package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/spf13/viper"
)

func loadString(envName string) string {
	validate(envName)

	return viper.GetString(envName)
}

func loadInt(envName string) int {
	validate(envName)

	return viper.GetInt(envName)
}

func loadInt64(envName string) int64 {
	validate(envName)

	return viper.GetInt64(envName)
}

func loadBool(envName string) bool {
	validate(envName)

	return viper.GetBool(envName)
}

func loadSliceString(envName string) []string {
	validate(envName)

	return strings.Fields(strings.ReplaceAll(viper.GetString(envName), ",", " "))
}

func loadSessionLogEvents(envName string, fallback map[constant.SessionLogEvent]struct{}) map[constant.SessionLogEvent]struct{} {
	if !viper.IsSet(envName) {
		return fallback
	}
	raw := strings.Fields(strings.ReplaceAll(viper.GetString(envName), ",", " "))
	events := make(map[constant.SessionLogEvent]struct{}, len(raw))
	for _, event := range raw {
		events[constant.SessionLogEvent(event)] = struct{}{}
	}
	return events
}

func loadDuration(envName string) time.Duration {
	validate(envName)

	return viper.GetDuration(envName)
}

func loadDurationWithDefault(envName string, fallback time.Duration) time.Duration {
	if !viper.IsSet(envName) {
		return fallback
	}
	return viper.GetDuration(envName)
}

func loadIntWithDefault(envName string, fallback int) int {
	if !viper.IsSet(envName) {
		return fallback
	}
	return viper.GetInt(envName)
}

func loadBoolWithDefault(envName string, fallback bool) bool {
	if !viper.IsSet(envName) {
		return fallback
	}
	return viper.GetBool(envName)
}

func loadStringOptional(envName string) string {
	return viper.GetString(envName)
}

func loadFloat64(envName string) float64 {
	validate(envName)

	return viper.GetFloat64(envName)
}

func validate(envName string) {
	if !viper.IsSet(envName) {
		panic(fmt.Sprintf("environment variable [%s] does not exist", envName))
	}
}
