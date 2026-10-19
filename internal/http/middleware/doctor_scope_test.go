package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// These cases are decided before any DB lookup, so no database is needed.
func TestDoctorScopeWithoutDB(t *testing.T) {
	newApp := func(scoped bool, doctorID string) *fiber.App {
		app := fiber.New()
		app.Use(func(c *fiber.Ctx) error {
			if scoped {
				c.Locals("doctorScoped", true)
				c.Locals("doctorId", doctorID)
			}
			c.Locals("tenantId", "t1")
			return c.Next()
		})
		app.Use(DoctorScope(nil))
		app.All("/*", func(c *fiber.Ctx) error { return c.SendStatus(200) })
		return app
	}
	const id = "11111111-1111-1111-1111-111111111111"

	cases := []struct {
		name     string
		scoped   bool
		doctorID string
		path     string
		want     int
	}{
		{"non-doctor sees everything", false, "", "/api/opd-visits/" + id, 200},
		{"doctor list route passes to handler", true, "d1", "/api/opd-visits", 200},
		{"doctor cannot read clinic revenue stats", true, "d1", "/api/appointments/dashboard-stats", 403},
		{"doctor cannot read per-clinic stats", true, "d1", "/api/appointments/dashboard-stats-by-clinic", 403},
		{"doctor not linked to a doctor sees no visit", true, "", "/api/opd-visits/" + id, 403},
		{"doctor not linked sees no patient", true, "", "/api/patients/" + id, 403},
		{"doctor not linked sees no appointment", true, "", "/api/appointments/" + id, 403},
		{"doctor cannot delete a patient", true, "d1", "/api/patients/" + id, 403},
		{"unrelated resource untouched", true, "d1", "/api/medications/" + id, 200},
	}
	for _, tc := range cases {
		method := "GET"
		if tc.name == "doctor cannot delete a patient" {
			method = "DELETE"
		}
		resp, err := newApp(tc.scoped, tc.doctorID).Test(httptest.NewRequest(method, tc.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, resp.StatusCode, tc.want)
		}
	}
}
