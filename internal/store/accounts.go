package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	passwordvalidator "github.com/wagslane/go-password-validator"
	"golang.org/x/crypto/argon2"

	"kvr/internal/store/db"
)

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin"`
}

var (
	usernamePattern   = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)
	ErrUsername       = errors.New("use 3–32 letters (A–Z), digits, underscores or hyphens")
	ErrPassword       = errors.New("use a stronger password of 15–128 characters, such as several unrelated words")
	ErrTaken          = errors.New("username already taken")
	ErrSessionExpired = errors.New("session expired")
	ErrCredentials    = errors.New("invalid username or password")
)

func randomString(size int) string {
	b := make([]byte, size)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// v1 uses Argon2id with 32 MiB, three iterations and one lane.
func derive(password, salt string) string {
	key := argon2.IDKey([]byte(password), []byte(salt), 3, 32*1024, 1, 32)
	return "v1$" + salt + "$" + base64.RawStdEncoding.EncodeToString(key)
}

func newHash(username, password string) (string, error) {
	n := utf8.RuneCountInString(password)
	if n < 15 || n > 128 {
		return "", ErrPassword
	}
	candidate := strings.ToLower(strings.TrimSpace(password))
	for _, word := range []string{strings.ToLower(username), "password", "letmein", "qwerty"} {
		candidate = strings.ReplaceAll(candidate, word, "")
	}
	// Reduce repeated patterns to one copy before estimating strength.
	if len(candidate) > 1 {
		if period := strings.Index((candidate + candidate)[1:], candidate) + 1; period < len(candidate) {
			candidate = candidate[:period]
		}
	}
	if passwordvalidator.GetEntropy(candidate) < 60 {
		return "", ErrPassword
	}
	return derive(password, randomString(16)), nil
}

// BootstrapAdmin initializes the reserved owner once per database. Only a
// newly generated password is returned to the caller for startup logging.
func (s *Store) BootstrapAdmin(password string) (string, error) {
	ctx := context.Background()
	q := db.New(s.db)
	initialized, err := q.AdminInitialized(ctx)
	if err != nil || initialized {
		return "", err
	}
	generated := ""
	if password == "" {
		generated = randomString(24)
		password = generated
	}
	hash, err := newHash("admin", password)
	if err != nil {
		return "", err
	}
	return generated, q.InitializeAdmin(ctx, hash)
}

func (s *Store) Register(username, password string) (User, error) {
	if !usernamePattern.MatchString(username) {
		return User{}, ErrUsername
	}
	hash, err := newHash(username, password)
	if err != nil {
		return User{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return User{}, err
	}
	defer func() { _ = tx.Rollback() }()
	u := User{Username: username}
	ctx := context.Background()
	q := db.New(tx)
	u.ID, err = q.RegisterUser(ctx, db.RegisterUserParams{Username: username, PasswordHash: hash})
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrTaken
	}
	if err != nil {
		return User{}, err
	}
	if _, err = q.CreateDeck(ctx, db.CreateDeckParams{OwnerID: u.ID, Title: "My cards"}); err != nil {
		return User{}, err
	}
	return u, tx.Commit()
}

func passwordMatches(hash, password string) bool {
	_, rest, _ := strings.Cut(hash, "$")
	salt, _, _ := strings.Cut(rest, "$")
	return subtle.ConstantTimeCompare([]byte(hash), []byte(derive(password, salt))) == 1
}

func (s *Store) Login(username, password string) (User, error) {
	row, err := db.New(s.db).LookupUser(context.Background(), username)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return User{}, err
	}
	// Perform the same expensive operation for an unknown account.
	if !passwordMatches(row.PasswordHash, password) {
		return User{}, ErrCredentials
	}
	return User{ID: row.ID, Username: row.Username, Admin: row.Admin == 1}, nil
}

// ChangePassword hashes outside the transaction to keep SQLite available.
// The write checks that the verified password and session are still current.
func (s *Store) ChangePassword(id int64, current, next, keepToken string) error {
	ctx := context.Background()
	row, err := db.New(s.db).UserPassword(ctx, id)
	if err != nil {
		return err
	}
	if !passwordMatches(row.PasswordHash, current) {
		return ErrCredentials
	}
	hash, err := newHash(row.Username, next)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := db.New(tx)
	tokenHash := digest(keepToken)
	updated, err := q.UpdatePassword(ctx, db.UpdatePasswordParams{
		UserID: id, OldHash: row.PasswordHash, NewHash: hash, TokenHash: tokenHash, Expires: s.now(),
	})
	if err != nil {
		return err
	}
	if updated == 0 {
		return ErrSessionExpired
	}
	if err := q.DeleteOtherSessions(ctx, db.DeleteOtherSessionsParams{UserID: id, TokenHash: tokenHash}); err != nil {
		return err
	}
	return tx.Commit()
}

const SessionLifetime = 7 * 24 * time.Hour

func digest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s *Store) NewSession(id int64) (string, error) {
	now := s.now()
	ctx := context.Background()
	q := db.New(s.db)
	if err := q.ExpireSessions(ctx, now); err != nil {
		return "", err
	}
	token := randomString(32)
	err := q.CreateSession(ctx, db.CreateSessionParams{
		TokenHash: digest(token), UserID: id, Expires: now + int64(SessionLifetime/time.Second),
	})
	return token, err
}

func (s *Store) Session(token string) (User, error) {
	row, err := db.New(s.db).SessionUser(context.Background(), db.SessionUserParams{TokenHash: digest(token), Expires: s.now()})
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrCredentials
	}
	return User{ID: row.ID, Username: row.Username, Admin: row.Admin == 1}, err
}

func (s *Store) Logout(token string) error {
	return db.New(s.db).DeleteSession(context.Background(), digest(token))
}
