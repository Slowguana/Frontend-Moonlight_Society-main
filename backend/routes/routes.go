package routes

import (
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"backend/api/controllers"
	"backend/api/database"
	_ "backend/api/docs"
	"backend/api/middleware"
	service "backend/api/services"
	"backend/api/utils"
)

func SetupRouter(config *utils.Config) *gin.Engine {
	if utils.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()

	firebaseApp := middleware.CreateFirebaseApp(config.Firebase)
	databaseApp := database.InitializeDB(config.DB)

	router.Use(gin.Recovery())
	router.Use(middleware.ZerologMiddleware())
	router.Use(database.DBMiddleware(databaseApp))
	// router.Use(middleware.CloudResourceManagerMiddleware(config.GoogleCloud))
	router.Use(middleware.FirebaseAppMiddleware(firebaseApp))
	// router.Use(utils.ConfigMiddleware(*config))
	if !config.Mode {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	if config.Mode {
		router.TrustedPlatform = "X-Forwarded-For"
		log.Println("Running in production mode. TrustedPlatform set to X-Forwarded-For.")
	} else {
		log.Println("Running in development mode.")
	}

	firebaseService := service.NewFirebaseService(firebaseApp, config)
	adminService := service.NewAdminService(databaseApp)
	volunteerService := service.NewVolunteerService(databaseApp)
	userService := service.NewUserClientService(databaseApp)
	eventService := service.NewEventService(databaseApp)
	// thresholdService := service.NewThresholdService(databaseApp)
	ticketService := service.NewTicketService(databaseApp)
	settingsService := service.NewSettingService(databaseApp)

	authService := service.NewAuthService(
		databaseApp,
		*firebaseService,
		*adminService,
		*volunteerService,
		*userService,
	)

	authController := controllers.NewAuthController(authService)
	adminController := controllers.NewAdminController(authService)
	eventController := controllers.NewEventController(eventService)
	ticketController := controllers.NewTicketController(ticketService)
	settingsController := controllers.NewSettingsController(settingsService)
	typeOfTicketController := controllers.NewTypeOfTicketController(ticketService)

	SetupAuthRoutes(&router.RouterGroup, config, firebaseApp, authController)
	SetupAdminRoutes(
		&router.RouterGroup,
		firebaseApp,
		authController,
		adminController,
		ticketController,
	)
	SetupEventRoutes(&router.RouterGroup, firebaseApp, eventController)
	SetupTicketRoutes(&router.RouterGroup, firebaseApp, ticketController)
	SetupSettingsRoutes(&router.RouterGroup, firebaseApp, settingsController)
	SetupTypeOfTickets(&router.RouterGroup, firebaseApp, typeOfTicketController)

	return router
}
