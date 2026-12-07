package response

// APIResponse provides a consistent structure for all API returns.
type APIResponse struct {
	// Message is a human-readable string describing the result of the operation.
	Message string `json:"message"`

	// Error holds an error string or code. It is omitted if nil.
	Error *string `json:"error,omitempty"`

	// Data holds the actual payload (e.g., a User struct, a list, etc.). It is omitted if nil.
	Data any `json:"data,omitempty"`
}

// Success returns a successful APIResponse with data.
func Success(msg string, data any) APIResponse {
	return APIResponse{
		Message: msg,
		Data:    data,
	}
}

// Error returns an APIResponse containing an error message.
func Error(msg string) APIResponse {
	return APIResponse{
		Error: &msg,
	}
}

func ErrorWithData(msg string, data any) APIResponse {
	return APIResponse{
		Error: &msg,
		Data:  data,
	}
}
