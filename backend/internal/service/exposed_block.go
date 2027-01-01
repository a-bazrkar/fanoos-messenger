package service

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
)

// ================================
// 			ListBlocks
// ================================

// ListBlocks returns the users the caller has blocked.
func (s *Service) ListBlocks(ctx context.Context, in input.ListBlocks) ([]model.UserBlock, error) {
	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return nil, err
	}

	return s.repo.User.Block.ListByBlocker(ctx, in.UserID)
}

// ================================
// 			BlockUser
// ================================

// BlockUser blocks another user and drops any friendship between them.
func (s *Service) BlockUser(ctx context.Context, in input.BlockUser) (model.UserBlock, error) {

	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return model.UserBlock{}, err
	}

	if in.UserID == in.OtherID {
		return model.UserBlock{}, errcore.New(ctx, errs.ValidationInvalidInputKey)
	}

	target, err := s.repo.User.GetByID(ctx, in.OtherID)
	if err != nil {
		return model.UserBlock{}, err
	}
	if target.DeletedAt != nil {
		return model.UserBlock{}, errcore.New(ctx, errs.UserNotFoundKey)
	}

	existing, err := s.repo.User.Block.Get(ctx, in.UserID, in.OtherID)
	if err == nil {
		return existing, nil
	}
	if !errcore.IsKey(err, errs.BlockNotFoundKey) {
		return model.UserBlock{}, err
	}

	now := s.clock.Now()
	block := model.UserBlock{
		BlockerID: in.UserID,
		BlockedID: in.OtherID,
		BlockedAt: now,
	}

	var dropped model.UserFriendship
	var hadFriendship bool

	err = s.transactor.Run(ctx, func(ctx context.Context) error {
		created, err := s.repo.User.Block.Create(ctx, &block)
		if err != nil {
			return err
		}
		block = created

		pair, droppedPair, err := s.dropFriendshipPair(ctx, in.UserID, in.OtherID)
		if err != nil {
			return err
		}
		dropped = pair
		hadFriendship = droppedPair
		return nil
	})
	if err != nil {
		if errors.Is(err, errcore.New(ctx, errs.DatabaseConflictKey)) {
			return s.repo.User.Block.Get(ctx, in.UserID, in.OtherID)
		}
		return model.UserBlock{}, err
	}

	if hadFriendship {
		s.pub.PublishEvent([]id.User{dropped.RequesterID, dropped.AddresseeID}, s.events.FriendshipDeleted(dropped))
	}
	s.pub.PublishEvent([]id.User{in.UserID}, s.events.BlockAdded(block))
	s.shared.watch.syncBlock(in.UserID, in.OtherID)
	return block, nil
}

// ================================
// 			UnblockUser
// ================================

// UnblockUser removes the caller's block on another user.
func (s *Service) UnblockUser(ctx context.Context, in input.UnblockUser) error {

	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return err
	}

	if in.UserID == in.OtherID {
		return errcore.New(ctx, errs.ValidationInvalidInputKey)
	}

	_, err := s.repo.User.Block.Get(ctx, in.UserID, in.OtherID)
	if err != nil {
		if errcore.IsKey(err, errs.BlockNotFoundKey) {
			return nil
		}
		return err
	}

	if err := s.repo.User.Block.Delete(ctx, in.UserID, in.OtherID); err != nil {
		return err
	}

	s.pub.PublishEvent([]id.User{in.UserID}, s.events.BlockRemoved(in.OtherID))
	s.shared.watch.syncPair(ctx, in.UserID, in.OtherID)
	return nil
}
