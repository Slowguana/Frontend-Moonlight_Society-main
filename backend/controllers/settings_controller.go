package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"backend/api/models/response"
	service "backend/api/services"
)

// AuthController handles HTTP requests related to authentication and user provisioning.
type SettingsController struct {
	SettingsService *service.SettingService
}

func NewSettingsController(
	settingsService *service.SettingService,
) *SettingsController {
	return &SettingsController{SettingsService: settingsService}
}

// @Summary Get Description
// @Description Retrieves the current description from settings.
// @Tags settings
// @Accept json
// @Produce json
// @Success 200 {object} swagger_response.SuccessWithDataResponse "Description retrieved successfully"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal Server Error"
// @Router /settings/description [get]
func (controller *SettingsController) GetDescription(c *gin.Context) {
	result, err := controller.SettingsService.GetDescription()
	if err != nil {
		log.Fatal().Err(err).Msg("Couldn't find description")
		c.JSON(http.StatusInternalServerError, response.Error("Internal Server Error"))
		return
	}

	c.JSON(http.StatusOK, response.Success("Description retrieved succesfully", result))
}
