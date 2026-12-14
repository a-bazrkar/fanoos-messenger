package command

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/config"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/spf13/cobra"
)

type Migrate struct {
	logger logger.Logger
}

func (cmd *Migrate) Command(ctx context.Context, log logger.Logger, cfg *config.Config) *cobra.Command {
	migrateCmd := &cobra.Command{
		Use:   "migrate",
		Short: "Move the schema forward or backward",
	}
	migrateCmd.AddCommand(
		cmd.upCommand(ctx, log, cfg),
		cmd.downCommand(ctx, log, cfg),
		cmd.versionCommand(ctx, log, cfg),
	)
	return migrateCmd
}

func (cmd *Migrate) upCommand(ctx context.Context, log logger.Logger, cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Apply every pending migration",
		RunE: func(_ *cobra.Command, _ []string) error {
			cmd.logger = log
			return cmd.main(ctx, cfg, func(ctx context.Context, migrator *database.Migrator) error {
				return migrator.Up(ctx, 0)
			})
		},
	}
}

func (cmd *Migrate) downCommand(ctx context.Context, log logger.Logger, cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Roll back the current migration",
		RunE: func(_ *cobra.Command, _ []string) error {
			cmd.logger = log
			return cmd.main(ctx, cfg, func(ctx context.Context, migrator *database.Migrator) error {
				return migrator.Down(ctx, 1)
			})
		},
	}
}

func (cmd *Migrate) versionCommand(ctx context.Context, log logger.Logger, cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the current schema version",
		RunE: func(_ *cobra.Command, _ []string) error {
			cmd.logger = log
			return cmd.main(ctx, cfg, func(context.Context, *database.Migrator) error {
				return nil
			})
		},
	}
}

func (cmd *Migrate) main(ctx context.Context, cfg *config.Config, fn func(context.Context, *database.Migrator) error) error {

	// create database connection
	db, _, err := database.New(ctx, cfg.Database, cmd.logger)
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("database init failed")
		return err
	}
	defer db.Close()

	migrator, err := database.NewMigrator(db, "migration")
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("migrator init failed")
		return err
	}

	if err := fn(ctx, migrator); err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("migration failed")
		return err
	}

	// print schema version
	version, dirty, err := migrator.Version(ctx)
	if err != nil {
		cmd.logger.WithLevel(logger.Error).Err(err).Msg("schema version")
		return err
	}

	// print schema version
	cmd.logger.WithLevel(logger.Info).Int64("version", version).Bool("dirty", dirty).Msg("schema")
	return nil
}
