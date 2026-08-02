package publicapi

import (
	"github.com/ronnakrit/chat-api/internal/storage"
)

// Handler holds a direct DB reference so each sub-handler can query
// existing tables without importing every single module's repo.
// This is intentional: the public API is a thin proxy layer.
type Handler struct {
	db *storage.Postgres
}

func NewHandler(db *storage.Postgres) *Handler {
	return &Handler{db: db}
}
