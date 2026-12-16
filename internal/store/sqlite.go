package store

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

func validateDBPath(path string) error {
	db, err := openDB(path)
	if err != nil {
		return fmt.Errorf("open %q: %w", path, err)
	}
	defer func() { _ = db.Close() }()
	// Force SQLite to create a rollback journal, including in an existing
	// database with a writable file but a read-only parent directory.
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec("PRAGMA user_version=6"); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%q is not writable: %w", path, err)
	}
	return tx.Rollback()
}

func openDB(path string) (*sql.DB, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, fmt.Errorf("expected absolute database filename: %q", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	switch {
	case os.IsNotExist(err):
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err != nil {
			return nil, err
		}
		if err = f.Close(); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	case !info.Mode().IsRegular() || info.Mode().Perm()&0222 == 0:
		return nil, fmt.Errorf("expected a writable regular file: %q", path)
	}
	q := url.Values{}
	q.Set("_txlock", "immediate")
	q.Add("_pragma", "busy_timeout(5000)")

	q.Add("_pragma", "synchronous(FULL)")
	q.Add("_pragma", "foreign_keys(ON)")
	db, err := sql.Open("sqlite", sqliteDSN(filepath.ToSlash(path), q))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxIdleTime(0)
	if err := prepare(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return db, nil
}

// sqliteDSN builds a SQLite file URI from a forward-slash absolute path,
// covering Unix paths, Windows drive-letter paths and UNC paths.
func sqliteDSN(slashed string, q url.Values) string {
	dsn := url.URL{Scheme: "file", RawQuery: q.Encode()}
	if rest, ok := strings.CutPrefix(slashed, "//"); ok {
		host, p, _ := strings.Cut(rest, "/")
		dsn.Host = host
		dsn.Path = "/" + p
	} else {
		if !strings.HasPrefix(slashed, "/") {
			slashed = "/" + slashed
		}
		dsn.Path = slashed
	}
	return dsn.String()
}

// Check compatibility before changing a file's journal or schema.
func prepare(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if err := checkGoose(db, version); err != nil {
		return err
	}
	switch version {
	case 0:
		// Goose bookkeeping may already be there from an initialization that was
		// interrupted before its baseline committed, so a retry stays possible.
		var objects int
		if err := db.QueryRow(`SELECT count(*) FROM sqlite_schema WHERE lower(name) NOT IN ('goose_db_version', 'sqlite_sequence')`).Scan(&objects); err != nil {
			return err
		}
		// Goose creates its table and sqlite_sequence together, so a sequence
		// without the table is another tool's leftover, not an interrupted retry.
		var orphan int
		if err := db.QueryRow(`SELECT count(*) FROM sqlite_schema WHERE lower(name) = 'sqlite_sequence' AND NOT EXISTS (SELECT 1 FROM sqlite_schema WHERE lower(name) = 'goose_db_version')`).Scan(&orphan); err != nil {
			return err
		}
		if objects != 0 || orphan != 0 {
			return fmt.Errorf("select an empty file or a KVR database")
		}
	case 1:
		if err := checkColumns(db, cardColumns, "cards"); err != nil {
			return err
		}
		if err := checkNameAvailable(db, "review_events"); err != nil {
			return err
		}
	case 2, 3, 4, 5, 6:
		columns, eventColumns := cardColumns, reviewEventColumns
		switch version {
		case 2:
			eventColumns = `id, card_id, at, rating`
		case 4:
			columns += ", deck_id"
			eventColumns += ", deck_id"
			if err := checkColumns(db, "id, title, description", "decks"); err != nil {
				return err
			}
			var id int64
			if err := db.QueryRow("SELECT id FROM decks WHERE id = 1").Scan(&id); err != nil {
				return fmt.Errorf("missing default deck: %w", err)
			}
		case 5, 6:
			columns += ", deck_id"
			eventColumns += ", deck_id"
			deckColumns := "id, title, description, owner_id"
			if version == 6 {
				columns += ", " + studyUpgradeColumns
				eventColumns += ", reverse"
				deckColumns += ", key_lang, value_lang"
			}
			if err := checkColumns(db, deckColumns, "decks"); err != nil {
				return err
			}
			if err := checkColumns(db, "id, username, password_hash, admin", "users"); err != nil {
				return err
			}
			if err := checkColumns(db, "token_hash, user_id, expires", "sessions"); err != nil {
				return err
			}
			var id int64
			if err := db.QueryRow("SELECT id FROM users WHERE id = 1").Scan(&id); err != nil {
				return fmt.Errorf("missing admin user: %w", err)
			}
		}
		if err := checkColumns(db, columns, "cards"); err != nil {
			return err
		}
		if err := checkColumns(db, eventColumns, "review_events"); err != nil {
			return err
		}
	default:
		return fmt.Errorf("select an empty file or a KVR database")
	}
	if version > 0 && version < 4 {
		if err := checkNameAvailable(db, "decks"); err != nil {
			return err
		}
	}
	if version > 0 && version < 5 {
		if err := checkNameAvailable(db, "users"); err != nil {
			return err
		}
		if err := checkNameAvailable(db, "sessions"); err != nil {
			return err
		}
	}
	var mode string
	if err := db.QueryRow("PRAGMA journal_mode=DELETE").Scan(&mode); err != nil {
		return err
	}
	if mode != "delete" {
		return fmt.Errorf("could not enable DELETE journaling")
	}
	return nil
}

const gooseColumns = `id, version_id, is_applied, tstamp`

// Goose must own its bookkeeping table. Reject a foreign shape, a history with no
// initial row, and any version that disagrees with user_version or came from a newer release.
func checkGoose(db *sql.DB, version int) error {
	var tracked int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE lower(name) = 'goose_db_version'").Scan(&tracked); err != nil {
		return err
	}
	if tracked == 0 {
		if version >= 4 {
			return fmt.Errorf("missing database migration history")
		}
		return nil
	}
	// An index may reuse a table name, so every object with it has to be a table.
	var tables int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE lower(name) = 'goose_db_version' AND type = 'table'").Scan(&tables); err != nil {
		return err
	}
	if tables != tracked {
		return fmt.Errorf("goose_db_version is not a table")
	}
	if err := checkColumns(db, gooseColumns, "goose_db_version"); err != nil {
		return err
	}
	var initial int
	if err := db.QueryRow("SELECT count(*) FROM goose_db_version WHERE version_id = 0 AND is_applied = 1").Scan(&initial); err != nil {
		return err
	}
	if initial == 0 {
		return fmt.Errorf("goose_db_version has no applied version 0 row")
	}
	var recorded int
	if err := db.QueryRow("SELECT COALESCE(MAX(version_id), 0) FROM goose_db_version").Scan(&recorded); err != nil {
		return err
	}
	if recorded > 4 {
		return fmt.Errorf("database was migrated by a newer KVR release")
	}
	if (recorded == 1 && version < 3) || (recorded == 2) != (version == 4) || (recorded == 3) != (version == 5) || (recorded == 4) != (version == 6) {
		return fmt.Errorf("database migration history does not match its schema")
	}
	return nil
}

func checkColumns(db *sql.DB, columns, table string) error {
	rows, err := db.Query("SELECT " + columns + " FROM " + table + " LIMIT 0")
	if err != nil {
		return err
	}
	return rows.Close()
}

// Reject conflicts before switching journal mode or starting migrations.
func checkNameAvailable(db *sql.DB, name string) error {
	var conflicts int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name = ? COLLATE NOCASE", name).Scan(&conflicts); err != nil {
		return err
	}
	if conflicts != 0 {
		return fmt.Errorf("database already has an object named %s", name)
	}
	return nil
}
