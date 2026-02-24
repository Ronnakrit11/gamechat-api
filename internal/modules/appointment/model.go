package appointment

import "time"

type Appointment struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenantId"`
	ClinicID        string    `json:"clinicId"`
	PatientID       string    `json:"patientId"`
	DoctorID        string    `json:"doctorId"`
	ServiceID       string    `json:"serviceId"`
	ConversationID  string    `json:"conversationId"`
	BookingID       string    `json:"bookingId"`
	AppointmentDate string    `json:"appointmentDate"`
	StartTime       time.Time `json:"startTime"`
	EndTime         time.Time `json:"endTime"`
	Room            string    `json:"room"`
	Status          string    `json:"status"`
	Notes           string    `json:"notes"`
	IsWalkin        bool      `json:"isWalkin"`
	QueueNumber     int       `json:"queueNumber"`
	PatientName     string    `json:"patientName,omitempty"`
	DoctorName      string    `json:"doctorName,omitempty"`
	ServiceName     string    `json:"serviceName,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
