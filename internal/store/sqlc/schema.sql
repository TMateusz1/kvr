-- Standalone v6 snapshot of internal/store/schema.go for sqlc analysis.
CREATE TABLE users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	username      TEXT UNIQUE COLLATE NOCASE NOT NULL,
	password_hash TEXT NOT NULL,
	admin         INTEGER NOT NULL
);

CREATE TABLE sessions (
	token_hash BLOB PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id),
	expires    INTEGER NOT NULL
);

CREATE TABLE decks (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	title       TEXT NOT NULL,
	description TEXT NOT NULL,
	owner_id    INTEGER NOT NULL REFERENCES users(id),
	key_lang    TEXT NOT NULL DEFAULT '',
	value_lang  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE cards (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	term          TEXT NOT NULL,
	translation   TEXT NOT NULL,
	notes         TEXT NOT NULL DEFAULT '',
	due           INTEGER NOT NULL,
	interval      INTEGER NOT NULL,
	ease          REAL NOT NULL,
	reviews       INTEGER NOT NULL,
	deck_id       INTEGER NOT NULL REFERENCES decks(id),
	stability     REAL NOT NULL DEFAULT 0,
	difficulty    REAL NOT NULL DEFAULT 0,
	lapses        INTEGER NOT NULL DEFAULT 0,
	last_review   INTEGER NOT NULL DEFAULT 0,
	suspended     INTEGER NOT NULL DEFAULT 0,
	buried_until  INTEGER NOT NULL DEFAULT 0,
	rev_due       INTEGER NOT NULL DEFAULT 0,
	rev_interval  INTEGER NOT NULL DEFAULT 0,
	rev_ease      REAL NOT NULL DEFAULT 2.5,
	rev_reviews   INTEGER NOT NULL DEFAULT 0,
	rev_stability REAL NOT NULL DEFAULT 0,
	rev_difficulty REAL NOT NULL DEFAULT 0,
	rev_lapses    INTEGER NOT NULL DEFAULT 0,
	rev_last_review INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE review_events (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	card_id  INTEGER NOT NULL,
	at       INTEGER NOT NULL,
	rating   INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 4),
	practice TEXT NOT NULL DEFAULT '',
	deck_id  INTEGER NOT NULL REFERENCES decks(id),
	reverse  INTEGER NOT NULL DEFAULT 0
);