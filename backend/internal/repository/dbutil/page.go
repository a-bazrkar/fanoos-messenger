package dbutil

import (
	"context"
	"slices"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"gorm.io/gorm"
)

const (
	defaultPageLimit = 50
	maxPageLimit     = 100
)

// Page is one repository list page. Items are newest-first.
// HasMore means more rows exist in the direction that was asked.
type Page[T any] struct {
	Items   []T
	HasMore bool
}

// Cursor is a (timestamp, id) keyset position. Timestamp must be NOT NULL.
type Cursor struct {
	TS timer.Millis
	ID int64
}

// ListByID pages q by idCol. Default order is newest id first.
// before keeps rows with a smaller id. after keeps rows with a larger id,
// then reverses so Items stay newest-first.
// If both before and after are set, after wins. Callers validate this at the request.
// q must already include the caller's scope.
// idCol must be a constant written in the repository, never request input.
// A qualified name such as messages.id is allowed for joined queries.
func ListByID[T any](ctx context.Context, q *gorm.DB, idCol string, limit int, before, after *int64) (Page[T], error) {
	q = q.WithContext(ctx)
	limit = clampLimit(limit)

	switch {
	case after != nil:
		q = q.Where(idCol+" > ?", *after).Order(idCol + " ASC")
	case before != nil:
		q = q.Where(idCol+" < ?", *before).Order(idCol + " DESC")
	default:
		q = q.Order(idCol + " DESC")
	}

	return findPage[T](ctx, q, limit, after != nil)
}

// ListByCursor pages q by (tsCol, idCol). Timestamp column must be NOT NULL.
// Default order is newest first. before is strictly older than the cursor.
// after is strictly newer, then reversed so Items stay newest-first.
// If both before and after are set, after wins. Callers validate this at the request.
// q must already include the caller's scope.
// tsCol and idCol must be constants written in the repository, never request input.
// Qualified names such as messages.updated_at are allowed for joined queries.
func ListByCursor[T any](ctx context.Context, q *gorm.DB, tsCol, idCol string, limit int, before, after *Cursor) (Page[T], error) {
	q = q.WithContext(ctx)
	limit = clampLimit(limit)

	key := "(" + tsCol + ", " + idCol + ")"
	switch {
	case after != nil:
		q = q.Where(key+" > (?, ?)", int64(after.TS), after.ID).Order(tsCol + " ASC, " + idCol + " ASC")
	case before != nil:
		q = q.Where(key+" < (?, ?)", int64(before.TS), before.ID).Order(tsCol + " DESC, " + idCol + " DESC")
	default:
		q = q.Order(tsCol + " DESC, " + idCol + " DESC")
	}

	return findPage[T](ctx, q, limit, after != nil)
}

func findPage[T any](ctx context.Context, q *gorm.DB, limit int, reverse bool) (Page[T], error) {
	var items []T
	if err := q.Limit(limit + 1).Find(&items).Error; err != nil {
		return Page[T]{}, ClassifyError(ctx, err)
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	if reverse {
		slices.Reverse(items)
	}
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, HasMore: hasMore}, nil
}

func clampLimit(limit int) int {
	if limit <= 0 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		return maxPageLimit
	}
	return limit
}
