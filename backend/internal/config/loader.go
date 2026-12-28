package config

import (
	"fmt"
	"strings"
	"time"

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

func loadFloat64(envName string) float64 {
	validate(envName)

	return viper.GetFloat64(envName)
}

func validate(envName string) {
	if !viper.IsSet(envName) {
		panic(fmt.Sprintf("environment variable [%s] does not exist", envName))
	}
}
