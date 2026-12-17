package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Validation helpers
func getStringEnv(key string, errors *[]string) string {
	value := os.Getenv(key)
	if value == "" {
		*errors = append(*errors, fmt.Sprintf("- %s is required", key))
	}
	return value
}

// getOptionalStringEnv reads an env var without recording a "required" error when
// it is unset. Use for values that are mandatory only in some environments.
func getOptionalStringEnv(key string) string {
	return os.Getenv(key)
}

func getNumberEnv(key string, errors *[]string) int {
	value := os.Getenv(key)
	if value == "" {
		*errors = append(*errors, fmt.Sprintf("- %s is required", key))
		return 0
	}

	intValue, err := strconv.Atoi(value)
	if err != nil || intValue <= 0 {
		*errors = append(*errors, fmt.Sprintf("- %s must be a valid positive integer", key))
		return 0
	}

	return intValue
}

func getBoolEnv(key string, errors *[]string) bool {
	value := os.Getenv(key)
	if value == "" {
		*errors = append(*errors, fmt.Sprintf("- %s is required (true or false)", key))
		return false
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		*errors = append(*errors, fmt.Sprintf("- %s must be true or false", key))
		return false
	}

	return boolValue
}

// getTimezoneEnv reads a required IANA timezone name (e.g. "Asia/Ho_Chi_Minh") and
// loads it, recording an error when it is unset or unknown.
func getTimezoneEnv(key string, errors *[]string) *time.Location {
	name := os.Getenv(key)
	if name == "" {
		*errors = append(*errors, fmt.Sprintf("- %s is required", key))
		return nil
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		*errors = append(*errors, fmt.Sprintf("- %s must be an IANA timezone name: %v", key, err))
		return nil
	}
	return loc
}

func getLogLevelEnv(key string, errors *[]string) string {
	validLevels := []string{"debug", "info", "warn", "error"}
	value := strings.ToLower(os.Getenv(key))

	if value == "" {
		*errors = append(*errors, fmt.Sprintf("- %s is required", key))
		return ""
	}

	for _, level := range validLevels {
		if value == level {
			return value
		}
	}

	*errors = append(*errors, fmt.Sprintf("- %s must be one of: %s", key, strings.Join(validLevels, ", ")))
	return value
}

func getEnvironmentEnv(key string, errors *[]string) string {
	validEnvs := []string{"development", "production"}
	value := strings.ToLower(os.Getenv(key))

	if value == "" {
		*errors = append(*errors, fmt.Sprintf("- %s is required", key))
		return ""
	}

	// Normalize "prod" to "production"
	if value == "prod" {
		value = "production"
	}

	for _, env := range validEnvs {
		if value == env {
			return value
		}
	}

	*errors = append(*errors, fmt.Sprintf("- %s must be one of: %s", key, strings.Join(validEnvs, ", ")))
	return value
}
