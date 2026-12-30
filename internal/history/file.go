package history

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// File identifies a cache file in the tfin cache directory.
type File uint8

const (
	Filters File = iota
	Profiles
)

const extension = ".tfin"

// formatLines formats values as newline-terminated lines.
func formatLines(values []string) string {
	var content strings.Builder
	for _, value := range values {
		content.WriteString(value)
		content.WriteByte('\n')
	}
	return content.String()
}

// fileName returns the cache filename for file.
func fileName(file File) (string, error) {
	switch file {
	case Filters:
		return "filters" + extension, nil
	case Profiles:
		return "profiles" + extension, nil
	default:
		return "", fmt.Errorf("invalid cache file: %d", file)
	}
}

// historyPath returns the full path for filename in the tfin
// state directory or falls back to cache directory.
func historyPath(filename string) (string, error) {
	stateDir := os.Getenv("XDG_STATE_HOME")
	var err error
	if stateDir == "" {
		stateDir, err = os.UserCacheDir()
		if err != nil {
			return "", fmt.Errorf("get user cache dir: %w", err)
		}
	}
	return filepath.Join(stateDir, "tfin", filename), nil
}

// readPath reads the non-empty lines from path. A missing file is treated as empty.
func readPath(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read cache file: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	values := make([]string, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		values = append(values, line)
	}
	return values, nil
}

// writePath writes lines to path. A missing file is not created and instead an error is returned.
func writePath(path string, lines []string) error {
	data := []byte(formatLines(lines))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write cache file: %w", err)
	}
	return nil
}
