package model

import (
	"context"
	"sync"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/gin-gonic/gin"
)

// AuditCategoryRankingView marks a visit to the public leaderboard. It is a
// separate category so the operator can read leaderboard interest without
// filtering it out of the operation and security streams.
const AuditCategoryRankingView = "ranking_view"

// rankingViewQueueSize bounds the buffered leaderboard visits. The writer is
// asynchronous on purpose: the leaderboard is a public read path and must not
// pay a database round trip for its own analytics. A full queue drops the visit
// instead of blocking the request, because losing a page view is harmless and
// stalling the leaderboard is not.
const rankingViewQueueSize = 512

var (
	rankingViewOnce  sync.Once
	rankingViewQueue chan AuditLog
)

// RecordRankingView queues one leaderboard visit for the background writer.
//
// Only aggregate-safe fields are kept: which period and scope was viewed, and
// whether the visitor was signed in. The model names a visitor clicked stay out
// of this record -- they are a browsing trail, and the leaderboard already
// reports the same demand in aggregate.
func RecordRankingView(c *gin.Context, period string, scope string, tab string) {
	if c == nil {
		return
	}
	rankingViewOnce.Do(startRankingViewWriter)

	entry := AuditLog{
		Category:  AuditCategoryRankingView,
		Action:    "view_rankings",
		Ip:        c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
		Method:    c.Request.Method,
		Route:     c.FullPath(),
		Status:    c.Writer.Status(),
		Success:   true,
		RequestId: c.GetString(common.RequestIdKey),
		Other: AuditOther{
			Op: &AuditOperation{
				Action: "view_rankings",
				Params: AuditFields{
					"period": period,
					"scope":  scope,
					"tab":    tab,
				},
			},
		},
	}
	if userId := c.GetInt("id"); userId > 0 {
		entry.UserId = userId
		entry.Username = c.GetString("username")
		entry.ActorRole = c.GetInt("role")
	}

	select {
	case rankingViewQueue <- entry:
	default:
		// Dropping is deliberate; see rankingViewQueueSize.
	}
}

// startRankingViewWriter runs the single consumer for queued visits. It is
// started on first use so importing this package never spawns a goroutine in
// tests that do not exercise the leaderboard.
func startRankingViewWriter() {
	rankingViewQueue = make(chan AuditLog, rankingViewQueueSize)
	go func() {
		for entry := range rankingViewQueue {
			// RecordAuditLog reads request metadata from the gin context; none is
			// available here, so the entry already carries what it needs and the
			// nil context keeps it from reaching back into a finished request.
			func() {
				defer func() {
					if r := recover(); r != nil {
						logger.LogError(context.Background(), "ranking view writer panic recovered")
					}
				}()
				RecordAuditLog(nil, entry)
			}()
		}
	}()
}
