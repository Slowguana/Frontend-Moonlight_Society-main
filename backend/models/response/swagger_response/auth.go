package swagger_response

// AuthSuccessData represents the specific data payload for successful registration endpoints.
type AuthSuccessData struct {
	UID  string `json:"uid"  example:"00000000-0000-0000-0000-000000000001"`
	Role string `json:"role" example:"client_user"`
}

// AuthRegistrationResponse wraps the generic APIResponse for Swaggo documentation of successful registration.
// It explicitly sets the 'Data' field type.
type AuthRegistrationResponse struct {
	Message string          `json:"message"         example:"Client registration successful."`
	Error   *string         `json:"error,omitempty"`
	Data    AuthSuccessData `json:"data"`
}

// GenericSuccessResponse is for endpoints that return only a message (like DELETE/PUT) with no data payload.
type GenericSuccessResponse struct {
	Message string  `json:"message"         example:"Token Revoked for user"`
	Error   *string `json:"error,omitempty"`
	Data    *string `json:"data,omitempty"` // Data is explicitly nil/omitted
}

// SimpleErrorResponse is used for documenting error responses when no data is returned.
// It explicitly documents that the error field will be present and not nil.
type SimpleErrorResponse struct {
	Message string  `json:"message"        example:"Authentication context missing."`
	Error   string  `json:"error"          example:"Authentication context missing."`
	Data    *string `json:"data,omitempty"`
}

// TokenData represents the specific data payload for the successful login endpoint.
type TokenData struct {
	Token string `json:"token" example:"eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOiJleGFtcGxlLXVpZCIsImV4cCI6MTU2MDQyNjI0MH0.SflKxwRMTFN..."` // A valid Firebase ID Token
}

// TokenResponse wraps the generic APIResponse for Swaggo documentation of successful login.
type TokenResponse struct {
	Message string    `json:"message"         example:"Login successful. Token retrieved."`
	Error   *string   `json:"error,omitempty"`
	Data    TokenData `json:"data"`
}
