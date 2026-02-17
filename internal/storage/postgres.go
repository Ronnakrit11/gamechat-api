package storage

import (
	"database/sql"
	"strings"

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

	// Set connection pool settings - keep low for serverless
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)

	return &Postgres{DB: db}, nil
}

func (p *Postgres) Close() error {
	return p.DB.Close()
}
