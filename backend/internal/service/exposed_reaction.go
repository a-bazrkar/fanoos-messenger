package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
)

// ================================
// 			SetReaction
// ================================

// ✅ CHECKED
// SetReaction sets the caller's reaction on a message.
func (s *Service) SetReaction(ctx context.Context, in input.SetReaction) (model.MessageReaction, error) {

	// check permissions and accessibility
	conversation, message, err := s.internal.reaction.checkMessageAccessibility(ctx, in.ConversationID, in.UserID, in.MessageID)
	if err != nil {
		return model.MessageReaction{}, err
	}

	// Check if conversation type is direct
	if conversation.Type == constant.ConversationTypeDirect {

		// Get the direct conversation
		direct, err := s.repo.Conversation.Direct.Get(ctx, conversation.ID)
		if err != nil {
			return model.MessageReaction{}, err
		}

		// Get the peer of the direct conversation
		peer := direct.UserAID
		if peer == in.UserID {
			peer = direct.UserBID
		}

		// Check if the user is blocked by the peer
		if err := s.shared.access.rejectWhenBlocked(ctx, in.UserID, peer); err != nil {
			return model.MessageReaction{}, err
		}
	}

	// Get the existing reaction
	existingReaction, err := s.repo.Message.Reaction.Get(ctx, in.MessageID, in.UserID)

	if err == nil && existingReaction.Emoji == in.Emoji {
		return existingReaction, nil // same reaction: no write, no unread row, no event
	}

	if err != nil && !errcore.IsKey(err, errs.ReactionNotFoundKey) {
		return model.MessageReaction{}, err
	}

	// Resolve the author notifiability
	author, notify, err := s.internal.reaction.resolveAuthorNotifiability(ctx, conversation, message, in.UserID)
	if err != nil {
		return model.MessageReaction{}, err
	}

	// Create the reaction
	reaction := model.MessageReaction{
		MessageID: in.MessageID,
		UserID:    in.UserID,
		Emoji:     in.Emoji,
		CreatedAt: s.clock.Now(),
	}

	// Run the transaction to set the reaction
	err = s.transactor.Run(ctx, func(ctx context.Context) error {

		// create new reaction or update existing reaction
		if err := s.repo.Message.Reaction.Upsert(ctx, &reaction); err != nil {
			return err
		}

		// if the reaction is set by message author, no need to create unread reaction row
		// skip unread when the author left the group or cleared history at or past the message
		if !notify {
			return nil
		}

		// create unread reaction row if it doesn't exist
		return s.repo.Member.UnreadReaction.CreateWhenMissing(ctx, &model.MemberUnreadReaction{
			ReactionID: reaction.ID,
			MemberID:   author.ID,
			MessageID:  message.ID,
		})
	})

	if err != nil {
		return model.MessageReaction{}, err
	}

	// get the members of the conversation
	members, err := s.cache.Member.Get(ctx, in.ConversationID)
	if err != nil {
		s.log.WithLevel(logger.Error).Err(err).Int64("conversation_id", int64(in.ConversationID)).Msg("load conversation members failed")

		return reaction, nil
	}

	// publish the event
	s.pub.PublishEvent(members, s.events.ReactionAdded(in.ConversationID, in.MessageID, in.UserID, reaction.Emoji))

	return reaction, nil
}

// ================================
// 		  RemoveReaction
// ================================

// ✅ CHECKED
// RemoveReaction removes the caller's reaction from a message.
func (s *Service) RemoveReaction(ctx context.Context, in input.RemoveReaction) error {

	// check permissions and accessibility
	_, _, err := s.internal.reaction.checkMessageAccessibility(ctx, in.ConversationID, in.UserID, in.MessageID)
	if err != nil {
		return err
	}

	// Get the existing reaction
	reaction, err := s.repo.Message.Reaction.Get(ctx, in.MessageID, in.UserID)
	if err != nil {

		if errcore.IsKey(err, errs.ReactionNotFoundKey) {
			return nil
		}

		return err
	}

	// Run the transaction to remove the reaction
	err = s.transactor.Run(ctx, func(ctx context.Context) error {

		// delete the unread reaction row
		if err := s.repo.Member.UnreadReaction.Delete(ctx, reaction.ID); err != nil {
			return err
		}

		// delete the reaction
		return s.repo.Message.Reaction.Delete(ctx, in.MessageID, in.UserID)
	})

	if err != nil {
		return err
	}

	// Get the members of the conversation
	members, err := s.cache.Member.Get(ctx, in.ConversationID)
	if err != nil {
		s.log.WithLevel(logger.Error).Err(err).Int64("conversation_id", int64(in.ConversationID)).Msg("load conversation members failed")

		return nil
	}

	// Publish the event
	s.pub.PublishEvent(members, s.events.ReactionRemoved(in.ConversationID, in.MessageID, in.UserID))

	return nil
}
