package storage

import (
	"database/sql"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type Postgres struct {
	DB *sql.DB
}

func NewPostgres(databaseURL string) (*Postgres, error) {
	// Add binary_parameters=yes for Neon connection pooler compatibility
	if !strings.Contains(databaseURL, "binary_parameters") {
		if strings.Contains(databaseURL, "?") {
			databaseURL += "&binary_parameters=yes"
		} else {
			databaseURL += "?binary_parameters=yes"
		}
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Connection pool settings — sized for multi-channel concurrent workload
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(20)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	return &Postgres{DB: db}, nil
}

func (p *Postgres) Close() error {
	return p.DB.Close()
}
