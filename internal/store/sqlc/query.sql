-- name: ListDecks :many
SELECT id, title, description FROM decks ORDER BY id;

-- name: GetDeck :one
SELECT id, title, description FROM decks WHERE id = ?;

-- name: CreateDeck :one
INSERT INTO decks (title, description) VALUES (?, ?)
RETURNING id, title, description;

-- name: UpdateDeck :one
UPDATE decks SET title = ?, description = ? WHERE id = ?
RETURNING id, title, description;

-- name: ListCards :many
SELECT id, term, translation, notes, due, interval, ease, reviews, deck_id
FROM cards
ORDER BY due, id;

-- name: GetCard :one
SELECT id, term, translation, notes, due, interval, ease, reviews, deck_id
FROM cards
WHERE id = ?;

-- name: CreateCard :one
INSERT INTO cards (term, translation, notes, due, interval, ease, reviews, deck_id)
VALUES (?, ?, ?, ?, 0, ?, 0, ?)
RETURNING id, term, translation, notes, due, interval, ease, reviews, deck_id;

-- name: UpdateCard :one
UPDATE cards SET term = sqlc.arg(term), translation = sqlc.arg(translation), notes = sqlc.arg(notes),
    deck_id = COALESCE(NULLIF(CAST(sqlc.arg(deck_id) AS INTEGER), 0), deck_id)
WHERE id = sqlc.arg(id)
RETURNING id, term, translation, notes, due, interval, ease, reviews, deck_id;

-- name: DeleteCard :one
DELETE FROM cards WHERE id = ? RETURNING id;

-- name: UpdateCardSchedule :exec
UPDATE cards SET due = ?, interval = ?, ease = ?, reviews = ?
WHERE id = ?;

-- name: InsertReviewEvent :exec
INSERT INTO review_events (card_id, at, rating, deck_id) VALUES (?, ?, ?, ?);

-- name: InsertPracticeEvent :one
INSERT INTO review_events (card_id, at, rating, practice, deck_id)
SELECT cards.id, sqlc.arg(at), sqlc.arg(rating), sqlc.arg(practice), cards.deck_id
FROM cards WHERE cards.id = sqlc.arg(card_id)
RETURNING deck_id;

-- name: ListReviewEvents :many
SELECT id, card_id, at, rating, practice, deck_id
FROM review_events
ORDER BY at, id;

-- name: FrequentMistakes :many
SELECT c.term, c.translation,
       COUNT(CASE WHEN e.rating = 1 THEN 1 END) AS again,
       COUNT(CASE WHEN e.rating = 2 THEN 1 END) AS hard,
       COUNT(*) AS reviews
FROM cards c JOIN review_events e ON c.id = e.card_id
WHERE c.deck_id = ? AND e.deck_id = c.deck_id
GROUP BY c.id
HAVING again + hard > 0
ORDER BY again + hard DESC, again DESC, c.id
LIMIT 100;
