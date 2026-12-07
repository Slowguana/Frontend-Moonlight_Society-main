package routes

import (
	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"

	"backend/api/controllers"
	"backend/api/middleware"
	"backend/api/utils"
)

func SetupTypeOfTickets(
	group *gin.RouterGroup,
	firebaseApp *firebase.App,
	typeOfTicketController *controllers.TypeOfTicketController,
) {
	ticketGroup := group.Group("/type_of_tickets")
	{
		ticketGroup.GET("/event/:id", typeOfTicketController.GetByEventId)
	}

	ticketGroup.Use(middleware.FirebaseAuthMiddleware(firebaseApp))
	ticketGroup.Use(middleware.RoleRequired(utils.FirebaseRoleAdmin))
	{
		ticketGroup.GET("", typeOfTicketController.GetAll)
		ticketGroup.GET("/:id", typeOfTicketController.GetById)
		ticketGroup.POST("/", typeOfTicketController.CreateTypeOfTicket)
		ticketGroup.PUT("/", typeOfTicketController.UpdateTypeOfTicket)
	}
}
