package request

import (
	"strings"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// Register is the body for POST /auth/register.
type Register struct {
	Username        string `json:"username" validate:"required,username"`
	Email           string `json:"email" validate:"required,email,max=255"`
	Password        string `json:"password" validate:"required,password"`
	DisplayName     string `json:"display_name" validate:"required,min=1,max=64"`
	InstallationKey string `json:"installation_key" validate:"required,min=1,max=128"`
	Name            string `json:"name" validate:"omitempty,max=64"`
	Platform        string `json:"platform" validate:"omitempty,max=64"`
	AppVersion      string `json:"app_version" validate:"omitempty,max=32"`
}

func (r *Register) PrepareForValidation() {
	r.Username = strings.TrimSpace(r.Username)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.InstallationKey = strings.TrimSpace(r.InstallationKey)
	r.Name = strings.TrimSpace(r.Name)
	r.Platform = strings.TrimSpace(r.Platform)
	r.AppVersion = strings.TrimSpace(r.AppVersion)
}

func (r Register) ToInput(userAgent, ip string) input.Register {
	return input.Register{
		Username:    r.Username,
		Email:       r.Email,
		Password:    r.Password,
		DisplayName: r.DisplayName,
		Client: input.Client{
			InstallationKey: r.InstallationKey,
			Name:            r.Name,
			UserAgent:       userAgent,
			Platform:        r.Platform,
			AppVersion:      r.AppVersion,
			IP:              ip,
		},
	}
}

// Login is the body for POST /auth/login.
type Login struct {
	Login           string `json:"login" validate:"required,max=255"`
	Password        string `json:"password" validate:"required,password"`
	InstallationKey string `json:"installation_key" validate:"required,min=1,max=128"`
	Name            string `json:"name" validate:"omitempty,max=64"`
	Platform        string `json:"platform" validate:"omitempty,max=64"`
	AppVersion      string `json:"app_version" validate:"omitempty,max=32"`
}

func (r *Login) PrepareForValidation() {
	r.Login = strings.TrimSpace(r.Login)
	if strings.Contains(r.Login, "@") {
		r.Login = strings.ToLower(r.Login)
	}
	r.InstallationKey = strings.TrimSpace(r.InstallationKey)
	r.Name = strings.TrimSpace(r.Name)
	r.Platform = strings.TrimSpace(r.Platform)
	r.AppVersion = strings.TrimSpace(r.AppVersion)
}

func (r Login) ToInput(userAgent, ip string) input.Login {
	return input.Login{
		Login:    r.Login,
		Password: r.Password,
		Client: input.Client{
			InstallationKey: r.InstallationKey,
			Name:            r.Name,
			UserAgent:       userAgent,
			Platform:        r.Platform,
			AppVersion:      r.AppVersion,
			IP:              ip,
		},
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

func (r ChangePassword) ToInput(userID id.User, sessionID id.Session) input.ChangePassword {
	return input.ChangePassword{
		UserID:          userID,
		SessionID:       sessionID,
		CurrentPassword: r.CurrentPassword,
		NewPassword:     r.NewPassword,
	}
}

// LogoutSession is the path for POST /auth/sessions/:id/logout.
type LogoutSession struct {
	ID id.Session `uri:"id"`
}

func (r LogoutSession) ToInput(userID id.User, sessionID id.Session) input.LogoutSession {
	return input.LogoutSession{
		UserID:    userID,
		SessionID: sessionID,
		TargetID:  r.ID,
	}
}

// LoginSessions is the body for POST /auth/login/sessions.
type LoginSessions struct {
	Login    string `json:"login" validate:"required,max=255"`
	Password string `json:"password" validate:"required,password"`
}

func (r *LoginSessions) PrepareForValidation() {
	r.Login = strings.TrimSpace(r.Login)
	if strings.Contains(r.Login, "@") {
		r.Login = strings.ToLower(r.Login)
	}
}

func (r LoginSessions) ToInput() input.ListLoginSessions {
	return input.ListLoginSessions{Login: r.Login, Password: r.Password}
}

// LogoutLoginSession is the body and path for POST /auth/login/sessions/:id/logout.
type LogoutLoginSession struct {
	Login    string     `json:"login" validate:"required,max=255"`
	Password string     `json:"password" validate:"required,password"`
	ID       id.Session `uri:"id"`
}

func (r *LogoutLoginSession) PrepareForValidation() {
	r.Login = strings.TrimSpace(r.Login)
	if strings.Contains(r.Login, "@") {
		r.Login = strings.ToLower(r.Login)
	}
}

func (r LogoutLoginSession) ToInput() input.LogoutLoginSession {
	return input.LogoutLoginSession{Login: r.Login, Password: r.Password, TargetID: r.ID}
}
