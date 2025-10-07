package apputils

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors represents a collection of validation errors
type ValidationErrors []ValidationError

// Error implements the error interface
func (ve ValidationErrors) Error() string {
	msgs := make([]string, 0, len(ve))
	for _, err := range ve {
		msgs = append(msgs, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}

	return strings.Join(msgs, "; ")
}

// ValidateUUID validates a UUID string
func ValidateUUID(uuidStr string) error {
	_, err := uuid.Parse(uuidStr)
	if err != nil {
		return fmt.Errorf("invalid UUID format")
	}

	return nil
}

// ValidateFileSize validates that a file is within the size limit
func ValidateFileSize(file *multipart.FileHeader, maxSize int64) error {
	if file.Size > maxSize {
		return fmt.Errorf("file size exceeds limit of %d bytes", maxSize)
	}

	return nil
}

// ValidateFileType validates that a file is of an allowed type
func ValidateFileType(file *multipart.FileHeader, allowedTypes map[string]bool) error {
	// Open file to check MIME type
	openFile, err := file.Open()
	if err != nil {
		return fmt.Errorf("unable to open file")
	}

	defer func() {
		_ = openFile.Close()
	}()

	// Get MIME type
	buffer := make([]byte, 512)

	_, err = openFile.Read(buffer)
	if err != nil {
		// close file and return error
		_ = openFile.Close()
		return fmt.Errorf("unable to read file")
	}

	contentType := http.DetectContentType(buffer)
	if !allowedTypes[contentType] {
		return fmt.Errorf("invalid file type: %s", contentType)
	}

	return nil
}

// ValidateRequiredFields validates that all required fields are present
func ValidateRequiredFields(fields map[string]string) ValidationErrors {
	var errors ValidationErrors

	for field, value := range fields {
		if value == "" {
			errors = append(errors, ValidationError{
				Field:   field,
				Message: "field is required",
			})
		}
	}

	return errors
}
