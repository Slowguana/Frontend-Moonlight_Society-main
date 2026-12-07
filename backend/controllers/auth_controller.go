package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"backend/api/models/request"
	request_create "backend/api/models/request/create"
	"backend/api/models/response"
	service "backend/api/services"
	"backend/api/utils"
)

// AuthController handles HTTP requests related to authentication and user provisioning.
type AuthController struct {
	AuthService *service.AuthService
}

func NewAuthController(
	authService *service.AuthService,
) *AuthController {
	return &AuthController{AuthService: authService}
}

func checkIfRole(ctx *gin.Context) bool {
	roleVal, roleExists := ctx.Get(utils.ContextKeyRole)
	if roleExists {
		role, ok := roleVal.(string)
		if !ok || role == "" {
			log.Error().Msg("Invalid role")
		}

		if utils.ContainsRole(role) {
			log.Error().Msg("Role already assigned")
		}
		return true
	}

	return false
}

// RegisterClient godoc
// @Summary Registers client after account creation on local servers
// @Description After firebase account creation, the user needs to have a table in the local database for future use. This path registers that.
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 201 {object} swagger_response.AuthRegistrationResponse "Registration success with client UID and role."
// @Failure 400 {object} swagger_response.SimpleErrorResponse "Role is already assigned."
// @Failure 401 {object} swagger_response.SimpleErrorResponse "Authentication context missing."
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal server error."
// @Router /auth/register/client [post]
func (controller *AuthController) RegisterClient(c *gin.Context) {
	uidVal, exists := c.Get(utils.ContextKeyUID)

	if !exists {
		log.Error().
			Msg("UID missing from context. Caller must pass through authentication middleware.")
		c.JSON(
			http.StatusUnauthorized,
			response.Error("Authentication context missing."),
		)
		return
	}

	uidStr, ok := uidVal.(string)
	if !ok || uidStr == "" {
		log.Error().Msg("Invalid UID format in context.")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Invalid UID format in context"),
		)
		return
	}

	uid, err := uuid.Parse(uidStr)
	if err != nil {
		log.Error().Msg("Invalid UID parsing in context.")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Invalid UID parsing in context"),
		)
		return
	}

	if checkIfRole(c) {
		c.JSON(
			http.StatusBadRequest,
			response.Error("User already has a role assigned"),
		)
		return
	}

	client, err := controller.AuthService.RegisterClient(c.Request.Context(), uid)
	if err != nil {
		log.Error().Err(err).Str("uid", uid.String()).Msg("Client registration failed")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Failed to register client user."),
		)
		return
	}

	if client == nil {
		log.Error().Err(err).Msg("Client registration failed")
		c.JSON(http.StatusBadRequest, response.Error("Failed to register client user"))
		return
	}

	// Dynamic data payload
	data := map[string]string{
		"uid":  client.GoogleCloudUID,
		"role": utils.FirebaseRoleUserClient,
	}

	c.JSON(
		http.StatusCreated,
		response.Success("Client registration successful.", data),
	)
}

// RegisterAdmin godoc
// @Summary Provision a new Admin user
// @Description Assigns the 'admin' role to the specified target UID in the local database. Requires caller to have 'admin' role.
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.RegistrationRequest true "Target UID to assign admin role to"
// @Success 201 {object} swagger_response.AuthRegistrationResponse "Admin user successfully provisioned."
// @Failure 400 {object} swagger_response.SimpleErrorResponse "Invalid request payload or role already assigned."
// @Failure 403 {object} swagger_response.SimpleErrorResponse "Permission denied (caller not admin)."
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal server error."
// @Router /admin/create/admin [post]
func (controller *AuthController) RegisterAdmin(c *gin.Context) {
	var req request.RegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			response.Error("Invalid request payload (TargetUID required). Error: "+err.Error()),
		)
		return
	}
	targetUID := req.TargetUID

	uid, err := uuid.Parse(targetUID)
	if err != nil {
		log.Error().Msg("Invalid UID parsing in context.")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Invalid UID parsing"),
		)
		return
	}

	if checkIfRole(c) {
		c.JSON(
			http.StatusBadRequest,
			response.Error("Target user already has a role assigned"),
		)
		return
	}

	admin, err := controller.AuthService.RegisterAdmin(c.Request.Context(), uid)
	if err != nil {
		log.Error().Err(err).Str("uid", targetUID).Msg("Admin provisioning failed")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Failed to create Admin user. Error"+err.Error()),
		)
		return
	}

	// Dynamic data payload
	data := map[string]string{
		"uid":  admin.GoogleCloudUID,
		"role": utils.FirebaseRoleAdmin,
	}

	c.JSON(
		http.StatusCreated,
		response.Success("Admin user successfully provisioned.", data),
	)
}

// RegisterVolunteer godoc
// @Summary Provision a new Volunteer user
// @Description Assigns the 'volunteer' role to the specified target UID in the local database. Requires caller to have 'admin' role.
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.RegistrationRequest true "Target UID to assign volunteer role to"
// @Success 201 {object} swagger_response.AuthRegistrationResponse "Volunteer user successfully provisioned."
// @Failure 400 {object} swagger_response.SimpleErrorResponse "Invalid request payload or role already assigned."
// @Failure 403 {object} swagger_response.SimpleErrorResponse "Permission denied (caller not admin/volunteer)."
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal server error."
// @Router /admin/create/volunteer [post]
func (controller *AuthController) RegisterVolunteer(c *gin.Context) {
	var req request.RegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			response.Error("Invalid request payload (TargetUID required). Error: "+err.Error()),
		)
		return
	}
	targetUID := req.TargetUID

	if checkIfRole(c) {
		c.JSON(
			http.StatusBadRequest,
			response.Error("Target user already has a role assigned"),
		)
		return
	}

	uid, err := uuid.Parse(targetUID)
	if err != nil {
		log.Error().Msg("Invalid UID parsing in context.")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Invalid UID parsing"),
		)
		return
	}

	volunteer, err := controller.AuthService.RegisterVolunteer(c.Request.Context(), uid)
	if err != nil {
		log.Error().Err(err).Str("uid", targetUID).Msg("Volunteer provisioning failed")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Failed to create Volunteer user. Error: "+err.Error()),
		)
		return
	}

	// Dynamic data payload
	data := map[string]string{
		"uid":  volunteer.GoogleCloudUID,
		"role": utils.FirebaseRoleVolunteer,
	}

	c.JSON(
		http.StatusCreated,
		response.Success("Volunteer user successfully provisioned.", data),
	)
}

// RevokeTokenForUser godoc
// @Summary Revoke all active tokens for a user
// @Description Forces a user to re-authenticate by revoking all their active Firebase/Auth tokens. Requires caller to have 'admin' role.
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.RegistrationRequest true "Target UID for token revocation"
// @Success 200 {object} swagger_response.GenericSuccessResponse "Token Revoked for user"
// @Failure 400 {object} swagger_response.SimpleErrorResponse "Invalid request payload."
// @Failure 403 {object} swagger_response.SimpleErrorResponse "Permission denied (caller not admin)."
// @Router /admin/revoke/token [post]
func (controller *AuthController) RevokeTokenForUser(ctx *gin.Context) {
	var req request.RegistrationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			response.Error("Invalid request payload (TargetUID required)."),
		)
		return
	}

	targetUID := req.TargetUID
	// Note: You might want to check the error returned by this service method.
	controller.AuthService.RevokeTokenForUser(ctx, targetUID)

	log.Printf("Revoked tokens for user with id: %s", targetUID)
	ctx.JSON(
		http.StatusOK,
		response.Success("Token Revoked for user.", nil),
	)
}

// LoginForDev godoc
// @Summary Authenticate and get a Firebase ID Token - Just in Development
// @Description Use test credentials to retrieve an active Bearer Token for subsequent requests.
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body request_create.TestLoginRequest true "Login Credentials"
// @Success 200 {object} swagger_response.TokenResponse "Token retrieved successfully"
// @Failure 401 {object} swagger_response.SimpleErrorResponse "Invalid credentials"
// @Router /auth/dev/login [post]
func (controller *AuthController) LoginForDev(c *gin.Context) {
	var req request_create.TestLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			response.Error("Invalid request payload."),
		)
		return
	}

	// 1. **MAP TEST USER TO FIREBASE DATA**
	var targetUID string
	var claims map[string]any

	// Define your known test users and their roles/claims here:
	switch req.Username {
	case "test_admin":
		// Use a stable, non-production UID for testing
		targetUID = "a1b2c3d4-e5f6-7890-1234-567890abcdef"
		claims = map[string]any{"role": utils.FirebaseRoleAdmin, "dev": true}
	case "test_client":
		targetUID = "a2b2c3d4-e5f6-7890-1234-567890abcdef"
		claims = map[string]any{"dev": true}
	case "test_volunteer":
		targetUID = "a3b2c3d4-e5f6-7890-1234-567890abcdef"
		claims = map[string]any{"role": utils.FirebaseRoleVolunteer, "dev": true}
	default:
		// Unknown test user
		c.JSON(
			http.StatusUnauthorized,
			response.Error("Invalid credentials. Unknown test username: "+req.Username),
		)
		return
	}

	// 2. **GENERATE FIREBASE CUSTOM TOKEN**
	// Generates a JWT signed by your server's private key, carrying the claims.
	uuid, err := uuid.Parse(targetUID)
	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Failed to generate token. Contact Andrei - uuid invalid"),
		)
		return
	}
	customToken, err := controller.AuthService.CreateCustomTokenForDev(c, uuid, claims)
	if err != nil {
		log.Error().Err(err).Str("uid", targetUID).Msg("Failed to create Firebase custom token")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Failed to generate token. Firebase Admin SDK error."),
		)
		return
	}

	jwtToken, err := controller.AuthService.ValidateCustomToken(customToken)
	if err != nil {
		log.Error().Err(err).Msg("Failed to validate firebase custom toke")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Failed to validate token. Firebase api path error"),
		)
		return
	}

	// 3. **RETURN TOKEN FOR SWAGGER USE**
	data := map[string]string{
		"token": "Bearer " + jwtToken,
	}

	c.JSON(
		http.StatusOK,
		response.Success("Token generated. Paste it into the 'Authorize' button.", data),
	)
}
