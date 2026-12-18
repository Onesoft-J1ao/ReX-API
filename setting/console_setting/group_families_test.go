package console_setting

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeGroupFamiliesCanonicalisesTerms(t *testing.T) {
	// A prefix written with mixed case and separators must compare equal to the
	// loader's normalised form, otherwise `Go-Plan` would never match `goplan`.
	normalized, err := NormalizeGroupFamilies(`[
		{"id":"kimi","label":"Kimi","color":"#0f172a","prefixes":["Kimi","K3"]},
		{"id":"vectors","label":"Vectors","contains":["Re-rank","Go Plan"]}
	]`)
	require.NoError(t, err)
	assert.Contains(t, normalized, `"kimi"`)
	assert.Contains(t, normalized, `"k3"`)
	assert.Contains(t, normalized, `"rerank"`)
	assert.Contains(t, normalized, `"goplan"`)
	assert.NotContains(t, normalized, "Go Plan")
}

func TestNormalizeGroupFamiliesRejectsUnusableRules(t *testing.T) {
	cases := map[string]string{
		"missing id":       `[{"label":"X","prefixes":["a"]}]`,
		"missing label":    `[{"id":"x","prefixes":["a"]}]`,
		"no match terms":   `[{"id":"x","label":"X","prefixes":["  "],"contains":[]}]`,
		"duplicate id":     `[{"id":"x","label":"A","prefixes":["a"]},{"id":"x","label":"B","prefixes":["b"]}]`,
		"not an array":     `{"id":"x"}`,
		"blank match term": `[{"id":"x","label":"X","prefixes":[""]}]`,
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := NormalizeGroupFamilies(value)
			assert.Error(t, err, "value %s should be rejected", value)
		})
	}
}

func TestNormalizeGroupFamiliesAcceptsEmptyAsBuiltIn(t *testing.T) {
	for _, value := range []string{"", "  ", "[]", "null"} {
		normalized, err := NormalizeGroupFamilies(value)
		require.NoError(t, err, "value %q should mean 'keep the built-in rules'", value)
		assert.Equal(t, "[]", normalized)
	}
}

func TestGetGroupFamiliesReturnsNilWhenUnset(t *testing.T) {
	previous := consoleSetting.GroupFamilies
	t.Cleanup(func() { consoleSetting.GroupFamilies = previous })

	consoleSetting.GroupFamilies = "[]"
	assert.Nil(t, GetGroupFamilies())

	consoleSetting.GroupFamilies = `[{"id":"kimi","label":"Kimi","prefixes":["kimi"]}]`
	rules := GetGroupFamilies()
	require.Len(t, rules, 1)
	assert.Equal(t, "kimi", rules[0].ID)
	assert.Equal(t, []string{"kimi"}, rules[0].Prefixes)
}

func TestGetGroupFamiliesIgnoresCorruptValue(t *testing.T) {
	previous := consoleSetting.GroupFamilies
	t.Cleanup(func() { consoleSetting.GroupFamilies = previous })

	// A hand-edited database row must not take the pricing page down; the caller
	// treats nil as "use the built-ins".
	consoleSetting.GroupFamilies = "{not json"
	assert.Nil(t, GetGroupFamilies())
}

func TestNormalizeFamilyTermStripsSeparators(t *testing.T) {
	// Matching normalises both sides, so a separator difference in the operator's
	// rule or in the group name cannot make a rule miss.
	assert.Equal(t, "goplan", normalizeFamilyTerm(" Go_Plan "))
	assert.Equal(t, "kimi免费", normalizeFamilyTerm("Kimi-免费"))
}

// The normaliser rebuilds each rule from a fixed field list, so a field the list
// does not name is dropped on save. `icon` names the vendor mark the sidebar row
// draws instead of its colour dot, and losing it turned every family back into a
// dot the moment an operator saved the form.
func TestNormalizeGroupFamiliesKeepsTheVendorIcon(t *testing.T) {
	out, err := NormalizeGroupFamilies(`[
		{"id":"claude","label":"Claude","color":"#d97757","icon":"Anthropic","prefixes":["claude"]},
		{"id":"domestic","label":"国模 / 自部署","color":"#8b5cf6","prefixes":["glm"]}
	]`)
	require.NoError(t, err)

	var rules []GroupFamilyRule
	require.NoError(t, common.UnmarshalJsonStr(out, &rules))
	require.Len(t, rules, 2)

	assert.Equal(t, "Anthropic", rules[0].Icon)
	// A family with no single vendor behind it simply has no icon; the colour
	// still survives so the row can be drawn.
	assert.Empty(t, rules[1].Icon)
	assert.Equal(t, "#8b5cf6", rules[1].Color)
}
