-- Standalone v5 snapshot of internal/store/schema.go for sqlc analysis.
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
	owner_id    INTEGER NOT NULL REFERENCES users(id)
);

CREATE TABLE cards (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	term        TEXT NOT NULL,
	translation TEXT NOT NULL,
	notes       TEXT NOT NULL DEFAULT '',
	due         INTEGER NOT NULL,
	interval    INTEGER NOT NULL,
	ease        REAL NOT NULL,
	reviews     INTEGER NOT NULL,
	deck_id     INTEGER NOT NULL REFERENCES decks(id)
);

CREATE TABLE review_events (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	card_id  INTEGER NOT NULL,
	at       INTEGER NOT NULL,
	rating   INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 4),
	practice TEXT NOT NULL DEFAULT '',
	deck_id  INTEGER NOT NULL REFERENCES decks(id)
);
