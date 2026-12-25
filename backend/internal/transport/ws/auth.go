package ws

import (
	"net/http"
	"strings"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
)

// Authenticate resolves a WebSocket caller from an access token.
func Authenticate(svc *service.Service) websocket.Authenticator {
	return func(r *http.Request) (websocket.Identity, error) {
		raw := accessToken(r)
		if raw == "" {
			return websocket.Identity{}, errcore.New(r.Context(), errs.AuthUnauthorizedKey)
		}
		identity, err := svc.Authenticate(r.Context(), input.Authenticate{AccessToken: raw})
		if err != nil {
			return websocket.Identity{}, err
		}
		return websocket.Identity{
			UserID:    websocket.UserID(identity.UserID.Int64()),
			SessionID: websocket.SessionID(identity.SessionID.Int64()),
			Platform:  r.URL.Query().Get("platform"),
			ExpiresAt: identity.ExpiresAt,
		}, nil
	}
}

func accessToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(header) >= 8 && strings.EqualFold(header[:7], "bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return strings.TrimSpace(r.URL.Query().Get("access_token"))
}
