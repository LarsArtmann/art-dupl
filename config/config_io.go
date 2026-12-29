package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
	yaml "github.com/go-faster/yaml"
	errorfamily "github.com/larsartmann/go-error-family"
)

// LoadConfig loads configuration from file. Auto-detects format by extension:
// .yml/.yaml → YAML, everything else → JSON.
func LoadConfig(filename string) (*Config, error) {
	_, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return nil, errorfamily.Newf(errorfamily.Rejection, "config.not_found", "config file not found: %s", filename)
	}

	// #nosec G304 -- filename is controlled config path, not user input
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.Annotatef(err, errorfamily.Infrastructure, "config.read", "read config file %s", filename)
	}

	config := DefaultConfig()
	if len(data) > 0 {
		if isYAMLFile(filename) {
			if err := loadYAMLIntoConfig(data, config, filename); err != nil {
				return nil, err
			}
		} else {
			if err := json.Unmarshal(data, config); err != nil {
				return nil, errors.Annotatef(
					err,
					errorfamily.Rejection,
					"config.parse",
					"parse config file %s",
					filename,
				)
			}
		}
	}

	return config, nil
}

func isYAMLFile(filename string) bool {
	ext := filepath.Ext(filename)

	return ext == ".yaml" || ext == ".yml"
}

// loadYAMLIntoConfig bridges YAML through JSON to reuse all existing json tags
// and custom MarshalJSON/UnmarshalJSON hooks on Config and its enum fields.
func loadYAMLIntoConfig(data []byte, config *Config, filename string) error {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return errors.Annotatef(err, errorfamily.Rejection, "config.parse", "parse YAML config file %s", filename)
	}

	jsonData, err := jsonutil.Marshal(raw)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Orchestration,
			"json.marshal",
			"convert YAML config file %s to JSON",
			filename,
		)
	}

	if err := json.Unmarshal(jsonData, config); err != nil {
		return errors.Annotatef(err, errorfamily.Rejection, "config.parse", "parse YAML config file %s", filename)
	}

	return nil
}

// LoadOptionalConfig loads configuration from file if filename is not empty.
// Returns nil if filename is empty, allowing optional config file usage.
//
//nolint:nilnil // Intentional: nil config + nil error means "no config file, which is valid"
func LoadOptionalConfig(filename string) (*Config, error) {
	if filename == "" {
		return nil, nil
	}

	return LoadConfig(filename)
}

// SaveConfig saves configuration to file.
func SaveConfig(config *Config, filename string) error {
	dir := filepath.Dir(filename)

	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "config.write", "create config directory %s", dir)
	}

	data, err := errors.SafeMarshalIndent(config, "", "  ", "config")
	if err != nil {
		return err
	}

	err = os.WriteFile(filename, data, 0o600)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "config.write", "write config file %s", filename)
	}

	return nil
}
