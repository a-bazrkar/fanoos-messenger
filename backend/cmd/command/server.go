package command

import (
	"context"
	"net"
	"strconv"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/config"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/rules"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest"
	resthandler "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest/handler"
	mwhttp "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest/middleware"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws"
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

	// create hashid encoder
	hashid, err := hashid.New(cfg.HashID)
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("hashid init failed")
		return err
	}
	if err := ids.Init(cfg.HashID.Salt, cfg.HashID.MinLength); err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("ids init failed")
		return err
	}

	// create clock
	clock := timer.New()

	// create access-token signer
	signer := token.New(cfg.Token)

	// create validator and register custom rules
	validator := validation.New(errs.ValidationInvalidInputKey)
	if err := rules.RegisterRules(validator); err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("validation rules init failed")
		return err
	}

	// create database connection
	db, transactor, err := database.New(ctx, cfg.Database)
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("database init failed")
		return err
	}
	defer db.Close()
	if cfg.Metrics {
		db.EnableMetrics()
	}

	// create service
	svc := service.NewService(transactor, service.Repository{
		User: service.UserRepos{
			UserRepository: repository.NewUser(db),
			RefreshToken:   repository.NewUserRefreshToken(db),
			Friendship:     repository.NewUserFriendship(db),
			Block:          repository.NewUserBlock(db),
		},
		Conversation: service.ConversationRepos{
			ConversationCoreRepository: repository.NewConversation(db),
			Direct:                     repository.NewConversationDirect(db),
			Group: service.GroupRepos{
				ConversationGroupRepository: repository.NewConversationGroup(db),
				Invite:                      repository.NewConversationGroupInvite(db),
				MembershipRequest:           repository.NewConversationGroupMembershipRequest(db),
			},
		},
		Member: service.MemberRepos{
			MemberCoreRepository: repository.NewMember(db),
			Direct:               repository.NewMemberDirect(db),
			Group:                repository.NewMemberGroup(db),
		},
		Message: service.MessageRepos{
			MessageCoreRepository: repository.NewMessage(db),
			Text: service.TextRepos{
				MessageTextRepository: repository.NewMessageText(db),
				Attachment:            repository.NewMessageTextAttachment(db),
				MemberDelete:          repository.NewMessageTextMemberDelete(db),
				Mention:               repository.NewMessageTextMention(db),
				Pin:                   repository.NewMessageTextPin(db),
			},
			System:   repository.NewMessageSystem(db),
			Reaction: repository.NewMessageReaction(db),
		},
		File: repository.NewFile(db),
	}, service.Utility{
		HashID: hashid,
		Clock:  clock,
		Token:  signer,
	})

	// create HTTP and WebSocket handlers
	httpHandler := resthandler.NewHandler(validator, svc)
	socketHandler := ws.NewHandler(validator, svc)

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

	// setup routes
	srv.SetupRoutes(httpHandler)
	ws.Register(socketHandler)

	// start HTTP server
	if err := srv.Run(ctx, addr); err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("server stopped")
		return err
	}
	return nil
}
