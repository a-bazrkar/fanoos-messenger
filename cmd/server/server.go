package server

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/a-bazrkar/love-backend-go/internal/config"
	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore/classify"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore/recovery"
	"github.com/a-bazrkar/love-backend-go/internal/packages/hashid"
	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
	"github.com/a-bazrkar/love-backend-go/internal/packages/timer"
	"github.com/a-bazrkar/love-backend-go/internal/packages/validation"
	"github.com/a-bazrkar/love-backend-go/internal/repository"
	"github.com/a-bazrkar/love-backend-go/internal/service"
	"github.com/a-bazrkar/love-backend-go/internal/transport/rest"
	"github.com/a-bazrkar/love-backend-go/internal/transport/rest/middleware"
	"github.com/a-bazrkar/love-backend-go/internal/transport/ws"
	"github.com/spf13/cobra"
)

func Command() *cobra.Command {
	return &cobra.Command{
		Use:   "server",
		Short: "Run the HTTP server",
		RunE: func(cmd *cobra.Command, _ []string) error {

			// load configs
			cfg, err := config.Load()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return err
			}

			// create logger
			log, err := logger.New(cfg.Logger)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return err
			}

			ids, err := hashid.New(cfg.HashID)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return err
			}
			clock := timer.New()
			valid := validation.New()

			db, transactor, err := database.New(cfg.Database)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return err
			}
			defer db.Close()

			svc := service.NewService(transactor, service.Repository{
				User:       repository.NewUser(db),
				Auth:       repository.NewAuth(db),
				Friendship: repository.NewFriendship(db),
				Block:      repository.NewBlock(db),
				File:       repository.NewFile(db),
				Conversation: service.Conversation{
					ConversationRepository: repository.NewConversation(db),
					Direct:                 repository.NewConversationDirect(db),
					Group:                  repository.NewConversationGroup(db),
				},
				Member: service.Member{
					MemberRepository: repository.NewMember(db),
					Direct:           repository.NewMemberDirect(db),
					Group:            repository.NewMemberGroup(db),
				},
				Message: service.Message{
					MessageRepository: repository.NewMessage(db),
					Text:              repository.NewMessageText(db),
					System:            repository.NewMessageSystem(db),
				},
				Attachment: repository.NewAttachment(db),
				Reaction:   repository.NewReaction(db),
				Invite:     repository.NewInvite(db),
			}, ids, clock)

			httpHandler := rest.NewHandler(valid, svc)
			socketHandler := ws.NewHandler(valid, svc)

			// handle os signals
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			// create HTTP server address
			addr := net.JoinHostPort(cfg.HTTP.Host, strconv.Itoa(cfg.HTTP.Port))
			log.WithLevel(logger.Info).Str("addr", addr).Msg("server listening")

			errs.MustLoad()
			errcore.SetDebug(cfg.Debug)
			classify.Redact("password", "token")

			srv := rest.New(log)
			srv.Use(
				recovery.Gin(log),
				middleware.RequestID(),
				middleware.Access(log),
				middleware.Errors(log),
			)
			if cfg.Metrics {
				srv.MountMetrics()
			}

			// setup routes
			srv.SetupRoutes(httpHandler)
			ws.Register(socketHandler)

			// run HTTP server
			if err := srv.Run(ctx, addr); err != nil {
				log.WithLevel(logger.Error).Err(err).Msg("server stopped")
				return err
			}
			return nil
		},
	}
}
