package engine

import (
	"bufio"
	"os"
	"strings"
)

const defaultEnvFile = ".env"

// DefaultAppName returns APP_NAME from the environment, falling back to the
// APP_NAME entry in the given .env file (default ".env") when unset.
func DefaultAppName(envFile ...string) string {
	if value := strings.TrimSpace(os.Getenv("APP_NAME")); value != "" {
		return value
	}
	path := defaultEnvFile
	if len(envFile) > 0 && strings.TrimSpace(envFile[0]) != "" {
		path = strings.TrimSpace(envFile[0])
	}
	return readEnvKey(path, "APP_NAME")
}

func readEnvKey(path, targetKey string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()

	var result string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key != targetKey {
			continue
		}
		value = strings.TrimSpace(value)
		quoted := func() bool {
			return len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0]
		}
		if !quoted() { // KEY=value # comment
			value, _, _ = strings.Cut(" "+value, " #")
			value = strings.TrimSpace(value)
		}
		if quoted() {
			value = value[1 : len(value)-1]
		}
		result = value
	}
	if err := scanner.Err(); err != nil {
		return ""
	}
	return result
}
