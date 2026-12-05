package model

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A byte-offset cut inside a multi-byte character produced invalid UTF-8, which
// MySQL rejected as error 1366 and the whole content-review sample was dropped.
func TestTruncateContentKeepsValidUTF8(t *testing.T) {
	filler := strings.Repeat("a", MaxStoredContentBytes-2)
	// Places a 3-byte character so the cut lands inside it.
	text := filler + "中文内容"

	out, truncated := truncateContent(text)

	require.True(t, truncated)
	assert.True(t, utf8.ValidString(out), "truncated sample must be valid UTF-8")
	assert.LessOrEqual(t, len(out), MaxStoredContentBytes)
	assert.True(t, strings.HasPrefix(text, out), "truncation keeps a prefix")
}

// Upstream clients can send bytes that were never valid UTF-8. The driver
// cannot store those either, so the readable part has to survive.
func TestTruncateContentDropsInvalidBytes(t *testing.T) {
	text := "正常内容" + "\xe6\xe2\x80\xa6\x0a" + "尾部"

	out, truncated := truncateContent(text)

	assert.False(t, truncated, "short input is not truncated")
	assert.True(t, utf8.ValidString(out), "output must be valid even for invalid input")
	assert.Contains(t, out, "正常内容")
	assert.Contains(t, out, "尾部")
}

func TestTruncateContentLeavesShortTextAlone(t *testing.T) {
	out, truncated := truncateContent("短内容")

	assert.False(t, truncated)
	assert.Equal(t, "短内容", out)
}
