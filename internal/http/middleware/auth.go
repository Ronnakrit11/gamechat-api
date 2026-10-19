package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func Protected(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Missing authorization header",
			})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Invalid authorization header format",
			})
		}

		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Invalid or expired token",
			})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Invalid token claims",
			})
		}

		// Set user info in context
		c.Locals("userId", claims["sub"])
		c.Locals("tenantId", claims["tenant_id"])

		// Set user type (admin or user)
		if userType, ok := claims["type"].(string); ok {
			c.Locals("userType", userType)
		} else {
			c.Locals("userType", "user")
		}

		// Set user role (owner or user)
		if role, ok := claims["role"].(string); ok {
			c.Locals("role", role)
		} else {
			c.Locals("role", "owner")
		}

		// A doctor login is restricted to its linked doctor's own data (see DoctorScope)
		if claims["type"] == "admin" && claims["role"] == "doctor" {
			doctorID, _ := claims["doctor_id"].(string)
			c.Locals("doctorScoped", true)
			c.Locals("doctorId", doctorID)
		}

		// Sub-admins granted a menu list by the owner may only reach the APIs
		// behind those menus. A missing/null claim means "not configured" (legacy).
		if c.Locals("userType") == "admin" {
			if raw, ok := claims["allowed_menus"].([]interface{}); ok {
				allowed := make([]string, 0, len(raw))
				for _, v := range raw {
					if m, ok := v.(string); ok {
						allowed = append(allowed, m)
					}
				}
				c.Locals("allowedMenus", allowed)
				if !menuAccessAllowed(c.Path(), allowed) {
					return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
						"error":   true,
						"message": "You do not have permission to access this menu",
					})
				}
			}
		}

		// Set admin name if available
		if adminName, ok := claims["name"].(string); ok {
			c.Locals("adminName", adminName)
		}

		return c.Next()
	}
}

// RequirePlatformOwner must run after Protected. It rejects any request
// whose JWT role claim isn't "platform_owner" — used to gate the
// cross-tenant /api/platform routes.
func RequirePlatformOwner(c *fiber.Ctx) error {
	if c.Locals("role") != "platform_owner" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Only the platform owner can access this resource",
		})
	}
	return c.Next()
}
