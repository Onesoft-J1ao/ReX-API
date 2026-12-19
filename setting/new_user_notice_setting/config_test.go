package new_user_notice_setting

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewUserNoticeValidation(t *testing.T) {
	require.NoError(t, ValidateOption(LinkURLKey, "/wallet"))
	require.NoError(t, ValidateOption(LinkURLKey, "https://example.com/package"))
	require.Error(t, ValidateOption(LinkURLKey, "javascript:alert(1)"))
	require.Error(t, ValidateOption(LinkURLKey, "//evil.example"))
	require.NoError(t, ValidateOption(MaxAgeDaysKey, "7"))
	require.Error(t, ValidateOption(MaxAgeDaysKey, "-1"))
	require.NoError(t, ValidateOption(EnabledKey, "true"))
	require.Error(t, ValidateOption(EnabledKey, "maybe"))
}
