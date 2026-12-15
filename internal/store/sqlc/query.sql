-- name: ListCards :many
SELECT id, term, translation, notes, due, interval, ease, reviews
FROM cards
ORDER BY due, id;

-- name: GetCard :one
SELECT id, term, translation, notes, due, interval, ease, reviews
FROM cards
WHERE id = ?;

-- name: CreateCard :one
INSERT INTO cards (term, translation, notes, due, interval, ease, reviews)
VALUES (?, ?, ?, ?, 0, ?, 0)
RETURNING id, term, translation, notes, due, interval, ease, reviews;

-- name: UpdateCard :one
UPDATE cards SET term = ?, translation = ?, notes = ?
WHERE id = ?
RETURNING id, term, translation, notes, due, interval, ease, reviews;

-- name: DeleteCard :one
DELETE FROM cards WHERE id = ? RETURNING id;

-- name: UpdateCardSchedule :exec
UPDATE cards SET due = ?, interval = ?, ease = ?, reviews = ?
WHERE id = ?;

-- name: InsertReviewEvent :exec
INSERT INTO review_events (card_id, at, rating) VALUES (?, ?, ?);

-- name: InsertPracticeEvent :execrows
INSERT INTO review_events (card_id, at, rating, practice)
SELECT cards.id, sqlc.arg(at), sqlc.arg(rating), sqlc.arg(practice) FROM cards WHERE cards.id = sqlc.arg(card_id);

-- name: ListReviewEvents :many
SELECT id, card_id, at, rating, practice
FROM review_events
ORDER BY at, id;
