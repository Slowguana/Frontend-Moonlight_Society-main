package main

import (
	"backend/api/routes"
	"backend/api/utils"
)

// @title Backend API
// @version 0.1
// @description This is the documentation for the backend
// @host localhost:8080
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @type apiKey
func main() {
	config, err := utils.LoadConfig()
	if err != nil {
		println("Loading environment has failed.")
		return
	}
	utils.SetupLogger(config.Logs)

	router := routes.SetupRouter(config)

	router.Run(":" + config.Port)
}
