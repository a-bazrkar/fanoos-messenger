package service

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/geoip"
)

func NewService(deps Dependencies) *Service {
	if deps.GeoIP == nil {
		deps.GeoIP = geoip.Nop()
	}
	s := &Service{
		transactor: deps.Transactor,
		repo:       deps.Repo,
		clock:      deps.Clock,
		token:      deps.Token,
		policy:     deps.Policy,
		geoip:      deps.GeoIP,
		cache:      deps.Cache,
		pub:        deps.Pub,
		events:     deps.Events,
		sessions:   deps.Sessions,
		log:        deps.Log,
	}
	s.internal = newInternalOps(s)
	s.shared = newSharedOps(s)
	return s
}

func newInternalOps(s *Service) internalOps {
	return internalOps{
		auth:     internalAuth{svc: s},
		user:     internalUser{s: s},
		reaction: internalReaction{svc: s},
	}
}

func newSharedOps(s *Service) sharedOps {
	return sharedOps{
		session:  sharedSession{s: s},
		policy:   sharedPolicy{svc: s},
		presence: sharedPresence{s: s},
		access:   sharedAccess{svc: s},
	}
}
