package models

// ErrorResponse an error response with optional data field.
type ErrorResponse struct {
	// Data additional structured error data, if any.
	Data *map[string]interface{} `json:"data,omitempty"`

	// Message
	Message string `json:"message"`
}
