package middleware

import (
	"strings"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// Auth verifies a Bearer access token and a live session.
func Auth(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := bearerToken(c.GetHeader("Authorization"))
		if raw == "" {
			_ = c.Error(errcore.New(c.Request.Context(), errs.AuthUnauthorizedKey))
			c.Abort()
			return
		}
		identity, err := svc.Authenticate(c.Request.Context(), input.Authenticate{AccessToken: raw})
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}
		c.Set(constant.ContextUserID, identity.UserID)
		c.Set(constant.ContextSessionID, identity.SessionID)
		c.Set(constant.ContextDeviceID, identity.DeviceID)
		ctx := errcore.WithUserID(c.Request.Context(), identity.UserID.Int64())
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// UserID returns the authenticated user id stored by Auth.
func UserID(c *gin.Context) id.User {
	value, _ := c.Get(constant.ContextUserID)
	userID, _ := value.(id.User)
	return userID
}

// SessionID returns the authenticated session id stored by Auth.
func SessionID(c *gin.Context) id.RefreshToken {
	value, _ := c.Get(constant.ContextSessionID)
	sessionID, _ := value.(id.RefreshToken)
	return sessionID
}

// DeviceID returns the authenticated device id stored by Auth.
func DeviceID(c *gin.Context) id.Device {
	value, _ := c.Get(constant.ContextDeviceID)
	deviceID, _ := value.(id.Device)
	return deviceID
}

func bearerToken(header string) string {
	header = strings.TrimSpace(header)
	if len(header) < 8 || !strings.EqualFold(header[:7], "bearer ") {
		return ""
	}
	return strings.TrimSpace(header[7:])
}

