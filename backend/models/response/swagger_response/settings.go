package swagger_response

type SuccessWithDataResponse struct {
	Message string  `json:"message"         example:"Description retrieved successfully"`
	Error   *string `json:"error,omitempty"`
	Data    string  `json:"data"`
}
