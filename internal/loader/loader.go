package loader

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ricequant/rqdata-cli/internal/configs"
)

// readConfig prefers a local override, then the user's config, then the embedded default.
func readConfig(name string, fallback []byte, dest any) error {
	paths := []string{name}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".rqdata", name))
	}
	data := fallback
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		name, data = path, b
		break
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func Load() (Config, error) {
	var config Config
	if err := readConfig("commands.json", configs.EmbeddedCommands, &config); err != nil {
		return Config{}, err
	}
	if len(config.Groups) == 0 {
		return Config{}, fmt.Errorf("commands.json: missing command groups")
	}
	return config, nil
}
