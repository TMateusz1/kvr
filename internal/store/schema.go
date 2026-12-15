package store

import "kvr/internal/study"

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

func (s *Store) initSchema() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == 0 {
		if _, err := tx.Exec(schema); err != nil {
			return err
		}
		now := s.now()
		for _, seed := range seeds {
			if _, err := tx.Exec(
				`INSERT INTO cards (term, translation, notes, due, interval, ease, reviews) VALUES (?, ?, '', ?, 0, ?, 0)`,
				seed[0], seed[1], now, study.DefaultEase,
			); err != nil {
				return err
			}
		}
	}
	if version < 2 {
		if _, err := tx.Exec(reviewEventsSchema); err != nil {
			return err
		}
		if _, err := tx.Exec("PRAGMA user_version=2"); err != nil {
			return err
		}
	}
	if version < 3 {
		if _, err := tx.Exec(`ALTER TABLE review_events ADD COLUMN practice TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
		if _, err := tx.Exec("PRAGMA user_version=3"); err != nil {
			return err
		}
	}
	return tx.Commit()
}
