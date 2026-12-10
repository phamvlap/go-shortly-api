package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}

func getEnvAsInt(name string, defaultValue int) int {
	valueStr := strings.TrimSpace(os.Getenv(name))
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

func getEnvAsBool(name string, defaultValue bool) bool {
	valueStr := strings.TrimSpace(os.Getenv(name))
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

func getEnvAsDuration(name string, defaultValue time.Duration) time.Duration {
	valueStr := strings.TrimSpace(os.Getenv(name))
	if valueStr == "" {
		return defaultValue
	}

	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

func getEnvAsStringSlice(name string) []string {
	valueStr := strings.TrimSpace(os.Getenv(name))
	if valueStr == "" {
		return nil
	}

	parts := strings.Split(valueStr, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}
