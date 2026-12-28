package service

import (
	"context"
	"net"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/geoip"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/helper"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type replayAction int

const (
	replayGrace replayAction = iota
	replayReject
	replayRevoke
)

func (s *Service) sessionExpiry(createdAt, now timer.Millis) timer.Millis {
	expires := now.Add(s.token.RefreshTTL())
	if s.policy.MaxLifetime <= 0 {
		return expires
	}
	capAt := createdAt.Add(s.policy.MaxLifetime)
	if capAt < expires {
		return capAt
	}
	return expires
}

func (s *Service) checkSessionLimit(ctx context.Context, userID id.User, now timer.Millis) error {
	if s.policy.MaxActive <= 0 {
		return nil
	}
	sessionCount, err := s.repo.User.Session.CountActiveByUser(ctx, userID, now)
	if err != nil {
		return err
	}
	if sessionCount < int64(s.policy.MaxActive) {
		return nil
	}
	sessionList, err := s.repo.User.Session.ListActiveByUser(ctx, userID, now)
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

func (s *Service) locationToStore(ip string, loc geoip.Location) (ipOut, countryOut, cityOut *string) {
	if s.policy.StoreIP {
		ipOut = helper.OptionalString(ip)
	}
	if s.policy.StoreCountry {
		countryOut = helper.OptionalString(loc.Country)
	}
	if s.policy.StoreCity {
		cityOut = helper.OptionalString(loc.City)
	}
	return ipOut, countryOut, cityOut
}

func (s *Service) refreshReplay(rotatedAt, now timer.Millis) replayAction {
	grace := s.token.RefreshReuseGrace()
	if grace > 0 && now.Sub(rotatedAt) <= grace {
		return replayGrace
	}
	if s.policy.ReuseDetection {
		return replayRevoke
	}
	return replayReject
}

func (s *Service) lookupLocation(ip string) geoip.Location {
	return s.geoip.LocateLocation(net.ParseIP(ip))
}
