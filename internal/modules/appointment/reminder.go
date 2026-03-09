package appointment

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type ReminderService struct {
	db          *storage.Postgres
	lineService *line.Service
	messageRepo *message.Repository
	hub         *realtime.Hub
}

func NewReminderService(db *storage.Postgres, lineService *line.Service, messageRepo *message.Repository, hub *realtime.Hub) *ReminderService {
	return &ReminderService{
		db:          db,
		lineService: lineService,
		messageRepo: messageRepo,
		hub:         hub,
	}
}

type PendingReminder struct {
	AppointmentID  string
	TenantID       string
	PatientName    string
	DoctorName     string
	ServiceName    string
	StartTime      time.Time
	Room           string
	ConversationID string
	LineAccountID  string
	CustomerID     string
}

// ProcessReminders checks for upcoming appointments and sends reminders via chat
// Called every minute from the background worker
func (rs *ReminderService) ProcessReminders() {
	now := time.Now()

	// Send reminders for appointments 1 day ahead (between 23h50m and 24h10m from now)
	rs.sendReminders(now, 24*time.Hour-10*time.Minute, 24*time.Hour+10*time.Minute, "พรุ่งนี้")

	// Send reminders for appointments 1 hour ahead (between 50m and 70m from now)
	rs.sendReminders(now, 50*time.Minute, 70*time.Minute, "อีก 1 ชั่วโมง")
}

func (rs *ReminderService) sendReminders(now time.Time, minAhead, maxAhead time.Duration, timeLabel string) {
	fromTime := now.Add(minAhead)
	toTime := now.Add(maxAhead)

	query := `
		SELECT a.id, a.tenant_id,
			COALESCE(p.first_name || ' ' || p.last_name, ''),
			COALESCE(d.name, ''),
			COALESCE(cs.name, ''),
			a.start_time,
			COALESCE(a.room, ''),
			COALESCE(pc.conversation_id::text, ''),
			COALESCE(c.line_account_id::text, ''),
			COALESCE(c.customer_id, '')
		FROM appointments a
		LEFT JOIN patients p ON a.patient_id = p.id
		LEFT JOIN doctors d ON a.doctor_id = d.id
		LEFT JOIN clinic_services cs ON a.service_id = cs.id
		LEFT JOIN patient_conversations pc ON a.patient_id = pc.patient_id
		LEFT JOIN conversations c ON pc.conversation_id = c.id
		WHERE a.status IN ('scheduled', 'confirmed')
		  AND a.start_time >= $1
		  AND a.start_time < $2
		  AND a.reminder_sent_at IS NULL
		  AND pc.conversation_id IS NOT NULL
		  AND c.line_account_id IS NOT NULL
	`

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := rs.db.DB.QueryContext(ctx, query, fromTime, toTime)
	if err != nil {
		log.Printf("[AppointmentReminder] Query error: %v", err)
		return
	}
	defer rows.Close()

	var reminders []*PendingReminder
	for rows.Next() {
		r := &PendingReminder{}
		if err := rows.Scan(
			&r.AppointmentID, &r.TenantID,
			&r.PatientName, &r.DoctorName, &r.ServiceName,
			&r.StartTime, &r.Room,
			&r.ConversationID, &r.LineAccountID, &r.CustomerID,
		); err != nil {
			log.Printf("[AppointmentReminder] Scan error: %v", err)
			continue
		}
		reminders = append(reminders, r)
	}

	if len(reminders) == 0 {
		return
	}

	log.Printf("[AppointmentReminder] Sending %d reminders (%s)", len(reminders), timeLabel)

	for _, r := range reminders {
		if r.ConversationID == "" || r.LineAccountID == "" || r.CustomerID == "" {
			continue
		}

		// Build reminder message
		msg := rs.buildReminderMessage(r, timeLabel)

		// Send via LINE
		account, err := rs.lineService.GetByIDWithSecret(r.LineAccountID)
		if err != nil {
			log.Printf("[AppointmentReminder] Failed to get LINE account %s: %v", r.LineAccountID, err)
			continue
		}

		client := line.NewClient(account.AccessToken)
		if err := client.PushMessage(r.CustomerID, msg); err != nil {
			log.Printf("[AppointmentReminder] Failed to send to %s: %v", r.CustomerID, err)
			continue
		}

		// Save message to DB
		msgID := uuid.New().String()
		dbMsg := &message.Message{
			ID:             msgID,
			ConversationID: r.ConversationID,
			Content:        msg,
			Sender:         "agent",
			Status:         "sent",
			Timestamp:      time.Now(),
		}
		if err := rs.messageRepo.Create(dbMsg); err != nil {
			log.Printf("[AppointmentReminder] Failed to save message: %v", err)
		}

		// Broadcast to WebSocket
		rs.hub.BroadcastToTenant(r.TenantID, realtime.Message{
			Type: "new_message",
			Payload: map[string]interface{}{
				"conversationId": r.ConversationID,
				"message":        dbMsg,
			},
		})

		// Mark reminder as sent
		rs.db.DB.Exec(`UPDATE appointments SET reminder_sent_at = $1 WHERE id = $2`, time.Now(), r.AppointmentID)

		log.Printf("[AppointmentReminder] Sent reminder for appointment %s to %s", r.AppointmentID, r.PatientName)
	}
}

func (rs *ReminderService) buildReminderMessage(r *PendingReminder, timeLabel string) string {
	timeStr := r.StartTime.Format("15:04")
	dateStr := r.StartTime.Format("02/01/2006")

	msg := fmt.Sprintf("🔔 แจ้งเตือนนัดหมาย (%s)\n\n", timeLabel)
	msg += fmt.Sprintf("📅 วันที่: %s\n", dateStr)
	msg += fmt.Sprintf("🕐 เวลา: %s น.\n", timeStr)

	if r.PatientName != "" {
		msg += fmt.Sprintf("👤 คนไข้: %s\n", r.PatientName)
	}
	if r.DoctorName != "" {
		msg += fmt.Sprintf("👨‍⚕️ แพทย์: %s\n", r.DoctorName)
	}
	if r.ServiceName != "" {
		msg += fmt.Sprintf("💊 บริการ: %s\n", r.ServiceName)
	}
	if r.Room != "" {
		msg += fmt.Sprintf("🏥 ห้อง: %s\n", r.Room)
	}

	msg += "\nกรุณามาตรงเวลานะคะ 🙏"

	return msg
}
