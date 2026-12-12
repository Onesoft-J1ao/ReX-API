package model

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
)

// LogContent stores the request text and the assistant reply of one relay
// request, for human content review. It is only written when the review switch
// is on, and it is keyed by request_id so the usage-log row (which the user can
// see) carries nothing but ids — the bodies live here, behind admin-only
// endpoints.
type LogContent struct {
	Id        int64  `json:"id" gorm:"primaryKey"`
	RequestId string `json:"request_id" gorm:"type:varchar(64);uniqueIndex"`
	UserId    int    `json:"user_id" gorm:"index"`
	CreatedAt int64  `json:"created_at" gorm:"bigint;index"`
	// RequestText is the prompt exactly as the client sent it (user+system
	// messages serialized), truncated to MaxStoredContentBytes.
	RequestText string `json:"request_text" gorm:"type:mediumtext"`
	// ResponseText is the assistant-visible reply (reasoning and tool payloads
	// are not kept), truncated the same way.
	ResponseText string `json:"response_text" gorm:"type:mediumtext"`
	ModelName    string `json:"model_name" gorm:"type:varchar(191);default:''"`
	TokenName    string `json:"token_name" gorm:"type:varchar(191);default:''"`
	Truncated    bool   `json:"truncated" gorm:"default:false"`
}

const (
	// MaxStoredContentBytes bounds one side of a stored exchange. 64 KiB is
	// enough for review purposes; a full transcript belongs to the caller.
	MaxStoredContentBytes = 64 << 10
)

func (LogContent) TableName() string {
	return "log_contents"
}

func truncateContent(text string) (string, bool) {
	truncated := len(text) > MaxStoredContentBytes
	if truncated {
		// Cutting at a byte offset splits a multi-byte character whenever the
		// boundary lands inside one. MySQL rejects that outright as invalid
		// UTF-8 (error 1366) and the whole review sample is lost, so step back
		// to the last character boundary first.
		cut := MaxStoredContentBytes
		for cut > 0 && !utf8.RuneStart(text[cut]) {
			cut--
		}
		text = text[:cut]
	}
	if utf8.ValidString(text) {
		return text, truncated
	}
	// Upstream clients can send bytes that were never valid UTF-8; neither the
	// driver nor MySQL will store those, so drop the unencodable runes and keep
	// the readable part of the sample.
	return strings.ToValidUTF8(text, ""), truncated
}

// UpsertLogContent stores or replaces the bodies for one request. Failure to
// write is logged, never fatal: billing already happened, and losing a review
// sample is better than failing the request.
func UpsertLogContent(requestId string, userId int64, modelName, tokenName, requestText, responseText string) {
	if requestId == "" {
		return
	}
	reqText, reqTrunc := truncateContent(requestText)
	respText, respTrunc := truncateContent(responseText)
	row := LogContent{
		RequestId:    requestId,
		UserId:       int(userId),
		CreatedAt:    time.Now().Unix(),
		RequestText:  reqText,
		ResponseText: respText,
		ModelName:    modelName,
		TokenName:    tokenName,
		Truncated:    reqTrunc || respTrunc,
	}
	// 先按 request_id 找行；找到就只覆盖本次带来的非空字段，避免写入回复时
	// 把先前存好的 request_text 清空。
	var existing LogContent
	err := LOG_DB.Where("request_id = ?", requestId).First(&existing).Error
	if err == nil {
		updates := map[string]any{
			"user_id":    row.UserId,
			"model_name": row.ModelName,
			"token_name": row.TokenName,
			"truncated":  row.Truncated,
		}
		if reqText != "" {
			updates["request_text"] = reqText
		}
		if respText != "" {
			updates["response_text"] = respText
		}
		err = LOG_DB.Model(&LogContent{}).Where("id = ?", existing.Id).Updates(updates).Error
	} else {
		err = LOG_DB.Create(&row).Error
	}
	if err != nil {
		common.SysError("log_content: upsert failed: " + err.Error())
	}
}

// GetLogContentById returns one stored exchange for an admin viewer.
func GetLogContentById(id int64) (*LogContent, error) {
	var row LogContent
	err := LOG_DB.First(&row, "id = ?", id).Error
	return &row, err
}

// GetLogContentByRequest returns the stored exchange for one request.
func GetLogContentByRequest(requestId string) (*LogContent, error) {
	var row LogContent
	err := LOG_DB.First(&row, "request_id = ?", requestId).Error
	return &row, err
}

// GetLogContentsPage lists stored exchanges, newest first.
func GetLogContentsPage(startIdx, num int, usernameLike string, startTimestamp, endTimestamp int64) ([]*LogContent, int64, error) {
	if startIdx < 0 {
		startIdx = 0
	}
	if num <= 0 || num > 200 {
		num = 50
	}
	query := LOG_DB.Model(&LogContent{})
	if usernameLike != "" {
		query = query.Where("user_id IN (?)",
			LOG_DB.Table("users").Select("id").Where("username LIKE ?", "%"+usernameLike+"%"))
	}
	if startTimestamp > 0 {
		query = query.Where("created_at >= ?", startTimestamp)
	}
	if endTimestamp > 0 {
		query = query.Where("created_at <= ?", endTimestamp)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []*LogContent
	err := query.Order("id desc").Offset(startIdx).Limit(num).Find(&rows).Error
	return rows, total, err
}

// logContentDeleteBatch bounds one delete statement.
//
// A single `DELETE ... WHERE created_at < ?` over the whole history is what took
// the gateway down: every row writes an undo record, and a row here carries up
// to two mediumtext columns, so a few thousand of them hold the transaction open
// long enough to fill the buffer pool and saturate the disk. Because the usage
// logs and the user table live in the same database, that also starved login and
// the relay path — the site looked dead, not slow.
//
// 200 rows is a few megabytes of undo at the observed average row size, which
// InnoDB clears between statements instead of accumulating.
const logContentDeleteBatch = 200

// logContentDeletePause gives the storage layer room to breathe between batches.
// Without it the loop still issues back-to-back deletes and keeps the I/O queue
// full, which is exactly the condition that made the site unreachable.
const logContentDeletePause = 50 * time.Millisecond

// DeleteLogContentsBefore prunes rows older than the retention window in bounded
// batches, calling progress with the running total after each one.
//
// `ctx` is what makes this cancellable: the caller can stop a long prune when
// the admin navigates away, and the loop exits between batches rather than
// mid-statement. A nil ctx runs to completion.
func DeleteLogContentsBefore(ctx context.Context, cutoff int64, progress func(deleted int64)) (int64, error) {
	var total int64
	for {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return total, err
			}
		}

		// Collect the ids first, then delete by primary key. `DELETE ... LIMIT`
		// is not portable across the three supported databases, and selecting
		// ids keeps every statement on the primary key so the cost of a batch
		// does not depend on how much history is left.
		var ids []int64
		if err := LOG_DB.Model(&LogContent{}).
			Where("created_at < ?", cutoff).
			Order("id").
			Limit(logContentDeleteBatch).
			Pluck("id", &ids).Error; err != nil {
			return total, err
		}
		if len(ids) == 0 {
			return total, nil
		}

		result := LOG_DB.Where("id IN ?", ids).Delete(&LogContent{})
		if result.Error != nil {
			return total, result.Error
		}
		total += result.RowsAffected
		if progress != nil {
			progress(total)
		}
		// A batch that deleted nothing means the rows vanished underneath us;
		// continuing would spin on the same ids forever.
		if result.RowsAffected == 0 {
			return total, nil
		}

		if ctx != nil {
			select {
			case <-ctx.Done():
				return total, ctx.Err()
			case <-time.After(logContentDeletePause):
			}
		} else {
			time.Sleep(logContentDeletePause)
		}
	}
}

// CountLogContentsBefore reports how many rows a prune would remove, so the API
// can show the size of the job before starting it.
func CountLogContentsBefore(cutoff int64) (int64, error) {
	var total int64
	err := LOG_DB.Model(&LogContent{}).Where("created_at < ?", cutoff).Count(&total).Error
	return total, err
}
