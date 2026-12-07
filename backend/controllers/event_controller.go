package controllers

import (
	"net/http"
	"strconv"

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
type EventController struct {
	EventService *service.EventService
}

func NewEventController(
	eventService *service.EventService,
) *EventController {
	return &EventController{EventService: eventService}
}

// @Summary Get Events with Pagination
// @Description Get a paginated list of events.
// @Tags events
// @Accept json
// @Produce json
// @Param page query int false "Page number (0-indexed)" default(0)
// @Param pageSize query int false "Number of items per page" default(10)
// @Success 200 {object} swagger_response.PaginatedEventsResponse
// @Failure 400 {object} swagger_response.SimpleErrorResponse "Invalid page or pageSize format"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Failed to get events from database"
// @Router /eveniment/ [get]
func (controller *EventController) GetEventByPage(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "0")
	pageSizeStr := c.DefaultQuery("pageSize", "10")

	page, error := strconv.Atoi(pageStr)
	if error != nil {
		log.Error().Err(error).Msg("Couldn't parse page")
		c.JSON(
			http.StatusBadRequest,
			response.Error("Page is not a number"),
		)
		return
	}

	pageSize, error := strconv.Atoi(pageSizeStr)

	if error != nil {
		log.Error().Err(error).Msg("Couldn't parse page size")
		c.JSON(
			http.StatusBadRequest,
			response.Error("PageSize is not a number"),
		)
		return
	}

	events, err := controller.EventService.GetPaginated(page, pageSize)
	if err != nil {
		log.Error().Err(err).Msg("Failed getting events from database")
		c.JSON(
			http.StatusInternalServerError,
			response.Error("Failed to get events"),
		)
		return
	}

	c.JSON(http.StatusCreated, response.Success("Events successfully retrieved", events))
}

// @Summary Get Event by ID
// @Description Get a single event by its UUID identifier.
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID (UUID)" format(uuid)
// @Success 200 {object} swagger_response.EventResponse
// @Failure 400 {object} swagger_response.SimpleErrorResponse "Invalid ID format or event not found"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal Server Error"
// @Router /eveniment/{id} [get]
func (controller *EventController) GetEventByID(c *gin.Context) {
	id := c.Param("id")
	eventId, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error("Id is invalid"))
		return
	}

	event, err := controller.EventService.GetByID(eventId)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.Error("Object could not be found"))
		return
	}

	c.JSON(http.StatusOK, response.Success("Event retrieved successfully", event))
}

// @Summary Create a New Event
// @Description Create a new event entry in the database.
// @Tags events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param event body request_create.EventCreateRequest true "Event creation request body"
// @Success 201 {object} swagger_response.EventResponse
// @Failure 400 {object} swagger_response.ValidationErrorResponse "Request body validation failed"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Failed to create event"
// @Router /eveniment [post]
func (controller *EventController) CreateEvent(c *gin.Context) {
	var req request_create.EventCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Warn().Err(err).Msg("Form doesn't have the correct structure")
		if formattedErrors := utils.FormatValidationError(err); formattedErrors != nil {
			c.JSON(
				http.StatusBadRequest,
				response.ErrorWithData("Validation failed for request body.", formattedErrors),
			)
			return
		}
		c.JSON(http.StatusBadRequest, response.Error("Invalid request format"))
		return
	}

	event, err := controller.EventService.CreateEvent(req.ToModel())
	if err != nil {
		log.Error().Err(err).Msg("Failed to create event from database")
		c.JSON(http.StatusInternalServerError, response.Error("Failed to create event"))
		return
	}

	c.JSON(http.StatusCreated, response.Success("Event created successfully", event))
}

// @Summary Update an Existing Event
// @Description Update the details of an existing event by its UUID.
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID (UUID)" format(uuid)
// @Security BearerAuth
// @Param event body request.EventUpdateRequest true "Event update request body"
// @Success 201 {object} swagger_response.EventResponse
// @Failure 400 {object} swagger_response.SimpleErrorResponse "Invalid ID format or invalid request body"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Failed to update event"
// @Router /eveniment/{id} [put]
func (controller *EventController) UpdateEvent(c *gin.Context) {
	eventId := c.Param("id")
	eventUUID, err := uuid.Parse(eventId)
	if err != nil {
		log.Warn().Err(err).Msg("Invalid uuid")
		c.JSON(http.StatusBadRequest, response.Error("Invalid id"))
		return
	}

	var req request.EventUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Warn().Err(err).Msg("Form doesn't have the correct structure")
		c.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	event, err := controller.EventService.UpdateEvent(eventUUID, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update event from database")
		c.JSON(http.StatusInternalServerError, response.Error("Failed to update event"))
		return
	}

	c.JSON(http.StatusCreated, response.Success("Event updated successfully", event))
}

// @Summary Delete an Event
// @Description Delete an event from the database using its UUID.
// @Tags events
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)" format(uuid)
// @Success 201 {object} swagger_response.GenericSuccessResponse "Event deleted successfully"
// @Failure 400 {object} swagger_response.SimpleErrorResponse "Invalid ID format"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Failed to delete event"
// @Router /eveniment/{id} [delete]
func (controller *EventController) DeleteEvent(c *gin.Context) {
	eventId := c.Param("id")
	eventUUID, err := uuid.Parse(eventId)
	if err != nil {
		log.Warn().Err(err).Msg("Invalid uuid")
		c.JSON(http.StatusBadRequest, response.Error("Invalid id"))
		return
	}

	err = controller.EventService.DeleteEvent(eventUUID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to deleted event from database")
		c.JSON(http.StatusInternalServerError, response.Error("Failed to deleted event"))
		return
	}

	c.JSON(http.StatusCreated, response.Success("Event deleted successfully", nil))
}
