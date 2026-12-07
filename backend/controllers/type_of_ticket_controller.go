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

type TypeOfTicketController struct {
	TicketService *service.TicketService
}

func NewTypeOfTicketController(
	ticketService *service.TicketService,
) *TypeOfTicketController {
	return &TypeOfTicketController{TicketService: ticketService}
}

// @Summary Get All Type of Tickets
// @Description Retrieves all types of tickets
// @Tags type_tickets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} swagger_response.SuccessWithDataResponse "Type of Tickets retrieved successfully"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal Server Error"
// @Router /type_of_tickets [get]
func (s *TypeOfTicketController) GetAll(c *gin.Context) {
	data, err := s.TicketService.GetAllTypeOfTickets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error("Internal server error"))
		return
	}

	c.JSON(http.StatusOK, response.Success("All Type of Tickets returned", data))
}

// @Summary Get Tickets by a specific id
// @Description Retrieves the type of ticket by id
// @Tags type_tickets
// @Accept json
// @Produce json
// @Param id path string true "Type of Ticket ID (UUID)" format(uuid)
// @Security BearerAuth
// @Success 200 {object} swagger_response.SuccessWithDataResponse "Type of Ticket retrieved successfully"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal Server Error"
// @Router /type_of_tickets/{id} [get]
func (s *TypeOfTicketController) GetById(c *gin.Context) {
	id := c.Param("id")

	uid, error := uuid.Parse(id)
	if error != nil {
		c.JSON(http.StatusBadRequest, response.Error("Id invalid"))
	}

	data, err := s.TicketService.GetTypeOfTicketById(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error("Internal server error"))
		return
	}

	c.JSON(http.StatusOK, response.Success("Type of Ticket retrieved succesfully", data))
}

// @Summary Get Type of Tickets by a specific event
// @Description Retrieves the type of tickets associated with an event
// @Tags type_tickets
// @Accept json
// @Produce json
// @Param id path string true "Event ID (UUID)" format(uuid)
// @Success 200 {object} swagger_response.SuccessWithDataResponse "Type of Tickets retrieved successfully"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Internal Server Error"
// @Router /type_of_tickets/event/{id} [get]
func (s *TypeOfTicketController) GetByEventId(c *gin.Context) {
	id := c.Param("id")

	uid, error := uuid.Parse(id)
	if error != nil {
		c.JSON(http.StatusBadRequest, response.Error("Id invalid"))
	}

	data, err := s.TicketService.GetAllTypeOfTicketsByEvent(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error("Internal server error"))
		return
	}

	c.JSON(http.StatusOK, response.Success("Type of Tickets returned succesfully", data))
}

// @Summary Create a New Type of Ticket
// @Description Create a new type of ticket entry in the database.
// @Tags type_tickets
// @Accept json
// @Produce json
// @Param type_of_ticket body request_create.TypeOfTicketCreateRequest true "Type of Ticket creation request body"
// @Security BearerAuth
// @Success 201 {object} swagger_response.EventResponse
// @Failure 400 {object} swagger_response.ValidationErrorResponse "Request body validation failed"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Failed to create type of ticket"
// @Router /type_of_tickets [post]
func (controller *TypeOfTicketController) CreateTypeOfTicket(c *gin.Context) {
	var req request_create.TypeOfTicketCreateRequest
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

	type_of_ticket, err := controller.TicketService.CreateTypeOfTicket(req.ToModel())
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.Error("Failed to create type of ticket"))
		return
	}

	c.JSON(http.StatusCreated, response.Success("Type of Ticket created successfully", type_of_ticket))
}

// @Summary Create a New Type of Ticket
// @Description Create a new type of ticket entry in the database.
// @Tags type_tickets
// @Accept json
// @Produce json
// @Param type_of_ticket body request.TypeOfTicketUpdateRequest true "Type of Ticket update request body"
// @Security BearerAuth
// @Success 201 {object} swagger_response.EventResponse
// @Failure 400 {object} swagger_response.ValidationErrorResponse "Request body validation failed"
// @Failure 500 {object} swagger_response.SimpleErrorResponse "Failed to create event"
// @Router /type_of_tickets [put]
func (controller *TypeOfTicketController) UpdateTypeOfTicket(c *gin.Context) {
	typeOfTicketId := c.Param("id")
	typeOfTicketUUID, err := uuid.Parse(typeOfTicketId)
	if err != nil {
		log.Warn().Err(err).Msg("Invalid uuid")
		c.JSON(http.StatusBadRequest, response.Error("Invalid id"))
		return
	}

	var req request.TypeOfTicketUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Warn().Err(err).Msg("Form doesn't have the correct structure")
		c.JSON(http.StatusBadRequest, response.Error(err.Error()))
		return
	}

	event, err := controller.TicketService.UpdateTypeOfTicket(typeOfTicketUUID, req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update type of ticket from database")
		c.JSON(http.StatusInternalServerError, response.Error("Failed to update type of ticket"))
		return
	}

	c.JSON(http.StatusCreated, response.Success("Type of Ticket updated successfully", event))
}
