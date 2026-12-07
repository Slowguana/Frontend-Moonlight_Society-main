package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"backend/api/models/request"
	"backend/api/models/response"
	service "backend/api/services"
	"backend/api/utils"
)

type TicketController struct {
	TicketService *service.TicketService
}

func NewTicketController(
	ticketService *service.TicketService,
) *TicketController {
	return &TicketController{TicketService: ticketService}
}


// @Summary Reserve a Ticket
// @Description Reserves a ticket for a predetermined period of time
// @Tags ticket
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param reserve_ticket body request.ReserveTicketRequest true "Reserve Ticket Request"
// @Success 201 {object} swagger_response.EventResponse
// @Failure 400 {object} swagger_response.ValidationErrorResponse "Request body validation failed"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Failed to create event"
// @Router /ticket [post]
func (controller *TicketController) ReserveTicket(c *gin.Context) {
	var request request.ReserveTicketRequest

	uidVal, exists := c.Get(utils.ContextKeyUID)

	if !exists {
		log.Fatal().
			Msg("UID missing from context. Caller must pass through authentication middleware.")
		c.JSON(http.StatusInternalServerError, response.Error("Internal Server Error"))
		return
	}

	uidStr, ok := uidVal.(string)
	if !ok || uidStr == "" {
		log.Fatal().Msg("Invalid UID format in context.")
		c.JSON(http.StatusInternalServerError, response.Error("Internal Server Error"))
		return
	}

	uid, err := uuid.Parse(uidStr)
	if err != nil {
		log.Fatal().Msg("Invalid UID parsing in context.")
		c.JSON(http.StatusInternalServerError, response.Error("Internal server error"))
		return
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		log.Warn().Err(err).Msg("Form doesn't have the correct structure")
		if formattedErrors := utils.FormatValidationError(err); formattedErrors != nil {
			c.JSON(
				http.StatusBadRequest,
				response.ErrorWithData("Validation failed for request body", formattedErrors),
			)
			return
		}
		c.JSON(http.StatusBadRequest, response.Error("Invalid request format"))
		return
	}

	tickets, error := controller.TicketService.ReserveTicket(
		request.TypeOfTicketID,
		uid,
		request.Quantity,
	)
	if error != nil {
		log.Error().Err(error).Msg("Couldn't reserve ticket")
		c.JSON(http.StatusInternalServerError, response.Error("Couldn't reserve ticket"))
		return
	}

	c.JSON(
		http.StatusCreated,
		response.Success("Reservations created succesfully", tickets),
	)
}

// TODO: Implement
func (controller *TicketController) DeleteTicketReservation(c *gin.Context) {}

// @Summary Get Tickets by a specific event
// @Description Retrieves the tickets associated with an event
// @Tags tickets
// @Accept json
// @Produce json
// @Param id path string true "Event ID (UUID)" format(uuid)
// @Security BearerAuth
// @Success 200 {object} swagger_response.SuccessWithDataResponse "Tickets retrieved successfully"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal Server Error"
// @Router /ticket/event/{id} [get]
func (controller *TicketController) GetTicketsByEvent(c *gin.Context) {
	id := c.Param("id")

	uid, error := uuid.Parse(id)
	if error != nil {
		c.JSON(http.StatusBadRequest, response.Error("Id invalid"))
	}

	result, error := controller.TicketService.GetAllTicketsByEvent(uid)
	if error != nil {
		c.JSON(http.StatusInternalServerError, response.Error("Couldn't retrieve tickets"))
		return
	}

	c.JSON(http.StatusOK, response.Success("Tickets retrieved succesfully", result))
}

// @Summary Delete Cart
// @Description Deletes Cart and all the reservations
// @Tags tickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} swagger_response.SuccessWithDataResponse "Cart deleted succesfully"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal Server Error"
// @Router /ticket [delete]
func (controller *TicketController) DeleteCart(c *gin.Context) {
	uidVal, exists := c.Get(utils.ContextKeyUID)

	if !exists {
		log.Error().
			Msg("UID missing from context. Caller must pass through authentication middleware.")
		c.JSON(http.StatusUnauthorized, response.Error("Authentication context missing."))
		return
	}

	uidStr, ok := uidVal.(string)
	if !ok || uidStr == "" {
		log.Error().Msg("Invalid UID format in context.")
		c.JSON(http.StatusInternalServerError, response.Error("Internal server error"))
		return
	}

	uid, err := uuid.Parse(uidStr)
	if err != nil {
		log.Error().Msg("Invalid UID parsing in context.")
		c.JSON(http.StatusInternalServerError, response.Error("Internal server error"))
		return
	}

	error := controller.TicketService.DeleteAllTicketReservationsForUser(uid)
	if error != nil {
		c.JSON(http.StatusInternalServerError, response.Error("Couldn't delete reservations"))
		return
	}

	c.JSON(http.StatusOK, response.Success("Reservations deleted succesfully", "Reservations deleted succesfully"))
	}
