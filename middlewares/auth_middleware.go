package middlewares

import (
	"strings"
	"warehouse-app/config"
	"warehouse-app/utils"

	"github.com/gofiber/fiber/v2"
)

// VerifyUser validates the JWT access token and stores Claims in locals.
func VerifyUser(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return utils.Unauthorized(c, "missing authorization header")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return utils.Unauthorized(c, "invalid authorization format, expected: Bearer <token>")
		}

		claims, err := utils.ParseAccessToken(cfg, parts[1])
		if err != nil {
			return utils.Unauthorized(c, "invalid or expired token: "+err.Error())
		}

		// Store for downstream handlers
		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("roleID", claims.RoleID)

		return c.Next()
	}
}

// RequireRole checks that the authenticated user has one of the allowed role IDs.
// Role IDs: 1=owner, 2=head_warehouse, 3=admin_warehouse
func RequireRole(allowedRoleIDs ...int) fiber.Handler {
	allowed := make(map[int]struct{}, len(allowedRoleIDs))
	for _, id := range allowedRoleIDs {
		allowed[id] = struct{}{}
	}

	return func(c *fiber.Ctx) error {
		roleID, ok := c.Locals("roleID").(int)
		if !ok {
			return utils.Unauthorized(c, "role not found in token")
		}

		if _, ok := allowed[roleID]; !ok {
			return utils.Forbidden(c, "you do not have permission to access this resource")
		}

		return c.Next()
	}
}
