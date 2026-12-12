package model

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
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

// useLogContentDB installs an in-memory log database so the prune can be
// exercised without touching a real one.
func useLogContentDB(t *testing.T) *gorm.DB {
	t.Helper()
	previous := LOG_DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&LogContent{}))
	LOG_DB = db
	t.Cleanup(func() { LOG_DB = previous })
	return db
}

// The prune used to be one DELETE over the whole window. On a table whose rows
// carry two mediumtext columns that held a single transaction open long enough to
// saturate the disk, and because the user table shares the database the whole
// gateway became unreachable. The prune must therefore stay bounded per batch.
func TestDeleteLogContentsBeforeRemovesEveryExpiredRow(t *testing.T) {
	db := useLogContentDB(t)

	const rows = logContentDeleteBatch*2 + 7
	for i := range rows {
		row := LogContent{RequestId: fmt.Sprintf("req-%d", i)}
		require.NoError(t, db.Create(&row).Error)
		// Half of them are expired. CreatedAt is written separately: it is a
		// plain int64 field, so GORM's Create treats a zero value as "unset" and
		// the row would land with the same timestamp either way.
		require.NoError(t, db.Model(&LogContent{}).
			Where("id = ?", row.Id).
			UpdateColumn("created_at", int64(i%2)*1000).Error)
	}
	// Cutoff 500 keeps created_at=1000 alive and removes created_at=0.
	pending, err := CountLogContentsBefore(500)
	require.NoError(t, err)
	require.Greater(t, pending, int64(0))

	var seen []int64
	removed, err := DeleteLogContentsBefore(context.Background(), 500, func(total int64) {
		seen = append(seen, total)
	})
	require.NoError(t, err)
	assert.Equal(t, pending, removed)
	assert.Equal(t, int64(rows), removed+countLogContents(t, db))

	// Progress reports a running total, and no batch may exceed the bound.
	require.NotEmpty(t, seen)
	for i, total := range seen {
		if i > 0 {
			assert.LessOrEqual(t, total-seen[i-1], int64(logContentDeleteBatch))
		}
	}
	assert.Equal(t, removed, seen[len(seen)-1])

	// The surviving rows are exactly the ones inside the window.
	var alive []LogContent
	require.NoError(t, db.Order("id").Find(&alive).Error)
	for _, row := range alive {
		assert.GreaterOrEqual(t, row.CreatedAt, int64(500))
	}
}

func TestDeleteLogContentsBeforeStopsWhenCancelled(t *testing.T) {
	db := useLogContentDB(t)
	for i := range logContentDeleteBatch * 4 {
		require.NoError(t, db.Create(&LogContent{RequestId: fmt.Sprintf("req-%d", i)}).Error)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	removed, err := DeleteLogContentsBefore(ctx, 500, nil)
	require.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, removed, "a cancelled prune must not start deleting")
	assert.Equal(t, int64(logContentDeleteBatch*4), countLogContents(t, db))
}

func TestDeleteLogContentsBeforeNoOpWhenNothingExpired(t *testing.T) {
	db := useLogContentDB(t)
	fresh := LogContent{RequestId: "fresh"}
	require.NoError(t, db.Create(&fresh).Error)
	require.NoError(t, db.Model(&LogContent{}).
		Where("id = ?", fresh.Id).
		UpdateColumn("created_at", int64(2000)).Error)

	removed, err := DeleteLogContentsBefore(context.Background(), 500, nil)
	require.NoError(t, err)
	assert.Zero(t, removed)
	assert.Equal(t, int64(1), countLogContents(t, db))
}

func countLogContents(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var total int64
	require.NoError(t, db.Model(&LogContent{}).Count(&total).Error)
	return total
}
