package websocket

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
)

type bindKind struct{}
type bindID = hashid.ID[bindKind]

func TestBindAndEventIDs(t *testing.T) {
	hash, err := bindID(7).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	conn := NewConn(testKeys(), UserID(1))
	ctx := &Context{Context: context.Background(), Conn: conn, in: inbound{Type: "chat", ID: "1", Data: json.RawMessage(`{"user_id":"` + string(hash) + `"}`)}}
	var got struct {
		UserID bindID `json:"user_id"`
	}
	if err := ctx.Bind(&got); err != nil {
		t.Fatal(err)
	}
	if got.UserID != 7 {
		t.Fatalf("bound = %d", got.UserID)
	}

	bad := &Context{Context: context.Background(), Conn: conn, in: inbound{Type: "chat", ID: "2", Data: json.RawMessage(`{"user_id":"nope"}`)}}
	if err := bad.Bind(&got); classify.Classify(err).Key != errs.ValidationInvalidInputKey {
		t.Fatalf("bad id = %v", err)
	}
	missing := &Context{Context: context.Background(), Conn: conn, in: inbound{Type: "chat", ID: "3", Data: json.RawMessage(`{}`)}}
	var required struct {
		UserID bindID `json:"user_id"`
	}
	if err := missing.Bind(&required); classify.Classify(err).Key != errs.ValidationInvalidInputKey {
		t.Fatalf("missing id = %v", err)
	}

	raw, err := marshalResult("chat", "1", got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), string(hash)) || strings.Contains(string(raw), `"user_id":7`) {
		t.Fatalf("event = %s", raw)
	}
}
