package engine

import (
	"os"
	"strings"
)

// DefaultAppName [Public]: reads APP_NAME from the environment.
func DefaultAppName(_ ...string) string {
	return strings.TrimSpace(os.Getenv("APP_NAME"))
}
