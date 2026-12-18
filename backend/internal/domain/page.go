package domain

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// Page is one list page. Items are newest-first.
// HasMore means more rows exist in the direction that was asked.
type Page[T any] struct {
	Items   []T
	HasMore bool
}

// Cursor is a (timestamp, id) keyset position. TS must be NOT NULL.
type Cursor struct {
	TS timer.Millis
	ID int64
}

// MessageWindow is a page of messages around an anchor. Items are newest-first.
type MessageWindow struct {
	Items         []model.Message
	HasMoreBefore bool
	HasMoreAfter  bool
}
