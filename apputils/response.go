package apputils

// ErrorResponse represents a standard error response
type ErrorResponse struct {
	Error string `json:"error" example:"error message"`
}

// SuccessResponse represents a standard success response
type SuccessResponse struct {
	Message string `json:"message" example:"operation completed successfully"`
}

// SuccessResponseWithID represents a standard success response with ID
type SuccessResponseWithID struct {
	Message string `json:"message" example:"operation completed successfully"`
	ID      string `json:"id"      example:"550e8400-e29b-41d4-a716-446655440000"`
}
