//nolint:all // test file
package service

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

func TestBlockUserDropsFriendshipAndPublishes(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")
	mustFriends(t, env, ali, sam)
	env.pub.events = nil

	block, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: ali.ID, OtherID: sam.ID})
	if err != nil {
		t.Fatal(err)
	}
	if block.BlockerID != ali.ID || block.BlockedID != sam.ID {
		t.Fatalf("block = %+v", block)
	}
	if _, err := env.svc.GetFriendship(ctx, input.GetFriendship{UserID: ali.ID, OtherID: sam.ID}); !errors.Is(err, errcore.New(ctx, errs.FriendNotFoundKey)) {
		t.Fatalf("friendship after block = %v", err)
	}

	listed, err := env.svc.ListBlocks(ctx, input.ListBlocks{UserID: ali.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].BlockedID != sam.ID {
		t.Fatalf("list = %+v", listed)
	}

	if len(env.pub.events) != 2 {
		t.Fatalf("events = %+v", env.pub.events)
	}
	if env.pub.events[0].event.Name != constant.EventFriendshipDeleted || !sameUsers(env.pub.events[0].to, ali.ID, sam.ID) {
		t.Fatalf("friendship deleted = %+v", env.pub.events[0])
	}
	if env.pub.events[1].event.Name != constant.EventBlockAdded {
		t.Fatalf("block added = %+v", env.pub.events[1])
	}
	if len(env.pub.events[1].to) != 1 || env.pub.events[1].to[0] != ali.ID {
		t.Fatalf("block recipients = %v", env.pub.events[1].to)
	}
	payload := env.pub.events[1].event.Data.(response.Block)
	if payload.BlockerID != ali.ID || payload.BlockedID != sam.ID {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestBlockUserReturnsExistingWithoutPublishing(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")

	first, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: ali.ID, OtherID: sam.ID})
	if err != nil {
		t.Fatal(err)
	}
	env.pub.events = nil

	second, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: ali.ID, OtherID: sam.ID})
	if err != nil {
		t.Fatal(err)
	}
	if second.BlockedAt != first.BlockedAt || second.BlockedID != first.BlockedID {
		t.Fatalf("second = %+v", second)
	}
	if len(env.pub.events) != 0 {
		t.Fatalf("events = %+v", env.pub.events)
	}
}

func TestUnblockUserIsIdempotentAndDoesNotRestoreFriendship(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")
	mustFriends(t, env, ali, sam)

	if _, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	env.pub.events = nil

	if err := env.svc.UnblockUser(ctx, input.UnblockUser{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	listed, err := env.svc.ListBlocks(ctx, input.ListBlocks{UserID: ali.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 0 {
		t.Fatalf("blocks after unblock = %+v", listed)
	}
	if len(env.pub.events) != 1 || env.pub.events[0].event.Name != constant.EventBlockRemoved {
		t.Fatalf("events = %+v", env.pub.events)
	}
	payload := env.pub.events[0].event.Data.(response.BlockRemoved)
	if payload.BlockedID != sam.ID {
		t.Fatalf("payload = %+v", payload)
	}

	env.pub.events = nil
	if err := env.svc.UnblockUser(ctx, input.UnblockUser{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	if len(env.pub.events) != 0 {
		t.Fatalf("missing unblock events = %+v", env.pub.events)
	}
	if _, err := env.svc.GetFriendship(ctx, input.GetFriendship{UserID: ali.ID, OtherID: sam.ID}); !errors.Is(err, errcore.New(ctx, errs.FriendNotFoundKey)) {
		t.Fatalf("friendship restored = %v", err)
	}
}

func TestBlockUserRejectsSelf(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")

	if _, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: ali.ID, OtherID: ali.ID}); !errors.Is(err, errcore.New(ctx, errs.ValidationInvalidInputKey)) {
		t.Fatalf("self = %v", err)
	}
}
