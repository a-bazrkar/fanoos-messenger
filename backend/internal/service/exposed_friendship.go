package service

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
)

// ================================
// 			ListFriendships
// ================================

// ListFriendships returns the caller's pending and accepted friendships.
func (s *Service) ListFriendships(ctx context.Context, in input.ListFriendships) ([]model.UserFriendship, error) {
	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return nil, err
	}

	return s.repo.User.Friendship.ListByUser(ctx, in.UserID)
}

// ================================
// 			GetFriendship
// ================================

// GetFriendship returns the friendship between the caller and another user.
func (s *Service) GetFriendship(ctx context.Context, in input.GetFriendship) (model.UserFriendship, error) {
	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return model.UserFriendship{}, err
	}

	if in.UserID == in.OtherID {
		return model.UserFriendship{}, errcore.New(ctx, errs.ValidationInvalidInputKey)
	}

	return s.repo.User.Friendship.GetPair(ctx, in.UserID, in.OtherID)
}

// ================================
// 			SendFriendRequest
// ================================

// SendFriendRequest creates a pending request, or accepts an incoming one.
func (s *Service) SendFriendRequest(ctx context.Context, in input.SendFriendRequest) (model.UserFriendship, error) {

	// Check the caller is a live account
	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return model.UserFriendship{}, err
	}

	// Check the caller is not targeting themselves
	if in.UserID == in.OtherID {
		return model.UserFriendship{}, errcore.New(ctx, errs.ValidationInvalidInputKey)
	}

	// Load the target user
	target, err := s.repo.User.GetByID(ctx, in.OtherID)
	if err != nil {
		return model.UserFriendship{}, err
	}
	if target.DeletedAt != nil {
		return model.UserFriendship{}, errcore.New(ctx, errs.UserNotFoundKey)
	}

	// Get the existing friendship in either direction
	pair, err := s.repo.User.Friendship.GetPair(ctx, in.UserID, in.OtherID)

	switch {

	// No friendship yet: create a pending request
	case err != nil && errcore.IsKey(err, errs.FriendNotFoundKey):

		if err := s.CheckCanSendFriendRequest(ctx, in.UserID, in.OtherID); err != nil {
			return model.UserFriendship{}, err
		}

		now := s.clock.Now()
		created, err := s.repo.User.Friendship.Create(ctx, &model.UserFriendship{
			RequesterID: in.UserID,
			AddresseeID: in.OtherID,
			Status:      constant.FriendshipStatusPending,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
		if err != nil {
			if errors.Is(err, errcore.New(ctx, errs.DatabaseConflictKey)) {
				return model.UserFriendship{}, errcore.New(ctx, errs.FriendAlreadyExistsKey)
			}
			return model.UserFriendship{}, err
		}

		s.pub.PublishEvent([]id.User{in.UserID, in.OtherID}, s.events.FriendshipCreated(created))
		return created, nil

	// Check if the pair lookup failed for another reason
	case err != nil:
		return model.UserFriendship{}, err

	// Already friends
	case pair.Status == constant.FriendshipStatusAccepted:
		return model.UserFriendship{}, errcore.New(ctx, errs.FriendAlreadyExistsKey)

	// Outgoing pending request: return the existing row
	case pair.Status == constant.FriendshipStatusPending && pair.RequesterID == in.UserID:
		return pair, nil

	// Incoming pending request: treat this send as accept
	case pair.Status == constant.FriendshipStatusPending && pair.AddresseeID == in.UserID:

		if err := s.shared.access.rejectWhenBlocked(ctx, in.UserID, in.OtherID); err != nil {
			return model.UserFriendship{}, err
		}

		if err := s.repo.User.Friendship.Accept(ctx, pair.RequesterID, pair.AddresseeID, s.clock.Now()); err != nil {
			return model.UserFriendship{}, err
		}
		accepted, err := s.repo.User.Friendship.GetPair(ctx, pair.RequesterID, pair.AddresseeID)
		if err != nil {
			return model.UserFriendship{}, err
		}

		s.pub.PublishEvent([]id.User{in.UserID, in.OtherID}, s.events.FriendshipUpdated(accepted))
		s.shared.watch.syncPair(ctx, in.UserID, in.OtherID)
		return accepted, nil
	}

	return model.UserFriendship{}, errcore.New(ctx, errs.FriendAccessDeniedKey)
}

// ================================
// 			AcceptFriendRequest
// ================================

// AcceptFriendRequest accepts a pending request addressed to the caller.
func (s *Service) AcceptFriendRequest(ctx context.Context, in input.AcceptFriendRequest) (model.UserFriendship, error) {

	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return model.UserFriendship{}, err
	}

	if in.UserID == in.OtherID {
		return model.UserFriendship{}, errcore.New(ctx, errs.ValidationInvalidInputKey)
	}

	target, err := s.repo.User.GetByID(ctx, in.OtherID)
	if err != nil {
		return model.UserFriendship{}, err
	}
	if target.DeletedAt != nil {
		return model.UserFriendship{}, errcore.New(ctx, errs.UserNotFoundKey)
	}

	pair, err := s.repo.User.Friendship.GetPair(ctx, in.UserID, in.OtherID)
	if err != nil {
		return model.UserFriendship{}, err
	}

	// Already friends: return the existing row
	if pair.Status == constant.FriendshipStatusAccepted {
		return pair, nil
	}

	// Only the addressee can accept
	if pair.AddresseeID != in.UserID {
		return model.UserFriendship{}, errcore.New(ctx, errs.FriendAccessDeniedKey)
	}

	if err := s.shared.access.rejectWhenBlocked(ctx, in.UserID, in.OtherID); err != nil {
		return model.UserFriendship{}, err
	}

	if err := s.repo.User.Friendship.Accept(ctx, pair.RequesterID, pair.AddresseeID, s.clock.Now()); err != nil {
		return model.UserFriendship{}, err
	}
	accepted, err := s.repo.User.Friendship.GetPair(ctx, pair.RequesterID, pair.AddresseeID)
	if err != nil {
		return model.UserFriendship{}, err
	}

	s.pub.PublishEvent([]id.User{in.UserID, in.OtherID}, s.events.FriendshipUpdated(accepted))
	s.shared.watch.syncPair(ctx, in.UserID, in.OtherID)
	return accepted, nil
}

// ================================
// 			RemoveFriendship
// ================================

// RemoveFriendship cancels an outgoing request, declines an incoming one, or unfriends.
func (s *Service) RemoveFriendship(ctx context.Context, in input.RemoveFriendship) error {

	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return err
	}

	if in.UserID == in.OtherID {
		return errcore.New(ctx, errs.ValidationInvalidInputKey)
	}

	pair, dropped, err := s.dropFriendshipPair(ctx, in.UserID, in.OtherID)
	if err != nil {
		return err
	}
	if !dropped {
		return errcore.New(ctx, errs.FriendNotFoundKey)
	}

	s.pub.PublishEvent([]id.User{pair.RequesterID, pair.AddresseeID}, s.events.FriendshipDeleted(pair))
	s.shared.watch.syncPair(ctx, pair.RequesterID, pair.AddresseeID)
	return nil
}

// ================================
// 			ListMutualFriends
// ================================

// ListMutualFriends returns accepted friends shared with another user.
func (s *Service) ListMutualFriends(ctx context.Context, in input.ListMutualFriends) ([]model.User, error) {

	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return nil, err
	}

	if in.UserID == in.OtherID {
		return nil, errcore.New(ctx, errs.ValidationInvalidInputKey)
	}

	target, err := s.repo.User.GetByID(ctx, in.OtherID)
	if err != nil {
		return nil, err
	}
	if target.DeletedAt != nil {
		return nil, errcore.New(ctx, errs.UserNotFoundKey)
	}

	if err := s.shared.access.rejectWhenBlocked(ctx, in.UserID, in.OtherID); err != nil {
		return nil, err
	}

	friendIDs, err := s.repo.User.Friendship.ListMutualFriendIDs(ctx, in.UserID, in.OtherID)
	if err != nil {
		return nil, err
	}
	if len(friendIDs) == 0 {
		return []model.User{}, nil
	}

	users, err := s.repo.User.GetByIDs(ctx, friendIDs)
	if err != nil {
		return nil, err
	}

	live := make([]model.User, 0, len(users))
	for _, user := range users {
		if user.DeletedAt == nil {
			live = append(live, user)
		}
	}
	return live, nil
}

// ================================
// 		  Helper Functions
// ================================

// dropFriendshipPair deletes the friendship row between two users when one exists.
// Returns the deleted row and true when a row was removed.
func (s *Service) dropFriendshipPair(ctx context.Context, userID, otherID id.User) (model.UserFriendship, bool, error) {
	pair, err := s.repo.User.Friendship.GetPair(ctx, userID, otherID)
	if err != nil {
		if errcore.IsKey(err, errs.FriendNotFoundKey) {
			return model.UserFriendship{}, false, nil
		}
		return model.UserFriendship{}, false, err
	}

	if err := s.repo.User.Friendship.DeletePair(ctx, userID, otherID); err != nil {
		return model.UserFriendship{}, false, err
	}

	return pair, true, nil
}
