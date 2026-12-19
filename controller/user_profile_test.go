package controller

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/assert"
)

func TestBuildSelfUserDataIncludesGitHubCreatedAt(t *testing.T) {
	const createdAt int64 = 1_646_880_000

	data := buildSelfUserData(&model.User{
		Id:              7,
		Username:        "github-user",
		Role:            common.RoleCommonUser,
		Status:          common.UserStatusEnabled,
		GitHubId:        "12345",
		GitHubCreatedAt: createdAt,
	})

	assert.Equal(t, "12345", data["github_id"])
	assert.Equal(t, createdAt, data["github_created_at"])
}

// A notify URL is stored per user and fetched by the server on that user's
// behalf. `url.ParseRequestURI` alone accepts any absolute URI, so a stored value
// could name a scheme the notifier cannot speak, and nothing stopped it from
// naming an internal host.
func TestValidateNotifyURLRejectsNonFetchableAddresses(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		"file:///etc/passwd",
		"gopher://127.0.0.1:6379/_INFO",
		"data:text/plain,hello",
		"not-a-url",
		"//no-scheme.example.com/hook",
	} {
		if err := validateNotifyURL(raw); err == nil {
			t.Errorf("validateNotifyURL(%q) accepted a non-http(s) address", raw)
		}
	}
}
