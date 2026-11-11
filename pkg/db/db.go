package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

const tableSchema = `
CREATE TABLE IF NOT EXISTS scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT '',
	title VARCHAR(32) NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	repeat VARCHAR(128) NOT NULL DEFAULT ''
);`

type Store struct {
	db *sql.DB
}

func NewStore(dbFile string) (*Store, error) {
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if _, err = db.Exec(tableSchema); err != nil {
		db.Close()
		return nil, err
	}

	if _, err = db.Exec("CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler (date);"); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}
func (s *Store) Close() error {
	return s.db.Close()
}
