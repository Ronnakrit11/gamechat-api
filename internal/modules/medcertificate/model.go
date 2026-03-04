package medcertificate

import "time"

type MedicalCertificate struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenantId"`
	PatientID         string    `json:"patientId"`
	DoctorID          string    `json:"doctorId"`
	VisitID           string    `json:"visitId"`
	CertificateNumber string    `json:"certificateNumber"`
	PatientName       string    `json:"patientName"`
	PatientIDCard     string    `json:"patientIdCard"`
	PatientDOB        string    `json:"patientDob"`
	PatientAge        int       `json:"patientAge"`
	PatientGender     string    `json:"patientGender"`
	PatientPhone      string    `json:"patientPhone"`
	DoctorName        string    `json:"doctorName"`
	DoctorLicenseNo   string    `json:"doctorLicenseNo"`
	Diagnosis         string    `json:"diagnosis"`
	DoctorOpinion     string    `json:"doctorOpinion"`
	ChiefComplaint    string    `json:"chiefComplaint"`
	CanWork           bool      `json:"canWork"`
	RestDays          int       `json:"restDays"`
	RestStartDate     string    `json:"restStartDate"`
	RestEndDate       string    `json:"restEndDate"`
	OtherAdvice       string    `json:"otherAdvice"`
	Purpose           string    `json:"purpose"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}
