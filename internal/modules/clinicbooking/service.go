package clinicbooking

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/ronnakrit/chat-api/internal/modules/appointment"
)

var bangkok = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return time.FixedZone("ICT", 7*3600)
	}
	return loc
}()

type Service struct {
	repo        *Repository
	appointment *appointment.Service
}

// Bangkok is the clinic timezone used for all slot maths.
var Bangkok = bangkok

func (s *Service) GetReservation(id string) (*Reservation, error) { return s.repo.GetReservation(id) }

func NewService(repo *Repository, appt *appointment.Service) *Service {
	return &Service{repo: repo, appointment: appt}
}

func (s *Service) GetSettings(tenantID string) (*Settings, error) {
	return s.repo.GetSettings(tenantID)
}

// SaveSettings keeps the stored Slip2Go secret when the request leaves it blank.
func (s *Service) SaveSettings(st *Settings) error {
	if _, _, err := parseHM(st.OpenTime); err != nil {
		return fmt.Errorf("เวลาเปิดไม่ถูกต้อง")
	}
	if _, _, err := parseHM(st.CloseTime); err != nil {
		return fmt.Errorf("เวลาปิดไม่ถูกต้อง")
	}
	if st.OpenTime >= st.CloseTime {
		return fmt.Errorf("เวลาปิดต้องมากกว่าเวลาเปิด")
	}
	if st.HoldMinutes < 5 {
		st.HoldMinutes = 5
	}
	if st.AdvanceDays < 1 {
		st.AdvanceDays = 1
	}
	if st.Slip2GoSecret == "" {
		if cur, err := s.repo.GetSettings(st.TenantID); err == nil {
			st.Slip2GoSecret = cur.Slip2GoSecret
		}
	}
	return s.repo.SaveSettings(st)
}

func (s *Service) ListItems(tenantID string) ([]*Item, error) { return s.repo.ListItems(tenantID) }

func (s *Service) SaveItemConfig(tenantID string, c *ItemConfig) error {
	if c.ItemType != ItemService && c.ItemType != ItemBundle {
		return fmt.Errorf("itemType must be service or bundle")
	}
	if c.SlotCapacity < 1 {
		return fmt.Errorf("จำนวนคิวต่อ slot ต้องอย่างน้อย 1")
	}
	if c.DepositAmount < 0 || c.DurationMinutes < 0 {
		return fmt.Errorf("ค่าต้องไม่ติดลบ")
	}
	return s.repo.SaveItemConfig(tenantID, c)
}

func (s *Service) GetItem(tenantID, itemType, itemID string) (*Item, error) {
	return s.repo.GetItem(tenantID, itemType, itemID)
}

func (s *Service) ListReservations(tenantID, from, to string) ([]*Reservation, error) {
	return s.repo.ListReservations(tenantID, from, to)
}

func parseHM(v string) (int, int, error) {
	var h, m int
	if _, err := fmt.Sscanf(v, "%d:%d", &h, &m); err != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, fmt.Errorf("bad time %q", v)
	}
	return h, m, nil
}

// SlotsForDate computes the slot grid for an item on a date and subtracts occupied seats.
// Only slots with at least one free seat (and still in the future) are returned.
func (s *Service) SlotsForDate(tenantID string, item *Item, date string) ([]Slot, error) {
	st, err := s.repo.GetSettings(tenantID)
	if err != nil {
		return nil, err
	}
	day, err := time.ParseInLocation("2006-01-02", date, bangkok)
	if err != nil {
		return nil, fmt.Errorf("รูปแบบวันที่ไม่ถูกต้อง")
	}
	now := time.Now().In(bangkok)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, bangkok)
	if day.Before(today) || day.After(today.AddDate(0, 0, st.AdvanceDays)) {
		return nil, nil
	}
	for _, wd := range st.ClosedWeekdays {
		if int(day.Weekday()) == wd {
			return nil, nil
		}
	}

	oh, om, _ := parseHM(st.OpenTime)
	ch, cm, _ := parseHM(st.CloseTime)
	open := time.Date(day.Year(), day.Month(), day.Day(), oh, om, 0, 0, bangkok)
	closeAt := time.Date(day.Year(), day.Month(), day.Day(), ch, cm, 0, 0, bangkok)
	dur := time.Duration(item.DurationMinutes) * time.Minute
	step := dur
	if st.SlotStepMinutes > 0 {
		step = time.Duration(st.SlotStepMinutes) * time.Minute
	}

	taken, err := s.repo.TakenForDay(tenantID, item.Type, item.ID, date)
	if err != nil {
		return nil, err
	}
	var slots []Slot
	for t := open; !t.Add(dur).After(closeAt); t = t.Add(step) {
		end := t.Add(dur)
		if !t.After(now) {
			continue
		}
		used := 0
		for _, r := range taken {
			if r.StartTime.Before(end) && r.EndTime.After(t) {
				used++
			}
		}
		if rem := item.SlotCapacity - used; rem > 0 {
			slots = append(slots, Slot{Start: t, End: end, Remaining: rem})
		}
	}
	return slots, nil
}

// DatesWithSlots returns up to max upcoming dates (starting today) that still have a free slot.
func (s *Service) DatesWithSlots(tenantID string, item *Item, max int) ([]string, error) {
	st, err := s.repo.GetSettings(tenantID)
	if err != nil {
		return nil, err
	}
	var dates []string
	now := time.Now().In(bangkok)
	for i := 0; i <= st.AdvanceDays && len(dates) < max; i++ {
		d := now.AddDate(0, 0, i).Format("2006-01-02")
		slots, err := s.SlotsForDate(tenantID, item, d)
		if err != nil {
			return nil, err
		}
		if len(slots) > 0 {
			dates = append(dates, d)
		}
	}
	return dates, nil
}

type HoldRequest struct {
	TenantID, ConversationID, Channel string
	CustomerName, CustomerPhone       string
	Item                              *Item
	Date, SlotStart                   string // YYYY-MM-DD, HH:MM
}

// Hold reserves a seat. A deposit-free item is confirmed immediately; otherwise the seat is held
// until the deposit slip is verified or the hold expires.
func (s *Service) Hold(req *HoldRequest) (*Reservation, error) {
	st, err := s.repo.GetSettings(req.TenantID)
	if err != nil {
		return nil, err
	}
	start, err := time.ParseInLocation("2006-01-02 15:04", req.Date+" "+req.SlotStart, bangkok)
	if err != nil {
		return nil, fmt.Errorf("เวลาไม่ถูกต้อง")
	}
	res := &Reservation{
		TenantID: req.TenantID, ItemType: req.Item.Type, ItemID: req.Item.ID, ItemName: req.Item.Name,
		ConversationID: req.ConversationID, Channel: req.Channel,
		CustomerName: req.CustomerName, CustomerPhone: req.CustomerPhone,
		SlotDate: req.Date, StartTime: start, EndTime: start.Add(time.Duration(req.Item.DurationMinutes) * time.Minute),
		DepositAmount: req.Item.DepositAmount, Status: StatusHeld,
	}
	if req.Item.DepositAmount <= 0 {
		res.Status = StatusConfirmed
	} else {
		exp := time.Now().Add(time.Duration(st.HoldMinutes) * time.Minute)
		res.HoldExpiresAt = &exp
	}
	ok, err := s.repo.HoldTx(res, req.Item.SlotCapacity)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrSlotFull
	}
	if res.Status == StatusConfirmed {
		if apptID := s.createAppointment(res); apptID != "" {
			res.AppointmentID = apptID
			s.repo.db.DB.Exec(`UPDATE slot_reservations SET appointment_id=$2 WHERE id=$1::uuid`, res.ID, apptID)
		}
	}
	return res, nil
}

var ErrSlotFull = fmt.Errorf("slot is full")

func (s *Service) Cancel(reservationID string) error {
	return s.repo.SetStatus(reservationID, StatusCancelled)
}

// PromptPayQRURL returns the clinic's uploaded PromptPay QR image ("" when none).
func (s *Service) PromptPayQRURL(tenantID string) string {
	st, err := s.repo.GetSettings(tenantID)
	if err != nil {
		return ""
	}
	return st.PromptPayQRURL
}

// PaymentInstructions builds the text telling the customer where to pay the deposit.
func (s *Service) PaymentInstructions(tenantID string, res *Reservation) string {
	st, _ := s.repo.GetSettings(tenantID)
	var b strings.Builder
	fmt.Fprintf(&b, "💰 กรุณาโอนมัดจำ %s บาท เพื่อยืนยันการจอง\n", fmtMoney(res.DepositAmount))
	if st != nil && strings.TrimSpace(st.PaymentInstructions) != "" {
		b.WriteString(strings.TrimSpace(st.PaymentInstructions) + "\n")
	} else if acct := s.repo.DefaultBankAccount(tenantID); acct != "" {
		b.WriteString("🏦 " + acct + "\n")
	}
	hold := 30
	if st != nil {
		hold = st.HoldMinutes
	}
	fmt.Fprintf(&b, "\n📸 โอนแล้วส่งรูปสลิปในแชทนี้ได้เลย ระบบจะตรวจสอบอัตโนมัติ\n⏳ ระบบสงวนคิวให้ %d นาที (พิมพ์ \"ยกเลิก\" เพื่อยกเลิกการจอง)", hold)
	return b.String()
}

func fmtMoney(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%.2f", v)
}

// ProcessSlip verifies a slip image for the conversation's pending reservation.
// handled=false means the conversation has nothing awaiting a slip, so the image is ordinary chat.
func (s *Service) ProcessSlip(ctx context.Context, conversationID, imageURL string) (reply string, handled, done bool) {
	res, err := s.repo.LatestHeldForConversation(conversationID)
	if err != nil {
		return "", false, false
	}
	st, err := s.repo.GetSettings(res.TenantID)
	if err != nil || !st.Slip2GoConfigured {
		log.Printf("[ClinicBooking] slip received but Slip2Go is not configured for tenant %s", res.TenantID)
		return "ได้รับสลิปแล้วค่ะ ทีมงานจะตรวจสอบและยืนยันคิวให้โดยเร็วที่สุดนะคะ 🙏", true, false
	}

	result, err := VerifySlipImage(ctx, st, imageURL, res.DepositAmount)
	if err != nil {
		log.Printf("[ClinicBooking] slip verify error (reservation %s): %v", res.ID, err)
		return "ระบบตรวจสลิปขัดข้องชั่วคราว ทีมงานจะตรวจสอบและติดต่อกลับโดยเร็วนะคะ 🙏", true, false
	}
	if !result.OK {
		log.Printf("[ClinicBooking] slip rejected (reservation %s): code=%s msg=%s", res.ID, result.Code, result.Message)
		return "❌ " + result.UserError, true, false
	}

	status := StatusConfirmed
	if res.Status == StatusExpired || (res.HoldExpiresAt != nil && res.HoldExpiresAt.Before(time.Now())) {
		// Hold lapsed before payment: keep the booking only if the seat is still free.
		item, ierr := s.repo.GetItem(res.TenantID, res.ItemType, res.ItemID)
		taken, cerr := s.repo.CountTaken(s.repo.db.DB, res.TenantID, res.ItemType, res.ItemID, res.StartTime, res.EndTime)
		if ierr != nil || cerr != nil || taken >= item.SlotCapacity {
			status = StatusConflict
		}
	}

	// Record the slip first: the unique transRef index is what stops one slip paying twice.
	if err := s.repo.MarkPaid(res.ID, status, result.TransRef, result.Amount, ""); err != nil {
		if s.repo.IsUniqueViolation(err) {
			return "❌ สลิปนี้ถูกใช้งานไปแล้ว กรุณาส่งสลิปใหม่", true, false
		}
		log.Printf("[ClinicBooking] failed to record slip for %s: %v", res.ID, err)
		return "ได้รับสลิปแล้วค่ะ ทีมงานจะยืนยันคิวให้โดยเร็วที่สุดนะคะ 🙏", true, false
	}
	if status == StatusConfirmed {
		if apptID := s.createAppointment(res); apptID != "" {
			s.repo.db.DB.Exec(`UPDATE slot_reservations SET appointment_id=$2 WHERE id=$1::uuid`, res.ID, apptID)
		}
	}
	if status == StatusConflict {
		return "ได้รับสลิปและตรวจสอบแล้วค่ะ แต่คิวที่เลือกถูกจองเต็มระหว่างรอชำระเงิน ทีมงานจะติดต่อกลับเพื่อเลื่อนนัดหรือคืนเงินมัดจำให้นะคะ 🙏", true, true
	}
	return fmt.Sprintf("✅ ได้รับมัดจำ %s บาทเรียบร้อย ยืนยันคิวแล้วค่ะ\n\n📋 %s\n📅 %s\n🕐 %s - %s\n👤 %s\n\nแล้วพบกันนะคะ 💖",
		fmtMoney(result.Amount), res.ItemName, res.SlotDate,
		res.StartTime.In(bangkok).Format("15:04"), res.EndTime.In(bangkok).Format("15:04"), res.CustomerName), true, true
}

// createAppointment logs the confirmed slot into the clinic's appointment book.
func (s *Service) createAppointment(res *Reservation) string {
	if s.appointment == nil {
		return ""
	}
	a := &appointment.Appointment{
		TenantID: res.TenantID, ConversationID: res.ConversationID,
		AppointmentDate: res.SlotDate, StartTime: res.StartTime, EndTime: res.EndTime,
		Status: "confirmed", PatientName: res.CustomerName,
		Notes: fmt.Sprintf("%s: %s\nโทร: %s\nมัดจำ: %s บาท (%s)", map[string]string{ItemService: "บริการ", ItemBundle: "คอร์ส"}[res.ItemType],
			res.ItemName, res.CustomerPhone, fmtMoney(res.DepositAmount), res.Channel),
	}
	if res.ItemType == ItemService {
		a.ServiceID = res.ItemID
	}
	if err := s.appointment.CreateConfirmed(a); err != nil {
		log.Printf("[ClinicBooking] failed to create appointment for reservation %s: %v", res.ID, err)
		return ""
	}
	return a.ID
}
