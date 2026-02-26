package controllers

import (
	"warehouse-app/model"
	"warehouse-app/services"
	"warehouse-app/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	authSvc services.AuthService
}

func NewAuthController(authSvc services.AuthService) *AuthController {
	return &AuthController{authSvc: authSvc}
}

// POST /api/auth/register
func (ctrl *AuthController) Register(c *fiber.Ctx) error {
	req := new(model.RegisterRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}

	if errMsg := utils.ValidateStruct(req); errMsg != "" {
		return utils.BadRequest(c, errMsg)
	}

	resp, err := ctrl.authSvc.Register(req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}

	return utils.Created(c, "user registered successfully", resp)
}

// POST /api/auth/login
func (ctrl *AuthController) Login(c *fiber.Ctx) error {
	req := new(model.LoginRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}

	if errMsg := utils.ValidateStruct(req); errMsg != "" {
		return utils.BadRequest(c, errMsg)
	}

	resp, err := ctrl.authSvc.Login(req)
	if err != nil {
		return utils.Unauthorized(c, err.Error())
	}

	return utils.OK(c, "login successful", resp)
}

// POST /api/auth/refresh
func (ctrl *AuthController) RefreshToken(c *fiber.Ctx) error {
	req := new(model.RefreshRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}

	if errMsg := utils.ValidateStruct(req); errMsg != "" {
		return utils.BadRequest(c, errMsg)
	}

	resp, err := ctrl.authSvc.RefreshToken(req.RefreshToken)
	if err != nil {
		return utils.Unauthorized(c, err.Error())
	}

	return utils.OK(c, "token refreshed", resp)
}

// POST /api/auth/logout  (requires VerifyUser middleware)
func (ctrl *AuthController) Logout(c *fiber.Ctx) error {
	req := new(model.RefreshRequest)
	if err := c.BodyParser(req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}

	_ = ctrl.authSvc.Logout(req.RefreshToken)
	return utils.OK(c, "logged out successfully", nil)
}

// GET /api/auth/me  (requires VerifyUser middleware)
func (ctrl *AuthController) Me(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	user, err := ctrl.authSvc.Me(userID)
	if err != nil {
		return utils.NotFound(c, "user not found")
	}

	return utils.OK(c, "ok", user)
}
