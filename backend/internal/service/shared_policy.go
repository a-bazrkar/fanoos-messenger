package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/geoip"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/helper"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type sharedPolicy struct{ svc *Service }

// ✅ CHECKED
// shouldLog checks if the session log event should be logged based on the policy defined.
func (h sharedPolicy) shouldLog(event constant.SessionLogEvent) bool {

	if !h.svc.policy.SessionLogging {
		return false
	}

	_, ok := h.svc.policy.SessionLogEvents[event]
	return ok
}

// ✅ CHECKED
// sessionExpiry calculates the session expiration time based on the policy defined.
// this is effective when you set an absolute capacity on how long a session can live.
func (h sharedPolicy) sessionExpiry(createdAt, now timer.Millis) timer.Millis {

	tokenExpiresAt := now.Add(h.svc.token.RefreshTTL())

	if h.svc.policy.MaxLifetime <= 0 {
		return tokenExpiresAt
	}

	capacityReachesAt := createdAt.Add(h.svc.policy.MaxLifetime)

	if capacityReachesAt < tokenExpiresAt {
		return capacityReachesAt
	}

	return tokenExpiresAt
}

// ✅ CHECKED
// checkSessionCountLimit checks if the user has reached the maximum active session capacity limit.
func (h sharedPolicy) checkSessionCountLimit(ctx context.Context, userID id.User, now timer.Millis) error {

	if h.svc.policy.MaxActive <= 0 {
		return nil
	}

	sessionCount, err := h.svc.repo.User.Session.CountActiveByUser(ctx, userID, now)
	if err != nil {
		return err
	}

	if sessionCount < int64(h.svc.policy.MaxActive) {
		return nil
	}

	sessionList, err := h.svc.repo.User.Session.ListActiveByUser(ctx, userID, now)
	if err != nil {
		return err
	}

	sessionItems := make([]output.SessionCountLimitItem, 0, len(sessionList))
	for _, session := range sessionList {

		name := session.Name
		if name == nil {
			name = session.UserAgent
		}

		sessionItems = append(sessionItems, output.SessionCountLimitItem{
			ID:         session.ID,
			Name:       name,
			LastSeenAt: session.LastSeenAt,
			CreatedAt:  session.CreatedAt,
		})
	}

	return errcore.New(ctx, errs.AuthSessionLimitKey).WithClientMetadata(map[string]any{
		"sessions": sessionItems,
	})
}

// ✅ CHECKED
// prepareLocationMetadata prepares the location fields to store in the database.
func (h sharedPolicy) prepareLocationMetadata(ip string, loc geoip.Location) (ipOut, countryOut, cityOut *string) {

	if h.svc.policy.StoreIP {
		ipOut = helper.OptionalString(ip)
	}

	if h.svc.policy.StoreCountry {
		countryOut = helper.OptionalString(loc.Country)
	}

	if h.svc.policy.StoreCity {
		cityOut = helper.OptionalString(loc.City)
	}

	return ipOut, countryOut, cityOut
}

// ✅ CHECKED
// refreshReuse determines the action to take when a refresh token is reused.
func (h sharedPolicy) refreshReuse(rotatedAt, now timer.Millis) constant.RefreshReuseAction {

	reuseGrace := h.svc.token.RefreshReuseGrace()

	if reuseGrace > 0 && now.Sub(rotatedAt) <= reuseGrace {
		return constant.RefreshReuseGrace
	}
	if h.svc.policy.ReuseDetection {
		return constant.RefreshReuseRevoke
	}

	return constant.RefreshReuseReject
}

// ✅ CHECKED
// skipRefreshReuseHistory reports that grace is off and reuse detection is off.
func (h sharedPolicy) skipRefreshReuseHistory() bool {
	return h.svc.token.RefreshReuseGrace() <= 0 && !h.svc.policy.ReuseDetection
}

// ✅ CHECKED
// rotationFlags says which stored location fields a refresh may overwrite.
func (h sharedPolicy) rotationFlags(loc domain.LocationMetadata) (setIP, setCountry, setCity bool) {
	return h.svc.policy.StoreIP,
		h.svc.policy.StoreCountry && loc.Country != nil,
		h.svc.policy.StoreCity && loc.City != nil
}

// ✅ CHECKED
// resolveLocationMetadata returns the location fields to store based on the policy defined.
func (h sharedPolicy) resolveLocationMetadata(ip string) domain.LocationMetadata {

	var loc geoip.Location

	if h.svc.policy.StoreCountry || h.svc.policy.StoreCity {
		loc, _ = h.svc.geoip.Lookup(ip)
	}

	ipOut, country, city := h.prepareLocationMetadata(ip, loc)

	return domain.LocationMetadata{
		IP:      ipOut,
		Country: country,
		City:    city,
	}
}
