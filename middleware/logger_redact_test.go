package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Gemini-compatible clients pass the API key as `?key=`, and this line is written
// to the container log and the reverse proxy's access log — both read by more
// people than the key's owner. The name stays so the line is still useful in a
// trace; only the value is masked.
func TestRedactSecretQueryParams(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "gemini key",
			in:   "/v1beta/models/gemini-4-neon:generateContent?key=sk-abc123",
			want: "/v1beta/models/gemini-4-neon:generateContent?key=***",
		},
		{
			name: "keeps non-secret parameters so the line still shows them",
			in:   "/v1/models?key=sk-abc&page=2&limit=50",
			want: "/v1/models?key=***&page=2&limit=50",
		},
		{
			name: "matches regardless of case",
			in:   "/v1/models?API_KEY=sk-abc",
			want: "/v1/models?API_KEY=***",
		},
		{
			name: "several secrets in one request",
			in:   "/x?token=aaa&sig=bbb&keep=me",
			want: "/x?token=***&sig=***&keep=me",
		},
		{
			name: "an empty value is still masked",
			in:   "/x?key=",
			want: "/x?key=***",
		},
		{
			name: "no query is left alone",
			in:   "/v1/models",
			want: "/v1/models",
		},
		{
			name: "an empty query is left alone",
			in:   "/v1/models?",
			want: "/v1/models?",
		},
		{
			name: "a parameter named like a secret keeps only its name",
			in:   "/x?secret=hunter2",
			want: "/x?secret=***",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, redactSecretQueryParams(tc.in))
		})
	}
}
