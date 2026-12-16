// Package store persists flashcards in a local SQLite database and manages
// the TOML configuration that selects the database file for the next start.
package store

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"kvr/internal/config"
)

// Store owns a single SQLite connection and the resolved settings.
type Store struct {
	db       *sql.DB
	mu       sync.Mutex
	settings config.Settings
	now      func() int64
}

// Collection scopes deck, card, review, event and AI data access to one user.
type Collection struct {
	store  *Store
	userID int64
}

// ForUser returns a data collection scoped to the given user ID.
func (s *Store) ForUser(id int64) *Collection {
	return &Collection{store: s, userID: id}
}

// Open resolves the database path from override (flag/env, empty when unset),
// then the config file, creating missing parents and config along the way.
func Open(override string) (*Store, error) {
	settings, err := config.Load(override)
	if err != nil {
		return nil, err
	}
	db, err := openDB(settings.DBPath)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db, settings: settings, now: func() int64 { return time.Now().Unix() }}
	if err := s.initSchema(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// Settings reports the active paths; NextPath takes effect on restart.
func (s *Store) Settings() config.Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

// SetPath validates path as a writable SQLite file and atomically records it
// in the config. The switch happens on restart; no data is copied.
func (s *Store) SetPath(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings.SavePath(path, validateDBPath)
}

// SetAI serializes changes to the provider and database settings.
func (s *Store) SetAI(ai config.AI) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings.SaveAI(ai)
}

// SetScheduler validates and persists the scheduling algorithm.
func (s *Store) SetScheduler(scheduler string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings.SaveScheduler(scheduler)
}

// SetRegistration serializes changes to registration gating and other settings.
func (s *Store) SetRegistration(reg config.Registration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings.SaveRegistration(reg)
}

// BackupTo writes a consistent point-in-time snapshot with VACUUM INTO,
// without stopping KVR. The destination file must not already exist.
func (s *Store) BackupTo(ctx context.Context, destPath string) error {
	_, err := s.db.ExecContext(ctx, "VACUUM INTO ?", destPath)
	return err
}
