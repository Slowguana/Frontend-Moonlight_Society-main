package utils

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

func FormatValidationError(err error) map[string]string {
	// Check if the error is specifically a ValidationErrors type
	if errs, ok := err.(validator.ValidationErrors); ok {
		// If the original error came from a JSON binding error, we can iterate
		formattedErrors := make(map[string]string)

		for _, e := range errs {
			// e.Field() gives the struct field name (e.g., "Name", "TimeOfEvent")
			fieldName := e.Field()

			// e.Tag() gives the failed validation tag (e.g., "required", "min")
			errorMessage := ""

			switch e.Tag() {
			case "required":
				// Custom message for mandatory fields
				errorMessage = fieldName + " is required and cannot be empty."
			case "email":
				errorMessage = fieldName + " must be a valid email address."
			case "min":
				// Example for length checks
				errorMessage = fieldName + " must be at least " + e.Param() + " characters long."
			default:
				// Fallback generic message
				errorMessage = fieldName + " failed validation on the '" + e.Tag() + "' rule."
			}

			// Convert Name to Title Case (e.g., TimeOfEvent -> Time Of Event)
			// and add the final error message to the map
			formattedErrors[formatFieldName(fieldName)] = errorMessage
		}
		return formattedErrors
	}

	// If it's not a validation error (e.g., unexpected JSON structure, I/O error), return nil
	return nil
}

// formatFieldName converts a struct field name (e.g., "TimeOfEvent") to a user-friendly format (e.g., "Time Of Event").
func formatFieldName(fieldName string) string {
	// Insert space before capital letters (except the first character)
	s := ""
	for i, char := range fieldName {
		if i > 0 && char >= 'A' && char <= 'Z' {
			s += " "
		}
		s += string(char)
	}
	return strings.TrimSpace(s)
}
