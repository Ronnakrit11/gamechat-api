package broadcast

import "time"

type BroadcastRequest struct {
	TagID string `json:"tagId"`

	// LineAccountID is kept for backward compatibility with the existing LINE
	// broadcast flow. ChannelType/ChannelID drive facebook/whatsapp/telegram
	// broadcasts; when ChannelType is "" or "line", LineAccountID is used instead.
	LineAccountID string `json:"lineAccountId"`
	ChannelType   string `json:"channelType"` // "line" | "facebook" | "whatsapp" | "telegram"
	ChannelID     string `json:"channelId"`

	Message     string `json:"message"`
	ImageURL    string `json:"imageUrl,omitempty"`
	MessageType string `json:"messageType,omitempty"` // "text", "flex" (LINE-only), or "template" (Facebook-only)
	FlexJSON    string `json:"flexJson,omitempty"`    // JSON string for flex message

	// Template fields, used when MessageType is "template" (Facebook generic
	// template card: image + title + optional subtitle + optional button).
	TemplateTitle      string `json:"templateTitle,omitempty"`
	TemplateSubtitle   string `json:"templateSubtitle,omitempty"`
	TemplateButtonText string `json:"templateButtonText,omitempty"`
	TemplateButtonURL  string `json:"templateButtonUrl,omitempty"`
}

type BroadcastResult struct {
	TotalUsers   int `json:"totalUsers"`
	SuccessCount int `json:"successCount"`
	FailedCount  int `json:"failedCount"`
	// OutsideWindowCount counts tagged users skipped because they fall outside
	// Facebook Messenger's 24-hour messaging window. Always 0 for other channels.
	OutsideWindowCount int       `json:"outsideWindowCount,omitempty"`
	SentAt             time.Time `json:"sentAt"`
}

type BroadcastHistory struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	LineAccountID   string    `json:"lineAccountId,omitempty"`
	LineAccountName string    `json:"lineAccountName,omitempty"`
	ChannelType     string    `json:"channelType"`
	ChannelID       string    `json:"channelId"`
	ChannelName     string    `json:"channelName,omitempty"`
	TagID           string    `json:"tagId"`
	TagName         string    `json:"tagName,omitempty"`
	TagColor        string    `json:"tagColor,omitempty"`
	Message         string    `json:"message,omitempty"`
	MessageType     string    `json:"messageType"`
	FlexJSON        string    `json:"flexJson,omitempty"`
	ImageURL        string    `json:"imageUrl,omitempty"`
	TotalUsers      int       `json:"totalUsers"`
	SuccessCount    int       `json:"successCount"`
	FailedCount     int       `json:"failedCount"`
	CreatedAt       time.Time `json:"createdAt"`
}

// AudienceMember previews one broadcast recipient before sending, so the UI
// can show who is currently reachable (relevant for Facebook's 24-hour window).
type AudienceMember struct {
	ConversationID        string     `json:"conversationId"`
	CustomerName          string     `json:"customerName"`
	LastCustomerMessageAt *time.Time `json:"lastCustomerMessageAt,omitempty"`
	Eligible              bool       `json:"eligible"`
	HoursSinceLastMessage *float64   `json:"hoursSinceLastMessage,omitempty"`
}

type LineAccountQuota struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	QuotaType  string `json:"quotaType"`  // "none", "limited", "limited_extra"
	TotalQuota int64  `json:"totalQuota"` // Total quota for the month (-1 if unlimited)
	UsedQuota  int64  `json:"usedQuota"`  // Number of messages sent this month
	Remaining  int64  `json:"remaining"`  // Remaining quota
}
