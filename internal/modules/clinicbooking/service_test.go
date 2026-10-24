package clinicbooking

import (
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

const tenant = "11111111-1111-1111-1111-111111111111"

func testService(t *testing.T) (*Service, *sql.DB) {
	url := os.Getenv("SLOT_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("SLOT_TEST_DATABASE_URL not set")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(&storage.Postgres{DB: db})
	db.Exec(`TRUNCATE slot_reservations, booking_item_config, clinic_booking_settings, clinic_services, course_bundles`)
	return NewService(repo, nil), db
}

func tomorrow() string { return time.Now().In(bangkok).AddDate(0, 0, 1).Format("2006-01-02") }

func TestCapacityAndHold(t *testing.T) {
	svc, db := testService(t)
	var id string
	db.QueryRow(`INSERT INTO clinic_services (tenant_id,name,price,duration_minutes) VALUES ($1,'Botox',3000,15) RETURNING id`, tenant).Scan(&id)
	if err := svc.SaveItemConfig(tenant, &ItemConfig{ItemType: ItemService, ItemID: id, SlotCapacity: 2, DepositAmount: 500}); err != nil {
		t.Fatal(err)
	}
	item, err := svc.GetItem(tenant, ItemService, id)
	if err != nil || item.SlotCapacity != 2 || item.DepositAmount != 500 || item.DurationMinutes != 15 {
		t.Fatalf("item = %+v err=%v", item, err)
	}
	d := tomorrow()
	slots, err := svc.SlotsForDate(tenant, item, d)
	if err != nil || len(slots) != 36 { // 09:00-18:00 in 15-min steps
		t.Fatalf("slots=%d err=%v", len(slots), err)
	}
	hold := func(name string) error {
		_, err := svc.Hold(&HoldRequest{TenantID: tenant, ConversationID: name, Channel: "line", CustomerName: name, CustomerPhone: "0800000000", Item: item, Date: d, SlotStart: "10:00"})
		return err
	}
	if err := hold("a"); err != nil {
		t.Fatal(err)
	}
	if err := hold("b"); err != nil {
		t.Fatal(err)
	}
	if err := hold("c"); err != ErrSlotFull {
		t.Fatalf("third booking should be full, got %v", err)
	}
	slots, _ = svc.SlotsForDate(tenant, item, d)
	if len(slots) != 35 {
		t.Fatalf("10:00 should be gone, slots=%d", len(slots))
	}
	// expired hold frees the seat
	db.Exec(`UPDATE slot_reservations SET hold_expires_at = NOW() - INTERVAL '1 minute' WHERE conversation_id='a'`)
	if err := hold("c"); err != nil {
		t.Fatalf("expired hold should free the seat: %v", err)
	}
}

func TestBundleDurationAndNoDepositConfirms(t *testing.T) {
	svc, db := testService(t)
	var id string
	db.QueryRow(`INSERT INTO course_bundles (tenant_id,name,selling_price) VALUES ($1,'Glow 5x',9000) RETURNING id`, tenant).Scan(&id)
	svc.SaveItemConfig(tenant, &ItemConfig{ItemType: ItemBundle, ItemID: id, SlotCapacity: 1, DurationMinutes: 90})
	item, _ := svc.GetItem(tenant, ItemBundle, id)
	res, err := svc.Hold(&HoldRequest{TenantID: tenant, ConversationID: "x", Item: item, Date: tomorrow(), SlotStart: "09:00"})
	if err != nil || res.Status != StatusConfirmed {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	// 90-minute bundle at 09:00 blocks 09:00 and the overlapping 10:00 start? (step=90 -> 09:00,10:30,...)
	slots, _ := svc.SlotsForDate(tenant, item, tomorrow())
	if slots[0].Start.Format("15:04") != "10:30" {
		t.Fatalf("first free slot = %s", slots[0].Start.Format("15:04"))
	}
}

func TestClosedWeekday(t *testing.T) {
	svc, db := testService(t)
	var id string
	db.QueryRow(`INSERT INTO clinic_services (tenant_id,name,price,duration_minutes) VALUES ($1,'X',1,60) RETURNING id`, tenant).Scan(&id)
	d := tomorrow()
	wd, _ := time.ParseInLocation("2006-01-02", d, bangkok)
	st := defaultSettings(tenant)
	st.ClosedWeekdays = []int{int(wd.Weekday())}
	if err := svc.SaveSettings(st); err != nil {
		t.Fatal(err)
	}
	item, _ := svc.GetItem(tenant, ItemService, id)
	if slots, _ := svc.SlotsForDate(tenant, item, d); len(slots) != 0 {
		t.Fatalf("closed day returned %d slots", len(slots))
	}
}

func TestInterpretSlip(t *testing.T) {
	ok := interpretSlip(&slip2goResponse{Code: "200000", Data: &struct {
		TransRef string  `json:"transRef"`
		Amount   float64 `json:"amount"`
	}{"REF1", 500}})
	if !ok.OK || ok.TransRef != "REF1" {
		t.Fatalf("%+v", ok)
	}
	for _, code := range []string{"200401", "200402", "200501", "200404", "200500", "400001"} {
		if r := interpretSlip(&slip2goResponse{Code: code}); r.OK || r.UserError == "" {
			t.Fatalf("code %s: %+v", code, r)
		}
	}
	if interpretSlip(&slip2goResponse{Code: "200000"}).OK {
		t.Fatal("success without data must not pass")
	}
}
