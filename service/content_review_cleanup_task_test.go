package service

import (
	"testing"

	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/assert"
)

// A retention of zero is the "keep forever" value. The cleanup task must read it
// as such: subtracting zero from now would make every stored row older than the
// cutoff and the first tick would empty the whole table.
func TestContentReviewCleanupSkipsWhenRetentionIsUnset(t *testing.T) {
	setting := operation_setting.GetContentReviewSetting()
	previous := setting.RetentionDays
	t.Cleanup(func() { setting.RetentionDays = previous })

	setting.RetentionDays = 0
	assert.Equal(t, int64(0), operation_setting.ContentRetentionSeconds())

	setting.RetentionDays = 1
	assert.Equal(t, int64(86400), operation_setting.ContentRetentionSeconds())
}
