package command

import (
	"context"
	"net"
	"strconv"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/config"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/geoip"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/rules"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest"
	resthandler "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest/handler"
	mwhttp "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest/middleware"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws"
	wshandler "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/handler"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/publisher"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/session"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/worker"
	"github.com/spf13/cobra"
)

type Server struct {
	logger logger.Logger
}

func (cmd *Server) Command(ctx context.Context, log logger.Logger, cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "server",
		Short: "Run the HTTP server",
		RunE: func(_ *cobra.Command, _ []string) error {
			cmd.logger = log
			return cmd.main(ctx, cfg)
		},
	}
}

func (cmd *Server) main(ctx context.Context, cfg *config.Config) error {

	if err := hashid.Init(cfg.HashID); err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("hashid init failed")
		return err
	}

	// create clock
	clock := timer.New()

	// create access-token signer
	signer, err := token.New(cfg.Token)
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("token init failed")
		return err
	}

	// create validator and register custom rules
	validator := validation.New(errs.ValidationInvalidInputKey)
	if err := rules.RegisterRules(validator); err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("validation rules init failed")
		return err
	}

	// create database connection
	db, transactor, err := database.New(ctx, cfg.Database, cmd.logger)
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("database init failed")
		return err
	}
	defer db.Close()
	if cfg.Metrics {
		db.EnableMetrics()
	}

	// create websocket hub
	hub, err := websocket.NewHub(cfg.WebSocket, cmd.logger, websocket.Keys{
		InvalidMessage:  errs.WebsocketInvalidMessageKey,
		MethodNotFound:  errs.WebsocketMethodNotFoundKey,
		ConnectionLimit: errs.WebsocketConnectionLimitKey,
		Unauthorized:    errs.AuthUnauthorizedKey,
		Forbidden:       errs.AuthForbiddenKey,
		TokenExpired:    errs.AuthTokenExpiredKey,
		InvalidInput:    errs.ValidationInvalidInputKey,
		MissingField:    errs.ValidationMissingFieldKey,
		RateLimited:     errs.RateLimitExceededKey,
		Unavailable:     errs.ExternalServiceUnavailableKey,
	})
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("websocket hub init failed")
		return err
	}

	// create response builder
	builder := response.NewBuilder()

	// create event factory
	factory := event.NewFactory(builder)

	// create publisher
	pub := publisher.New(hub)

	// create session manager
	sessions := session.NewManager(hub)

	// create repository
	repo := service.Repository{
		User: service.UserRepos{
			UserRepository: repository.NewUser(db),
			Session: service.SessionRepos{
				UserSessionRepository: repository.NewUserSession(db),
				Token:                 repository.NewUserSessionToken(db),
				Log:                   repository.NewUserSessionLog(db),
			},
			Friendship: repository.NewUserFriendship(db),
			Block:      repository.NewUserBlock(db),
			Settings:   repository.NewUserSettings(db),
			Presence:   repository.NewUserPresence(db),
		},
		Conversation: service.ConversationRepos{
			ConversationRepository: repository.NewConversation(db),
			Direct:                 repository.NewConversationDirect(db),
			Group: service.GroupRepos{
				ConversationGroupRepository: repository.NewConversationGroup(db),
				Invite:                      repository.NewConversationGroupInvite(db),
				JoinRequest:                 repository.NewConversationGroupJoinRequest(db),
			},
		},
		Member: service.MemberRepos{
			MemberRepository: repository.NewMember(db),
			Direct:           repository.NewMemberDirect(db),
			Group:            repository.NewMemberGroup(db),
			MessageDelete:    repository.NewMemberMessageDelete(db),
			MessageTextPin:   repository.NewMemberMessageTextPin(db),
			UnreadMention:    repository.NewMemberUnreadMention(db),
			UnreadReaction:   repository.NewMemberUnreadReaction(db),
		},
		Message: service.MessageRepos{
			MessageRepository: repository.NewMessage(db),
			Text: service.TextRepos{
				MessageTextRepository: repository.NewMessageText(db),
				Pin:                   repository.NewMessageTextPin(db),
			},
			System:     repository.NewMessageSystem(db),
			Attachment: repository.NewMessageAttachment(db),
			Reaction:   repository.NewMessageReaction(db),
		},
		File: repository.NewFile(db),
	}

	// create revoked session cache
	revoked := cache.NewRevoked(signer.AccessTTL(), clock.Now)
	revokedRows, err := repo.User.Session.ListRevokedSince(ctx, clock.Now().Add(-signer.AccessTTL()))
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("revoked session cache init failed")
		return err
	}
	revoked.Rebuild(revokedRows)

	_, logExpire := cfg.Policy.SessionLogEvents[constant.SessionLogEventExpire]
	go worker.NewCleanup(
		repo.User.Session,
		repo.User.Session.Log,
		clock,
		cfg.Policy.LogRetention,
		cfg.CleanupInterval,
		cfg.Policy.SessionLogging && logExpire,
		cmd.logger,
	).Run(ctx)

	// create caches
	caches := service.Caches{
		Member:  cache.NewMembers(repo.Member, cfg.MembersCache),
		Revoked: revoked,
	}

	// create user watchers registry
	watchers := subscription.New[id.User, domain.WatchAccess](cfg.Watch.MaxPerConn)

	locator := geoip.Nop()
	if cfg.GeoIPPath != "" {
		reader, err := geoip.New(cfg.GeoIPPath)
		if err != nil {
			cmd.logger.WithLevel(logger.Error).Err(err).Msg("geoip init failed")
			return err
		}
		defer reader.Close()
		locator = reader
	}

	// create service
	svc := service.NewService(service.Dependencies{
		Transactor: transactor,
		Repo:       repo,
		Clock:      clock,
		Token:      signer,
		Policy: service.Policy{
			MaxActive:        cfg.Policy.MaxActive,
			MaxLifetime:      cfg.Policy.MaxLifetime,
			StoreIP:          cfg.Policy.StoreIP,
			StoreCountry:     cfg.Policy.StoreCountry,
			StoreCity:        cfg.Policy.StoreCity,
			ReuseDetection:   cfg.Policy.ReuseDetection,
			SessionLogging:   cfg.Policy.SessionLogging,
			SessionLogEvents: cfg.Policy.SessionLogEvents,
			LogRetention:     cfg.Policy.LogRetention,
		},
		GeoIP:    locator,
		Pub:      pub,
		Events:   factory,
		Sessions: sessions,
		Watchers: watchers,
		Cache:    caches,
		Log:      cmd.logger,
	})

	// create HTTP and WebSocket handlers
	httpHandler := resthandler.NewHandler(validator, svc, builder)
	socketHandler := wshandler.NewHandler(validator, svc, builder)

	// load error catalogs and set debug mode for error handling
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	errcore.SetDebug(cfg.Debug)

	// create HTTP server address
	addr := net.JoinHostPort(cfg.HTTP.Host, strconv.Itoa(cfg.HTTP.Port))
	cmd.logger.WithLevel(logger.Info).Str("addr", addr).Msg("server listening")

	// create HTTP server
	srv, err := rest.New(cmd.logger, cfg.HTTP.TrustedProxies)
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("http server init failed")
		return err
	}
	srv.Use(
		mwhttp.RequestID(),
		mwhttp.Access(cmd.logger),
		mwhttp.Recovery(cmd.logger),
		mwhttp.Errors(cmd.logger),
	)
	if cfg.Metrics {
		srv.MountMetrics()
	}

	// create websocket server
	socket, err := websocket.NewServer(hub, cmd.logger, ws.Authenticate(svc),
		websocket.WithOnConnect(func(ctx context.Context, conn *websocket.Conn) error {
			return svc.HandleConnect(ctx, id.User(conn.UserID().Int64()))
		}),
		websocket.WithOnDisconnect(func(ctx context.Context, conn *websocket.Conn) {
			if err := svc.HandleDisconnect(ctx, id.User(conn.UserID().Int64()), conn.ID()); err != nil {
				cmd.logger.WithLevel(logger.Error).Err(err).
					Int64("user_id", conn.UserID().Int64()).
					Str("connection_id", conn.ID()).
					Msg("websocket disconnect handling failed")
			}
		}),
	)
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("websocket server init failed")
		return err
	}

	// setup routes
	srv.SetupRoutes(httpHandler, cmd.logger, socket)
	ws.SetupRoutes(socket, socketHandler, cmd.logger)

	// start HTTP server
	if err := srv.Run(ctx, addr); err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("server stopped")
		return err
	}
	return nil
}
