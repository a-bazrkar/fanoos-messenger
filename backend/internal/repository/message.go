package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
)

// Message persists message rows.
type Message struct {
	db *database.DB
}

// NewMessage constructs a Message repository.
func NewMessage(db *database.DB) *Message {
	return &Message{db: db}
}

// Create inserts a message and returns the stored row.
func (r *Message) Create(ctx context.Context, row *model.Message) (model.Message, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByID loads an active message by primary key.
func (r *Message) GetByID(ctx context.Context, id id.Message) (model.Message, error) {
	var message model.Message
	err := r.db.GORM(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}

	return message, nil
}

// GetByIDWithDeleted loads a message by primary key, including a soft-deleted row.
func (r *Message) GetByIDWithDeleted(ctx context.Context, id id.Message) (model.Message, error) {
	var message model.Message
	err := r.db.GORM(ctx).Where("id = ?", id).First(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}

	return message, nil
}

// GetByIDs loads active messages for the given ids.
func (r *Message) GetByIDs(ctx context.Context, messageIDs []id.Message) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).Where("id IN ? AND deleted_at IS NULL", messageIDs).Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// GetByIDsWithDeleted loads messages for the given ids, including soft-deleted rows.
func (r *Message) GetByIDsWithDeleted(ctx context.Context, messageIDs []id.Message) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).Where("id IN ?", messageIDs).Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// GetByIdempotencyKey loads an active message by sender and idempotency key.
func (r *Message) GetByIdempotencyKey(ctx context.Context, senderID id.User, key string) (model.Message, error) {
	var message model.Message
	err := r.db.GORM(ctx).
		Where("sender_id = ? AND idempotency_key = ? AND deleted_at IS NULL", senderID, key).
		First(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}

	return message, nil
}

// GetByIdempotencyKeyWithDeleted loads a message by sender and idempotency key, including a soft-deleted row.
func (r *Message) GetByIdempotencyKeyWithDeleted(ctx context.Context, senderID id.User, key string) (model.Message, error) {
	var message model.Message
	err := r.db.GORM(ctx).
		Where("sender_id = ? AND idempotency_key = ?", senderID, key).
		First(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}

	return message, nil
}

// ListNewest lists the newest active messages in a conversation.
func (r *Message) ListNewest(ctx context.Context, conversationID id.Conversation, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND deleted_at IS NULL", conversationID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListNewestWithDeleted lists the newest messages in a conversation, including soft-deleted rows.
func (r *Message) ListNewestWithDeleted(ctx context.Context, conversationID id.Conversation, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ?", conversationID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListBefore lists active messages in a conversation with id less than beforeID, newest first.
func (r *Message) ListBefore(ctx context.Context, conversationID id.Conversation, beforeID id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND id < ? AND deleted_at IS NULL", conversationID, beforeID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListBeforeWithDeleted lists messages in a conversation with id less than beforeID, including soft-deleted rows, newest first.
func (r *Message) ListBeforeWithDeleted(ctx context.Context, conversationID id.Conversation, beforeID id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND id < ?", conversationID, beforeID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListBeforeAfter lists active messages in a conversation between afterID and beforeID, newest first.
func (r *Message) ListBeforeAfter(ctx context.Context, conversationID id.Conversation, beforeID, afterID id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND id < ? AND id > ? AND deleted_at IS NULL", conversationID, beforeID, afterID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListBeforeAfterWithDeleted lists messages in a conversation between afterID and beforeID, including soft-deleted rows, newest first.
func (r *Message) ListBeforeAfterWithDeleted(ctx context.Context, conversationID id.Conversation, beforeID, afterID id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND id < ? AND id > ?", conversationID, beforeID, afterID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListAfter lists active messages in a conversation after the given id, oldest first.
func (r *Message) ListAfter(ctx context.Context, conversationID id.Conversation, afterID id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND id > ? AND deleted_at IS NULL", conversationID, afterID).
		Order("id ASC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListAfterWithDeleted lists messages in a conversation after the given id, including soft-deleted rows, oldest first.
func (r *Message) ListAfterWithDeleted(ctx context.Context, conversationID id.Conversation, afterID id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND id > ?", conversationID, afterID).
		Order("id ASC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListUpdatedSince lists active messages updated after the (updated_at, id) cursor.
func (r *Message) ListUpdatedSince(ctx context.Context, conversationID id.Conversation, updatedAt timer.Millis, id id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where(
			"conversation_id = ? AND (updated_at > ? OR (updated_at = ? AND id > ?)) AND deleted_at IS NULL",
			conversationID, updatedAt, updatedAt, id,
		).
		Order("updated_at, id").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListUpdatedSinceWithDeleted lists messages updated after the (updated_at, id) cursor, including soft-deleted rows.
func (r *Message) ListUpdatedSinceWithDeleted(ctx context.Context, conversationID id.Conversation, updatedAt timer.Millis, id id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where(
			"conversation_id = ? AND (updated_at > ? OR (updated_at = ? AND id > ?))",
			conversationID, updatedAt, updatedAt, id,
		).
		Order("updated_at, id").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// Latest loads the newest non-deleted message in a conversation.
func (r *Message) Latest(ctx context.Context, conversationID id.Conversation) (model.Message, error) {
	var message model.Message
	err := r.db.GORM(ctx).
		Where("conversation_id = ? AND deleted_at IS NULL", conversationID).
		Order("id DESC").
		Limit(1).
		Take(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}

	return message, nil
}

// CountAfter counts non-deleted messages after the given id in a conversation.
func (r *Message) CountAfter(ctx context.Context, conversationID id.Conversation, afterID id.Message) (int64, error) {
	var count int64
	err := r.db.GORM(ctx).Model(&model.Message{}).
		Where("conversation_id = ? AND deleted_at IS NULL AND id > ?", conversationID, afterID).
		Count(&count).Error
	if err != nil {
		return 0, dbutil.ClassifyError(ctx, err)
	}

	return count, nil
}

// ListBySender lists the newest active messages sent by a user.
func (r *Message) ListBySender(ctx context.Context, senderID id.User, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("sender_id = ? AND deleted_at IS NULL", senderID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// ListBySenderBefore lists active messages sent by a user with id less than beforeID, newest first.
func (r *Message) ListBySenderBefore(ctx context.Context, senderID id.User, beforeID id.Message, limit int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.GORM(ctx).
		Where("sender_id = ? AND id < ? AND deleted_at IS NULL", senderID, beforeID).
		Order("id DESC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return messages, nil
}

// UpdateTimestamp updates a message's updated_at and returns the reloaded row.
func (r *Message) UpdateTimestamp(ctx context.Context, id id.Message, updatedAt timer.Millis) (model.Message, error) {
	err := r.db.GORM(ctx).Model(&model.Message{}).Where("id = ?", id).Update("updated_at", updatedAt).Error
	if err != nil {
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByID(ctx, id)
}

// SoftDelete marks a message deleted. It returns the not-found error when no live row matched.
func (r *Message) SoftDelete(ctx context.Context, messageID id.Message, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.Message{}).
		Where("id = ? AND deleted_at IS NULL", messageID).
		Updates(map[string]any{"deleted_at": at, "updated_at": at})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.MessageNotFoundKey)
	}
	return nil
}

// Restore clears soft-delete on a message and returns the reloaded row.
func (r *Message) Restore(ctx context.Context, id id.Message, updatedAt timer.Millis) (model.Message, error) {
	err := r.db.GORM(ctx).Model(&model.Message{}).Where("id = ?", id).Updates(map[string]any{
		"deleted_at": nil,
		"updated_at": updatedAt,
	}).Error
	if err != nil {
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}
	return r.GetByID(ctx, id)
}

// TODO: needs to be refactored
// Get loads one active message visible to the member in the conversation.
func (r *Message) Get(ctx context.Context, conv id.Conversation, member id.Member, clearedBefore *id.Message, messageID id.Message) (model.Message, error) {
	q := r.db.GORM(ctx).Model(&model.Message{}).
		Where("messages.conversation_id = ? AND messages.deleted_at IS NULL", conv)
	if clearedBefore != nil {
		q = q.Where("messages.id > ?", *clearedBefore)
	}
	q = q.Where(
		"NOT EXISTS (SELECT 1 FROM member_message_deletes d WHERE d.message_id = messages.id AND d.member_id = ?)",
		member,
	)

	var message model.Message
	err := q.Where("messages.id = ?", messageID).First(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}
	return message, nil
}

// TODO: needs to be refactored
// GetWithDeleted loads one message visible to the member in the conversation, including a soft-deleted row.
func (r *Message) GetWithDeleted(ctx context.Context, conv id.Conversation, member id.Member, clearedBefore *id.Message, messageID id.Message) (model.Message, error) {
	q := r.db.GORM(ctx).Model(&model.Message{}).Where("messages.conversation_id = ?", conv)
	if clearedBefore != nil {
		q = q.Where("messages.id > ?", *clearedBefore)
	}
	q = q.Where(
		"NOT EXISTS (SELECT 1 FROM member_message_deletes d WHERE d.message_id = messages.id AND d.member_id = ?)",
		member,
	)

	var message model.Message
	err := q.Where("messages.id = ?", messageID).First(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Message{}, errcore.New(ctx, errs.MessageNotFoundKey)
		}
		return model.Message{}, dbutil.ClassifyError(ctx, err)
	}
	return message, nil
}

// TODO: needs to be refactored
// List pages active messages visible to the member in the conversation, newest first.
func (r *Message) List(ctx context.Context, conv id.Conversation, member id.Member, clearedBefore *id.Message, limit int, before, after *id.Message) (domain.Page[model.Message], error) {
	q := r.db.GORM(ctx).Model(&model.Message{}).
		Where("messages.conversation_id = ? AND messages.deleted_at IS NULL", conv)
	if clearedBefore != nil {
		q = q.Where("messages.id > ?", *clearedBefore)
	}
	q = q.Where(
		"NOT EXISTS (SELECT 1 FROM member_message_deletes d WHERE d.message_id = messages.id AND d.member_id = ?)",
		member,
	)
	return dbutil.ListByID[model.Message](ctx, q, "messages.id", limit, idPtr(before), idPtr(after))
}

// ListWithDeleted pages messages visible to the member in the conversation, including soft-deleted rows, newest first.
func (r *Message) ListWithDeleted(ctx context.Context, conv id.Conversation, member id.Member, clearedBefore *id.Message, limit int, before, after *id.Message) (domain.Page[model.Message], error) {
	q := r.db.GORM(ctx).Model(&model.Message{}).Where("messages.conversation_id = ?", conv)
	if clearedBefore != nil {
		q = q.Where("messages.id > ?", *clearedBefore)
	}
	q = q.Where(
		"NOT EXISTS (SELECT 1 FROM member_message_deletes d WHERE d.message_id = messages.id AND d.member_id = ?)",
		member,
	)
	return dbutil.ListByID[model.Message](ctx, q, "messages.id", limit, idPtr(before), idPtr(after))
}

func idPtr(m *id.Message) *int64 {
	if m == nil {
		return nil
	}
	v := m.Int64()
	return &v
}
