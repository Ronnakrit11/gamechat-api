package ttm

import "time"

// ==================== TTM Records (เวชระเบียนแพทย์แผนไทย) ====================

type TTMRecord struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	PatientID       string    `json:"patientId"`
	RecordNumber    string    `json:"recordNumber"`
	VisitDate       string    `json:"visitDate"`
	ChiefComplaint  string    `json:"chiefComplaint"`
	PresentIllness  string    `json:"presentIllness"`
	TTMHistory      string    `json:"ttmHistory"` // JSONB stored as raw JSON string
	DominantElement string    `json:"dominantElement"`
	TTMSymptoms     string    `json:"ttmSymptoms"`
	Diagnosis       string    `json:"diagnosis"`
	DiseaseGroup    string    `json:"diseaseGroup"`
	SoapSubjective  string    `json:"soapSubjective"`
	SoapObjective   string    `json:"soapObjective"`
	SoapAssessment  string    `json:"soapAssessment"`
	SoapPlan        string    `json:"soapPlan"`
	Status          string    `json:"status"`
	Notes           string    `json:"notes"`
	CreatedBy       string    `json:"createdBy"`
	PatientName     string    `json:"patientName,omitempty"`
	Images          []TTMRecordImage `json:"images,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type TTMRecordImage struct {
	ID        string    `json:"id"`
	RecordID  string    `json:"recordId"`
	ImageURL  string    `json:"imageUrl"`
	Caption   string    `json:"caption"`
	SortOrder int       `json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
}

// ==================== Treatment Types & Treatments (การรักษา) ====================

type TTMTreatmentType struct {
	ID                 string    `json:"id"`
	TenantID           string    `json:"tenantId"`
	Name               string    `json:"name"`
	Category           string    `json:"category"` // thai | chinese
	DefaultDurationMin int       `json:"defaultDurationMin"`
	Price              float64   `json:"price"`
	IsActive           bool      `json:"isActive"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type TTMTreatment struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	RecordID        string    `json:"recordId"`
	PatientID       string    `json:"patientId"`
	TreatmentTypeID string    `json:"treatmentTypeId"`
	TreatmentName   string    `json:"treatmentName,omitempty"`
	DurationMin     int       `json:"durationMin"`
	Positions       string    `json:"positions"` // JSONB array of position strings
	TherapistID     string    `json:"therapistId"`
	TherapistName   string    `json:"therapistName,omitempty"`
	Notes           string    `json:"notes"`
	TreatedAt       time.Time `json:"treatedAt"`
	PatientName     string    `json:"patientName,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// ==================== Herbs & Formulas (สูตรยาสมุนไพร) ====================

type TTMHerb struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenantId"`
	Name       string     `json:"name"`
	ThaiName   string     `json:"thaiName"`
	Properties string     `json:"properties"`
	Unit       string     `json:"unit"`
	Stock      int        `json:"stock"`
	MinStock   int        `json:"minStock"`
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	IsActive   bool       `json:"isActive"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

type TTMFormula struct {
	ID              string           `json:"id"`
	TenantID        string           `json:"tenantId"`
	Name            string           `json:"name"`
	FormulaType     string           `json:"formulaType"` // standard | clinic
	Indication      string           `json:"indication"`
	UsageInstruction string         `json:"usageInstruction"`
	IsActive        bool             `json:"isActive"`
	Items           []TTMFormulaItem `json:"items,omitempty"`
	CreatedAt       time.Time        `json:"createdAt"`
	UpdatedAt       time.Time        `json:"updatedAt"`
}

type TTMFormulaItem struct {
	ID        string  `json:"id"`
	FormulaID string  `json:"formulaId"`
	HerbID    string  `json:"herbId"`
	HerbName  string  `json:"herbName,omitempty"`
	Amount    float64 `json:"amount"`
	Unit      string  `json:"unit"`
}

// ==================== Prescriptions (การจ่ายยา) ====================

type TTMPrescription struct {
	ID          string                 `json:"id"`
	TenantID    string                 `json:"tenantId"`
	RecordID    string                 `json:"recordId"`
	PatientID   string                 `json:"patientId"`
	DoctorID    string                 `json:"doctorId"`
	Status      string                 `json:"status"`
	Notes       string                 `json:"notes"`
	Items       []TTMPrescriptionItem  `json:"items,omitempty"`
	PatientName string                 `json:"patientName,omitempty"`
	CreatedAt   time.Time              `json:"createdAt"`
	UpdatedAt   time.Time              `json:"updatedAt"`
}

type TTMPrescriptionItem struct {
	ID               string  `json:"id"`
	PrescriptionID   string  `json:"prescriptionId"`
	FormulaID        string  `json:"formulaId"`
	FormulaName      string  `json:"formulaName,omitempty"`
	HerbID           string  `json:"herbId"`
	HerbName         string  `json:"herbName,omitempty"`
	Amount           float64 `json:"amount"`
	AdjustedAmount   float64 `json:"adjustedAmount"`
	Unit             string  `json:"unit"`
	UsageInstruction string  `json:"usageInstruction"`
}

// ==================== Packages (แพ็กเกจการรักษา) ====================

type TTMPackage struct {
	ID            string             `json:"id"`
	TenantID      string             `json:"tenantId"`
	Name          string             `json:"name"`
	Description   string             `json:"description"`
	OriginalPrice float64            `json:"originalPrice"`
	SellingPrice  float64            `json:"sellingPrice"`
	TotalSessions int                `json:"totalSessions"`
	ValidityDays  int                `json:"validityDays"`
	IsActive      bool               `json:"isActive"`
	Items         []TTMPackageItem   `json:"items,omitempty"`
	CreatedAt     time.Time          `json:"createdAt"`
	UpdatedAt     time.Time          `json:"updatedAt"`
}

type TTMPackageItem struct {
	ID              string `json:"id"`
	PackageID       string `json:"packageId"`
	TreatmentTypeID string `json:"treatmentTypeId"`
	TreatmentName   string `json:"treatmentName,omitempty"`
	Sessions        int    `json:"sessions"`
	SortOrder       int    `json:"sortOrder"`
}

type TTMPackagePurchase struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenantId"`
	PackageID         string     `json:"packageId"`
	PackageName       string     `json:"packageName,omitempty"`
	PatientID         string     `json:"patientId"`
	PatientName       string     `json:"patientName,omitempty"`
	PurchaseNumber    string     `json:"purchaseNumber"`
	PricePaid         float64    `json:"pricePaid"`
	TotalSessions     int        `json:"totalSessions"`
	UsedSessions      int        `json:"usedSessions"`
	RemainingSessions int        `json:"remainingSessions"`
	Status            string     `json:"status"`
	PurchasedAt       time.Time  `json:"purchasedAt"`
	ExpiresAt         *time.Time `json:"expiresAt,omitempty"`
	Notes             string     `json:"notes"`
	CreatedBy         string     `json:"createdBy"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

type TTMPackageUsageLog struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	PurchaseID      string    `json:"purchaseId"`
	PackageItemID   string    `json:"packageItemId"`
	TreatmentTypeID string    `json:"treatmentTypeId"`
	TreatmentName   string    `json:"treatmentName"`
	TherapistID     string    `json:"therapistId"`
	PatientID       string    `json:"patientId"`
	PatientName     string    `json:"patientName,omitempty"`
	Notes           string    `json:"notes"`
	UsedAt          time.Time `json:"usedAt"`
	CreatedBy       string    `json:"createdBy"`
	CreatedAt       time.Time `json:"createdAt"`
}

// ==================== Appointments (นัดหมาย) ====================

type TTMAppointment struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenantId"`
	PatientID           string    `json:"patientId"`
	AppointmentType     string    `json:"appointmentType"` // massage | followup | medicine_pickup | course
	AppointmentDate     string    `json:"appointmentDate"`
	StartTime           string    `json:"startTime"`
	EndTime             string    `json:"endTime"`
	PackagePurchaseID   string    `json:"packagePurchaseId"`
	TherapistID         string    `json:"therapistId"`
	Status              string    `json:"status"`
	Notes               string    `json:"notes"`
	PatientName         string    `json:"patientName,omitempty"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

// ==================== Assessments (แบบประเมิน) ====================

type TTMAssessment struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	PatientID   string    `json:"patientId"`
	RecordID    string    `json:"recordId"`
	TreatmentID string    `json:"treatmentId"`
	Phase       string    `json:"phase"` // pre | post
	PainScore   int       `json:"painScore"`
	ROMData     string    `json:"romData"` // JSONB
	Notes       string    `json:"notes"`
	AssessedAt  time.Time `json:"assessedAt"`
	PatientName string    `json:"patientName,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// AssessmentCompare holds pre/post comparison for a patient/record.
type AssessmentCompare struct {
	Pre  *TTMAssessment `json:"pre"`
	Post *TTMAssessment `json:"post"`
}
