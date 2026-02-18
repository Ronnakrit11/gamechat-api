package sparoom

import "time"

type SpaRoom struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	Name      string    `json:"name"`
	RoomType  string    `json:"roomType"`
	Capacity  int       `json:"capacity"`
	Status    string    `json:"status"`
	Notes     string    `json:"notes"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
