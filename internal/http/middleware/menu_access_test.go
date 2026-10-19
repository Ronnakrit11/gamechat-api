package middleware

import "testing"

func TestMenuAccessAllowed(t *testing.T) {
	cases := []struct {
		path    string
		allowed []string
		want    bool
	}{
		{"/api/inbox/conversations", []string{}, true},
		{"/api/patients/1/alerts", []string{}, false},
		{"/api/patients/1/alerts", []string{"/doctors"}, true},
		{"/api/ttm/records", []string{"/ttm-records"}, true},
		{"/api/ttm/records", []string{"/patients"}, false},
		{"/api/finance-categories", []string{"/erp-finance"}, true},
		{"/api/finance", []string{"/inv-items"}, false},
		{"/api/ai-knowledge", []string{"/knowledge"}, false},
		{"/api/knowledge", []string{"/knowledge"}, true},
		{"/api/car-bookings", []string{"/car-bookings"}, true},
		{"/api/broadcast/history", []string{"/inbox"}, false},
		{"/api/channels/line", []string{}, true},
	}
	for _, c := range cases {
		if got := menuAccessAllowed(c.path, c.allowed); got != c.want {
			t.Errorf("%s %v: got %v want %v", c.path, c.allowed, got, c.want)
		}
	}
}
