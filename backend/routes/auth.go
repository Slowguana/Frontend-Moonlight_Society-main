package routes

import (
	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"

	"backend/api/controllers"
	"backend/api/middleware"
	"backend/api/utils"
)

func SetupAuthRoutes(
	group *gin.RouterGroup,
	config *utils.Config,
	firebaseApp *firebase.App,
	authController *controllers.AuthController,
) {
	authGroup := group.Group("/auth")

	if !config.Mode {
		devGroup := authGroup.Group("/dev")
		{
			devGroup.POST("/login", authController.LoginForDev)
		}
	}

	authGroup.Use(middleware.FirebaseAuthMiddleware(firebaseApp))
	{
		authGroup.POST("/register/client", authController.RegisterClient)
	}
}
