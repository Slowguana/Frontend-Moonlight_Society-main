package request_create

type TestLoginRequest struct {
	// A test user identifier, e.g., "test_admin" or "test_client"
	Username string `json:"username" example:"test_admin" binding:"required"`
}
