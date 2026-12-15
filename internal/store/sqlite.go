package store

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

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
	if _, err := tx.Exec("PRAGMA user_version=3"); err != nil {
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
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}
	db, err := sql.Open("sqlite", dsn.String())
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

// Check compatibility before changing a file's journal or schema.
func prepare(db *sql.DB) error {
	var version, objects int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema").Scan(&objects); err != nil {
		return err
	}
	switch version {
	case 0:
		if objects != 0 {
			return fmt.Errorf("select an empty file or a KVR database")
		}
	case 1:
		if err := checkColumns(db, cardColumns, "cards"); err != nil {
			return err
		}
		// An unrelated object with this name would make the v2 migration
		// silently skip creating the real review history table.
		var conflicts int
		if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name = 'review_events' COLLATE NOCASE").Scan(&conflicts); err != nil {
			return err
		}
		if conflicts != 0 {
			return fmt.Errorf("database already has an object named review_events")
		}
	case 2, 3:
		if err := checkColumns(db, cardColumns, "cards"); err != nil {
			return err
		}
		eventColumns := reviewEventColumns
		if version == 2 {
			eventColumns = `id, card_id, at, rating`
		}
		if err := checkColumns(db, eventColumns, "review_events"); err != nil {
			return err
		}
	default:
		return fmt.Errorf("select an empty file or a KVR database")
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

func checkColumns(db *sql.DB, columns, table string) error {
	rows, err := db.Query("SELECT " + columns + " FROM " + table + " LIMIT 0")
	if err != nil {
		return err
	}
	return rows.Close()
}
