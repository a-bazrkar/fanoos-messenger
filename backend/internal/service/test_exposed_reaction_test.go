//nolint:all // test file
package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	pkgcache "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

type reactionPub struct {
	events []publishedReaction
}

type publishedReaction struct {
	to    []id.User
	event event.Event
}

func (p *reactionPub) PublishEvent(to []id.User, e event.Event) {
	p.events = append(p.events, publishedReaction{to: append([]id.User(nil), to...), event: e})
}

func (p *reactionPub) PublishEventToSession(id.User, id.Session, event.Event) {}
func (p *reactionPub) PublishEventToConns([]string, event.Event)              {}

func TestSetReactionCreatesUnreadAndPublishes(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	author, actor, conv, msg := env.directPair(t, now)

	got, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Emoji != "👍" || got.UserID != actor.user.ID || got.ID == 0 {
		t.Fatalf("reaction = %+v", got)
	}

	unread, err := repository.NewMemberUnreadReaction(env.db).Get(ctx, got.ID)
	if err != nil || unread.MemberID != author.member.ID || unread.MessageID != msg.ID {
		t.Fatalf("unread = %+v, %v", unread, err)
	}
	if len(env.pub.events) != 1 || env.pub.events[0].event.Name != constant.EventReactionAdded {
		t.Fatalf("events = %+v", env.pub.events)
	}
	payload := env.pub.events[0].event.Data.(response.ReactionAdded)
	if payload.UserID != actor.user.ID || payload.Emoji != "👍" || payload.MessageID != msg.ID {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestChangeReactionKeepsIDAndUnreadRow(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	author, actor, conv, msg := env.directPair(t, now)

	first, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "❤️",
	})
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || second.Emoji != "❤️" {
		t.Fatalf("changed = %+v from %+v", second, first)
	}

	listed, err := repository.NewMessageReaction(env.db).ListByMessage(ctx, msg.ID)
	if err != nil || len(listed) != 1 || listed[0].ID != first.ID {
		t.Fatalf("listed = %+v, %v", listed, err)
	}
	unread, err := repository.NewMemberUnreadReaction(env.db).Get(ctx, first.ID)
	if err != nil || unread.MemberID != author.member.ID {
		t.Fatalf("unread after change = %+v, %v", unread, err)
	}
	if len(env.pub.events) != 2 {
		t.Fatalf("events = %d", len(env.pub.events))
	}
}

func TestSetSameEmojiIsNoop(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	_, actor, conv, msg := env.directPair(t, now)

	first, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.NewMemberUnreadReaction(env.db).Delete(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	env.pub.events = nil

	same, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	})
	if err != nil {
		t.Fatal(err)
	}
	if same.ID != first.ID || same.CreatedAt != first.CreatedAt {
		t.Fatalf("same = %+v first = %+v", same, first)
	}
	if _, err := repository.NewMemberUnreadReaction(env.db).Get(ctx, first.ID); !errors.Is(err, errcore.New(ctx, errs.ReactionNotFoundKey)) {
		t.Fatalf("unread recreated = %v", err)
	}
	if len(env.pub.events) != 0 {
		t.Fatalf("noop published %+v", env.pub.events)
	}
}

func TestRemoveReactionDeletesUnreadAndPublishes(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	_, actor, conv, msg := env.directPair(t, now)

	got, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	})
	if err != nil {
		t.Fatal(err)
	}
	env.pub.events = nil

	if err := env.svc.RemoveReaction(ctx, input.RemoveReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewMessageReaction(env.db).Get(ctx, msg.ID, actor.user.ID); !errors.Is(err, errcore.New(ctx, errs.ReactionNotFoundKey)) {
		t.Fatalf("reaction still present = %v", err)
	}
	if _, err := repository.NewMemberUnreadReaction(env.db).Get(ctx, got.ID); !errors.Is(err, errcore.New(ctx, errs.ReactionNotFoundKey)) {
		t.Fatalf("unread still present = %v", err)
	}
	if len(env.pub.events) != 1 || env.pub.events[0].event.Name != constant.EventReactionRemoved {
		t.Fatalf("events = %+v", env.pub.events)
	}
	payload := env.pub.events[0].event.Data.(response.ReactionRemoved)
	if payload.UserID != actor.user.ID || payload.MessageID != msg.ID {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestRemoveMissingReactionSucceedsWithoutPublish(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	_, actor, conv, msg := env.directPair(t, now)

	if err := env.svc.RemoveReaction(ctx, input.RemoveReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID,
	}); err != nil {
		t.Fatal(err)
	}
	if len(env.pub.events) != 0 {
		t.Fatalf("events = %+v", env.pub.events)
	}
}

func TestOwnMessageReactionCreatesNoUnread(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	author, _, conv, msg := env.directPair(t, now)

	got, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: author.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewMemberUnreadReaction(env.db).Get(ctx, got.ID); !errors.Is(err, errcore.New(ctx, errs.ReactionNotFoundKey)) {
		t.Fatalf("own reaction unread = %v", err)
	}
}

func TestSetReactionRejectsDeletedMessageAndOutsider(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	_, actor, conv, msg := env.directPair(t, now)
	outsider := env.user(t, "pat", "pat@example.com", now)

	if err := repository.NewMessage(env.db).SoftDelete(ctx, msg.ID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	}); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("deleted message = %v", err)
	}

	live := env.message(t, conv.ID, actor.user.ID, now)
	if _, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: outsider.ID, ConversationID: conv.ID, MessageID: live.ID, Emoji: "👍",
	}); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("outsider = %v", err)
	}
}

func TestDirectBlockRejectsSetAndAllowsRemove(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	author, actor, conv, msg := env.directPair(t, now)

	if _, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	}); err != nil {
		t.Fatal(err)
	}
	env.block(t, author.user.ID, actor.user.ID, now)
	if _, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "❤️",
	}); !errors.Is(err, errcore.New(ctx, errs.BlockAccessDeniedKey)) {
		t.Fatalf("set while blocked = %v", err)
	}
	if err := env.svc.RemoveReaction(ctx, input.RemoveReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID,
	}); err != nil {
		t.Fatalf("remove while blocked = %v", err)
	}
	if _, err := repository.NewMessageReaction(env.db).Get(ctx, msg.ID, actor.user.ID); !errors.Is(err, errcore.New(ctx, errs.ReactionNotFoundKey)) {
		t.Fatalf("reaction still present = %v", err)
	}

	author2, actor2, conv2, msg2 := env.directPairNamed(t, "lee", "lee@example.com", "kim", "kim@example.com", now)
	env.block(t, actor2.user.ID, author2.user.ID, now)
	if _, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor2.user.ID, ConversationID: conv2.ID, MessageID: msg2.ID, Emoji: "👍",
	}); !errors.Is(err, errcore.New(ctx, errs.BlockAccessDeniedKey)) {
		t.Fatalf("set after actor blocked peer = %v", err)
	}
}

func TestSetReactionSkipsUnreadWhenAuthorLeftGroup(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	author, actor, conv, msg := env.groupPair(t, now)

	reason := constant.LeftReasonLeft
	if err := repository.NewMemberGroup(env.db).MarkLeft(ctx, author.member.ID, now, reason); err != nil {
		t.Fatal(err)
	}

	got, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Emoji != "👍" || got.ID == 0 {
		t.Fatalf("reaction = %+v", got)
	}
	if _, err := repository.NewMemberUnreadReaction(env.db).Get(ctx, got.ID); !errors.Is(err, errcore.New(ctx, errs.ReactionNotFoundKey)) {
		t.Fatalf("unread for left author = %v", err)
	}
}

func TestSetReactionSkipsUnreadWhenAuthorClearedHistory(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	author, actor, conv, msg := env.directPair(t, now)

	moved, err := repository.NewMember(env.db).SetClearedBefore(ctx, author.member.ID, msg.ID, now)
	if err != nil || !moved {
		t.Fatalf("clear history = %v, %v", moved, err)
	}

	got, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Emoji != "👍" || got.ID == 0 {
		t.Fatalf("reaction = %+v", got)
	}
	if _, err := repository.NewMemberUnreadReaction(env.db).Get(ctx, got.ID); !errors.Is(err, errcore.New(ctx, errs.ReactionNotFoundKey)) {
		t.Fatalf("unread for cleared author = %v", err)
	}
}

func TestSetReactionCannotHitUniqueViolation(t *testing.T) {
	ctx := context.Background()
	env := openReactionEnv(t)
	now := timer.Millis(1_700_000_000_000)
	_, actor, conv, msg := env.directPair(t, now)

	if _, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "👍",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.SetReaction(ctx, input.SetReaction{
		UserID: actor.user.ID, ConversationID: conv.ID, MessageID: msg.ID, Emoji: "😂",
	}); err != nil {
		t.Fatal(err)
	}
	listed, err := repository.NewMessageReaction(env.db).ListByMessage(ctx, msg.ID)
	if err != nil || len(listed) != 1 {
		t.Fatalf("listed = %+v, %v", listed, err)
	}
}

type reactionPerson struct {
	user   model.User
	member model.Member
}

type reactionEnv struct {
	db  *database.DB
	svc *Service
	pub *reactionPub
}

func openReactionEnv(t *testing.T) reactionEnv {
	t.Helper()
	ctx := context.Background()
	db, transactor, err := database.New(ctx, database.Config{
		Path: ":memory:", MaxOpenConns: 1, MaxIdleConns: 1,
		BusyTimeout: time.Second, SlowThreshold: 200 * time.Millisecond, LogLevel: database.LogWarn,
	}, logger.Nop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mig, err := database.NewMigrator(db, filepath.Join("..", "..", "migration"))
	if err != nil {
		t.Fatal(err)
	}
	if err := mig.Up(ctx, 0); err != nil {
		t.Fatal(err)
	}
	repo := Repository{
		Conversation: ConversationRepos{
			ConversationRepository: repository.NewConversation(db),
			Direct:                 repository.NewConversationDirect(db),
		},
		Member: MemberRepos{
			MemberRepository: repository.NewMember(db),
			Group:            repository.NewMemberGroup(db),
			UnreadReaction:   repository.NewMemberUnreadReaction(db),
		},
		Message: MessageRepos{
			MessageRepository: repository.NewMessage(db),
			Reaction:          repository.NewMessageReaction(db),
		},
		User: UserRepos{Block: repository.NewUserBlock(db)},
	}
	pub := &reactionPub{}
	svc := NewService(Dependencies{
		Transactor: transactor,
		Repo:       repo,
		Clock:      timer.New(),
		Pub:        pub,
		Events:     event.NewFactory(response.NewBuilder()),
		Watchers:   subscription.New[id.User, domain.WatchAccess](200),
		Cache: Caches{
			Member: cache.NewMembers(repo.Member, pkgcache.Config{MaxSize: 100, TTL: time.Hour}),
		},
		Log: logger.Nop(),
	})
	return reactionEnv{db: db, svc: svc, pub: pub}
}

func (e reactionEnv) directPair(t *testing.T, now timer.Millis) (reactionPerson, reactionPerson, model.Conversation, model.Message) {
	t.Helper()
	return e.directPairNamed(t, "ali", "ali@example.com", "sam", "sam@example.com", now)
}

func (e reactionEnv) directPairNamed(t *testing.T, authorName, authorEmail, actorName, actorEmail string, now timer.Millis) (reactionPerson, reactionPerson, model.Conversation, model.Message) {
	t.Helper()
	authorUser := e.user(t, authorName, authorEmail, now)
	actorUser := e.user(t, actorName, actorEmail, now)
	conv := e.conversation(t, authorUser.ID, now)
	if _, err := repository.NewConversationDirect(e.db).Create(context.Background(), &model.ConversationDirect{
		ConversationID: conv.ID, UserAID: authorUser.ID, UserBID: actorUser.ID,
	}); err != nil {
		t.Fatal(err)
	}
	authorMember := e.member(t, conv.ID, authorUser.ID, now)
	actorMember := e.member(t, conv.ID, actorUser.ID, now)
	msg := e.message(t, conv.ID, authorUser.ID, now)
	return reactionPerson{user: authorUser, member: authorMember}, reactionPerson{user: actorUser, member: actorMember}, conv, msg
}

func (e reactionEnv) groupPair(t *testing.T, now timer.Millis) (reactionPerson, reactionPerson, model.Conversation, model.Message) {
	t.Helper()
	authorUser := e.user(t, "ali", "ali@example.com", now)
	actorUser := e.user(t, "sam", "sam@example.com", now)
	conv, err := repository.NewConversation(e.db).Create(context.Background(), &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: authorUser.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	authorMember := e.member(t, conv.ID, authorUser.ID, now)
	actorMember := e.member(t, conv.ID, actorUser.ID, now)
	e.groupMember(t, authorMember.ID, constant.MemberRoleOwner, now)
	e.groupMember(t, actorMember.ID, constant.MemberRoleMember, now)
	msg := e.message(t, conv.ID, authorUser.ID, now)
	return reactionPerson{user: authorUser, member: authorMember}, reactionPerson{user: actorUser, member: actorMember}, conv, msg
}

func (e reactionEnv) groupMember(t *testing.T, memberID id.Member, role constant.MemberRole, now timer.Millis) {
	t.Helper()
	if _, err := repository.NewMemberGroup(e.db).Create(context.Background(), &model.MemberGroup{
		MemberID: memberID, Role: role, NotificationLevel: constant.NotificationLevelAll, JoinedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
}

func (e reactionEnv) block(t *testing.T, blocker, blocked id.User, now timer.Millis) {
	t.Helper()
	if _, err := repository.NewUserBlock(e.db).Create(context.Background(), &model.UserBlock{
		BlockerID: blocker, BlockedID: blocked, BlockedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
}

func (e reactionEnv) user(t *testing.T, username, email string, now timer.Millis) model.User {
	t.Helper()
	user, err := repository.NewUser(e.db).Create(context.Background(), &model.User{
		Username: username, Email: email, PasswordHash: "hash", DisplayName: username,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func (e reactionEnv) conversation(t *testing.T, createdBy id.User, now timer.Millis) model.Conversation {
	t.Helper()
	conv, err := repository.NewConversation(e.db).Create(context.Background(), &model.Conversation{
		Type: constant.ConversationTypeDirect, CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return conv
}

func (e reactionEnv) member(t *testing.T, conv id.Conversation, user id.User, now timer.Millis) model.Member {
	t.Helper()
	member, err := repository.NewMember(e.db).Create(context.Background(), &model.Member{
		ConversationID: conv, UserID: user, LastReadAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func (e reactionEnv) message(t *testing.T, conv id.Conversation, sender id.User, now timer.Millis) model.Message {
	t.Helper()
	msg, err := repository.NewMessage(e.db).Create(context.Background(), &model.Message{
		ConversationID: conv, SenderID: sender, Kind: constant.MessageKindText,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return msg
}
