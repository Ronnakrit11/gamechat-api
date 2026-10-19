package coursebundle

import "time"

type CourseBundle struct {
	ID            string             `json:"id"`
	TenantID      string             `json:"tenantId"`
	Name          string             `json:"name"`
	Description   string             `json:"description"`
	OriginalPrice float64            `json:"originalPrice"`
	SellingPrice  float64            `json:"sellingPrice"`
	TotalSessions int                `json:"totalSessions"`
	ValidityDays  int                `json:"validityDays"`
	IsActive      bool               `json:"isActive"`
	Items         []CourseBundleItem `json:"items,omitempty"`
	CreatedAt     time.Time          `json:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt"`
}

type CourseBundleItem struct {
	ID                  string  `json:"id"`
	BundleID            string  `json:"bundleId"`
	ServiceID           string  `json:"serviceId"`
	ServiceName         string  `json:"serviceName,omitempty"`
	Sessions            int     `json:"sessions"`
	DoctorFeePerSession float64 `json:"doctorFeePerSession"`
	DoctorFeeType       string  `json:"doctorFeeType"`
	SortOrder           int     `json:"sortOrder"`
}

type CoursePurchase struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenantId"`
	BundleID          string     `json:"bundleId"`
	BundleName        string     `json:"bundleName,omitempty"`
	PatientID         string     `json:"patientId"`
	PatientName       string     `json:"patientName,omitempty"`
	PurchaseNumber    string     `json:"purchaseNumber"`
	PricePaid         float64    `json:"pricePaid"`
	TotalSessions     int        `json:"totalSessions"`
	UsedSessions      int        `json:"usedSessions"`
	RemainingSessions int        `json:"remainingSessions"`
	Status            string     `json:"status"`
	PurchasedAt       time.Time  `json:"purchasedAt"`
	ExpiresAt         *time.Time `json:"expiresAt"`
	Notes             string     `json:"notes"`
	CreatedBy         string     `json:"createdBy"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
	// Request-only: how the customer paid for this course (recorded to the ERP ledger).
	PaymentMethod string `json:"paymentMethod,omitempty"`
	BankAccountID string `json:"bankAccountId,omitempty"`
	Channel       string `json:"channel,omitempty"`
	SlipURL       string `json:"slipUrl,omitempty"`
}

type CourseUsageLog struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenantId"`
	PurchaseID   string    `json:"purchaseId"`
	BundleItemID string    `json:"bundleItemId"`
	ServiceID    string    `json:"serviceId"`
	ServiceName  string    `json:"serviceName"`
	DoctorID     string    `json:"doctorId"`
	DoctorName   string    `json:"doctorName"`
	PatientID    string    `json:"patientId"`
	PatientName  string    `json:"patientName,omitempty"`
	DoctorFee    float64   `json:"doctorFee"`
	FeeStatus    string    `json:"feeStatus"`
	Notes        string    `json:"notes"`
	UsedAt       time.Time `json:"usedAt"`
	CreatedBy    string    `json:"createdBy"`
	CreatedAt    time.Time `json:"createdAt"`
}

type DoctorFeeSummary struct {
	DoctorID     string  `json:"doctorId"`
	DoctorName   string  `json:"doctorName"`
	TotalFee     float64 `json:"totalFee"`
	PendingFee   float64 `json:"pendingFee"`
	PaidFee      float64 `json:"paidFee"`
	TotalSession int     `json:"totalSession"`
}

// DoctorFeeDetail is one earned doctor fee: a course session used, or a completed OPD visit.
type DoctorFeeDetail struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"` // "course" | "visit"
	Date        time.Time `json:"date"`
	PatientName string    `json:"patientName"`
	ServiceName string    `json:"serviceName"`
	DoctorID    string    `json:"doctorId"`
	DoctorName  string    `json:"doctorName"`
	Fee         float64   `json:"fee"`
	FeeStatus   string    `json:"feeStatus"`
	Notes       string    `json:"notes"`
	CreatedBy   string    `json:"createdBy"`
}
