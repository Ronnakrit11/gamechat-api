package therapist

import "time"

type Therapist struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	BranchID    string    `json:"branchId"`
	Name        string    `json:"name"`
	Nickname    string    `json:"nickname"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	AvatarURL   string    `json:"avatarUrl"`
	Specialties []string  `json:"specialties"`
	IsActive    bool      `json:"isActive"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type TherapistSchedule struct {
	ID          string    `json:"id"`
	TherapistID string    `json:"therapistId"`
	DayOfWeek   int       `json:"dayOfWeek"`
	StartTime   string    `json:"startTime"`
	EndTime     string    `json:"endTime"`
	IsAvailable bool      `json:"isAvailable"`
	CreatedAt   time.Time `json:"createdAt"`
}
