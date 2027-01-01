//nolint:all // test file
package service

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

type relationshipPub struct {
	events []publishedRelationship
}

type publishedRelationship struct {
	to    []id.User
	event event.Event
}

func (p *relationshipPub) PublishEvent(to []id.User, e event.Event) {
	p.events = append(p.events, publishedRelationship{to: append([]id.User(nil), to...), event: e})
}

func (p *relationshipPub) PublishEventToSession(id.User, id.Session, event.Event) {}
func (p *relationshipPub) PublishEventToConns([]string, event.Event)              {}

func TestSendFriendRequestCreatesPendingAndPublishes(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")

	got, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got.RequesterID != ali.ID || got.AddresseeID != sam.ID || got.Status != constant.FriendshipStatusPending || got.ID == 0 {
		t.Fatalf("friendship = %+v", got)
	}

	listed, err := env.svc.ListFriendships(ctx, input.ListFriendships{UserID: ali.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != got.ID {
		t.Fatalf("list = %+v", listed)
	}

	loaded, err := env.svc.GetFriendship(ctx, input.GetFriendship{UserID: sam.ID, OtherID: ali.ID})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != got.ID {
		t.Fatalf("get = %+v", loaded)
	}

	if len(env.pub.events) != 1 || env.pub.events[0].event.Name != constant.EventFriendshipCreated {
		t.Fatalf("events = %+v", env.pub.events)
	}
	if !sameUsers(env.pub.events[0].to, ali.ID, sam.ID) {
		t.Fatalf("recipients = %v", env.pub.events[0].to)
	}
	payload := env.pub.events[0].event.Data.(response.Friendship)
	if payload.ID != got.ID || payload.Status != string(constant.FriendshipStatusPending) {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestSendFriendRequestReturnsExistingOutgoingPending(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")

	first, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID})
	if err != nil {
		t.Fatal(err)
	}
	env.pub.events = nil

	second, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID})
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || second.Status != constant.FriendshipStatusPending {
		t.Fatalf("second = %+v", second)
	}
	if len(env.pub.events) != 0 {
		t.Fatalf("events = %+v", env.pub.events)
	}
}

func TestSendFriendRequestAutoAcceptsIncomingPending(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")

	pending, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID})
	if err != nil {
		t.Fatal(err)
	}
	env.pub.events = nil

	accepted, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: sam.ID, OtherID: ali.ID})
	if err != nil {
		t.Fatal(err)
	}
	if accepted.ID != pending.ID || accepted.Status != constant.FriendshipStatusAccepted {
		t.Fatalf("accepted = %+v", accepted)
	}
	if len(env.pub.events) != 1 || env.pub.events[0].event.Name != constant.EventFriendshipUpdated {
		t.Fatalf("events = %+v", env.pub.events)
	}
}

func TestSendFriendRequestRejectsAlreadyFriends(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")

	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.AcceptFriendRequest(ctx, input.AcceptFriendRequest{UserID: sam.ID, OtherID: ali.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID}); !errors.Is(err, errcore.New(ctx, errs.FriendAlreadyExistsKey)) {
		t.Fatalf("already friends = %v", err)
	}
}

func TestSendFriendRequestHonorsNobodyAndBlocks(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")
	pat := registerUser(t, env.authEnv, "pat", "pat@example.com")

	nobody := constant.WhoCanSendFriendRequestsNobody
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{UserID: sam.ID, WhoCanSendFriendRequests: &nobody}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID}); !errors.Is(err, errcore.New(ctx, errs.UserNotAcceptingFriendRequestsKey)) {
		t.Fatalf("nobody = %v", err)
	}

	if _, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: pat.ID, OtherID: ali.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: pat.ID}); !errors.Is(err, errcore.New(ctx, errs.BlockAccessDeniedKey)) {
		t.Fatalf("blocked by peer = %v", err)
	}
	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: pat.ID, OtherID: ali.ID}); !errors.Is(err, errcore.New(ctx, errs.BlockAccessDeniedKey)) {
		t.Fatalf("caller blocked peer = %v", err)
	}
}

func TestAcceptFriendRequestAddresseeOnly(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")

	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.AcceptFriendRequest(ctx, input.AcceptFriendRequest{UserID: ali.ID, OtherID: sam.ID}); !errors.Is(err, errcore.New(ctx, errs.FriendAccessDeniedKey)) {
		t.Fatalf("requester accept = %v", err)
	}

	env.pub.events = nil
	accepted, err := env.svc.AcceptFriendRequest(ctx, input.AcceptFriendRequest{UserID: sam.ID, OtherID: ali.ID})
	if err != nil {
		t.Fatal(err)
	}
	if accepted.Status != constant.FriendshipStatusAccepted {
		t.Fatalf("accepted = %+v", accepted)
	}
	if len(env.pub.events) != 1 || env.pub.events[0].event.Name != constant.EventFriendshipUpdated {
		t.Fatalf("events = %+v", env.pub.events)
	}

	again, err := env.svc.AcceptFriendRequest(ctx, input.AcceptFriendRequest{UserID: sam.ID, OtherID: ali.ID})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != accepted.ID || again.Status != constant.FriendshipStatusAccepted {
		t.Fatalf("already accepted = %+v", again)
	}
}

func TestRemoveFriendshipCancelDeclineAndUnfriend(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")
	pat := registerUser(t, env.authEnv, "pat", "pat@example.com")
	kim := registerUser(t, env.authEnv, "kim", "kim@example.com")

	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	env.pub.events = nil
	if err := env.svc.RemoveFriendship(ctx, input.RemoveFriendship{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.GetFriendship(ctx, input.GetFriendship{UserID: ali.ID, OtherID: sam.ID}); !errors.Is(err, errcore.New(ctx, errs.FriendNotFoundKey)) {
		t.Fatalf("after cancel = %v", err)
	}
	if len(env.pub.events) != 1 || env.pub.events[0].event.Name != constant.EventFriendshipDeleted {
		t.Fatalf("cancel events = %+v", env.pub.events)
	}

	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: pat.ID, OtherID: kim.ID}); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.RemoveFriendship(ctx, input.RemoveFriendship{UserID: kim.ID, OtherID: pat.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.GetFriendship(ctx, input.GetFriendship{UserID: pat.ID, OtherID: kim.ID}); !errors.Is(err, errcore.New(ctx, errs.FriendNotFoundKey)) {
		t.Fatalf("after decline = %v", err)
	}

	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: pat.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.AcceptFriendRequest(ctx, input.AcceptFriendRequest{UserID: pat.ID, OtherID: ali.ID}); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.RemoveFriendship(ctx, input.RemoveFriendship{UserID: pat.ID, OtherID: ali.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.GetFriendship(ctx, input.GetFriendship{UserID: ali.ID, OtherID: pat.ID}); !errors.Is(err, errcore.New(ctx, errs.FriendNotFoundKey)) {
		t.Fatalf("after unfriend = %v", err)
	}

	if err := env.svc.RemoveFriendship(ctx, input.RemoveFriendship{UserID: ali.ID, OtherID: sam.ID}); !errors.Is(err, errcore.New(ctx, errs.FriendNotFoundKey)) {
		t.Fatalf("missing pair = %v", err)
	}
}

func TestListMutualFriendsAndBlockDenial(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")
	sam := registerUser(t, env.authEnv, "sam", "sam@example.com")
	pat := registerUser(t, env.authEnv, "pat", "pat@example.com")

	mustFriends(t, env, ali, pat)
	mustFriends(t, env, sam, pat)

	mutual, err := env.svc.ListMutualFriends(ctx, input.ListMutualFriends{UserID: ali.ID, OtherID: sam.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(mutual) != 1 || mutual[0].ID != pat.ID {
		t.Fatalf("mutual = %+v", mutual)
	}

	if _, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: sam.ID, OtherID: ali.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.ListMutualFriends(ctx, input.ListMutualFriends{UserID: ali.ID, OtherID: sam.ID}); !errors.Is(err, errcore.New(ctx, errs.BlockAccessDeniedKey)) {
		t.Fatalf("blocked mutual = %v", err)
	}
}

func TestSendFriendRequestRejectsSelfAndMissingUser(t *testing.T) {
	ctx := context.Background()
	env := openRelationshipEnv(t)
	ali := registerUser(t, env.authEnv, "ali", "ali@example.com")

	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: ali.ID}); !errors.Is(err, errcore.New(ctx, errs.ValidationInvalidInputKey)) {
		t.Fatalf("self = %v", err)
	}
	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: 999}); !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		t.Fatalf("missing = %v", err)
	}
}

type relationshipEnv struct {
	authEnv
	pub *relationshipPub
}

func openRelationshipEnv(t *testing.T) relationshipEnv {
	t.Helper()
	env := openUserEnv(t)
	pub := &relationshipPub{}
	env.svc.pub = pub
	return relationshipEnv{authEnv: env, pub: pub}
}

func mustFriends(t *testing.T, env relationshipEnv, a, b model.User) {
	t.Helper()
	if _, err := env.svc.SendFriendRequest(context.Background(), input.SendFriendRequest{UserID: a.ID, OtherID: b.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.AcceptFriendRequest(context.Background(), input.AcceptFriendRequest{UserID: b.ID, OtherID: a.ID}); err != nil {
		t.Fatal(err)
	}
}

func sameUsers(got []id.User, a, b id.User) bool {
	if len(got) != 2 {
		return false
	}
	return (got[0] == a && got[1] == b) || (got[0] == b && got[1] == a)
}
