package greeting

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/channel/facebook"
	"github.com/ronnakrit/chat-api/internal/modules/channel/instagram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/clinicbooking"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/realtime"
)

const (
	quickReplyPageSize = 11 // leaves room for a "next page" reply within the 13-reply channel limit
	nextPageLabel      = "▶ ถัดไป"
	cancelKeyword      = "ยกเลิก"
)

var thaiWeekdays = []string{"อา", "จ", "อ", "พ", "พฤ", "ศ", "ส"}

// igSender implements MessageSender for Instagram DMs (text only).
type igSender struct {
	client  *instagram.Client
	account *instagram.InstagramAccount
}

func (s *igSender) ChannelType() string { return "instagram" }
func (s *igSender) ChannelName() string { return s.account.Username }
func (s *igSender) SendText(recipientID, text string, quickReplies []string) error {
	if r := []rune(text); len(r) > 1000 { // Instagram DM text limit
		text = string(r[:997]) + "..."
	}
	if len(quickReplies) > 0 {
		_, err := s.client.SendMessageWithQuickReplies(recipientID, text, quickReplies)
		return err
	}
	_, err := s.client.SendMessage(recipientID, text)
	return err
}
func (s *igSender) SendImage(recipientID, imageURL string) error {
	_, err := s.client.SendImageMessage(recipientID, imageURL)
	return err
}
func (s *igSender) SendFlexMessage(recipientID, altText string, contents map[string]interface{}) error {
	_, err := s.client.SendMessage(recipientID, altText)
	return err
}
func (s *igSender) GetUserName(userID string) string { return "คุณพี่" }
func (s *igSender) TenantID() string                 { return s.account.TenantID }

func (s *Service) sendAndSaveText(sender MessageSender, customerID, conversationID, text string, quickReplies []string) {
	if err := sender.SendText(customerID, text, quickReplies); err != nil {
		log.Printf("[ClinicFlow] Failed to send message: %v", err)
	}
	msg := &message.Message{
		ID: uuid.New().String(), ConversationID: conversationID,
		Content: text, Sender: "agent", Status: "sent", Timestamp: time.Now(),
	}
	s.messageRepo.Create(msg)
	s.hub.BroadcastToTenant(sender.TenantID(), realtime.Message{
		Type:    "new_message",
		Payload: map[string]interface{}{"conversationId": conversationID, "message": msg},
	})
}

// instagramSender builds a sender for an Instagram account (internal id), or nil when unavailable.
func (s *Service) instagramSender(accountID string) *igSender {
	if s.instagramRepo == nil {
		return nil
	}
	acc, err := s.instagramRepo.GetByID(accountID)
	if err != nil {
		log.Printf("[Greeting] Failed to get Instagram account %s: %v", accountID, err)
		return nil
	}
	return &igSender{client: instagram.NewClient(acc.AccessToken, acc.InstagramAccountID), account: acc}
}

// HandleSlipImage verifies a payment slip image sent on any channel. Returns true when the
// conversation had a deposit awaiting payment (the customer has been answered).
func (s *Service) HandleSlipImage(channel, accountID, customerID, conversationID, imageURL string) bool {
	if s.clinicBooking == nil || imageURL == "" {
		return false
	}
	var sender MessageSender
	switch channel {
	case "line":
		acc, err := s.lineService.GetByIDWithSecret(accountID)
		if err != nil {
			return false
		}
		sender = &lineSender{client: line.NewClient(acc.AccessToken), account: acc}
	case "facebook":
		if s.facebookRepo == nil {
			return false
		}
		page, err := s.facebookRepo.GetByIDWithToken(accountID)
		if err != nil {
			return false
		}
		sender = &facebookSender{client: facebook.NewClient(page.PageAccessToken, page.PageID), page: page}
	case "instagram":
		igs := s.instagramSender(accountID)
		if igs == nil {
			return false
		}
		sender = igs
	default:
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	reply, handled, done := s.clinicBooking.ProcessSlip(ctx, conversationID, imageURL)
	if !handled {
		return false
	}
	s.sendAndSaveText(sender, customerID, conversationID, reply, nil)
	if done {
		s.nodeRepo.DeleteSession(conversationID)
	}
	return true
}

// handleClinicBookingNode drives: ask_item → ask_date → ask_slot → ask_name → ask_phone → await_slip.
func (s *Service) handleClinicBookingNode(sender MessageSender, customerID, conversationID, messageText string, node *FlowNode, session *FlowSession) {
	tenantID := sender.TenantID()
	text := strings.TrimSpace(messageText)

	bc := &BookingContext{BookingType: node.BookingType, NodeID: node.ID, Step: "ask_item"}
	if session.BookingContext != nil && session.BookingContext.NodeID == node.ID && session.BookingContext.Step != "" {
		bc = session.BookingContext
	} else {
		text = "" // first entry: the trigger text is not an answer
	}

	reply := func(msg string, qr []string) { s.sendAndSaveText(sender, customerID, conversationID, msg, qr) }
	save := func() {
		session.BookingContext = bc
		if err := s.nodeRepo.UpsertSession(session); err != nil {
			log.Printf("[ClinicFlow] failed to save session: %v", err)
		}
	}
	finish := func() { s.nodeRepo.DeleteSession(conversationID) }

	if text == cancelKeyword {
		if bc.ReservationID != "" {
			s.clinicBooking.Cancel(bc.ReservationID)
		}
		finish()
		reply("ยกเลิกการจองเรียบร้อยแล้วค่ะ หากต้องการจองใหม่ พิมพ์ข้อความมาได้เลยนะคะ 🙏", nil)
		return
	}

	askItem := func() {
		items, err := s.clinicBooking.ListItems(tenantID)
		if err != nil || len(items) == 0 {
			finish()
			reply("ขออภัยค่ะ ขณะนี้ยังไม่มีบริการที่เปิดให้จองผ่านแชท กรุณาติดต่อเจ้าหน้าที่นะคะ 🙏", nil)
			return
		}
		pageItems, hasNext := paginate(len(items), bc.Page)
		var b strings.Builder
		b.WriteString("📋 กรุณาเลือกบริการ/คอร์สที่ต้องการจอง\n")
		var qr []string
		for _, i := range pageItems {
			it := items[i]
			tag := "บริการ"
			if it.Type == clinicbooking.ItemBundle {
				tag = "คอร์ส"
			}
			fmt.Fprintf(&b, "\n%d. [%s] %s — %s บาท (%d นาที", i+1, tag, it.Name, money(it.Price), it.DurationMinutes)
			if it.DepositAmount > 0 {
				fmt.Fprintf(&b, ", มัดจำ %s บาท", money(it.DepositAmount))
			}
			b.WriteString(")")
			qr = append(qr, truncateRunes(fmt.Sprintf("%d. %s", i+1, it.Name), 20))
		}
		if hasNext {
			qr = append(qr, nextPageLabel)
		}
		b.WriteString("\n\nพิมพ์เลขหรือกดเลือกได้เลยค่ะ")
		bc.Step = "choose_item"
		save()
		reply(b.String(), qr)
	}

	askDate := func() {
		item, err := s.clinicBooking.GetItem(tenantID, bc.ItemType, bc.ItemID)
		if err != nil {
			bc.Step, bc.Page = "ask_item", 0
			askItem()
			return
		}
		dates, err := s.clinicBooking.DatesWithSlots(tenantID, item, 10)
		if err != nil || len(dates) == 0 {
			bc.Step, bc.Page = "ask_item", 0
			save()
			reply("ขออภัยค่ะ บริการนี้ไม่มีคิวว่างในช่วงนี้ กรุณาเลือกบริการอื่น หรือติดต่อเจ้าหน้าที่นะคะ 🙏", nil)
			askItem()
			return
		}
		var qr []string
		for _, d := range dates {
			qr = append(qr, dateLabel(d))
		}
		bc.Step = "choose_date"
		save()
		reply(fmt.Sprintf("📅 %s\nกรุณาเลือกวันที่ต้องการ (หรือพิมพ์วันที่เอง เช่น 2026-03-15)", item.Name), qr)
	}

	askSlot := func() {
		item, err := s.clinicBooking.GetItem(tenantID, bc.ItemType, bc.ItemID)
		if err != nil {
			bc.Step, bc.Page = "ask_item", 0
			askItem()
			return
		}
		slots, _ := s.clinicBooking.SlotsForDate(tenantID, item, bc.Date)
		if len(slots) == 0 {
			bc.Step = "choose_date"
			save()
			reply("😔 วันนี้คิวเต็มแล้วค่ะ กรุณาเลือกวันอื่น", nil)
			askDate()
			return
		}
		pageSlots, hasNext := paginate(len(slots), bc.Page)
		var qr []string
		var b strings.Builder
		fmt.Fprintf(&b, "🕐 คิวว่างวันที่ %s\n", bc.Date)
		for _, i := range pageSlots {
			sl := slots[i]
			label := sl.Start.Format("15:04") + "-" + sl.End.Format("15:04")
			qr = append(qr, label)
			if item.SlotCapacity > 1 {
				fmt.Fprintf(&b, "• %s (ว่าง %d คิว)\n", label, sl.Remaining)
			}
		}
		if hasNext {
			qr = append(qr, nextPageLabel)
		}
		b.WriteString("กรุณาเลือกเวลา:")
		bc.Step = "choose_slot"
		save()
		reply(b.String(), qr)
	}

	switch bc.Step {
	case "ask_item":
		bc.Page = 0
		askItem()

	case "choose_item":
		items, err := s.clinicBooking.ListItems(tenantID)
		if err != nil || len(items) == 0 {
			askItem()
			return
		}
		if text == nextPageLabel {
			bc.Page++
			askItem()
			return
		}
		idx := parseLeadingNumber(text)
		if idx < 1 || idx > len(items) {
			reply("❌ กรุณาเลือกบริการจากรายการ โดยพิมพ์เลขหรือกดปุ่มด้านล่างค่ะ", nil)
			return
		}
		it := items[idx-1]
		bc.ItemType, bc.ItemID, bc.ItemName, bc.Page = it.Type, it.ID, it.Name, 0
		askDate()

	case "choose_date":
		item, err := s.clinicBooking.GetItem(tenantID, bc.ItemType, bc.ItemID)
		if err != nil {
			bc.Step, bc.Page = "ask_item", 0
			askItem()
			return
		}
		date, ok := parseDateInput(text, time.Now().In(clinicbooking.Bangkok))
		if !ok {
			reply("❌ รูปแบบวันที่ไม่ถูกต้อง กรุณาเลือกจากปุ่ม หรือพิมพ์เช่น 2026-03-15", nil)
			return
		}
		slots, err := s.clinicBooking.SlotsForDate(tenantID, item, date)
		if err != nil || len(slots) == 0 {
			reply(fmt.Sprintf("😔 ไม่มีคิวว่างในวันที่ %s กรุณาเลือกวันอื่นค่ะ", date), nil)
			return
		}
		bc.Date, bc.Page = date, 0
		askSlot()

	case "choose_slot":
		if text == nextPageLabel {
			bc.Page++
			askSlot()
			return
		}
		item, err := s.clinicBooking.GetItem(tenantID, bc.ItemType, bc.ItemID)
		if err != nil {
			bc.Step, bc.Page = "ask_item", 0
			askItem()
			return
		}
		start := parseSlotStart(text)
		slots, _ := s.clinicBooking.SlotsForDate(tenantID, item, bc.Date)
		found := false
		for _, sl := range slots {
			if sl.Start.Format("15:04") == start {
				found = true
				break
			}
		}
		if !found {
			reply("❌ กรุณาเลือกเวลาจากตัวเลือกที่มีค่ะ (ถ้าคิวเพิ่งเต็ม ระบบจะแสดงเวลาที่ยังว่างให้ใหม่)", nil)
			if len(slots) == 0 {
				bc.Step = "choose_date"
				askDate()
			}
			return
		}
		bc.SlotStart, bc.Step = start, "ask_name"
		save()
		reply("👤 กรุณาระบุชื่อ-นามสกุล ผู้ที่ต้องการนัด", nil)

	case "ask_name":
		if text == "" {
			reply("❌ กรุณาระบุชื่อ-นามสกุล", nil)
			return
		}
		bc.Name, bc.Step = text, "ask_phone"
		save()
		reply("📱 กรุณาระบุเบอร์โทรศัพท์", nil)

	case "ask_phone":
		if !phoneRe.MatchString(text) {
			reply("❌ กรุณาระบุเบอร์โทรศัพท์ให้ถูกต้อง (ตัวเลข 9-10 หลัก)", nil)
			return
		}
		bc.Phone = text
		item, err := s.clinicBooking.GetItem(tenantID, bc.ItemType, bc.ItemID)
		if err != nil {
			bc.Step, bc.Page = "ask_item", 0
			askItem()
			return
		}
		res, err := s.clinicBooking.Hold(&clinicbooking.HoldRequest{
			TenantID: tenantID, ConversationID: conversationID, Channel: sender.ChannelType(),
			CustomerName: bc.Name, CustomerPhone: bc.Phone, Item: item, Date: bc.Date, SlotStart: bc.SlotStart,
		})
		if err == clinicbooking.ErrSlotFull {
			bc.Step = "choose_slot"
			save()
			reply("😔 ขออภัยค่ะ คิวเวลานี้เพิ่งถูกจองเต็ม กรุณาเลือกเวลาใหม่", nil)
			askSlot()
			return
		}
		if err != nil {
			log.Printf("[ClinicFlow] hold failed: %v", err)
			reply("❌ เกิดข้อผิดพลาดในการจอง กรุณาลองใหม่อีกครั้ง", nil)
			return
		}
		bc.ReservationID = res.ID
		summary := fmt.Sprintf("📋 %s\n📅 %s\n🕐 %s - %s\n👤 %s\n📱 %s",
			item.Name, bc.Date, res.StartTime.In(clinicbooking.Bangkok).Format("15:04"), res.EndTime.In(clinicbooking.Bangkok).Format("15:04"), bc.Name, bc.Phone)
		if res.Status == clinicbooking.StatusConfirmed {
			finish()
			reply("✅ จองคิวสำเร็จ!\n\n"+summary+"\n\nแล้วพบกันนะคะ 💖", nil)
			return
		}
		bc.Step = "await_slip"
		save()
		reply("📌 สรุปการจอง\n"+summary+"\n\n"+s.clinicBooking.PaymentInstructions(tenantID, res), nil)
		if qr := s.clinicBooking.PromptPayQRURL(tenantID); qr != "" {
			if err := sender.SendImage(customerID, qr); err != nil {
				log.Printf("[ClinicFlow] failed to send PromptPay QR image (%s): %v", qr, err)
				reply("📲 QR สำหรับโอนมัดจำ: "+qr, nil)
			}
		}

	case "await_slip":
		res, err := s.clinicBooking.GetReservation(bc.ReservationID)
		if err != nil || res.Status == clinicbooking.StatusCancelled {
			bc.Step, bc.Page = "ask_item", 0
			askItem()
			return
		}
		if res.HoldExpiresAt != nil && res.HoldExpiresAt.Before(time.Now()) {
			bc.ReservationID, bc.Step, bc.Page = "", "ask_item", 0
			reply("⏳ หมดเวลาสงวนคิวแล้วค่ะ กรุณาเลือกจองใหม่อีกครั้ง", nil)
			askItem()
			return
		}
		reply("📸 กรุณาส่งรูปสลิปการโอนมัดจำในแชทนี้ ระบบจะตรวจสอบให้อัตโนมัติ (พิมพ์ \"ยกเลิก\" เพื่อยกเลิกการจอง)", nil)

	default:
		bc.Step, bc.Page = "ask_item", 0
		askItem()
	}
}

var phoneRe = regexp.MustCompile(`^\+?[0-9\- ]{9,15}$`)

func paginate(total, page int) (idx []int, hasNext bool) {
	if page < 0 {
		page = 0
	}
	start := page * quickReplyPageSize
	if start >= total {
		start, page = 0, 0
	}
	end := start + quickReplyPageSize
	if end > total {
		end = total
	}
	for i := start; i < end; i++ {
		idx = append(idx, i)
	}
	return idx, end < total
}

func truncateRunes(v string, n int) string {
	r := []rune(v)
	if len(r) <= n {
		return v
	}
	return string(r[:n])
}

func money(v float64) string {
	if v == float64(int64(v)) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func parseLeadingNumber(v string) int {
	end := 0
	for end < len(v) && v[end] >= '0' && v[end] <= '9' {
		end++
	}
	n, _ := strconv.Atoi(v[:end])
	return n
}

func dateLabel(d string) string {
	t, err := time.ParseInLocation("2006-01-02", d, clinicbooking.Bangkok)
	if err != nil {
		return d
	}
	return fmt.Sprintf("%s %02d/%02d", thaiWeekdays[t.Weekday()], t.Day(), int(t.Month()))
}

var dmRe = regexp.MustCompile(`(\d{1,2})/(\d{1,2})$`)

// parseDateInput accepts a button label ("จ 16/03"), "DD/MM", or "YYYY-MM-DD" and returns YYYY-MM-DD.
func parseDateInput(v string, now time.Time) (string, bool) {
	if t, err := time.ParseInLocation("2006-01-02", v, clinicbooking.Bangkok); err == nil {
		return t.Format("2006-01-02"), true
	}
	if m := dmRe.FindStringSubmatch(v); m != nil {
		day, _ := strconv.Atoi(m[1])
		mon, _ := strconv.Atoi(m[2])
		for _, year := range []int{now.Year(), now.Year() + 1} {
			t := time.Date(year, time.Month(mon), day, 0, 0, 0, 0, clinicbooking.Bangkok)
			if int(t.Month()) == mon && t.Day() == day && !t.Before(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, clinicbooking.Bangkok)) {
				return t.Format("2006-01-02"), true
			}
		}
	}
	return "", false
}

func parseSlotStart(v string) string {
	v = strings.TrimSpace(strings.SplitN(v, "-", 2)[0])
	if t, err := time.Parse("15:04", v); err == nil {
		return t.Format("15:04")
	}
	return ""
}
