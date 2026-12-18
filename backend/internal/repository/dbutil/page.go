package dbutil

import (
	"context"
	"slices"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"gorm.io/gorm"
)

// Column is a column name written in code. Pass a string literal or a
// constant, never request input.
type Column string

// ListByID pages q by idCol. Default order is newest id first.
// before keeps rows with a smaller id. after keeps rows with a larger id,
// then reverses so Items stay newest-first.
// If both before and after are set, after wins. Callers validate this at the request.
// q must already include the caller's scope.
// idCol is a Column written in the repository, never request input.
// A qualified name such as messages.id is allowed for joined queries.
func ListByID[T any](ctx context.Context, q *gorm.DB, idCol Column, limit int, before, after *int64) (domain.Page[T], error) {
	q = q.WithContext(ctx)
	limit = clampLimit(limit)

	col := string(idCol)
	switch {
	case after != nil:
		q = q.Where(col+" > ?", *after).Order(col + " ASC")
	case before != nil:
		q = q.Where(col+" < ?", *before).Order(col + " DESC")
	default:
		q = q.Order(col + " DESC")
	}

	return findPage[T](ctx, q, limit, after != nil)
}

// ListByCursor pages q by (tsCol, idCol). Timestamp column must be NOT NULL.
// Default order is newest first. before is strictly older than the cursor.
// after is strictly newer, then reversed so Items stay newest-first.
// If both before and after are set, after wins. Callers validate this at the request.
// q must already include the caller's scope.
// tsCol and idCol are Column values written in the repository, never request input.
// Qualified names such as messages.updated_at are allowed for joined queries.
func ListByCursor[T any](ctx context.Context, q *gorm.DB, tsCol, idCol Column, limit int, before, after *domain.Cursor) (domain.Page[T], error) {
	q = q.WithContext(ctx)
	limit = clampLimit(limit)

	ts := string(tsCol)
	id := string(idCol)
	key := "(" + ts + ", " + id + ")"
	switch {
	case after != nil:
		q = q.Where(key+" > (?, ?)", int64(after.TS), after.ID).Order(ts + " ASC, " + id + " ASC")
	case before != nil:
		q = q.Where(key+" < (?, ?)", int64(before.TS), before.ID).Order(ts + " DESC, " + id + " DESC")
	default:
		q = q.Order(ts + " DESC, " + id + " DESC")
	}

	return findPage[T](ctx, q, limit, after != nil)
}

func findPage[T any](ctx context.Context, q *gorm.DB, limit int, reverse bool) (domain.Page[T], error) {
	var items []T
	if err := q.Limit(limit + 1).Find(&items).Error; err != nil {
		return domain.Page[T]{}, ClassifyError(ctx, err)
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
	return domain.Page[T]{Items: items, HasMore: hasMore}, nil
}

func clampLimit(limit int) int {
	if limit <= 0 {
		limit = constant.PageDefaultLimit
	}
	if limit > constant.PageMaxLimit {
		return constant.PageMaxLimit
	}
	return limit
}
