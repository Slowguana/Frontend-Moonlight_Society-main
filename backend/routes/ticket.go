package routes

import (
	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"

	"backend/api/controllers"
	"backend/api/middleware"
	"backend/api/utils"
)

func SetupTicketRoutes(group *gin.RouterGroup, firebaseApp *firebase.App, ticketController *controllers.TicketController) {
	ticketGroup := group.Group("/ticket")
	{
	}

	ticketGroup.Use(middleware.FirebaseAuthMiddleware(firebaseApp))
	middleware.RoleRequired(utils.FirebaseRoleUserClient)
	{
		ticketGroup.POST("/", ticketController.ReserveTicket)
		ticketGroup.DELETE("/:id", ticketController.DeleteTicketReservation)
		ticketGroup.DELETE("/", ticketController.DeleteCart)
	}

	ticketGroup.Use(middleware.RoleRequired(utils.FirebaseRoleAdmin))
	{
		ticketGroup.GET("/event/:id", ticketController.GetTicketsByEvent)
	}
}
