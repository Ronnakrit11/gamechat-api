package telegram

import "time"

type TelegramAccount struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	OwnerUserID string    `json:"ownerUserId"`
	Name        string    `json:"name"`
	Phone       string    `json:"phone"`
	UserID      int64     `json:"userId"`
	Username    string    `json:"username"`
	FirstName   string    `json:"firstName"`
	LastName    string    `json:"lastName"`
	SessionData []byte    `json:"-"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type PhoneCodeHash struct {
	Phone    string `json:"phone"`
	CodeHash string `json:"codeHash"`
}

type Conversation struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenantId"`
	TelegramAccountID string    `json:"telegramAccountId"`
	CustomerID        string    `json:"customerId"`
	CustomerName      string    `json:"customerName"`
	CustomerAvatar    string    `json:"customerAvatar,omitempty"`
	ChatID            int64     `json:"chatId"`
	LastMessage       string    `json:"lastMessage,omitempty"`
	LastMessageAt     time.Time `json:"lastMessageAt,omitempty"`
	UnreadCount       int       `json:"unreadCount"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	Content        string    `json:"content"`
	ImageURL       string    `json:"imageUrl,omitempty"`
	Sender         string    `json:"sender"`
	Status         string    `json:"status"`
	Timestamp      time.Time `json:"timestamp"`
}
