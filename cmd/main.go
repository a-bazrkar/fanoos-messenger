package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/a-bazrkar/love-backend-go/cmd/command"
	"github.com/a-bazrkar/love-backend-go/internal/config"
	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:           "love",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	// load configs
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// create logger
	log, err := logger.New(cfg.Logger)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// create context and signal handler
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// create commands
	var serverCmd command.Server
	var migrateCmd command.Migrate

	// add commands to root command
	root.AddCommand(
		serverCmd.Command(ctx, log, cfg),
		migrateCmd.Command(ctx, log, cfg),
	)

	// execute root command
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
