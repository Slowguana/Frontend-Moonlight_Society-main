package middleware

import (
	"backend/api/utils"
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	cloudresourcemanager "google.golang.org/api/cloudresourcemanager/v1beta1"
	"google.golang.org/api/option"
)

func CloudResourceManagerMiddleware(config utils.GoogleCloudConfig) gin.HandlerFunc {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	crmService, err := cloudresourcemanager.NewService(ctx, option.WithScopes(
		"https://www.googleapis.com/auth/cloud-platform",
	))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create Google Cloud Resource Manager client: %v")
	}

	log.Debug().Msg("Google Cloud Resource Manager initialized")
	return func(c *gin.Context) {
		// Set the service client and project ID in the context.

		c.Set(utils.ContextKeyCRMService, crmService)
		c.Set(utils.ContextKeyProjectID, config.ProjectID)

		// Proceed to the next handler.
		c.Next()
	}
}

