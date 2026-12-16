// Package config resolves XDG paths and atomically persists KVR settings.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Settings describes the resolved configuration exposed over the API.
type Settings struct {
	AIWarning    string       `json:"aiWarning,omitempty"`
	invalidAI    *AI          // Preserve the original section when saving only the database path.
	AI           AI           `json:"ai"`
	ConfigPath   string       `json:"configPath"`
	DBPath       string       `json:"dbPath"`
	NextPath     string       `json:"nextPath"`
	Override     bool         `json:"override"`
	Scheduler    string       `json:"scheduler"`
	Registration Registration `json:"registration"`
}

type config struct {
	DBPath       string       `toml:"db_path"`
	AI           AI           `toml:"ai"`
	Scheduler    string       `toml:"scheduler"`
	Registration Registration `toml:"registration"`
}

// normalizeScheduler falls back to SM-2 for empty or unknown values.
func normalizeScheduler(s string) string {
	if strings.ToLower(strings.TrimSpace(s)) == "fsrs" {
		return "fsrs"
	}
	return "sm2"
}

func configPath() (string, error) {
	dir, err := xdgDir("XDG_CONFIG_HOME", ".config")
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kvr", "config.toml"), nil
}

func defaultDBPath() (string, error) {
	dir, err := xdgDir("XDG_DATA_HOME", filepath.Join(".local", "share"))
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kvr", "flashcards.db"), nil
}

// xdgDir honors the XDG spec: a relative env value is ignored in favor of
// the $HOME-relative default.
func xdgDir(env, fallback string) (string, error) {
	if v := os.Getenv(env); filepath.IsAbs(v) {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, fallback), nil
}

func loadOrCreateConfig(path string) (config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		def, err := defaultDBPath()
		if err != nil {
			return config{}, err
		}
		cfg := config{DBPath: def, AI: AI{BaseURL: defaultBaseURL}, Scheduler: "sm2"}
		if err := writeConfig(path, cfg); err != nil {
			return config{}, err
		}
		return cfg, nil
	}
	if err != nil {
		return config{}, err
	}
	var cfg config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.DBPath == "" {
		def, err := defaultDBPath()
		if err != nil {
			return config{}, err
		}
		cfg.DBPath = def
	}
	cfg.Scheduler = normalizeScheduler(cfg.Scheduler)
	// A gated config with a blank token stays gated so registration fails closed.
	cfg.Registration.normalize()
	return cfg, nil
}

func writeConfig(path string, cfg config) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".config-*.toml")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() { _ = os.Remove(tmp) }() // no-op once the rename below succeeded
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Load resolves the active database and the configured path for future starts.
func Load(override string) (Settings, error) {
	path, err := configPath()
	if err != nil {
		return Settings{}, err
	}
	cfg, err := loadOrCreateConfig(path)
	if err != nil {
		return Settings{}, err
	}
	settings := Settings{AI: cfg.AI, ConfigPath: path, DBPath: cfg.DBPath, NextPath: cfg.DBPath, Scheduler: cfg.Scheduler, Registration: cfg.Registration}
	settings.AI.normalize()
	if err := settings.AI.validate(); err != nil {
		settings.invalidAI = &cfg.AI
		settings.AIWarning = "AI disabled: " + err.Error()
		// Never expose an invalid URL (it may contain credentials) or reuse
		// the original secret with a fallback endpoint.
		settings.AI = AI{BaseURL: defaultBaseURL}
	}
	if override != "" {
		settings.DBPath = override
		settings.Override = true
	}
	return settings, nil
}

// Keep unrelated settings, including an invalid AI section, across saves.
func (s *Settings) diskConfig() config {
	ai := s.AI
	if s.invalidAI != nil {
		ai = *s.invalidAI
	}
	return config{DBPath: s.NextPath, AI: ai, Scheduler: s.Scheduler, Registration: s.Registration}
}

// SavePath validates and records a database filename for the next launch.
func (s *Settings) SavePath(path string, validate func(string) error) error {
	if s.Override {
		return fmt.Errorf("database path is overridden by -db or KVR_DB")
	}
	if err := validate(path); err != nil {
		return err
	}
	cfg := s.diskConfig()
	cfg.DBPath = path
	if err := writeConfig(s.ConfigPath, cfg); err != nil {
		return err
	}
	s.NextPath = path
	return nil
}

// SaveScheduler validates and persists the scheduling algorithm.
func (s *Settings) SaveScheduler(scheduler string) error {
	scheduler = strings.ToLower(strings.TrimSpace(scheduler))
	if scheduler != "sm2" && scheduler != "fsrs" {
		return fmt.Errorf("invalid scheduler %q: must be sm2 or fsrs", scheduler)
	}
	cfg := s.diskConfig()
	cfg.Scheduler = scheduler
	if err := writeConfig(s.ConfigPath, cfg); err != nil {
		return err
	}
	s.Scheduler = scheduler
	return nil
}
