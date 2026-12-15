package store

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"

	"kvr/internal/study"
)

const schema = `CREATE TABLE IF NOT EXISTS cards (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	term        TEXT NOT NULL,
	translation TEXT NOT NULL,
	notes       TEXT NOT NULL DEFAULT '',
	due         INTEGER NOT NULL,
	interval    INTEGER NOT NULL,
	ease        REAL NOT NULL,
	reviews     INTEGER NOT NULL
)`

const reviewEventsSchema = `CREATE TABLE review_events (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	card_id INTEGER NOT NULL,
	at      INTEGER NOT NULL,
	rating  INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 4)
)`

var seeds = [][2]string{
	{"Serendipity", "Szczęśliwy traf"},
	{"Resilience", "Odporność"},
	{"Ephemeral", "Przemijający"},
	{"Ubiquitous", "Wszechobecny"},
	{"Meticulous", "Skrupulatny"},
	{"Ambiguous", "Niejednoznaczny"},
	{"Curiosity", "Ciekawość"},
	{"Perseverance", "Wytrwałość"},
}

// initSchema applies the pending Goose migrations on every start. Migration 1 is
// the v3 baseline, so it also adopts databases that only track user_version.
func (s *Store) initSchema() error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, s.db, nil,
		goose.WithDisableGlobalRegistry(true),
		goose.WithGoMigrations(goose.NewGoMigration(1, &goose.GoFunc{RunTx: s.baseline}, nil)),
	)
	if err != nil {
		return err
	}
	_, err = provider.Up(context.Background())
	return err
}

// baseline builds a fresh v3 collection or upgrades a legacy one. Goose owns the
// surrounding transaction.
func (s *Store) baseline(ctx context.Context, tx *sql.Tx) error {
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == 0 {
		if _, err := tx.ExecContext(ctx, schema); err != nil {
			return err
		}
		now := s.now()
		for _, seed := range seeds {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO cards (term, translation, notes, due, interval, ease, reviews) VALUES (?, ?, '', ?, 0, ?, 0)`,
				seed[0], seed[1], now, study.DefaultEase,
			); err != nil {
				return err
			}
		}
	}
	if version < 2 {
		if _, err := tx.ExecContext(ctx, reviewEventsSchema); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version=2"); err != nil {
			return err
		}
	}
	if version < 3 {
		if _, err := tx.ExecContext(ctx, `ALTER TABLE review_events ADD COLUMN practice TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version=3"); err != nil {
			return err
		}
	}
	return nil
}
