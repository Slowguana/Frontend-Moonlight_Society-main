package controllers

import service "backend/api/services"

// AuthController handles HTTP requests related to authentication and user provisioning.
type AdminController struct {
	AuthService     *service.AuthService
}

func NewAdminController(
	authService *service.AuthService,
) *AdminController {
	return &AdminController{AuthService: authService}
}
