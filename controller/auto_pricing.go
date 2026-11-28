package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/price_sentinel_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
)

const autoPricingTimeout = 30 * time.Second

var autoPricingTerm = regexp.MustCompile(`\b(p|c|cr|cc|cc1h|img|img_cr|img_o|image_count|request_count|seconds)\s*\*\s*([0-9]+(?:\.[0-9]+)?)`)
var autoPricingFixed = regexp.MustCompile(`\bfixed\(\s*([0-9]+(?:\.[0-9]+)?)\s*\)`)

type upstreamAutoPricingRow struct {
	ModelName    string   `json:"model_name"`
	ModelRatio   float64  `json:"model_ratio"`
	ModelPrice   float64  `json:"model_price"`
	Completion   float64  `json:"completion_ratio"`
	Cache        *float64 `json:"cache_ratio"`
	BillingMode  string   `json:"billing_mode"`
	BillingExpr  string   `json:"billing_expr"`
	EnableGroups []string `json:"enable_groups"`
	QuotaType    int      `json:"quota_type"`
}

type upstreamAutoPricingEnvelope struct {
	Success bool                     `json:"success"`
	Data    []upstreamAutoPricingRow `json:"data"`
}

type upstreamAutoGroup struct {
	Ratio float64 `json:"ratio"`
}

type autoPricingCandidate struct {
	Model      string
	Group      string
	Upstream   string
	Kind       string
	Scale      float64
	Ratio      float64
	Price      float64
	Completion float64
	Cache      *float64
	Expression string
}

type autoPricingSummary struct {
	Channels int      `json:"channels"`
	Priced   []string `json:"priced"`
	Skipped  []string `json:"skipped"`
	Blocked  []string `json:"blocked"`
}

func sourceNameForPricingURL(raw string) string {
	host := strings.ToLower(raw)
	switch {
	case strings.Contains(host, "furry.vg"):
		return "furry"
	case strings.Contains(host, "sheapi"):
		return "sheapi"
	case strings.Contains(host, "mcapple.top"):
		return "mcapple"
	default:
		return ""
	}
}

func autoPricingJSONOption(key string) (string, error) {
	options, err := model.AllOption()
	if err != nil {
		return "", err
	}
	for _, option := range options {
		if option.Key == key {
			return option.Value, nil
		}
	}
	return "", nil
}

func autoPricingHealthMappings() map[string]map[string][]string {
	raw, err := autoPricingJSONOption("perf_metrics_setting.upstream_health_groups")
	if err != nil || strings.TrimSpace(raw) == "" {
		return map[string]map[string][]string{}
	}
	var sourceMap map[string]map[string]string
	if json.Unmarshal([]byte(raw), &sourceMap) != nil {
		return map[string]map[string][]string{}
	}
	result := make(map[string]map[string][]string, len(sourceMap))
	for source, groups := range sourceMap {
		result[source] = make(map[string][]string, len(groups))
		for local, mapped := range groups {
			for _, upstream := range strings.Split(mapped, ",") {
				if upstream = strings.TrimSpace(upstream); upstream != "" {
					result[source][local] = append(result[source][local], upstream)
				}
			}
		}
	}
	return result
}

func autoPricingFetch(ctx context.Context, base, key string) ([]upstreamAutoPricingRow, map[string]float64, error) {
	client := &http.Client{Timeout: autoPricingTimeout}
	get := func(path string, target any) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Accept", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("upstream returned HTTP %d", resp.StatusCode)
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 12<<20))
		if err != nil {
			return err
		}
		return json.Unmarshal(body, target)
	}
	var pricing upstreamAutoPricingEnvelope
	if err := get("/api/pricing", &pricing); err != nil {
		return nil, nil, err
	}
	if !pricing.Success && len(pricing.Data) == 0 {
		return nil, nil, fmt.Errorf("upstream pricing response was not successful")
	}
	var groups struct {
		Success bool                         `json:"success"`
		Data    map[string]upstreamAutoGroup `json:"data"`
	}
	if err := get("/api/user/groups", &groups); err != nil {
		return nil, nil, err
	}
	rates := make(map[string]float64, len(groups.Data))
	for name, group := range groups.Data {
		if math.IsNaN(group.Ratio) || math.IsInf(group.Ratio, 0) || group.Ratio < 0 {
			continue
		}
		rates[name] = group.Ratio
	}
	return pricing.Data, rates, nil
}

func autoPricingScaleExpression(expression string, factor float64) (string, error) {
	if strings.TrimSpace(expression) == "" || factor <= 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return "", fmt.Errorf("invalid billing expression scale")
	}
	count := 0
	result := autoPricingTerm.ReplaceAllStringFunc(expression, func(term string) string {
		parts := autoPricingTerm.FindStringSubmatch(term)
		value := 0.0
		fmt.Sscanf(parts[2], "%f", &value)
		count++
		return strings.Replace(term, parts[2], fmt.Sprintf("%.8g", value*factor), 1)
	})
	result = autoPricingFixed.ReplaceAllStringFunc(result, func(term string) string {
		parts := autoPricingFixed.FindStringSubmatch(term)
		value := 0.0
		fmt.Sscanf(parts[1], "%f", &value)
		count++
		return "fixed(" + fmt.Sprintf("%.8g", value*factor) + ")"
	})
	if count == 0 {
		return "", fmt.Errorf("billing expression has no scalable price terms")
	}
	return result, nil
}

func autoPricingIsSentinel(row upstreamAutoPricingRow) bool {
	return math.Abs(row.ModelRatio-37.5) < 1e-9 && row.Completion == 1 &&
		strings.TrimSpace(row.BillingExpr) == "" && row.ModelPrice <= 0
}

func autoPricingResolveGroup(channel *model.Channel, row upstreamAutoPricingRow, rates map[string]float64, mappings map[string]map[string][]string) (string, float64, error) {
	source := sourceNameForPricingURL(channel.GetBaseURL())
	preferred := make([]string, 0)
	for _, local := range channel.GetGroups() {
		preferred = append(preferred, mappings[source][local]...)
	}
	seen := make(map[string]struct{})
	candidates := make([]string, 0)
	for _, name := range preferred {
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		if _, ok := rates[name]; ok && containsString(row.EnableGroups, name) {
			candidates = append(candidates, name)
		}
	}
	if len(candidates) == 0 {
		for _, name := range row.EnableGroups {
			if _, ok := rates[name]; ok {
				candidates = append(candidates, name)
			}
		}
	}
	if len(candidates) == 0 {
		return "", 0, fmt.Errorf("no authenticated upstream group matches channel %d and model %s", channel.Id, row.ModelName)
	}
	rate := rates[candidates[0]]
	for _, candidate := range candidates[1:] {
		if math.Abs(rates[candidate]-rate) > 1e-9 {
			return "", 0, fmt.Errorf("ambiguous upstream groups for channel %d model %s: %s", channel.Id, row.ModelName, strings.Join(candidates, ","))
		}
	}
	return candidates[0], rate, nil
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func autoPricingJSON(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

// runAutomaticPricingSync fills only unpriced models. Existing prices are
// deliberately immutable here; manual pricing always wins over automation.
func runAutomaticPricingSync(ctx context.Context) autoPricingSummary {
	summary := autoPricingSummary{}
	if !common.GetEnvOrDefaultBool("AUTO_PRICE_SYNC_ENABLED", true) {
		return summary
	}
	channels, err := model.GetAllChannels(0, 0, true, true)
	if err != nil {
		common.SysLog("auto pricing: query channels failed: " + err.Error())
		return summary
	}
	mappings := autoPricingHealthMappings()
	margin := price_sentinel_setting.GetMarginPercent()
	if margin < 0 || margin >= 1 {
		margin = 0.2
	}
	groupRatios := ratio_setting.GetGroupRatioCopy()
	modelRatios := ratio_setting.GetModelRatioCopy()
	modelPrices := ratio_setting.GetModelPriceCopy()
	completion := ratio_setting.GetCompletionRatioCopy()
	cache := ratio_setting.GetCacheRatioCopy()
	billingModes := billing_setting.GetBillingModeCopy()
	billingExprs := billing_setting.GetBillingExprCopy()
	groupSources := billing_setting.GetGroupPricingSourceCopy()
	groupRatiosOverride := billing_setting.GetGroupModelRatioCopy()
	groupCompletion := billing_setting.GetGroupModelCompletionRatioCopy()
	groupCache := billing_setting.GetGroupModelCacheRatioCopy()
	activeGroups := make(map[string]map[string]struct{})
	for _, channel := range channels {
		if channel.Status != common.ChannelStatusEnabled {
			continue
		}
		for _, group := range channel.GetGroups() {
			for _, modelName := range channel.GetModels() {
				if activeGroups[modelName] == nil {
					activeGroups[modelName] = make(map[string]struct{})
				}
				activeGroups[modelName][group] = struct{}{}
			}
		}
	}
	candidates := make(map[string][]autoPricingCandidate)
	seenChannels := 0
	for _, channel := range channels {
		if ctx != nil && ctx.Err() != nil {
			break
		}
		if channel.Status != common.ChannelStatusEnabled || sourceNameForPricingURL(channel.GetBaseURL()) == "" {
			continue
		}
		key, _, apiErr := channel.GetNextEnabledKey()
		if apiErr != nil || strings.TrimSpace(key) == "" {
			continue
		}
		rows, rates, fetchErr := autoPricingFetch(ctx, channel.GetBaseURL(), strings.TrimSpace(key))
		if fetchErr != nil {
			common.SysLog(fmt.Sprintf("auto pricing: channel %d fetch failed: %v", channel.Id, fetchErr))
			continue
		}
		seenChannels++
		byName := make(map[string]upstreamAutoPricingRow, len(rows))
		for _, row := range rows {
			byName[row.ModelName] = row
		}
		mapping := map[string]string{}
		if channel.ModelMapping != nil {
			_ = json.Unmarshal([]byte(*channel.ModelMapping), &mapping)
		}
		for _, localModel := range channel.GetModels() {
			if _, exists := modelRatios[localModel]; exists || modelPrices[localModel] > 0 || strings.TrimSpace(billingExprs[localModel]) != "" {
				summary.Skipped = append(summary.Skipped, localModel)
				continue
			}
			upstreamName := localModel
			if mapped := mapping[localModel]; mapped != "" {
				upstreamName = mapped
			}
			row, ok := byName[upstreamName]
			if !ok {
				continue
			}
			if autoPricingIsSentinel(row) {
				summary.Blocked = append(summary.Blocked, localModel+": upstream price sentinel")
				continue
			}
			upstreamGroup, upstreamRate, groupErr := autoPricingResolveGroup(channel, row, rates, mappings)
			if groupErr != nil {
				summary.Blocked = append(summary.Blocked, localModel+": "+groupErr.Error())
				continue
			}
			for _, localGroup := range channel.GetGroups() {
				localRate, ok := groupRatios[localGroup]
				if !ok || localRate <= 0 {
					continue
				}
				factor := upstreamRate / (localRate * (1 - margin))
				candidate := autoPricingCandidate{Model: localModel, Group: localGroup, Upstream: upstreamGroup, Scale: factor, Completion: row.Completion, Cache: row.Cache}
				switch {
				case strings.TrimSpace(row.BillingExpr) != "":
					candidate.Kind = "expr"
					candidate.Expression, groupErr = autoPricingScaleExpression(row.BillingExpr, factor)
				case row.QuotaType == 1 || row.ModelPrice > 0:
					candidate.Kind = "price"
					candidate.Price = row.ModelPrice * factor
				case row.ModelRatio >= 0:
					candidate.Kind = "ratio"
					candidate.Ratio = row.ModelRatio * factor
				default:
					groupErr = fmt.Errorf("no trustworthy upstream price")
				}
				if groupErr != nil {
					summary.Blocked = append(summary.Blocked, localModel+": "+groupErr.Error())
					continue
				}
				candidates[localModel] = append(candidates[localModel], candidate)
			}
		}
	}
	for modelName, items := range candidates {
		if len(items) == 0 {
			continue
		}
		groups := activeGroups[modelName]
		covered := make(map[string]struct{})
		kind := items[0].Kind
		scale := items[0].Scale
		expression := items[0].Expression
		valid := true
		for _, item := range items {
			covered[item.Group] = struct{}{}
			if item.Kind != kind || math.Abs(item.Scale-scale) > 1e-9 || (kind == "expr" && item.Expression != expression) {
				valid = false
			}
		}
		if !valid || len(covered) != len(groups) {
			summary.Blocked = append(summary.Blocked, modelName+": active groups have different or incomplete pricing sources")
			continue
		}
		for _, item := range items {
			groupSources[item.Group] = ensureStringMap(groupSources, item.Group)
			groupSources[item.Group][modelName] = map[string]string{"ratio": "ratio", "price": "price", "expr": "tiered_expr"}[kind]
			if kind == "ratio" {
				groupRatiosOverride[item.Group] = ensureFloatMap(groupRatiosOverride, item.Group)
				groupRatiosOverride[item.Group][modelName] = item.Ratio
				if item.Completion > 0 {
					groupCompletion[item.Group] = ensureFloatMap(groupCompletion, item.Group)
					groupCompletion[item.Group][modelName] = item.Completion
				}
				if item.Cache != nil {
					groupCache[item.Group] = ensureFloatMap(groupCache, item.Group)
					groupCache[item.Group][modelName] = *item.Cache
				}
			}
		}
		if kind == "ratio" {
			modelRatios[modelName] = items[0].Ratio
			if items[0].Completion > 0 {
				completion[modelName] = items[0].Completion
			}
			if items[0].Cache != nil {
				cache[modelName] = *items[0].Cache
			}
		} else if kind == "price" {
			modelPrices[modelName] = items[0].Price
		} else {
			billingModes[modelName] = billing_setting.BillingModeTieredExpr
			billingExprs[modelName] = expression
		}
		summary.Priced = append(summary.Priced, modelName)
	}
	if len(summary.Priced) == 0 {
		return summary
	}
	values := map[string]string{
		"ModelRatio": autoPricingJSON(modelRatios), "ModelPrice": autoPricingJSON(modelPrices),
		"CompletionRatio": autoPricingJSON(completion), "CacheRatio": autoPricingJSON(cache),
		"billing_setting.billing_mode": autoPricingJSON(billingModes), "billing_setting.billing_expr": autoPricingJSON(billingExprs),
		"billing_setting.group_pricing_source":         autoPricingJSON(groupSources),
		"billing_setting.group_model_ratio":            autoPricingJSON(groupRatiosOverride),
		"billing_setting.group_model_completion_ratio": autoPricingJSON(groupCompletion),
		"billing_setting.group_model_cache_ratio":      autoPricingJSON(groupCache),
	}
	if err := model.UpdateOptionsBulk(values); err != nil {
		common.SysLog("auto pricing: atomic option update failed: " + err.Error())
		return autoPricingSummary{Channels: seenChannels, Blocked: append(summary.Blocked, "write failed: "+err.Error())}
	}
	summary.Channels = seenChannels
	sort.Strings(summary.Priced)
	return summary
}

func ensureStringMap(values map[string]map[string]string, group string) map[string]string {
	if values[group] == nil {
		values[group] = make(map[string]string)
	}
	return values[group]
}

func ensureFloatMap(values map[string]map[string]float64, group string) map[string]float64 {
	if values[group] == nil {
		values[group] = make(map[string]float64)
	}
	return values[group]
}
