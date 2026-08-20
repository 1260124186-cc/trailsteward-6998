package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

func boolEnv(name string, fallback bool) bool {
	raw, ok := os.LookupEnv(name)
	if !ok {
		return fallback
	}
	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}
func durationEnv(name string, fallback time.Duration) time.Duration {
	raw, ok := os.LookupEnv(name)
	if !ok {
		return fallback
	}
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
func ReadinessWindow() time.Duration {
	return durationEnv("TRAIL_STEWARD_READINESS_WINDOW", 30*time.Second)
}
func AllowSeedData() bool { return boolEnv("TRAIL_STEWARD_SEED", true) }
func AddressFromEnvironment(fallback string) string {
	value := strings.TrimSpace(os.Getenv("TRAIL_STEWARD_ADDR"))
	if value == "" {
		return fallback
	}
	return value
}
func EnvironmentSummary() map[string]string {
	return map[string]string{"address": AddressFromEnvironment(":18080"), "seed": strconv.FormatBool(AllowSeedData()), "readiness": ReadinessWindow().String()}
}
