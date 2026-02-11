package auth

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// JWTMiddleware validates JWT tokens from Authorization header or cookie
func JWTMiddleware(svc *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var tokenString string

		// Check Authorization header first
		auth := c.Get("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			tokenString = strings.TrimPrefix(auth, "Bearer ")
		}

		// Fall back to cookie (for web pages)
		if tokenString == "" {
			tokenString = c.Cookies("ysa_token")
		}

		if tokenString == "" {
			// Check if this is an API request or web request
			if strings.HasPrefix(c.Path(), "/api/") {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error":   true,
					"message": "Authentication required",
				})
			}
			// Redirect web requests to login
			return c.Redirect("/login")
		}

		userID, err := svc.ValidateToken(tokenString)
		if err != nil {
			if strings.HasPrefix(c.Path(), "/api/") {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error":   true,
					"message": "Invalid or expired token",
				})
			}
			return c.Redirect("/login")
		}

		// Store user ID in context
		c.Locals("userID", userID)
		return c.Next()
	}
}

// RequireRole middleware checks if the user has a specific role
func RequireRole(svc *Service, roleName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, ok := c.Locals("userID").(uuid.UUID)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Authentication required",
			})
		}

		if !svc.HasRole(c.Context(), userID, roleName) {
			if strings.HasPrefix(c.Path(), "/api/") {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error":   true,
					"message": "Insufficient role: " + roleName + " required",
				})
			}
			return c.Status(fiber.StatusForbidden).SendString("Access denied: insufficient role")
		}

		return c.Next()
	}
}

// RequirePermission middleware checks if the user has a specific permission
func RequirePermission(svc *Service, permName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, ok := c.Locals("userID").(uuid.UUID)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Authentication required",
			})
		}

		if !svc.HasPermission(c.Context(), userID, permName) {
			if strings.HasPrefix(c.Path(), "/api/") {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error":   true,
					"message": "Insufficient permission: " + permName + " required",
				})
			}
			return c.Status(fiber.StatusForbidden).SendString("Access denied: insufficient permission")
		}

		return c.Next()
	}
}
