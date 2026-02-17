package tag

import "time"

type Tag struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ConversationTag struct {
	ConversationID string    `json:"conversationId"`
	TagID          string    `json:"tagId"`
	CreatedAt      time.Time `json:"createdAt"`
}
