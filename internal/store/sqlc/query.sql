-- name: ListDecks :many
SELECT id, title, description, key_lang, value_lang FROM decks
WHERE owner_id = ?
ORDER BY id;

-- name: GetDeck :one
SELECT id, title, description, key_lang, value_lang FROM decks
WHERE id = ? AND owner_id = ?;

-- name: FirstDeck :one
SELECT id, title, description, key_lang, value_lang FROM decks
WHERE owner_id = ?
ORDER BY id
LIMIT 1;

-- name: CreateDeck :one
INSERT INTO decks (title, description, owner_id, key_lang, value_lang) VALUES (?, ?, ?, ?, ?)
RETURNING id, title, description, key_lang, value_lang;

-- name: UpdateDeck :one
UPDATE decks SET title = ?, description = ?, key_lang = ?, value_lang = ?
WHERE id = ? AND owner_id = ?
RETURNING id, title, description, key_lang, value_lang;

-- name: ListCards :many
SELECT c.id, c.term, c.translation, c.notes, c.due, c.interval, c.ease, c.reviews, c.deck_id,
       c.stability, c.difficulty, c.lapses, c.last_review, c.suspended, c.buried_until,
       c.rev_due, c.rev_interval, c.rev_ease, c.rev_reviews, c.rev_stability, c.rev_difficulty, c.rev_lapses, c.rev_last_review
FROM cards c
JOIN decks d ON d.id = c.deck_id
WHERE d.owner_id = ?
ORDER BY c.due, c.id;

-- name: GetCard :one
SELECT c.id, c.term, c.translation, c.notes, c.due, c.interval, c.ease, c.reviews, c.deck_id,
       c.stability, c.difficulty, c.lapses, c.last_review, c.suspended, c.buried_until,
       c.rev_due, c.rev_interval, c.rev_ease, c.rev_reviews, c.rev_stability, c.rev_difficulty, c.rev_lapses, c.rev_last_review
FROM cards c
JOIN decks d ON d.id = c.deck_id
WHERE c.id = ? AND d.owner_id = ?;

-- name: CreateCard :one
INSERT INTO cards (term, translation, notes, due, interval, ease, reviews, deck_id, rev_due, rev_ease)
SELECT sqlc.arg(term), sqlc.arg(translation), sqlc.arg(notes), sqlc.arg(due), 0, sqlc.arg(ease), 0, d.id, sqlc.arg(due), sqlc.arg(ease)
FROM decks d
WHERE d.id = sqlc.arg(deck_id) AND d.owner_id = sqlc.arg(owner_id)
RETURNING id, term, translation, notes, due, interval, ease, reviews, deck_id,
          stability, difficulty, lapses, last_review, suspended, buried_until,
          rev_due, rev_interval, rev_ease, rev_reviews, rev_stability, rev_difficulty, rev_lapses, rev_last_review;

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
RETURNING cards.id, cards.term, cards.translation, cards.notes, cards.due, cards.interval, cards.ease, cards.reviews, cards.deck_id,
          cards.stability, cards.difficulty, cards.lapses, cards.last_review, cards.suspended, cards.buried_until,
          cards.rev_due, cards.rev_interval, cards.rev_ease, cards.rev_reviews, cards.rev_stability, cards.rev_difficulty, cards.rev_lapses, cards.rev_last_review;

-- name: DeleteCard :one
DELETE FROM cards
WHERE cards.id = ?
  AND cards.deck_id IN (SELECT d.id FROM decks d WHERE d.owner_id = ?)
RETURNING cards.id;

-- name: UpdateCardSchedule :exec
UPDATE cards SET
    due = sqlc.arg(due), interval = sqlc.arg(interval), ease = sqlc.arg(ease), reviews = sqlc.arg(reviews),
    stability = sqlc.arg(stability), difficulty = sqlc.arg(difficulty), lapses = sqlc.arg(lapses), last_review = sqlc.arg(last_review),
    buried_until = sqlc.arg(buried_until),
    rev_due = sqlc.arg(rev_due), rev_interval = sqlc.arg(rev_interval), rev_ease = sqlc.arg(rev_ease), rev_reviews = sqlc.arg(rev_reviews),
    rev_stability = sqlc.arg(rev_stability), rev_difficulty = sqlc.arg(rev_difficulty), rev_lapses = sqlc.arg(rev_lapses), rev_last_review = sqlc.arg(rev_last_review)
WHERE id = sqlc.arg(id);

-- name: SetCardSuspended :one
UPDATE cards SET suspended = sqlc.arg(suspended)
WHERE cards.id = sqlc.arg(id)
  AND cards.deck_id IN (SELECT d.id FROM decks d WHERE d.owner_id = sqlc.arg(owner_id))
RETURNING cards.id, cards.term, cards.translation, cards.notes, cards.due, cards.interval, cards.ease, cards.reviews, cards.deck_id,
          cards.stability, cards.difficulty, cards.lapses, cards.last_review, cards.suspended, cards.buried_until,
          cards.rev_due, cards.rev_interval, cards.rev_ease, cards.rev_reviews, cards.rev_stability, cards.rev_difficulty, cards.rev_lapses, cards.rev_last_review;

-- name: SetCardBuried :one
UPDATE cards SET buried_until = sqlc.arg(buried_until)
WHERE cards.id = sqlc.arg(id)
  AND cards.deck_id IN (SELECT d.id FROM decks d WHERE d.owner_id = sqlc.arg(owner_id))
RETURNING cards.id, cards.term, cards.translation, cards.notes, cards.due, cards.interval, cards.ease, cards.reviews, cards.deck_id,
          cards.stability, cards.difficulty, cards.lapses, cards.last_review, cards.suspended, cards.buried_until,
          cards.rev_due, cards.rev_interval, cards.rev_ease, cards.rev_reviews, cards.rev_stability, cards.rev_difficulty, cards.rev_lapses, cards.rev_last_review;

-- name: CardReviewHistory :many
SELECT at, rating, reverse FROM review_events
WHERE card_id = ? AND practice = ''
ORDER BY at, id;

-- name: InsertReviewEvent :exec
INSERT INTO review_events (card_id, at, rating, reverse, deck_id) VALUES (?, ?, ?, ?, ?);

-- name: InsertPracticeEvent :one
INSERT INTO review_events (card_id, at, rating, practice, deck_id)
SELECT c.id, sqlc.arg(at), sqlc.arg(rating), sqlc.arg(practice), c.deck_id
FROM cards c
JOIN decks d ON d.id = c.deck_id
WHERE c.id = sqlc.arg(card_id) AND d.owner_id = sqlc.arg(owner_id)
RETURNING deck_id;

-- name: ListReviewEvents :many
SELECT e.id, e.card_id, e.at, e.rating, e.practice, e.deck_id, e.reverse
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

-- name: UserPassword :one
SELECT username, password_hash FROM users WHERE id = ?;

-- name: UpdatePassword :execrows
UPDATE users SET password_hash = sqlc.arg(new_hash)
WHERE id = sqlc.arg(user_id) AND password_hash = sqlc.arg(old_hash)
AND EXISTS (SELECT 1 FROM sessions WHERE user_id = users.id AND token_hash = sqlc.arg(token_hash) AND expires > sqlc.arg(expires));

-- name: DeleteOtherSessions :exec
DELETE FROM sessions WHERE user_id = ? AND token_hash <> ?;