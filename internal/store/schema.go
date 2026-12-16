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
	{"Poland", "Warsaw"},
	{"Japan", "Tokyo"},
	{"Canada", "Ottawa"},
	{"Kenya", "Nairobi"},
	{"Peru", "Lima"},
	{"Portugal", "Lisbon"},
	{"Australia", "Canberra"},
	{"Norway", "Oslo"},
}

// initSchema applies the pending Goose migrations on every start. Migration 1 is
// the v3 baseline, so it also adopts databases that only track user_version.
func (s *Store) initSchema() error {
	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, s.db, nil,
		goose.WithDisableGlobalRegistry(true),
		goose.WithGoMigrations(
			goose.NewGoMigration(1, &goose.GoFunc{RunTx: func(ctx context.Context, tx *sql.Tx) error {
				return s.baseline(ctx, tx, version)
			}}, nil),
			goose.NewGoMigration(2, &goose.GoFunc{RunTx: func(ctx context.Context, tx *sql.Tx) error {
				return addDecks(ctx, tx, version == 0)
			}}, nil),
			goose.NewGoMigration(3, &goose.GoFunc{RunTx: addOwnership}, nil),
			goose.NewGoMigration(4, &goose.GoFunc{RunTx: addStudyUpgrades}, nil),
		),
	)
	if err != nil {
		return err
	}
	_, err = provider.Up(context.Background())
	return err
}

// baseline builds a fresh v3 collection or upgrades a legacy one. Goose owns the
// surrounding transaction.
func (s *Store) baseline(ctx context.Context, tx *sql.Tx, version int) error {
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

// addDecks puts all existing cards and events (including those for deleted
// cards) in one deck. SQLite requires a nullable default when adding a foreign
// key to a populated table. Backfill it before enforcing NOT NULL.
func addDecks(ctx context.Context, tx *sql.Tx, fresh bool) error {
	title, description := "My cards", ""
	if fresh {
		title, description = "World capitals", "Countries and their capital cities. Use English names."
	}
	if _, err := tx.ExecContext(ctx, `CREATE TABLE decks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL
	)`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO decks (id, title, description) VALUES (?, ?, ?)`,
		study.DefaultDeckID, title, description); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		ALTER TABLE cards ADD COLUMN deck_id INTEGER REFERENCES decks(id);
		ALTER TABLE review_events ADD COLUMN deck_id INTEGER REFERENCES decks(id);
		UPDATE cards SET deck_id = 1;
		UPDATE review_events SET deck_id = 1;
		ALTER TABLE cards ALTER COLUMN deck_id SET NOT NULL;
		ALTER TABLE review_events ALTER COLUMN deck_id SET NOT NULL;
		PRAGMA user_version=4;
	`)
	return err
}

// addOwnership creates user accounts and sessions, reserves admin user 1, and
// assigns all existing decks to user 1.
func addOwnership(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
		CREATE TABLE users (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			username      TEXT UNIQUE COLLATE NOCASE NOT NULL,
			password_hash TEXT NOT NULL,
			admin         INTEGER NOT NULL
		);
		INSERT INTO users (id, username, password_hash, admin) VALUES (1, 'admin', '', 1);
		CREATE TABLE sessions (
			token_hash BLOB PRIMARY KEY,
			user_id    INTEGER NOT NULL REFERENCES users(id),
			expires    INTEGER NOT NULL
		);
		ALTER TABLE decks ADD COLUMN owner_id INTEGER REFERENCES users(id);
		UPDATE decks SET owner_id = 1;
		ALTER TABLE decks ALTER COLUMN owner_id SET NOT NULL;
		PRAGMA user_version=5;
	`)
	return err
}

// addStudyUpgrades adds deck languages, FSRS and status columns, independent
// reverse scheduling seeded from the forward due date, and reverse events.
func addStudyUpgrades(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
		ALTER TABLE decks ADD COLUMN key_lang TEXT NOT NULL DEFAULT '';
		ALTER TABLE decks ADD COLUMN value_lang TEXT NOT NULL DEFAULT '';
		ALTER TABLE cards ADD COLUMN stability REAL NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN difficulty REAL NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN lapses INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN last_review INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN suspended INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN buried_until INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN rev_due INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN rev_interval INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN rev_ease REAL NOT NULL DEFAULT 2.5;
		ALTER TABLE cards ADD COLUMN rev_reviews INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN rev_stability REAL NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN rev_difficulty REAL NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN rev_lapses INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE cards ADD COLUMN rev_last_review INTEGER NOT NULL DEFAULT 0;
		UPDATE cards SET rev_due = due;
		ALTER TABLE review_events ADD COLUMN reverse INTEGER NOT NULL DEFAULT 0;
		PRAGMA user_version=6;
	`)
	return err
}
