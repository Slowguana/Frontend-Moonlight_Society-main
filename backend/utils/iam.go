package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"google.golang.org/api/cloudresourcemanager/v3"
)

const (
	ContextKeyCRMService = "google.cloud.crm.service"
	ContextKeyProjectID  = "google.cloud.crm.projectID"
)

// CloudResourceManagerMiddleware injects a pre-initialized Google Cloud
// Resource Manager client and the project ID into the Gin context.

// GetCloudResourceManagerService retrieves the pre-initialized Google Cloud
// Resource Manager service and project ID from the Gin context.
// It is intended for use inside your Gin handlers.
func GetCloudResourceManagerService(c *gin.Context) (*cloudresourcemanager.Service, string) {
	service, exists := c.Get(ContextKeyCRMService)
	if !exists {
		// This should not happen if the middleware is correctly placed.
		log.Fatal().Msg("Google Cloud Resource Manager service not found in context")
	}

	projectID, exists := c.Get(ContextKeyProjectID)
	if !exists {
		log.Fatal().Msg("Google Cloud Project ID not found in context")
	}

	return service.(*cloudresourcemanager.Service), projectID.(string)
}
