package routes

import (
	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"

	"backend/api/controllers"
	"backend/api/middleware"
	"backend/api/utils"
)

func SetupEventRoutes(
	group *gin.RouterGroup,
	firebaseApp *firebase.App,
	eventController *controllers.EventController,
) {
	eventsGroup := group.Group("/eveniment")
	{
		eventsGroup.GET("/", eventController.GetEventByPage)
		eventsGroup.GET("/:id", eventController.GetEventByID)
	}

	eventsGroup.Use(middleware.FirebaseAuthMiddleware(firebaseApp))
	eventsGroup.Use(middleware.RoleRequired(utils.FirebaseRoleAdmin))
	{
		eventsGroup.POST("/", eventController.CreateEvent)
		eventsGroup.PUT("/:id", eventController.UpdateEvent)
		eventsGroup.DELETE("/:id", eventController.DeleteEvent)
	}
}
