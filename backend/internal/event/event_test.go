//nolint:all // test file
package event

import (
	"encoding/json"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

func TestMain(m *testing.M) {
	if err := hashid.Init(hashid.Config{
		Salt:      "event-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil {
		panic(err)
	}
	m.Run()
}

func TestFactoryNamesAndPayloads(t *testing.T) {
	f := NewFactory(response.NewBuilder())
	now := timer.Millis(1_700_000_000_000)
	content := "hello"
	msg := model.Message{
		ID: 11, ConversationID: 22, SenderID: 33, Kind: constant.MessageKindText,
		CreatedAt: now, UpdatedAt: now,
		Text: &model.MessageText{MessageID: 11, Content: &content},
	}
	conv := model.Conversation{ID: 22, Type: constant.ConversationTypeDirect, CreatedBy: 33, CreatedAt: now, UpdatedAt: now}
	member := model.Member{ID: 44, ConversationID: 22, UserID: 33, LastReadAt: now, UpdatedAt: now}
	join := model.ConversationGroupJoinRequest{
		ID: 55, ConversationGroupID: 22, UserID: 33,
		Status: constant.JoinRequestStatusPending, CreatedAt: now, UpdatedAt: now,
	}
	invite := model.ConversationGroupInvite{Code: "abc", ConversationGroupID: 22, CreatedBy: 33, CreatedAt: now}
	friend := model.UserFriendship{
		ID: 66, RequesterID: 33, AddresseeID: 77,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}
	block := model.UserBlock{BlockerID: 33, BlockedID: 77, BlockedAt: now}
	user := model.User{ID: 33, Username: "ali", DisplayName: "Ali"}
	settings := model.UserSettings{
		UserID: 33, PresenceMode: constant.PresenceModeOnline,
		PresenceVisibility: constant.VisibilityEveryone, LastSeenVisibility: constant.VisibilityEveryone,
		WhoCanMessage: constant.WhoCanMessageEveryone, WhoCanSendFriendRequests: constant.WhoCanSendFriendRequestsEveryone,
		WhoCanAddToGroups: constant.WhoCanAddToGroupsEveryone, UpdatedAt: now,
	}
	pinnedBy := id.User(33)
	pinnedAt := now
	lastRead := id.Message(11)

	online := constant.PresenceModeOnline
	cases := []struct {
		name string
		got  Event
		want constant.EventName
		keys []string
	}{
		{"created", f.MessageCreated(msg), constant.EventMessageCreated, []string{"id", "conversation_id"}},
		{"updated", f.MessageUpdated(msg), constant.EventMessageUpdated, []string{"id", "conversation_id"}},
		{"deleted", f.MessageDeleted(22, 11), constant.EventMessageDeleted, []string{"conversation_id", "message_id"}},
		{"hidden", f.MessageHidden(22, 11), constant.EventMessageHidden, []string{"conversation_id", "message_id"}},
		{"pinned", f.MessagePinned(22, 11, constant.ScopeEveryone, &pinnedBy, &pinnedAt), constant.EventMessagePinned, []string{"conversation_id", "message_id", "scope", "pinned_by", "pinned_at"}},
		{"unpinned", f.MessageUnpinned(22, 11, constant.ScopeSelf), constant.EventMessageUnpinned, []string{"conversation_id", "message_id", "scope"}},
		{"reaction added", f.ReactionAdded(22, 11, 33, "👍"), constant.EventReactionAdded, []string{"conversation_id", "message_id", "user_id", "emoji"}},
		{"reaction removed", f.ReactionRemoved(22, 11, 33), constant.EventReactionRemoved, []string{"conversation_id", "message_id", "user_id"}},
		{"conversation created", f.ConversationCreated(conv, now), constant.EventConversationCreated, []string{"id", "type"}},
		{"conversation updated", f.ConversationUpdated(conv, now), constant.EventConversationUpdated, []string{"id", "type"}},
		{"conversation deleted", f.ConversationDeleted(22), constant.EventConversationDeleted, []string{"conversation_id"}},
		{"conversation read", f.ConversationRead(22, 33, &lastRead), constant.EventConversationRead, []string{"conversation_id", "user_id", "last_read_message_id"}},
		{"conversation cleared", f.ConversationCleared(22, &lastRead), constant.EventConversationCleared, []string{"conversation_id", "cleared_before_message_id"}},
		{"member joined", f.MemberJoined(member, now), constant.EventMemberJoined, []string{"id", "conversation_id", "user_id"}},
		{"member updated", f.MemberUpdated(member, now), constant.EventMemberUpdated, []string{"id", "conversation_id", "user_id"}},
		{"member left", f.MemberLeft(member, now), constant.EventMemberLeft, []string{"id", "conversation_id", "user_id"}},
		{"member settings", f.MemberPreferencesUpdated(member, now), constant.EventMemberPreferencesUpdated, []string{"id", "conversation_id", "user_id"}},
		{"join sent", f.JoinRequestSent(join), constant.EventJoinRequestSent, []string{"id", "conversation_id", "status"}},
		{"join resolved", f.JoinRequestResolved(join), constant.EventJoinRequestResolved, []string{"id", "conversation_id", "status"}},
		{"invite created", f.InviteCreated(invite), constant.EventInviteCreated, []string{"code", "conversation_id"}},
		{"invite revoked", f.InviteRevoked(invite), constant.EventInviteRevoked, []string{"code", "conversation_id"}},
		{"invite deleted", f.InviteDeleted(22, "abc"), constant.EventInviteDeleted, []string{"conversation_id", "code"}},
		{"friend created", f.FriendshipCreated(friend), constant.EventFriendshipCreated, []string{"id", "requester_id", "addressee_id"}},
		{"friend updated", f.FriendshipUpdated(friend), constant.EventFriendshipUpdated, []string{"id", "requester_id", "addressee_id"}},
		{"friend deleted", f.FriendshipDeleted(friend), constant.EventFriendshipDeleted, []string{"id", "requester_id", "addressee_id"}},
		{"block added", f.BlockAdded(block), constant.EventBlockAdded, []string{"blocker_id", "blocked_id"}},
		{"block removed", f.BlockRemoved(77), constant.EventBlockRemoved, []string{"blocked_id"}},
		{"user updated", f.UserUpdated(user), constant.EventUserUpdated, []string{"id", "username"}},
		{"user presence", f.UserPresenceChanged(33, &online), constant.EventUserPresenceChanged, []string{"user_id", "status"}},
		{"user presence hidden", f.UserPresenceChanged(33, nil), constant.EventUserPresenceChanged, []string{"user_id", "status"}},
		{"user last seen", f.UserLastSeenUpdated(33, &now), constant.EventUserLastSeenUpdated, []string{"user_id", "last_seen_at"}},
		{"user last seen hidden", f.UserLastSeenUpdated(33, nil), constant.EventUserLastSeenUpdated, []string{"user_id", "last_seen_at"}},
		{"user settings", f.UserSettingsUpdated(settings), constant.EventUserSettingsUpdated, []string{"presence_mode"}},
		{"session revoked", f.SessionRevoked(99), constant.EventSessionRevoked, []string{"session_id"}},
		{"typing", f.Typing(22, 33), constant.EventTyping, []string{"conversation_id", "user_id"}},
	}

	for _, tc := range cases {
		if tc.got.Name != tc.want {
			t.Fatalf("%s name = %s want %s", tc.name, tc.got.Name, tc.want)
		}
		raw, err := json.Marshal(tc.got.Data)
		if err != nil {
			t.Fatalf("%s marshal: %v", tc.name, err)
		}
		var payload map[string]any
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatalf("%s unmarshal: %v", tc.name, err)
		}
		for _, key := range tc.keys {
			if _, ok := payload[key]; !ok {
				t.Fatalf("%s missing %s in %s", tc.name, key, raw)
			}
		}
	}

	pin := f.MessagePinned(22, 11, constant.ScopeEveryone, &pinnedBy, &pinnedAt)
	if pin.Data.(response.PinData).Scope != string(constant.ScopeEveryone) {
		t.Fatalf("pin scope = %+v", pin.Data)
	}
	unpinned := f.MessageUnpinned(22, 11, constant.ScopeSelf)
	data := unpinned.Data.(response.PinData)
	if data.PinnedBy != nil || data.PinnedAt != nil {
		t.Fatalf("unpinned carried pin metadata: %+v", data)
	}

	removed, err := json.Marshal(f.ReactionRemoved(22, 11, 33).Data)
	if err != nil {
		t.Fatal(err)
	}
	var removedPayload map[string]any
	if err := json.Unmarshal(removed, &removedPayload); err != nil {
		t.Fatal(err)
	}
	if _, ok := removedPayload["emoji"]; ok {
		t.Fatalf("reaction.removed carried emoji: %s", removed)
	}
}
