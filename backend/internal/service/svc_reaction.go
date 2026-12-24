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

// SetReaction sets the caller's reaction on a message.
func (s *Service) SetReaction(ctx context.Context, in input.SetReaction) (model.MessageReaction, error) {

	// Get the member based on the conversation the user is trying to react
	member, err := s.repo.Member.Get(ctx, in.ConversationID, in.UserID)
	if err != nil {
		return model.MessageReaction{}, err
	}

	// Get the conversation
	conversation, err := s.repo.Conversation.GetByID(ctx, in.ConversationID)
	if err != nil {
		return model.MessageReaction{}, err
	}

	// Check if conversation type is group
	if conversation.Type == constant.ConversationTypeGroup {

		// Get the member from that groupMember
		groupMember, err := s.repo.Member.Group.Get(ctx, member.ID)
		if err != nil {
			return model.MessageReaction{}, err
		}

		// Check if member is still in the group
		if groupMember.LeftAt != nil {
			return model.MessageReaction{}, errcore.New(ctx, errs.MemberNotFoundKey)
		}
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
		if err := s.rejectIfBlocked(ctx, in.UserID, peer); err != nil {
			return model.MessageReaction{}, err
		}
	}

	// Get the message that the user is trying to react to
	message, err := s.repo.Message.Get(ctx, in.ConversationID, member.ID, member.ClearedBeforeMessageID, in.MessageID)
	if err != nil {
		return model.MessageReaction{}, err
	}

	// Check if message is deleted
	if message.DeletedAt != nil {
		return model.MessageReaction{}, errcore.New(ctx, errs.MessageNotFoundKey)
	}

	// Get the existing reaction
	existingReaction, err := s.repo.Message.Reaction.Get(ctx, in.MessageID, in.UserID)

	switch {

	// Check if the reaction is already set
	case err == nil && existingReaction.Emoji == in.Emoji:
		return existingReaction, nil // same reaction: no write, no unread row, no event

	// Check if the error is not a not found error
	case err != nil && !errcore.IsKey(err, errs.ReactionNotFoundKey):
		return model.MessageReaction{}, err
	}

	// Check if the user is the author of the message
	fromOtherUser := message.SenderID != in.UserID

	// A flag to indicate if the author of the message should be notified
	notifyAuthor := false

	var messageAuthor model.Member
	if fromOtherUser {

		// Get the author of the message
		messageAuthor, err = s.repo.Member.Get(ctx, message.ConversationID, message.SenderID)
		if err != nil {
			return model.MessageReaction{}, err
		}

		notifyAuthor = true

		// Skip unread when the author cleared history at or past this message
		if messageAuthor.ClearedBeforeMessageID != nil && *messageAuthor.ClearedBeforeMessageID >= message.ID {
			notifyAuthor = false
		}

		// Skip unread when the author left the group
		if notifyAuthor && conversation.Type == constant.ConversationTypeGroup {

			// Get message author group infomation
			groupMessageAuthor, err := s.repo.Member.Group.Get(ctx, messageAuthor.ID)
			if err != nil {
				return model.MessageReaction{}, err
			}

			// Check if message author left the group
			if groupMessageAuthor.LeftAt != nil {
				notifyAuthor = false
			}
		}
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
		if !notifyAuthor {
			return nil
		}

		// create unread reaction row if it doesn't exist
		return s.repo.Member.UnreadReaction.CreateWhenMissing(ctx, &model.MemberUnreadReaction{
			ReactionID: reaction.ID,
			MemberID:   messageAuthor.ID,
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

// RemoveReaction removes the caller's reaction from a message.
func (s *Service) RemoveReaction(ctx context.Context, in input.RemoveReaction) error {

	// Get the member
	member, err := s.repo.Member.Get(ctx, in.ConversationID, in.UserID)
	if err != nil {
		return err
	}

	// Get the conversation
	conversation, err := s.repo.Conversation.GetByID(ctx, in.ConversationID)
	if err != nil {
		return err
	}

	// Check if conversation type is group
	if conversation.Type == constant.ConversationTypeGroup {

		// Get the group member
		groupMember, err := s.repo.Member.Group.Get(ctx, member.ID)
		if err != nil {
			return err
		}

		// Check if member left the group
		if groupMember.LeftAt != nil {
			return errcore.New(ctx, errs.MemberNotFoundKey)
		}
	}

	// Check if conversation type is direct
	if conversation.Type == constant.ConversationTypeDirect {

		// Get the direct conversation
		direct, err := s.repo.Conversation.Direct.Get(ctx, conversation.ID)
		if err != nil {
			return err
		}

		// Get the peer of the direct conversation
		peer := direct.UserAID
		if peer == in.UserID {
			peer = direct.UserBID
		}

		// Check if the user is blocked by the peer
		if err := s.rejectIfBlocked(ctx, in.UserID, peer); err != nil {
			return err
		}
	}

	// Get the message
	message, err := s.repo.Message.Get(ctx, in.ConversationID, member.ID, member.ClearedBeforeMessageID, in.MessageID)
	if err != nil {
		return err
	}

	// Check if message is deleted
	if message.DeletedAt != nil {
		return errcore.New(ctx, errs.MessageNotFoundKey)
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

// ================================
// 		  Helper Functions
// ================================
