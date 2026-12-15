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
	var exists int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'cards'`).Scan(&exists); err != nil {
		return err
	}
	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	if exists == 0 {
		if _, err := tx.Exec("PRAGMA user_version=1"); err != nil {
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
	return tx.Commit()
}
