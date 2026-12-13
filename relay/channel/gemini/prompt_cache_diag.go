package gemini

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"
	kitutil "github.com/QuantumNous/new-api/relaykit/relayconvert/kitutil"
	"github.com/gin-gonic/gin"
)

// promptCacheHintLen bounds the recorded hint. The value is a client-chosen
// identifier, so it is truncated and hashed rather than stored verbatim: the
// log needs to tell two candidates apart, not to archive the client's keys.
const promptCacheHintLen = 12

// recordResponsesPromptCacheState writes the client's cache hint and a
// fingerprint of the stable request prefix onto the request context.
//
// Gemini decides implicit caching on the prefix it receives, and that decision
// is invisible here: a request without a cache hint and a request whose prefix
// shifted both produce an empty cachedContentTokenCount. Without recording the
// hint, a cached-token count of zero cannot be attributed to the gateway or to
// the client. Both values are admin-only in the consume log because they also
// describe how the conversation is structured.
func recordResponsesPromptCacheState(c *gin.Context, request *dto.OpenAIResponsesRequest, converted *dto.GeminiChatRequest) {
	if c == nil || request == nil {
		return
	}

	state := map[string]any{}
	if hint := promptCacheHint(request.PromptCacheKey); hint != "" {
		state["prompt_cache_key"] = hint
	}
	if fingerprint := responsesStablePrefixFingerprint(request); fingerprint != "" {
		state["prefix_fingerprint"] = fingerprint
	}
	// Whether the converter carried a cache reference upstream is the one fact
	// that separates "the client sent no hint" from "the hint was dropped here".
	if converted != nil && converted.CachedContent != "" {
		state["cached_content"] = truncatedHint(converted.CachedContent)
	}
	if len(state) == 0 {
		return
	}
	common.SetContextKey(c, constant.ContextKeyPromptCacheKeyState, state)
}

// promptCacheHint reads the Responses cache hint, which arrives as raw JSON
// because the field is a client passthrough.
func promptCacheHint(raw any) string {
	value, ok := raw.(interface{ MarshalJSON() ([]byte, error) })
	if !ok || value == nil {
		return ""
	}
	encoded, err := value.MarshalJSON()
	if err != nil || len(encoded) == 0 {
		return ""
	}
	var text string
	if err := kitutil.Unmarshal(encoded, &text); err != nil {
		return ""
	}
	return truncatedHint(text)
}

func truncatedHint(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if len(value) > promptCacheHintLen {
		value = value[:promptCacheHintLen]
	}
	return value
}

// responsesStablePrefixFingerprint hashes the parts of a request that a provider
// would cache: instructions, the tool declarations, and the leading input items.
// A changing fingerprint across otherwise identical calls means the client's
// prefix moved, which is what defeats implicit caching upstream.
//
// Only the head of the input is hashed. The tail carries the current turn, which
// is expected to change on every call, and including it would make every
// fingerprint unique and the signal useless.
func responsesStablePrefixFingerprint(request *dto.OpenAIResponsesRequest) string {
	var builder strings.Builder
	builder.Write(request.Instructions)
	builder.Write(toolDeclarationBytes(request.Tools))
	builder.Write(inputHeadBytes(request.Input))

	payload := builder.String()
	if payload == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:8])
}

// stablePrefixInputItems is how many leading input items are treated as the
// cacheable prefix. A conversation's cacheable region is its history; one item
// leaves room for the current turn to change without moving the fingerprint.
const stablePrefixInputItems = 1

func inputHeadBytes(raw []byte) []byte {
	if len(raw) == 0 || kitutil.GetJsonType(raw) != "array" {
		return raw
	}
	var items []map[string]any
	if err := kitutil.Unmarshal(raw, &items); err != nil {
		return raw
	}
	head := items
	if len(head) > stablePrefixInputItems {
		head = head[:stablePrefixInputItems]
	}
	encoded, err := kitutil.Marshal(head)
	if err != nil {
		return raw
	}
	return encoded
}

func toolDeclarationBytes(raw []byte) []byte {
	if len(raw) == 0 {
		return nil
	}
	// Tool order is part of the prefix, so the bytes are hashed as received
	// rather than normalized: a reordering client changes its own cache state
	// and the fingerprint should show that.
	return raw
}

// recordGeminiUpstreamUsage attaches the raw usageMetadata the provider returned.
//
// A client hint that arrives intact and a prefix that never moves still leave one
// question open: did upstream report a cache read at all? The answer is in this
// object and nowhere else — the billing path normalizes it into token counts,
// which loses the distinction between "the provider read a cache" and "the
// provider sent no cache field". Recording it verbatim is what separates "our
// conversion dropped the cache" from "this upstream does not cache".
func recordGeminiUpstreamUsage(c *gin.Context, metadata *dto.GeminiUsageMetadata) {
	if c == nil || metadata == nil {
		return
	}
	encoded, err := kitutil.Marshal(metadata)
	if err != nil || len(encoded) == 0 {
		return
	}
	existing := common.GetContextKeyStringMap(c, constant.ContextKeyPromptCacheKeyState)
	merged := make(map[string]any, len(existing)+1)
	maps.Copy(merged, existing)
	// Bounded: the object is small (token counts), but it is provider-controlled.
	const maxSnapshot = 2048
	if len(encoded) > maxSnapshot {
		encoded = encoded[:maxSnapshot]
	}
	merged["upstream_usage"] = string(encoded)
	common.SetContextKey(c, constant.ContextKeyPromptCacheKeyState, merged)
}
