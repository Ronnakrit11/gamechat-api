package spareview

import "time"

type SpaReview struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenantId"`
	BranchID       string    `json:"branchId"`
	BookingID      string    `json:"bookingId"`
	TherapistID    string    `json:"therapistId"`
	ConversationID string    `json:"conversationId"`
	CustomerName   string    `json:"customerName"`
	Rating         int       `json:"rating"`
	Comment        string    `json:"comment"`
	TherapistName  string    `json:"therapistName,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}
