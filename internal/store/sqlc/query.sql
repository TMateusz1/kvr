-- name: ListDecks :many
SELECT id, title, description FROM decks
WHERE owner_id = ?
ORDER BY id;

-- name: GetDeck :one
SELECT id, title, description FROM decks
WHERE id = ? AND owner_id = ?;

-- name: FirstDeck :one
SELECT id, title, description FROM decks
WHERE owner_id = ?
ORDER BY id
LIMIT 1;

-- name: CreateDeck :one
INSERT INTO decks (title, description, owner_id) VALUES (?, ?, ?)
RETURNING id, title, description;

-- name: UpdateDeck :one
UPDATE decks SET title = ?, description = ?
WHERE id = ? AND owner_id = ?
RETURNING id, title, description;

-- name: ListCards :many
SELECT c.id, c.term, c.translation, c.notes, c.due, c.interval, c.ease, c.reviews, c.deck_id
FROM cards c
JOIN decks d ON d.id = c.deck_id
WHERE d.owner_id = ?
ORDER BY c.due, c.id;

-- name: GetCard :one
SELECT c.id, c.term, c.translation, c.notes, c.due, c.interval, c.ease, c.reviews, c.deck_id
FROM cards c
JOIN decks d ON d.id = c.deck_id
WHERE c.id = ? AND d.owner_id = ?;

-- name: CreateCard :one
INSERT INTO cards (term, translation, notes, due, interval, ease, reviews, deck_id)
SELECT sqlc.arg(term), sqlc.arg(translation), sqlc.arg(notes), sqlc.arg(due), 0, sqlc.arg(ease), 0, d.id
FROM decks d
WHERE d.id = sqlc.arg(deck_id) AND d.owner_id = sqlc.arg(owner_id)
RETURNING id, term, translation, notes, due, interval, ease, reviews, deck_id;

-- name: UpdateCard :one
UPDATE cards
SET term = sqlc.arg(term),
    translation = sqlc.arg(translation),
    notes = sqlc.arg(notes),
    deck_id = COALESCE(NULLIF(CAST(sqlc.arg(deck_id) AS INTEGER), 0), deck_id)
WHERE cards.id = sqlc.arg(id)
  AND cards.deck_id IN (SELECT d.id FROM decks d WHERE d.owner_id = sqlc.arg(owner_id))
  AND (
      sqlc.arg(deck_id) = 0
      OR EXISTS (
          SELECT 1 FROM decks d
          WHERE d.id = sqlc.arg(deck_id) AND d.owner_id = sqlc.arg(owner_id)
      )
  )
RETURNING cards.id, cards.term, cards.translation, cards.notes, cards.due, cards.interval, cards.ease, cards.reviews, cards.deck_id;

-- name: DeleteCard :one
DELETE FROM cards
WHERE cards.id = ?
  AND cards.deck_id IN (SELECT d.id FROM decks d WHERE d.owner_id = ?)
RETURNING cards.id;

-- name: UpdateCardSchedule :exec
UPDATE cards SET due = ?, interval = ?, ease = ?, reviews = ?
WHERE id = ?;

-- name: InsertReviewEvent :exec
INSERT INTO review_events (card_id, at, rating, deck_id) VALUES (?, ?, ?, ?);

-- name: InsertPracticeEvent :one
INSERT INTO review_events (card_id, at, rating, practice, deck_id)
SELECT c.id, sqlc.arg(at), sqlc.arg(rating), sqlc.arg(practice), c.deck_id
FROM cards c
JOIN decks d ON d.id = c.deck_id
WHERE c.id = sqlc.arg(card_id) AND d.owner_id = sqlc.arg(owner_id)
RETURNING deck_id;

-- name: ListReviewEvents :many
SELECT e.id, e.card_id, e.at, e.rating, e.practice, e.deck_id
FROM review_events e
JOIN decks d ON d.id = e.deck_id
WHERE d.owner_id = ?
ORDER BY e.at, e.id;

-- name: FrequentMistakes :many
SELECT c.term, c.translation,
       COUNT(CASE WHEN e.rating = 1 THEN 1 END) AS again,
       COUNT(CASE WHEN e.rating = 2 THEN 1 END) AS hard,
       COUNT(*) AS reviews
FROM cards c
JOIN decks d ON d.id = c.deck_id
JOIN review_events e ON c.id = e.card_id
WHERE c.deck_id = ? AND d.owner_id = ? AND e.deck_id = c.deck_id
GROUP BY c.id
HAVING again + hard > 0
ORDER BY again + hard DESC, again DESC, c.id
LIMIT 100;

-- name: AdminInitialized :one
SELECT password_hash <> '' AS initialized FROM users WHERE id = 1 AND admin = 1;

-- name: InitializeAdmin :exec
UPDATE users SET password_hash = ? WHERE id = 1 AND password_hash = '';

-- name: RegisterUser :one
INSERT INTO users (username, password_hash, admin) VALUES (?, ?, 0)
ON CONFLICT(username) DO NOTHING RETURNING id;

-- name: LookupUser :one
SELECT id, username, password_hash, admin FROM users WHERE username = ?;

-- name: ExpireSessions :exec
DELETE FROM sessions WHERE expires <= ?;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires) VALUES (?, ?, ?);

-- name: SessionUser :one
SELECT u.id, u.username, u.admin FROM users u JOIN sessions s ON u.id = s.user_id
WHERE s.token_hash = ? AND s.expires > ?;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = ?;
