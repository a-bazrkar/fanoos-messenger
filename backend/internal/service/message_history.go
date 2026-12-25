// TODO: needs to be refactored
package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
)

func (s *Service) activeMember(ctx context.Context, actor id.User, conv id.Conversation) (model.Member, error) {
	member, err := s.repo.Member.Get(ctx, conv, actor)
	if err != nil {
		return model.Member{}, err
	}
	conversation, err := s.repo.Conversation.GetByID(ctx, conv)
	if err != nil {
		return model.Member{}, err
	}
	if conversation.Type == constant.ConversationTypeGroup {
		group, err := s.repo.Member.Group.Get(ctx, member.ID)
		if err != nil {
			return model.Member{}, err
		}
		if group.LeftAt != nil {
			return model.Member{}, errcore.New(ctx, errs.MemberNotFoundKey)
		}
	}
	return member, nil
}

// Messages lists messages the actor can see in a conversation.
func (s *Service) Messages(ctx context.Context, actor id.User, in input.ListMessages) (domain.Page[model.Message], error) {
	member, err := s.activeMember(ctx, actor, in.ConversationID)
	if err != nil {
		return domain.Page[model.Message]{}, err
	}
	return s.repo.Message.ListWithDeleted(ctx, in.ConversationID, member.ID, member.ClearedBeforeMessageID, in.Limit, in.Before, in.After)
}

// MessagesAround returns a newest-first window around one visible message.
func (s *Service) MessagesAround(ctx context.Context, actor id.User, in input.MessagesAround) (domain.MessageWindow, error) {
	member, err := s.activeMember(ctx, actor, in.ConversationID)
	if err != nil {
		return domain.MessageWindow{}, err
	}
	anchor, err := s.repo.Message.GetWithDeleted(ctx, in.ConversationID, member.ID, member.ClearedBeforeMessageID, in.Anchor)
	if err != nil {
		return domain.MessageWindow{}, err
	}
	newer, err := s.repo.Message.ListWithDeleted(ctx, in.ConversationID, member.ID, member.ClearedBeforeMessageID, in.Limit, nil, &in.Anchor)
	if err != nil {
		return domain.MessageWindow{}, err
	}
	older, err := s.repo.Message.ListWithDeleted(ctx, in.ConversationID, member.ID, member.ClearedBeforeMessageID, in.Limit, &in.Anchor, nil)
	if err != nil {
		return domain.MessageWindow{}, err
	}
	items := make([]model.Message, 0, len(newer.Items)+1+len(older.Items))
	items = append(items, newer.Items...)
	items = append(items, anchor)
	items = append(items, older.Items...)
	return domain.MessageWindow{
		Items:         items,
		HasMoreBefore: older.HasMore,
		HasMoreAfter:  newer.HasMore,
	}, nil
}
