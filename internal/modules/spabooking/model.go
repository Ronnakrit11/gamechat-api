package spabooking

import "time"

type SpaBooking struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenantId"`
	BranchID       string    `json:"branchId"`
	CustomerName   string    `json:"customerName"`
	CustomerPhone  string    `json:"customerPhone"`
	ConversationID string    `json:"conversationId"`
	ServiceID      string    `json:"serviceId"`
	TherapistID    string    `json:"therapistId"`
	RoomID         string    `json:"roomId"`
	BookingDate    string    `json:"bookingDate"`
	StartTime      time.Time `json:"startTime"`
	EndTime        time.Time `json:"endTime"`
	Status         string    `json:"status"`
	Notes          string    `json:"notes"`
	IsWalkin       bool      `json:"isWalkin"`
	QueueNumber    int       `json:"queueNumber"`
	GoogleEventID  string    `json:"googleEventId,omitempty"`
	ServiceName    string    `json:"serviceName,omitempty"`
	TherapistName  string    `json:"therapistName,omitempty"`
	RoomName       string    `json:"roomName,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}
