package appointment

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/booking"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type NotificationService struct {
	db          *storage.Postgres
	bookingSvc  *booking.Service
	lineService *line.Service
	messageRepo *message.Repository
	hub         *realtime.Hub
}

func NewNotificationService(
	db *storage.Postgres,
	bookingSvc *booking.Service,
	lineService *line.Service,
	messageRepo *message.Repository,
	hub *realtime.Hub,
) *NotificationService {
	return &NotificationService{
		db:          db,
		bookingSvc:  bookingSvc,
		lineService: lineService,
		messageRepo: messageRepo,
		hub:         hub,
	}
}

// CreateCalendarEvent creates a Google Calendar event for the appointment
func (ns *NotificationService) CreateCalendarEvent(tenantID string, a *Appointment) {
	if ns.bookingSvc == nil {
		return
	}

	b := &booking.Booking{
		TenantID:    tenantID,
		Title:       buildAppointmentTitle(a),
		Description: buildAppointmentDescription(a),
		StartTime:   a.StartTime,
		EndTime:     a.EndTime,
	}

	eventID, err := ns.bookingSvc.CreateGoogleEvent(tenantID, b)
	if err != nil {
		log.Printf("[Appointment] Failed to create Google Calendar event: %v", err)
		return
	}

	// Store google_event_id in appointments table
	ns.db.DB.Exec(`UPDATE appointments SET google_event_id = $1 WHERE id = $2`, eventID, a.ID)
	log.Printf("[Appointment] Created Google Calendar event %s for appointment %s", eventID, a.ID)
}

// SendLineFlexConfirmation sends a LINE Flex Message asking patient to confirm/reject
func (ns *NotificationService) SendLineFlexConfirmation(tenantID string, a *Appointment) {
	if ns.lineService == nil {
		return
	}

	var customerID, conversationID, lineAccountID string

	// Try 1: If conversationId is set (e.g. booking from chat), use it directly
	if a.ConversationID != "" {
		row := ns.db.DB.QueryRow(`
			SELECT customer_id, id::text, COALESCE(line_account_id::text, '')
			FROM conversations
			WHERE id = $1 AND tenant_id = $2 AND line_account_id IS NOT NULL
		`, a.ConversationID, tenantID)
		if err := row.Scan(&customerID, &conversationID, &lineAccountID); err != nil {
			log.Printf("[Appointment] Conversation %s is not a LINE conversation: %v", a.ConversationID, err)
		}
	}

	// Try 2: If no LINE conversation found via conversationId, try via patientId
	if lineAccountID == "" && a.PatientID != "" {
		row := ns.db.DB.QueryRow(`
			SELECT c.customer_id, c.id::text, c.line_account_id::text
			FROM patient_conversations pc
			JOIN conversations c ON pc.conversation_id = c.id
			WHERE pc.patient_id = $1 AND c.line_account_id IS NOT NULL
			LIMIT 1
		`, a.PatientID)
		if err := row.Scan(&customerID, &conversationID, &lineAccountID); err != nil {
			log.Printf("[Appointment] No LINE conversation found for patient %s: %v", a.PatientID, err)
		}
	}

	// If still no LINE conversation found, give up
	if lineAccountID == "" || customerID == "" {
		log.Printf("[Appointment] No LINE conversation found for appointment %s (conversationId=%s, patientId=%s)", a.ID, a.ConversationID, a.PatientID)
		return
	}

	account, err := ns.lineService.GetByIDWithSecret(lineAccountID)
	if err != nil {
		log.Printf("[Appointment] Failed to get LINE account %s: %v", lineAccountID, err)
		return
	}

	flexContents := buildAppointmentFlexMessage(a)
	client := line.NewClient(account.AccessToken)
	if err := client.PushFlexMessage(customerID, "แจ้งนัดหมายใหม่", flexContents); err != nil {
		log.Printf("[Appointment] Failed to send LINE Flex Message: %v", err)
		return
	}

	// Save message to DB
	msgText := fmt.Sprintf("[นัดหมาย] %s", buildAppointmentTitle(a))
	msgID := uuid.New().String()
	dbMsg := &message.Message{
		ID:             msgID,
		ConversationID: conversationID,
		Content:        msgText,
		Sender:         "agent",
		Status:         "sent",
		Timestamp:      time.Now(),
	}
	if err := ns.messageRepo.Create(dbMsg); err != nil {
		log.Printf("[Appointment] Failed to save flex message: %v", err)
	}

	// Broadcast to WebSocket
	if ns.hub != nil {
		ns.hub.BroadcastToTenant(tenantID, realtime.Message{
			Type: "new_message",
			Payload: map[string]interface{}{
				"conversationId": conversationID,
				"message":        dbMsg,
			},
		})
	}

	log.Printf("[Appointment] Sent LINE Flex confirmation for appointment %s to patient %s", a.ID, a.PatientID)
}

func buildAppointmentTitle(a *Appointment) string {
	title := "นัดหมายคลินิก"
	if a.PatientName != "" {
		title = fmt.Sprintf("นัดหมาย: %s", a.PatientName)
	}
	return title
}

func buildAppointmentDescription(a *Appointment) string {
	desc := ""
	if a.PatientName != "" {
		desc += fmt.Sprintf("คนไข้: %s\n", a.PatientName)
	}
	if a.DoctorName != "" {
		desc += fmt.Sprintf("แพทย์: %s\n", a.DoctorName)
	}
	if a.ServiceName != "" {
		desc += fmt.Sprintf("บริการ: %s\n", a.ServiceName)
	}
	if a.Room != "" {
		desc += fmt.Sprintf("ห้องตรวจ: %s\n", a.Room)
	}
	if a.Notes != "" {
		desc += fmt.Sprintf("หมายเหตุ: %s", a.Notes)
	}
	return desc
}

func buildAppointmentFlexMessage(a *Appointment) map[string]interface{} {
	loc, _ := time.LoadLocation("Asia/Bangkok")
	startLocal := a.StartTime.In(loc)
	endLocal := a.EndTime.In(loc)

	dateStr := startLocal.Format("02/01/2006")
	timeStr := fmt.Sprintf("%s - %s น.", startLocal.Format("15:04"), endLocal.Format("15:04"))

	bodyContents := []interface{}{
		map[string]interface{}{
			"type":   "text",
			"text":   "📅 นัดหมายใหม่",
			"weight": "bold",
			"size":   "xl",
			"color":  "#1DB446",
		},
		map[string]interface{}{
			"type":     "box",
			"layout":   "vertical",
			"margin":   "lg",
			"spacing":  "sm",
			"contents": buildInfoRows(dateStr, timeStr, a),
		},
	}

	footerContents := []interface{}{
		map[string]interface{}{
			"type":   "button",
			"style":  "primary",
			"color":  "#1DB446",
			"height": "sm",
			"action": map[string]interface{}{
				"type":  "message",
				"label": "✅ ยืนยันนัดหมาย",
				"text":  fmt.Sprintf("ยืนยันนัดหมาย:%s", a.ID),
			},
		},
		map[string]interface{}{
			"type":   "button",
			"style":  "secondary",
			"height": "sm",
			"margin": "sm",
			"action": map[string]interface{}{
				"type":  "message",
				"label": "❌ ปฏิเสธนัดหมาย",
				"text":  fmt.Sprintf("ปฏิเสธนัดหมาย:%s", a.ID),
			},
		},
	}

	return map[string]interface{}{
		"type": "bubble",
		"body": map[string]interface{}{
			"type":     "box",
			"layout":   "vertical",
			"contents": bodyContents,
		},
		"footer": map[string]interface{}{
			"type":     "box",
			"layout":   "vertical",
			"spacing":  "sm",
			"contents": footerContents,
			"flex":     0,
		},
	}
}

func buildInfoRows(dateStr, timeStr string, a *Appointment) []interface{} {
	rows := []interface{}{
		infoRow("📅 วันที่", dateStr),
		infoRow("🕐 เวลา", timeStr),
	}
	if a.DoctorName != "" {
		rows = append(rows, infoRow("👨‍⚕️ แพทย์", a.DoctorName))
	}
	if a.ServiceName != "" {
		rows = append(rows, infoRow("💊 บริการ", a.ServiceName))
	}
	if a.Room != "" {
		rows = append(rows, infoRow("🏥 ห้องตรวจ", a.Room))
	}
	if a.Notes != "" {
		rows = append(rows, infoRow("📝 หมายเหตุ", a.Notes))
	}
	return rows
}

func infoRow(label, value string) map[string]interface{} {
	return map[string]interface{}{
		"type":   "box",
		"layout": "horizontal",
		"contents": []interface{}{
			map[string]interface{}{
				"type":  "text",
				"text":  label,
				"size":  "sm",
				"color": "#555555",
				"flex":  3,
			},
			map[string]interface{}{
				"type":  "text",
				"text":  value,
				"size":  "sm",
				"color": "#111111",
				"flex":  5,
				"wrap":  true,
			},
		},
	}
}
