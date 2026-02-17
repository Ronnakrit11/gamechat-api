package instagram

import "time"

type InstagramAccount struct {
	ID                 string    `json:"id"`
	TenantID           string    `json:"tenantId"`
	UserID             string    `json:"userId"`
	Name               string    `json:"name"`
	InstagramAccountID string    `json:"instagramAccountId"`
	Username           string    `json:"username"`
	AccessToken        string    `json:"accessToken,omitempty"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type Conversation struct {
	ID                 string    `json:"id"`
	TenantID           string    `json:"tenantId"`
	InstagramAccountID string    `json:"instagramAccountId"`
	CustomerID         string    `json:"customerId"`
	CustomerName       string    `json:"customerName"`
	CustomerAvatar     string    `json:"customerAvatar,omitempty"`
	Platform           string    `json:"platform"`
	Status             string    `json:"status"`
	LastMessage        string    `json:"lastMessage,omitempty"`
	LastMessageAt      time.Time `json:"lastMessageAt,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	Sender         string    `json:"sender"`
	Content        string    `json:"content"`
	ImageURL       string    `json:"imageUrl,omitempty"`
	Timestamp      time.Time `json:"timestamp"`
	Status         string    `json:"status"`
}
