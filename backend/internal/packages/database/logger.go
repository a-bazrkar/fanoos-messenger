package database

import (
	"fmt"
	"log"
	"os"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	gormlogger "gorm.io/gorm/logger"
)

func (l LogLevel) gorm() (gormlogger.LogLevel, error) {
	switch l {
	case LogSilent:
		return gormlogger.Silent, nil
	case LogError:
		return gormlogger.Error, nil
	case LogWarn:
		return gormlogger.Warn, nil
	case LogInfo:
		return gormlogger.Info, nil
	default:
		return 0, fmt.Errorf("database: invalid log level %q", l)
	}
}

func resolveLogLevel(cfg Config) (gormlogger.LogLevel, error) {
	level, err := cfg.LogLevel.gorm()
	if err != nil {
		return 0, err
	}
	if cfg.Debug {
		return gormlogger.Info, nil
	}
	return level, nil
}

func newGormLogger(cfg Config, appLog logger.Logger) (gormlogger.Interface, error) {
	level, err := resolveLogLevel(cfg)
	if err != nil {
		return nil, err
	}
	if cfg.Debug {
		return gormlogger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), gormlogger.Config{
			SlowThreshold: cfg.SlowThreshold,
			LogLevel:      level,
			Colorful:      true,
		}), nil
	}
	return gormLog{log: appLog, level: level, slow: cfg.SlowThreshold}, nil
}
