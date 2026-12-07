package routes

import (
	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"

	"backend/api/controllers"
)

func SetupSettingsRoutes(
	group *gin.RouterGroup,
	firebaseApp *firebase.App,
	settingsController *controllers.SettingsController,
) {
	settingsGroup := group.Group("/settings")
	// settingsGroup.Use(middleware.FirebaseAuthMiddleware(firebaseApp))
	// settingsGroup.Use(middleware.RoleRequired(utils.FirebaseRoleAdmin))
	{
		settingsGroup.GET("/description", settingsController.GetDescription)
	}
}
