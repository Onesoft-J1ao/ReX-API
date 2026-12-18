package console_setting

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
)

// GroupFamilyRule is one operator-defined bucket in the model square's group
// list. A group belongs to the first rule that claims it, so the order is the
// precedence order.
//
// Matching is deliberately split into two lists instead of a regex: the group
// names on a deployment are operator data, and a prefix/contains pair covers
// every real case while staying readable in the settings form. Both lists are
// matched against the group name after lowercasing and dropping spaces,
// underscores and hyphens, which is the same normalisation the frontend applies
// to its built-in rules.
type GroupFamilyRule struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Color string `json:"color"`
	// Icon names a vendor mark for the family row. Absent means the row keeps
	// its colour dot, which is what an aggregate family (国模 / 自部署) needs
	// because no single vendor's logo speaks for it.
	Icon     string   `json:"icon,omitempty"`
	Prefixes []string `json:"prefixes"`
	Contains []string `json:"contains"`
}

// normalizeFamilyTerm lowercases a term and drops the separators that carry no
// meaning in a group name, so `go-plan`, `Go Plan` and `goplan` all compare
// equal on both sides.
func normalizeFamilyTerm(term string) string {
	lowered := strings.ToLower(strings.TrimSpace(term))
	replacer := strings.NewReplacer(" ", "", "_", "", "-", "")
	return replacer.Replace(lowered)
}

// NormalizeGroupFamilies validates and canonicalises operator-supplied family
// rules. An empty value is valid and means "keep the built-in rules"; anything
// else is rejected loudly rather than being silently dropped, because a rule
// the operator believes is active but that the loader discarded is worse than a
// save error.
func NormalizeGroupFamilies(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || trimmed == "[]" || trimmed == "null" {
		return "[]", nil
	}

	var rules []GroupFamilyRule
	if err := common.UnmarshalJsonStr(trimmed, &rules); err != nil {
		return "", fmt.Errorf("group families must be a JSON array: %w", err)
	}

	seen := make(map[string]struct{}, len(rules))
	canonical := make([]GroupFamilyRule, 0, len(rules))
	for index, rule := range rules {
		id := strings.TrimSpace(rule.ID)
		if id == "" {
			return "", fmt.Errorf("group family #%d is missing an id", index+1)
		}
		if _, exists := seen[id]; exists {
			return "", fmt.Errorf("group family id %q appears more than once", id)
		}
		seen[id] = struct{}{}

		label := strings.TrimSpace(rule.Label)
		if label == "" {
			return "", fmt.Errorf("group family %q is missing a label", id)
		}

		prefixes := make([]string, 0, len(rule.Prefixes))
		for _, prefix := range rule.Prefixes {
			if normalized := normalizeFamilyTerm(prefix); normalized != "" {
				prefixes = append(prefixes, normalized)
			}
		}
		contains := make([]string, 0, len(rule.Contains))
		for _, term := range rule.Contains {
			if normalized := normalizeFamilyTerm(term); normalized != "" {
				contains = append(contains, normalized)
			}
		}
		if len(prefixes) == 0 && len(contains) == 0 {
			// A rule that matches nothing would silently swallow nothing and
			// confuse the operator reading the form, so it is a validation error
			// rather than an accepted no-op.
			return "", fmt.Errorf("group family %q needs at least one prefix or contains term", id)
		}

		canonical = append(canonical, GroupFamilyRule{
			ID:       id,
			Label:    label,
			Color:    strings.TrimSpace(rule.Color),
			Icon:     strings.TrimSpace(rule.Icon),
			Prefixes: prefixes,
			Contains: contains,
		})
	}

	encoded, err := common.Marshal(canonical)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// GetGroupFamilies returns the operator-supplied rules, or an empty slice when
// none are configured. Callers treat empty as "use the built-in rules".
func GetGroupFamilies() []GroupFamilyRule {
	raw := strings.TrimSpace(consoleSetting.GroupFamilies)
	if raw == "" || raw == "[]" || raw == "null" {
		return nil
	}
	var rules []GroupFamilyRule
	if err := common.UnmarshalJsonStr(raw, &rules); err != nil {
		common.SysLog("failed to parse group family rules: " + err.Error())
		return nil
	}
	return rules
}
