package broadcast

import "time"

type BroadcastRequest struct {
	TagID         string `json:"tagId"`
	LineAccountID string `json:"lineAccountId"`
	Message       string `json:"message"`
	ImageURL      string `json:"imageUrl,omitempty"`
	MessageType   string `json:"messageType,omitempty"` // "text" or "flex"
	FlexJSON      string `json:"flexJson,omitempty"`    // JSON string for flex message
}

type BroadcastResult struct {
	TotalUsers   int       `json:"totalUsers"`
	SuccessCount int       `json:"successCount"`
	FailedCount  int       `json:"failedCount"`
	SentAt       time.Time `json:"sentAt"`
}

type BroadcastHistory struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	LineAccountID   string    `json:"lineAccountId"`
	LineAccountName string    `json:"lineAccountName,omitempty"`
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

type LineAccountQuota struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	QuotaType  string `json:"quotaType"`  // "none", "limited", "limited_extra"
	TotalQuota int64  `json:"totalQuota"` // Total quota for the month (-1 if unlimited)
	UsedQuota  int64  `json:"usedQuota"`  // Number of messages sent this month
	Remaining  int64  `json:"remaining"`  // Remaining quota
}
