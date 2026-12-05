package command

import (
	"context"
	"net"
	"strconv"

	"github.com/a-bazrkar/love-backend-go/internal/config"
	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore/recovery"
	"github.com/a-bazrkar/love-backend-go/internal/packages/hashid"
	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
	"github.com/a-bazrkar/love-backend-go/internal/packages/timer"
	"github.com/a-bazrkar/love-backend-go/internal/packages/token"
	"github.com/a-bazrkar/love-backend-go/internal/packages/validation"
	"github.com/a-bazrkar/love-backend-go/internal/repository"
	"github.com/a-bazrkar/love-backend-go/internal/service"
	"github.com/a-bazrkar/love-backend-go/internal/transport/rest"
	"github.com/a-bazrkar/love-backend-go/internal/transport/rest/middleware"
	"github.com/a-bazrkar/love-backend-go/internal/transport/ws"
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

	// create clock
	clock := timer.New()

	// create access-token signer
	signer := token.New(cfg.Token)

	// create validator
	validator := validation.New()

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
		User:             repository.NewUser(db),
		UserRefreshToken: repository.NewUserRefreshToken(db),
		UserFriendship:   repository.NewUserFriendship(db),
		UserBlock:        repository.NewUserBlock(db),
		File:             repository.NewFile(db),
		Conversation: service.ConversationRepository{
			Core:   repository.NewConversation(db),
			Direct: repository.NewConversationDirect(db),
			Group:  repository.NewConversationGroup(db),
		},
		Member: service.MemberRepository{
			Core:   repository.NewMember(db),
			Direct: repository.NewMemberDirect(db),
			Group:  repository.NewMemberGroup(db),
		},
		Message: service.MessageRepository{
			Core:   repository.NewMessage(db),
			Text:   repository.NewMessageText(db),
			System: repository.NewMessageSystem(db),
		},
		MessageTextAttachment:              repository.NewMessageTextAttachment(db),
		MessageReaction:                    repository.NewMessageReaction(db),
		MessageTextMention:                 repository.NewMessageTextMention(db),
		MessageTextPin:                     repository.NewMessageTextPin(db),
		ConversationGroupMembershipRequest: repository.NewConversationGroupMembershipRequest(db),
		ConversationGroupInvite:            repository.NewConversationGroupInvite(db),
	}, service.Utility{
		HashID: hashid,
		Clock:  clock,
		Token:  signer,
	})

	// create HTTP and WebSocket handlers
	httpHandler := rest.NewHandler(validator, svc)
	socketHandler := ws.NewHandler(validator, svc)

	// load error catalogs and set debug mode for error handling
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	errcore.SetDebug(cfg.Debug)

	// create HTTP server address
	addr := net.JoinHostPort(cfg.HTTP.Host, strconv.Itoa(cfg.HTTP.Port))
	cmd.logger.WithLevel(logger.Info).Str("addr", addr).Msg("server listening")

	// create HTTP server
	srv := rest.New(cmd.logger)
	srv.Use(
		recovery.Gin(cmd.logger),
		middleware.RequestID(),
		middleware.Access(cmd.logger),
		middleware.Errors(cmd.logger),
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
