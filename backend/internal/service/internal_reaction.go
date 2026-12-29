package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
)

type internalReaction struct{ svc *Service }

// ✅ CHECKED
// checkMessageAccessibility returns the message only if the user is still
// allowed to see it, along with its conversation.
func (h internalReaction) checkMessageAccessibility(ctx context.Context, conversationID id.Conversation, userID id.User, messageID id.Message,
) (model.Conversation, model.Message, error) {

	// Get the member
	member, err := h.svc.repo.Member.Get(ctx, conversationID, userID)
	if err != nil {
		return model.Conversation{}, model.Message{}, err
	}

	// Get the conversation
	conversation, err := h.svc.repo.Conversation.GetByID(ctx, conversationID)
	if err != nil {
		return model.Conversation{}, model.Message{}, err
	}

	// Check if conversation type is group
	if conversation.Type == constant.ConversationTypeGroup {

		// Get the group member
		groupMember, err := h.svc.repo.Member.Group.Get(ctx, member.ID)
		if err != nil {
			return model.Conversation{}, model.Message{}, err
		}

		// Check if member left the group
		if groupMember.LeftAt != nil {
			return model.Conversation{}, model.Message{}, errcore.New(ctx, errs.MemberNotFoundKey)
		}
	}

	// Get the message, respecting cleared history
	message, err := h.svc.repo.Message.Get(ctx, conversationID, member.ID, member.ClearedBeforeMessageID, messageID)
	if err != nil {
		return model.Conversation{}, model.Message{}, err
	}

	// Check if message is deleted
	if message.DeletedAt != nil {
		return model.Conversation{}, model.Message{}, errcore.New(ctx, errs.MessageNotFoundKey)
	}

	return conversation, message, nil
}

// ✅ CHECKED
// resolveAuthorNotifiability returns the message author's member row and true when a reaction
// on this message should create an unread entry for them.
func (h internalReaction) resolveAuthorNotifiability(ctx context.Context, conversation model.Conversation, message model.Message, actorID id.User,
) (model.Member, bool, error) {

	// Check if the user is the author of the message
	if message.SenderID == actorID {
		return model.Member{}, false, nil // reacting to your own message
	}

	// Get the author of the message
	author, err := h.svc.repo.Member.Get(ctx, message.ConversationID, message.SenderID)
	if err != nil {
		return model.Member{}, false, err
	}

	// the author cleared history at or past this message
	if author.ClearedBeforeMessageID != nil && *author.ClearedBeforeMessageID >= message.ID {
		return model.Member{}, false, nil
	}

	// the author left the group
	if conversation.Type == constant.ConversationTypeGroup {

		// Get the author group information
		groupMember, err := h.svc.repo.Member.Group.GetWithLeft(ctx, author.ID)
		if err != nil {
			return model.Member{}, false, err
		}

		// Check if the author left the group
		if groupMember.LeftAt != nil {
			return model.Member{}, false, nil
		}
	}

	return author, true, nil
}
