package clinicbooking

import "time"

const (
	ItemService = "service"
	ItemBundle  = "bundle"

	StatusHeld      = "held"      // slot reserved, waiting for the deposit slip
	StatusConfirmed = "confirmed" // deposit verified (or no deposit required)
	StatusCancelled = "cancelled"
	StatusExpired   = "expired"
	StatusConflict  = "paid_conflict" // slip verified after the hold expired and the slot was taken
)

// Settings are per-tenant booking rules and slip verification credentials.
type Settings struct {
	TenantID              string    `json:"tenantId"`
	OpenTime              string    `json:"openTime"`
	CloseTime             string    `json:"closeTime"`
	ClosedWeekdays        []int     `json:"closedWeekdays"`  // 0=Sunday .. 6=Saturday
	SlotStepMinutes       int       `json:"slotStepMinutes"` // 0 = use the item's duration
	AdvanceDays           int       `json:"advanceDays"`
	HoldMinutes           int       `json:"holdMinutes"`
	Slip2GoSecret         string    `json:"slip2goSecret,omitempty"`
	Slip2GoConfigured     bool      `json:"slip2goConfigured"`
	Slip2GoBaseURL        string    `json:"slip2goBaseUrl"`
	ReceiverAccountType   string    `json:"receiverAccountType"`
	ReceiverAccountNumber string    `json:"receiverAccountNumber"`
	PaymentInstructions   string    `json:"paymentInstructions"`
	PromptPayQRURL        string    `json:"promptpayQrUrl"`
	ReceiverAccountName   string    `json:"receiverAccountName"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

// ItemConfig is the owner-defined slot capacity, deposit and duration of a service or bundle.
type ItemConfig struct {
	ItemType        string  `json:"itemType"`
	ItemID          string  `json:"itemId"`
	SlotCapacity    int     `json:"slotCapacity"`
	DepositAmount   float64 `json:"depositAmount"`
	DurationMinutes int     `json:"durationMinutes"`
}

// Item is a bookable service or bundle with its effective booking config.
type Item struct {
	Type            string  `json:"type"`
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Price           float64 `json:"price"`
	DurationMinutes int     `json:"durationMinutes"`
	SlotCapacity    int     `json:"slotCapacity"`
	DepositAmount   float64 `json:"depositAmount"`
}

// Slot is one bookable start time with the number of seats still free.
type Slot struct {
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
	Remaining int       `json:"remaining"`
}

type Reservation struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenantId"`
	ItemType       string     `json:"itemType"`
	ItemID         string     `json:"itemId"`
	ItemName       string     `json:"itemName"`
	ConversationID string     `json:"conversationId"`
	Channel        string     `json:"channel"`
	CustomerName   string     `json:"customerName"`
	CustomerPhone  string     `json:"customerPhone"`
	SlotDate       string     `json:"slotDate"`
	StartTime      time.Time  `json:"startTime"`
	EndTime        time.Time  `json:"endTime"`
	Status         string     `json:"status"`
	DepositAmount  float64    `json:"depositAmount"`
	DepositPaid    bool       `json:"depositPaid"`
	SlipTransRef   string     `json:"slipTransRef,omitempty"`
	SlipAmount     float64    `json:"slipAmount"`
	SlipVerifiedAt *time.Time `json:"slipVerifiedAt,omitempty"`
	HoldExpiresAt  *time.Time `json:"holdExpiresAt,omitempty"`
	AppointmentID  string     `json:"appointmentId,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
}
