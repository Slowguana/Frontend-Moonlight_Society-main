package routes

import (
	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"

	"backend/api/controllers"
	"backend/api/middleware"
	"backend/api/utils"
)

func SetupAdminRoutes(
	group *gin.RouterGroup,
	firebaseApp *firebase.App,
	authController *controllers.AuthController,
	adminController *controllers.AdminController,
	ticketController *controllers.TicketController,
) {
	adminGroup := group.Group("/admin")
	adminGroup.Use(middleware.FirebaseAuthMiddleware(firebaseApp))
	adminGroup.Use(middleware.RoleRequired(utils.FirebaseRoleAdmin))
	{
		adminGroup.POST("/create/admin", authController.RegisterAdmin)
		adminGroup.POST("/create/volunteer", authController.RegisterVolunteer)
		adminGroup.POST("/revoke/token", authController.RevokeTokenForUser)
	}
}
