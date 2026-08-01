package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrNoAPIKey is returned when no API key can be resolved from any source.
var ErrNoAPIKey = errors.New("config: no API key found")

// resolveAPIKey fills c.APIKey from the config/env or, failing that, from the
// opencode-go entry in opencode's auth.json.
func (c *Config) resolveAPIKey() error {
	if c.APIKey != "" {
		return nil
	}
	key, err := opencodeAPIKey()
	if err != nil {
		return err
	}
	c.APIKey = key
	return nil
}

type opencodeAuth struct {
	OpencodeGo *struct {
		Key string `json:"key"`
	} `json:"opencode-go"`
}

func opencodeAPIKey() (string, error) {
	paths := []string{
		filepath.Join(os.Getenv("XDG_DATA_HOME"), "opencode", "auth.json"),
		filepath.Join(userHomeDir(), ".local", "share", "opencode", "auth.json"),
	}
	for _, p := range paths {
		if p == "" {
			continue
		}
		key, err := readOpencodeKey(p)
		if err == nil && key != "" {
			return key, nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("config: read %s: %w", p, err)
		}
	}
	return "", ErrNoAPIKey
}

func readOpencodeKey(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var auth opencodeAuth
	if err := json.Unmarshal(data, &auth); err != nil {
		return "", fmt.Errorf("parse: %w", err)
	}
	if auth.OpencodeGo == nil || auth.OpencodeGo.Key == "" {
		return "", ErrNoAPIKey
	}
	return auth.OpencodeGo.Key, nil
}
