package app

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/dirodriguezm/xmatch/service/internal/config"
)

func LightcurveIndexerDatabase(cfg config.Config) (*sql.DB, error) {
	conn := cfg.LightcurveIndexer.Database.Url
	if !strings.Contains(conn, "?") {
		conn += "?_journal_mode=WAL&_sync=NORMAL&_busy_timeout=5000"
	}
	db, err := sql.Open("sqlite3", conn)
	if err != nil {
		return nil, fmt.Errorf("could not create sqlite connection: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	_, err = db.Exec("select 'test conn'")
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}
	return db, nil
}
