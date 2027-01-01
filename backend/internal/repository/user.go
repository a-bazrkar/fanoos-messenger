package repository

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository/dbutil"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// User persists user rows.
type User struct {
	db *database.DB
}

// NewUser constructs a User repository.
func NewUser(db *database.DB) *User {
	return &User{db: db}
}

// Create inserts a user and returns the stored row.
func (r *User) Create(ctx context.Context, row *model.User) (model.User, error) {
	return dbutil.CreateOne(ctx, r.db, row)
}

// GetByID loads an active user by primary key.
func (r *User) GetByID(ctx context.Context, id id.User) (model.User, error) {
	var user model.User
	err := r.db.GORM(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
		}
		return model.User{}, dbutil.ClassifyError(ctx, err)
	}

	return user, nil
}

// GetByIDWithDeleted loads a user by primary key, including a soft-deleted row.
func (r *User) GetByIDWithDeleted(ctx context.Context, id id.User) (model.User, error) {
	var user model.User
	err := r.db.GORM(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
		}
		return model.User{}, dbutil.ClassifyError(ctx, err)
	}

	return user, nil
}

// GetByUsername loads an active user by username.
func (r *User) GetByUsername(ctx context.Context, username string) (model.User, error) {
	var user model.User
	err := r.db.GORM(ctx).Where("username = ? AND deleted_at IS NULL", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
		}
		return model.User{}, dbutil.ClassifyError(ctx, err)
	}

	return user, nil
}

// GetByEmail loads an active user by email.
func (r *User) GetByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	err := r.db.GORM(ctx).Where("email = ? AND deleted_at IS NULL", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
		}
		return model.User{}, dbutil.ClassifyError(ctx, err)
	}

	return user, nil
}

// GetByIDs loads active users for the given ids, ordered by id.
func (r *User) GetByIDs(ctx context.Context, userIDs []id.User) ([]model.User, error) {
	var users []model.User
	err := r.db.GORM(ctx).Where("id IN ? AND deleted_at IS NULL", userIDs).Order("id").Find(&users).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return users, nil
}

// GetByIDsWithDeleted loads users for the given ids, including soft-deleted rows, ordered by id.
func (r *User) GetByIDsWithDeleted(ctx context.Context, userIDs []id.User) ([]model.User, error) {
	var users []model.User
	err := r.db.GORM(ctx).Where("id IN ?", userIDs).Order("id").Find(&users).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return users, nil
}

// Search finds active users by username or display name prefix.
func (r *User) Search(ctx context.Context, query string, limit int) ([]model.User, error) {
	pattern := dbutil.LikePrefix(query)

	var users []model.User
	err := r.db.GORM(ctx).
		Where("(username LIKE ? ESCAPE '\\' OR display_name LIKE ? ESCAPE '\\') AND deleted_at IS NULL", pattern, pattern).
		Order("username").
		Limit(limit).
		Find(&users).Error
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}

	return users, nil
}

// UpdateUsername updates a user's username and returns the stored row.
func (r *User) UpdateUsername(ctx context.Context, userID id.User, username string, updatedAt timer.Millis) (model.User, error) {
	var user model.User
	res := r.db.GORM(ctx).Model(&user).
		Clauses(clause.Returning{}).
		Where("id = ? AND deleted_at IS NULL", userID).
		Updates(map[string]any{
			"username":   username,
			"updated_at": updatedAt,
		})
	if res.Error != nil {
		return model.User{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
	}
	return user, nil
}

// UpdateEmail updates a user's email and returns the stored row.
func (r *User) UpdateEmail(ctx context.Context, userID id.User, email string, updatedAt timer.Millis) (model.User, error) {
	var user model.User
	res := r.db.GORM(ctx).Model(&user).
		Clauses(clause.Returning{}).
		Where("id = ? AND deleted_at IS NULL", userID).
		Updates(map[string]any{
			"email":      email,
			"updated_at": updatedAt,
		})
	if res.Error != nil {
		return model.User{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
	}
	return user, nil
}

// UpdatePassword updates a user's password hash and returns the stored row.
func (r *User) UpdatePassword(ctx context.Context, userID id.User, passwordHash string, updatedAt timer.Millis) (model.User, error) {
	var user model.User
	res := r.db.GORM(ctx).Model(&user).
		Clauses(clause.Returning{}).
		Where("id = ? AND deleted_at IS NULL", userID).
		Updates(map[string]any{
			"password_hash": passwordHash,
			"updated_at":    updatedAt,
		})
	if res.Error != nil {
		return model.User{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
	}
	return user, nil
}

// UpdateDisplayName updates a user's display name and returns the stored row.
func (r *User) UpdateDisplayName(ctx context.Context, userID id.User, displayName string, updatedAt timer.Millis) (model.User, error) {
	var user model.User
	res := r.db.GORM(ctx).Model(&user).
		Clauses(clause.Returning{}).
		Where("id = ? AND deleted_at IS NULL", userID).
		Updates(map[string]any{
			"display_name": displayName,
			"updated_at":   updatedAt,
		})
	if res.Error != nil {
		return model.User{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
	}
	return user, nil
}

// UpdateAvatar updates a user's avatar file id and returns the stored row.
func (r *User) UpdateAvatar(ctx context.Context, userID id.User, avatarFileID *id.File, updatedAt timer.Millis) (model.User, error) {
	var user model.User
	res := r.db.GORM(ctx).Model(&user).
		Clauses(clause.Returning{}).
		Where("id = ? AND deleted_at IS NULL", userID).
		Updates(map[string]any{
			"avatar_file_id": avatarFileID,
			"updated_at":     updatedAt,
		})
	if res.Error != nil {
		return model.User{}, dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
	}
	return user, nil
}

// AudienceIDs lists users who may receive a user event (presence, last seen, or profile update),
// ordered by user id, excluding anyone blocked in either direction.
// visibility everyone keeps accepted friends and direct-chat peers.
// visibility friends keeps accepted friends only. nobody returns no ids.
func (r *User) AudienceIDs(ctx context.Context, userID id.User, visibility constant.Visibility) ([]id.User, error) {
	if visibility == constant.VisibilityNobody {
		return []id.User{}, nil
	}

	var userIDs []id.User
	var err error
	if visibility == constant.VisibilityFriends {
		err = r.db.GORM(ctx).Raw(`
			SELECT audience.id
			FROM (
				SELECT CASE WHEN requester_id = ? THEN addressee_id ELSE requester_id END AS id
				FROM user_friendships
				WHERE status = ? AND (requester_id = ? OR addressee_id = ?)
			) AS audience
			WHERE audience.id <> ?
			  AND audience.id NOT IN (
				SELECT blocked_id FROM user_blocks WHERE blocker_id = ?
				UNION
				SELECT blocker_id FROM user_blocks WHERE blocked_id = ?
			  )
			ORDER BY audience.id
		`,
			userID, constant.FriendshipStatusAccepted, userID, userID,
			userID,
			userID, userID,
		).Pluck("id", &userIDs).Error
	} else {
		err = r.db.GORM(ctx).Raw(`
			SELECT audience.id
			FROM (
				SELECT CASE WHEN requester_id = ? THEN addressee_id ELSE requester_id END AS id
				FROM user_friendships
				WHERE status = ? AND (requester_id = ? OR addressee_id = ?)
				UNION
				SELECT CASE WHEN user_a_id = ? THEN user_b_id ELSE user_a_id END AS id
				FROM conversation_directs
				WHERE user_a_id = ? OR user_b_id = ?
			) AS audience
			WHERE audience.id <> ?
			  AND audience.id NOT IN (
				SELECT blocked_id FROM user_blocks WHERE blocker_id = ?
				UNION
				SELECT blocker_id FROM user_blocks WHERE blocked_id = ?
			  )
			ORDER BY audience.id
		`,
			userID, constant.FriendshipStatusAccepted, userID, userID,
			userID, userID, userID,
			userID,
			userID, userID,
		).Pluck("id", &userIDs).Error
	}
	if err != nil {
		return nil, dbutil.ClassifyError(ctx, err)
	}
	return userIDs, nil
}

// SoftDelete marks a user deleted. It returns the not-found error when no live row matched.
func (r *User) SoftDelete(ctx context.Context, userID id.User, at timer.Millis) error {
	res := r.db.GORM(ctx).Model(&model.User{}).
		Where("id = ? AND deleted_at IS NULL", userID).
		Updates(map[string]any{"deleted_at": at, "updated_at": at})
	if res.Error != nil {
		return dbutil.ClassifyError(ctx, res.Error)
	}
	if res.RowsAffected == 0 {
		return errcore.New(ctx, errs.UserNotFoundKey)
	}
	return nil
}
