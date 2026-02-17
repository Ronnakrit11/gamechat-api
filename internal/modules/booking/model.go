package booking

import "time"

type GoogleCalendarToken struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenantId"`
	GoogleEmail  string    `json:"googleEmail"`
	AccessToken  string    `json:"-"`
	RefreshToken string    `json:"-"`
	TokenExpiry  time.Time `json:"tokenExpiry"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Booking struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	ConversationID  string    `json:"conversationId,omitempty"`
	GoogleEventID   string    `json:"googleEventId,omitempty"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	CustomerName    string    `json:"customerName"`
	CustomerPhone   string    `json:"customerPhone"`
	StartTime       time.Time `json:"startTime"`
	EndTime         time.Time `json:"endTime"`
	ChannelType     string    `json:"channelType"`
	ChannelName     string    `json:"channelName"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type CalendarEvent struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"startTime"`
	EndTime     time.Time `json:"endTime"`
	IsBooking   bool      `json:"isBooking"`
	Status      string    `json:"status"`
}

type FreeSlot struct {
	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`
}
