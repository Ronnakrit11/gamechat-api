package middleware

import (
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// A login with role "doctor" only sees its own doctor's appointments, OPD visits
// and patients. Protected records who that doctor is; DoctorScope enforces it on
// by-id routes, and list handlers filter with ScopedDoctor.

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ScopedDoctor returns the doctor a request is restricted to. scoped is false for
// every non-doctor login. A doctor login not linked to any doctor is still scoped,
// with an empty id, so it matches nothing.
func ScopedDoctor(c *fiber.Ctx) (doctorID string, scoped bool) {
	if s, _ := c.Locals("doctorScoped").(bool); !s {
		return "", false
	}
	id, _ := c.Locals("doctorId").(string)
	return id, true
}

func forbidden(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"error":   true,
		"message": "You can only access your own patients",
	})
}

// DoctorScope must run after Protected.
func DoctorScope(db *storage.Postgres) fiber.Handler {
	return func(c *fiber.Ctx) error {
		doctorID, scoped := ScopedDoctor(c)
		if !scoped {
			return c.Next()
		}
		tenantID, _ := c.Locals("tenantId").(string)

		segs := strings.Split(strings.Trim(strings.TrimPrefix(c.Path(), "/api/"), "/"), "/")
		if len(segs) < 2 {
			return c.Next() // collection route: handlers filter their lists
		}
		resource, id := segs[0], segs[1]
		method := c.Method()

		exists := func(query string) bool {
			if doctorID == "" || !uuidRe.MatchString(id) {
				return false
			}
			var ok bool
			if err := db.DB.QueryRow(query, id, tenantID, doctorID).Scan(&ok); err != nil {
				return false
			}
			return ok
		}

		switch resource {
		case "opd-visits":
			if !exists(`SELECT EXISTS(SELECT 1 FROM opd_visits WHERE id::text = $1 AND tenant_id::text = $2 AND doctor_id::text = $3)`) {
				return forbidden(c)
			}
		case "appointments":
			if !uuidRe.MatchString(id) {
				// Clinic-wide statistics contain revenue and every doctor's numbers
				if strings.HasPrefix(id, "dashboard-stats") {
					return forbidden(c)
				}
				return c.Next()
			}
			if !exists(`SELECT EXISTS(SELECT 1 FROM appointments WHERE id::text = $1 AND tenant_id::text = $2 AND doctor_id::text = $3)`) {
				return forbidden(c)
			}
		case "patients":
			if !uuidRe.MatchString(id) {
				return c.Next()
			}
			if method == fiber.MethodDelete && len(segs) == 2 {
				return forbidden(c)
			}
			if !exists(`SELECT EXISTS(
				SELECT 1 FROM appointments WHERE patient_id::text = $1 AND tenant_id::text = $2 AND doctor_id::text = $3
				UNION ALL
				SELECT 1 FROM opd_visits WHERE patient_id::text = $1 AND tenant_id::text = $2 AND doctor_id::text = $3)`) {
				return forbidden(c)
			}
		}
		return c.Next()
	}
}
