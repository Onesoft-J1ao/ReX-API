package service

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/bytedance/gopkg/util/gopool"
)

const contentReviewCleanupTickInterval = time.Hour

var contentReviewCleanupOnce sync.Once

// ContentCleanupRunning reports whether a prune is already in progress. The
// admin route and this task both delete from the same table, so they have to
// see each other: two concurrent prunes is how the original manual cleanup took
// the gateway down.
var contentCleanupMu sync.Mutex
var contentCleanupRunning bool

// StartContentReviewCleanupTask prunes stored content past the configured
// retention window without anyone having to press the button.
//
// The route that did this was manual only: the retention setting was read,
// displayed, and then ignored until an administrator remembered to open the
// console. On an installation where the table grows by tens of thousands of
// rows a day that meant the window described a policy the system had no way to
// keep, and the table kept every row it had ever accepted.
func StartContentReviewCleanupTask() {
	contentReviewCleanupOnce.Do(func() {
		if !common.IsMasterNode {
			return
		}
		gopool.Go(func() {
			common.SysLog("content review cleanup task started: tick=" + contentReviewCleanupTickInterval.String())
			ticker := time.NewTicker(contentReviewCleanupTickInterval)
			defer ticker.Stop()

			runContentReviewCleanupOnce()
			for range ticker.C {
				runContentReviewCleanupOnce()
			}
		})
	})
}

func runContentReviewCleanupOnce() {
	if !TryLockContentCleanup() {
		return
	}
	defer UnlockContentCleanup()

	seconds := operation_setting.ContentRetentionSeconds()
	if seconds <= 0 {
		// A retention of zero means "keep forever", not "delete everything
		// older than now". Skip rather than prune the whole table.
		return
	}
	cutoff := time.Now().Unix() - seconds

	pending, err := model.CountLogContentsBefore(cutoff)
	if err != nil {
		common.SysError("content review cleanup count failed: " + err.Error())
		return
	}
	if pending == 0 {
		return
	}

	deleted, runErr := model.DeleteLogContentsBefore(context.Background(), cutoff, func(running int64) {
		common.SysLog("content review cleanup progress: deleted=" + strconv.FormatInt(running, 10))
	})
	if runErr != nil {
		common.SysError("content review cleanup stopped: " + runErr.Error())
		return
	}
	common.SysLog("content review cleanup removed " + strconv.FormatInt(deleted, 10) + " rows")
}

// TryLockContentCleanup claims the prune slot. It answers false when another
// pass — the hourly task or an administrator's button — already holds it.
func TryLockContentCleanup() bool {
	contentCleanupMu.Lock()
	defer contentCleanupMu.Unlock()
	if contentCleanupRunning {
		return false
	}
	contentCleanupRunning = true
	return true
}

// UnlockContentCleanup releases the slot. A pass that returns early must call
// it too, or the task stays locked out until the next restart.
func UnlockContentCleanup() {
	contentCleanupMu.Lock()
	contentCleanupRunning = false
	contentCleanupMu.Unlock()
}

// ContentCleanupInProgress reports whether a prune is running.
func ContentCleanupInProgress() bool {
	contentCleanupMu.Lock()
	defer contentCleanupMu.Unlock()
	return contentCleanupRunning
}
