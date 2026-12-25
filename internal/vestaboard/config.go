package vestaboard

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds the Vestaboard settings
type Config struct {
	APIKey string
	Theme  string // see ParseTheme
	Overs  int    // send an update every this many overs
}

// LoadConfig reads VESTABOARD_* settings from the environment, falling back to
// ./.env and then ~/.crictty.env. If no API key is set in any of those, it is
// read from ~/.vestaboard_api_key, a file holding only the key.
func LoadConfig() (Config, error) {
	files := []string{".env"}
	keyFile := ""
	if home, err := os.UserHomeDir(); err == nil {
		files = append(files, filepath.Join(home, ".crictty.env"))
		keyFile = filepath.Join(home, ".vestaboard_api_key")
	}
	return loadConfig(files, keyFile)
}

func loadConfig(files []string, keyFile string) (Config, error) {
	config := Config{Theme: "auto", Overs: 1}

	settings := map[string]string{}
	for _, file := range files {
		if err := readDotFile(file, settings); err != nil {
			return config, err
		}
	}
	setting := func(name string) string {
		if v := os.Getenv(name); v != "" {
			return v
		}
		return settings[name]
	}

	config.APIKey = setting("VESTABOARD_API_KEY")
	if config.APIKey == "" && keyFile != "" {
		key, err := os.ReadFile(keyFile)
		if err != nil && !os.IsNotExist(err) {
			return config, err
		}
		config.APIKey = strings.TrimSpace(string(key))
	}
	if v := setting("VESTABOARD_THEME"); v != "" {
		config.Theme = v
	}
	if v := setting("VESTABOARD_OVERS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return config, fmt.Errorf("VESTABOARD_OVERS must be a whole number of overs, got %q", v)
		}
		config.Overs = n
	}
	return config, nil
}

// readDotFile adds the VESTABOARD_* settings in a KEY=value file to settings,
// without replacing those already there. A missing file is not an error.
func readDotFile(path string, settings map[string]string) error {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimPrefix(strings.TrimSpace(scanner.Text()), "export ")
		name, value, ok := strings.Cut(line, "=")
		value, _, _ = strings.Cut(value, " #")
		name = strings.TrimSpace(name)
		if !ok || !strings.HasPrefix(name, "VESTABOARD_") {
			continue
		}
		if _, exists := settings[name]; !exists {
			settings[name] = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return scanner.Err()
}
