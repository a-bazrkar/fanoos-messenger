package service

import (
	"context"
	"strings"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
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

type replayAction int

const (
	replayGrace replayAction = iota
	replayReject
	replayRevoke
)

func (h sharedPolicy) shouldLog(event constant.SessionLogEvent) bool {
	if !h.svc.policy.SessionLogging {
		return false
	}
	_, ok := h.svc.policy.SessionLogEvents[event]
	return ok
}

func (h sharedPolicy) sessionExpiry(createdAt, now timer.Millis) timer.Millis {
	expires := now.Add(h.svc.token.RefreshTTL())
	if h.svc.policy.MaxLifetime <= 0 {
		return expires
	}
	capAt := createdAt.Add(h.svc.policy.MaxLifetime)
	if capAt < expires {
		return capAt
	}
	return expires
}

func (h sharedPolicy) checkSessionLimit(ctx context.Context, userID id.User, now timer.Millis) error {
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
	sessionItems := make([]output.SessionLimitItem, 0, len(sessionList))
	for _, session := range sessionList {
		name := session.Name
		if name == nil {
			name = session.UserAgent
		}
		sessionItems = append(sessionItems, output.SessionLimitItem{
			ID: session.ID, Name: name, LastSeenAt: session.LastSeenAt, CreatedAt: session.CreatedAt,
		})
	}
	return errcore.New(ctx, errs.AuthSessionLimitKey).WithClientMetadata(map[string]any{
		"sessions": sessionItems,
	})
}

func (h sharedPolicy) locationToStore(ip string, loc geoip.Location) (ipOut, countryOut, cityOut *string) {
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

func (h sharedPolicy) refreshReplay(rotatedAt, now timer.Millis) replayAction {
	grace := h.svc.token.RefreshReuseGrace()
	if grace > 0 && now.Sub(rotatedAt) <= grace {
		return replayGrace
	}
	if h.svc.policy.ReuseDetection {
		return replayRevoke
	}
	return replayReject
}

// rotationFlags says which stored location fields a refresh may overwrite.
func (h sharedPolicy) rotationFlags(loc domain.StoredClient) (setIP, setCountry, setCity bool) {
	return h.svc.policy.StoreIP,
		h.svc.policy.StoreCountry && loc.Country != nil,
		h.svc.policy.StoreCity && loc.City != nil
}

func (h sharedPolicy) storeClientLocation(client input.Client) domain.StoredClient {
	var loc geoip.Location
	if h.svc.policy.StoreCountry || h.svc.policy.StoreCity {
		loc, _ = h.svc.geoip.Lookup(client.IP)
	}
	ip, country, city := h.locationToStore(client.IP, loc)
	return domain.StoredClient{
		IP: ip, Country: country, City: city,
		UserAgent: helper.OptionalString(helper.TruncateRunes(strings.TrimSpace(client.UserAgent), constant.SessionUserAgentMaxRunes)),
	}
}
