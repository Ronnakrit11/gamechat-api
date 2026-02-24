package patient

import "time"

type Patient struct {
	ID                  string     `json:"id"`
	TenantID            string     `json:"tenantId"`
	FirstName           string     `json:"firstName"`
	LastName            string     `json:"lastName"`
	IDCard              string     `json:"idCard"`
	DateOfBirth         *time.Time `json:"dateOfBirth"`
	Gender              string     `json:"gender"`
	BloodType           string     `json:"bloodType"`
	Address             string     `json:"address"`
	Phone               string     `json:"phone"`
	Email               string     `json:"email"`
	Allergies           string     `json:"allergies"`
	ChronicDiseases     string     `json:"chronicDiseases"`
	Notes               string     `json:"notes"`
	HNNumber            string     `json:"hnNumber"`
	EmergencyContact    string     `json:"emergencyContact"`
	EmergencyPhone      string     `json:"emergencyPhone"`
	Occupation          string     `json:"occupation"`
	Nationality         string     `json:"nationality"`
	Religion            string     `json:"religion"`
	MaritalStatus       string     `json:"maritalStatus"`
	PastMedicalHistory  string     `json:"pastMedicalHistory"`
	PastSurgicalHistory string     `json:"pastSurgicalHistory"`
	FamilyHistory       string     `json:"familyHistory"`
	SocialHistory       string     `json:"socialHistory"`
	CurrentMedications  string     `json:"currentMedications"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
}

type PatientConversation struct {
	PatientID      string    `json:"patientId"`
	ConversationID string    `json:"conversationId"`
	CreatedAt      time.Time `json:"createdAt"`
}
