package db

import (
	"database/sql"
	"fmt"

	"github.com/rafael-takahashi/boba/db/sqlc"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
	q  *sqlc.Queries
}

func (s *Store) Close() error { return s.db.Close() }

func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf(
		"file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)",
		path,
	)
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	if err := sqldb.Ping(); err != nil {
		sqldb.Close()
		return nil, fmt.Errorf("ping %s: %w", path, err)
	}
	if err := runMigrations(sqldb); err != nil {
		sqldb.Close()
		return nil, fmt.Errorf("migrations: %w", err)
	}
	return &Store{db: sqldb, q: sqlc.New(sqldb)}, nil
}
