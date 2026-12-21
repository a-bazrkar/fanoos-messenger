package request

import (
	"strings"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// Register is the body for POST /auth/register.
type Register struct {
	Username    string `json:"username" validate:"required,username"`
	Email       string `json:"email" validate:"required,email,max=255"`
	Password    string `json:"password" validate:"required,password"`
	DisplayName string `json:"display_name" validate:"required,min=1,max=64"`
	DeviceID    string `json:"device_id" validate:"required,min=1,max=128"`
	DeviceName  string `json:"device_name" validate:"omitempty,max=64"`
}

func (r *Register) PrepareForValidation() {
	r.Username = strings.TrimSpace(r.Username)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.DeviceID = strings.TrimSpace(r.DeviceID)
	r.DeviceName = strings.TrimSpace(r.DeviceName)
}

func (r Register) ToInput(userAgent, ip string) input.Register {
	return input.Register{
		Username:    r.Username,
		Email:       r.Email,
		Password:    r.Password,
		DisplayName: r.DisplayName,
		DeviceID:    r.DeviceID,
		DeviceName:  r.DeviceName,
		UserAgent:   userAgent,
		IP:          ip,
	}
}

// Login is the body for POST /auth/login.
type Login struct {
	Login      string `json:"login" validate:"required,max=255"`
	Password   string `json:"password" validate:"required,password"`
	DeviceID   string `json:"device_id" validate:"required,min=1,max=128"`
	DeviceName string `json:"device_name" validate:"omitempty,max=64"`
}

func (r *Login) PrepareForValidation() {
	r.Login = strings.TrimSpace(r.Login)
	if strings.Contains(r.Login, "@") {
		r.Login = strings.ToLower(r.Login)
	}
	r.DeviceID = strings.TrimSpace(r.DeviceID)
	r.DeviceName = strings.TrimSpace(r.DeviceName)
}

func (r Login) ToInput(userAgent, ip string) input.Login {
	return input.Login{
		Login:      r.Login,
		Password:   r.Password,
		DeviceID:   r.DeviceID,
		DeviceName: r.DeviceName,
		UserAgent:  userAgent,
		IP:         ip,
	}
}

// Refresh is the body for POST /auth/refresh.
type Refresh struct {
	RefreshToken string `json:"refresh_token" validate:"required,min=1,max=128"`
}

func (r *Refresh) PrepareForValidation() {
	r.RefreshToken = strings.TrimSpace(r.RefreshToken)
}

func (r Refresh) ToInput(userAgent, ip string) input.Refresh {
	return input.Refresh{
		RefreshToken: r.RefreshToken,
		UserAgent:    userAgent,
		IP:           ip,
	}
}

// ChangePassword is the body for POST /auth/password.
type ChangePassword struct {
	CurrentPassword string `json:"current_password" validate:"required,password"`
	NewPassword     string `json:"new_password" validate:"required,password"`
}

func (r *ChangePassword) PrepareForValidation() {}

func (r ChangePassword) ToInput(userID id.User, sessionID id.RefreshToken) input.ChangePassword {
	return input.ChangePassword{
		UserID:          userID,
		SessionID:       sessionID,
		CurrentPassword: r.CurrentPassword,
		NewPassword:     r.NewPassword,
	}
}

// LogoutSession is the path for POST /auth/sessions/:id/logout.
type LogoutSession struct {
	ID id.Device `uri:"id"`
}

func (r LogoutSession) ToInput(userID id.User, deviceID id.Device) input.LogoutSession {
	return input.LogoutSession{
		UserID:   userID,
		DeviceID: deviceID,
		TargetID: r.ID,
	}
}
