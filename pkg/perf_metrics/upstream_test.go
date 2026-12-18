package perfmetrics

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/setting/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withUpstreamSetting(t *testing.T, url string) {
	t.Helper()
	saved := map[string]string{}
	require.NoError(t, config.GlobalConfig.SaveToDB(func(key, value string) error {
		saved[key] = value
		return nil
	}))
	resetUpstreamCache()
	t.Cleanup(func() {
		require.NoError(t, config.GlobalConfig.LoadFromDB(saved))
		resetUpstreamCache()
	})
	require.NoError(t, config.GlobalConfig.LoadFromDB(map[string]string{
		"perf_metrics_setting.upstream_summary_url": url,
		"perf_metrics_setting.upstream_enabled":     "true",
	}))
}

func resetUpstreamCache() {
	upstreamSummaryCache.Lock()
	upstreamSummaryCache.entries = nil
	upstreamSummaryCache.Unlock()
}

// primeUpstreamMirror runs the same refresh the background loop runs, so the
// assertions below read the cache a request would read.
func primeUpstreamMirror(t *testing.T, hours int) {
	t.Helper()
	refreshUpstreamSummary(hours)
}

func upstreamServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

// Our own rows win for a model we served. They are the only figures about this
// deployment and the only ones that can be split by group; letting the mirror
// overwrite them is what made every group report one instance's blended number.
// withSourceConfig installs the mirror configuration the resolver reads. The
// resolver used to be a hard-coded switch, so a new upstream needed a rebuild;
// these tests pin the configuration-driven behaviour instead.
func withSourceConfig(t *testing.T, urls map[string]string, hosts map[string]string) {
	t.Helper()
	saved := map[string]string{}
	require.NoError(t, config.GlobalConfig.SaveToDB(func(key, value string) error {
		saved[key] = value
		return nil
	}))
	t.Cleanup(func() {
		require.NoError(t, config.GlobalConfig.LoadFromDB(saved))
		resetUpstreamCache()
	})
	urlsJSON, err := json.Marshal(urls)
	require.NoError(t, err)
	hostsJSON, err := json.Marshal(hosts)
	require.NoError(t, err)
	require.NoError(t, config.GlobalConfig.LoadFromDB(map[string]string{
		"perf_metrics_setting.upstream_summary_urls": string(urlsJSON),
		"perf_metrics_setting.upstream_source_hosts": string(hostsJSON),
	}))
}

// Sources are resolved from configuration, not a hard-coded switch: adding an
// upstream must be an options change. This fails if somebody reintroduces a
// per-provider branch for a deployment that only needs a new summary URL.
func TestUpstreamSourceIsResolvedFromConfiguredSummaryURLs(t *testing.T) {
	withSourceConfig(t, map[string]string{
		"furry":    "https://api.furry.vg/api/perf-metrics/summary",
		"sheapi":   "https://www.sheapi.cc/api/perf-metrics/summary",
		"mcapple":  "https://api.mcapple.top/api/perf-metrics/summary",
		"a6api":    "https://api.a6api.vip/api/perf-metrics/summary",
		"newco":    "https://api.newco.example/api/perf-metrics/summary",
		"noScheme": "gateway.another.example/api/perf-metrics/summary",
	}, nil)

	cases := map[string]string{
		"https://api.furry.vg":          "furry",
		"https://ai.furry.vg/v1":        "furry",
		"https://www.sheapi.cc":         "sheapi",
		"https://api.mcapple.top":       "mcapple",
		"https://api.a6api.vip":         "a6api",
		"https://api.a6api.vip/v1":      "a6api",
		"https://api.newco.example":     "newco",
		"GATEWAY.ANOTHER.EXAMPLE":       "noScheme",
		"https://unrelated.example.com": "",
		"":                              "",
	}
	for base, want := range cases {
		assert.Equal(t, want, upstreamSourceForBaseURL(base), "base URL %q", base)
	}
}

// An upstream whose API host shares no domain with its summary host is pinned
// explicitly instead of getting a code branch.
func TestUpstreamSourcePinsAnExactHost(t *testing.T) {
	withSourceConfig(t,
		map[string]string{"mirrorco": "https://mirror.example/api/perf-metrics/summary"},
		map[string]string{"api.elsewhere.example": "mirrorco"},
	)

	assert.Equal(t, "mirrorco", upstreamSourceForBaseURL("https://api.elsewhere.example"))
	assert.Equal(t, "mirrorco", upstreamSourceForBaseURL("https://mirror.example"))
	assert.Equal(t, "", upstreamSourceForBaseURL("https://other.example"))
}

func TestMergeUpstreamModelsKeepsOurRowsForSharedModels(t *testing.T) {
	server := upstreamServer(t, `{"success":true,"data":{"models":[
		{"model_name":"shared","avg_latency_ms":1234,"success_rate":99.5,"avg_tps":42.5}
	]}}`)
	withUpstreamSetting(t, server.URL)
	primeUpstreamMirror(t, 24)

	local := []ModelSummary{
		{ModelName: "shared", AvgLatencyMs: 9999, SuccessRate: 10, AvgTps: 1, RequestCount: 50},
		{ModelName: "local-only", AvgLatencyMs: 500, SuccessRate: 88, AvgTps: 20, RequestCount: 5},
	}

	merged := mergeUpstreamModels(local, 24)

	byName := map[string]ModelSummary{}
	for _, model := range merged {
		byName[model.ModelName] = model
	}
	require.Len(t, merged, 2)
	assert.EqualValues(t, 9999, byName["shared"].AvgLatencyMs, "our own rows must not be replaced by the mirror")
	assert.EqualValues(t, 10, byName["shared"].SuccessRate)
	assert.Empty(t, byName["shared"].Source, "a locally measured model carries no mirror marker")
	assert.EqualValues(t, 500, byName["local-only"].AvgLatencyMs)
}

// A model we carried no traffic for is filled from the mirror, and marked so a
// group-scoped card can tell it is another deployment's blended number rather
// than a reading of the group on screen.
func TestMergeUpstreamModelsMarksModelsOnlyTheMirrorKnows(t *testing.T) {
	server := upstreamServer(t, `{"success":true,"data":{"models":[
		{"model_name":"mirrored-only","avg_latency_ms":1234,"success_rate":43.9,"avg_tps":42.5}
	]}}`)
	withUpstreamSetting(t, server.URL)
	primeUpstreamMirror(t, 24)

	merged := mergeUpstreamModels([]ModelSummary{
		{ModelName: "local-model", AvgLatencyMs: 500, SuccessRate: 88, RequestCount: 5},
	}, 24)

	byName := map[string]ModelSummary{}
	for _, model := range merged {
		byName[model.ModelName] = model
	}
	require.Contains(t, byName, "mirrored-only")
	assert.Equal(t, SourceMirror, byName["mirrored-only"].Source,
		"a mirrored figure with no group dimension must be labelled as such")
	assert.Zero(t, byName["mirrored-only"].RequestCount,
		"we carried none of that traffic, so it has no request count")
}

// A model we have actually served sorts ahead of a mirrored one, because only
// local models carry a request count.
func TestMergeUpstreamModelsSortsLocallyServedFirst(t *testing.T) {
	server := upstreamServer(t, `{"success":true,"data":{"models":[
		{"model_name":"mirrored-a","avg_latency_ms":10,"success_rate":90,"avg_tps":1},
		{"model_name":"mirrored-b","avg_latency_ms":20,"success_rate":90,"avg_tps":1}
	]}}`)
	withUpstreamSetting(t, server.URL)
	primeUpstreamMirror(t, 24)

	merged := mergeUpstreamModels([]ModelSummary{
		{ModelName: "ours", RequestCount: 7},
	}, 24)

	require.Len(t, merged, 3)
	assert.Equal(t, "ours", merged[0].ModelName)
}

// An unreachable upstream must not empty the page: our own numbers still serve.
func TestMergeUpstreamModelsFallsBackWhenUpstreamFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	withUpstreamSetting(t, server.URL)
	primeUpstreamMirror(t, 24)

	local := []ModelSummary{{ModelName: "ours", AvgLatencyMs: 321, RequestCount: 3}}
	merged := mergeUpstreamModels(local, 24)

	require.Len(t, merged, 1)
	assert.Equal(t, "ours", merged[0].ModelName)
	assert.EqualValues(t, 321, merged[0].AvgLatencyMs)
}

// The upstream is a third party; turning it off must leave our data untouched.
func TestMergeUpstreamModelsRespectsDisabledSetting(t *testing.T) {
	withUpstreamSetting(t, "http://127.0.0.1:1/never-called")
	require.NoError(t, config.GlobalConfig.LoadFromDB(map[string]string{
		"perf_metrics_setting.upstream_enabled": "false",
	}))
	primeUpstreamMirror(t, 24)

	local := []ModelSummary{{ModelName: "ours", RequestCount: 1}}
	merged := mergeUpstreamModels(local, 24)

	require.Len(t, merged, 1)
	assert.Equal(t, "ours", merged[0].ModelName)
}

// The upstream answers in 7-19s, far longer than a page load can wait, so a
// request must never perform the fetch: it reads whatever the refresh stored.
func TestFetchUpstreamSummaryNeverCallsTheUpstream(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"models":[
			{"model_name":"mirrored","avg_latency_ms":10,"success_rate":90,"avg_tps":1}
		]}}`))
	}))
	t.Cleanup(server.Close)
	withUpstreamSetting(t, server.URL)

	// No refresh has run yet, so there is nothing to serve.
	_, ok := fetchUpstreamSummary(24)
	require.False(t, ok, "a cold mirror reports no data instead of fetching")
	require.Zero(t, calls, "reading the mirror must not touch the network")

	primeUpstreamMirror(t, 24)
	result, ok := fetchUpstreamSummary(24)
	require.True(t, ok)
	require.Len(t, result.Models, 1)
	require.Equal(t, 1, calls, "only the refresh fetched")
}

// Each window keeps its own mirror, so asking for hours=1 never returns the
// 24-hour numbers under a different label.
func TestFetchUpstreamSummaryIsKeyedByWindow(t *testing.T) {
	server := upstreamServer(t, `{"success":true,"data":{"models":[
		{"model_name":"mirrored","avg_latency_ms":10,"success_rate":90,"avg_tps":1}
	]}}`)
	withUpstreamSetting(t, server.URL)
	primeUpstreamMirror(t, 24)

	_, ok := fetchUpstreamSummary(1)
	assert.False(t, ok, "a window nobody refreshed has no mirror")

	result, ok := fetchUpstreamSummary(24)
	require.True(t, ok)
	require.Len(t, result.Models, 1)
}

// The detail view falls back to the mirror for a model this instance mirrors but
// has not carried traffic for, so its headline numbers are not blank.
func TestUpstreamModelSummaryBacksTheDetailView(t *testing.T) {
	server := upstreamServer(t, `{"success":true,"data":{"models":[
		{"model_name":"mirrored","avg_latency_ms":1234,"success_rate":99.5,"avg_tps":42.5}
	]}}`)
	withUpstreamSetting(t, server.URL)
	primeUpstreamMirror(t, 24)

	mirrored, ok := upstreamModelSummary("mirrored", 24)
	require.True(t, ok)
	assert.EqualValues(t, 1234, mirrored.AvgLatencyMs)
	assert.EqualValues(t, 99.5, mirrored.SuccessRate)
	assert.EqualValues(t, 42.5, mirrored.AvgTps)

	_, ok = upstreamModelSummary("never-seen", 24)
	assert.False(t, ok)
}

// The refresh loop retries soon after a cold start, and the signal for "still
// cold" is this return value. A failing upstream must report false so the loop
// retries, and a good one must report true so it settles into the normal cadence.
func TestRefreshUpstreamSummaryReportsWhetherTheMirrorWasStored(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(failing.Close)
	withUpstreamSetting(t, failing.URL)
	assert.False(t, refreshUpstreamSummary(24),
		"a failed fetch must report that the mirror stayed cold")

	good := upstreamServer(t, `{"success":true,"data":{"models":[
		{"model_name":"mirrored","avg_latency_ms":10,"success_rate":90,"avg_tps":1}
	]}}`)
	require.NoError(t, config.GlobalConfig.LoadFromDB(map[string]string{
		"perf_metrics_setting.upstream_summary_url": good.URL,
	}))
	assert.True(t, refreshUpstreamSummary(24),
		"a stored fetch must report that the mirror is warm")
}

// A group can sell a model under a name the supplier does not use: a dated build
// is advertised locally while the upstream keys the same model without the
// suffix. The mapping on the channel is what bridges them, and the mirror used to
// look the row up by the local name alone, so the group showed no health at all.
func TestUpstreamModelNameForRowPrefersTheChannelMapping(t *testing.T) {
	t.Parallel()

	// No database is open here, so the mapping lookup cannot answer and the local
	// name has to survive untouched rather than blanking the row.
	assert.Equal(t, "deepseek-v4.1-flash-1214",
		upstreamModelNameForRow("B200自部署", "sheapi", "deepseek-v4.1-flash-1214"))
}
