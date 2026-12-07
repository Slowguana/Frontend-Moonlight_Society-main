package middleware

import (
	"context"
	"net/http"
	"strings"

	firebase "firebase.google.com/go/v4"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"google.golang.org/api/option"

	"backend/api/utils"
)

// FirebaseAppMiddleware attaches the firebase.App instance to the Gin context.
// This allows any subsequent handler or middleware to retrieve the application instance.
func FirebaseAppMiddleware(app *firebase.App) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(utils.ContextKeyFirebaseApp, app)
		c.Next()
	}
}

func CreateFirebaseApp(config utils.FirebaseConfig) *firebase.App {
	opt := option.WithCredentialsFile(config.Path)

	firebaseApp, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatal().Err(err).Msg("Couldn't authenticate to firebase")
	}

	log.Print("Firebase app initialized")
	return firebaseApp
}

func GetFirebaseApp(context *gin.Context) *firebase.App {
	app, ok := context.Get(utils.ContextKeyFirebaseApp)
	if !ok {
		log.Fatal().Msg("Couldn't get firebase app")
	}
	return app.(*firebase.App)
}

// FirebaseAuthMiddleware verifies the Firebase ID token and injects user UID and Role into the Gin context.
// It requires the Bearer token in the Authorization header.
func FirebaseAuthMiddleware(app *firebase.App) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(
				http.StatusUnauthorized,
				gin.H{"error": "Authorization header format must be Bearer <token>"},
			)
			c.Abort()
			return
		}
		idToken := parts[1]

		authClient, err := app.Auth(context.Background())
		if err != nil {
			log.Error().Err(err).Msg("Failed to get Firebase Auth client")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Service Error"})
			c.Abort()
			return
		}

		// Verify the token
		token, err := authClient.VerifyIDTokenAndCheckRevoked(c.Request.Context(), idToken)
		if err != nil {
			log.Warn().Err(err).Msg("Invalid Firebase ID token")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Extract UID and Role, then store in context
		c.Set(utils.ContextKeyUID, token.UID)

		if role, ok := token.Claims[utils.FirebaseClaimKeyRole]; ok {
			if roleStr, isString := role.(string); isString {
				c.Set(utils.ContextKeyRole, roleStr)
			}
		}

		c.Next()
	}
}

// GetUserContext retrieves the authenticated user's UID and Role from the Gin context.
func GetUserContext(c *gin.Context) (uid string, role string) {
	uidVal, exists := c.Get(utils.ContextKeyUID)
	if exists {
		uid = uidVal.(string)
	}

	roleVal, exists := c.Get(utils.ContextKeyRole)
	if exists {
		role = roleVal.(string)
	}
	return uid, role
}

// RoleRequired is a Gin middleware generator that restricts access based on the user's role.
func RoleRequired(requiredRoles ...string) gin.HandlerFunc {
	requiredMap := make(map[string]bool)
	for _, role := range requiredRoles {
		requiredMap[role] = true
	}

	return func(c *gin.Context) {
		_, userRole := GetUserContext(c)

		if userRole == "" || !requiredMap[userRole] {
			log.Warn().
				Str("required_roles", strings.Join(requiredRoles, ",")).
				Str("user_role", userRole).
				Msg("Access denied due to insufficient role")
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: insufficient privileges"})
			c.Abort()
			return
		}

		c.Next()
	}
}
