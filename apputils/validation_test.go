package apputils_test

import (
	"testing"

	"processing_service/apputils"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestValidateUUID_Valid(t *testing.T) {
	// Test with a valid UUID
	validUUID := uuid.New().String()

	// Call the function
	err := apputils.ValidateUUID(validUUID)

	// Assertions
	assert.NoError(t, err)
}

func TestValidateUUID_Invalid(t *testing.T) {
	// Test with an invalid UUID
	invalidUUID := "invalid-uuid"

	// Call the function
	err := apputils.ValidateUUID(invalidUUID)

	// Assertions
	assert.Error(t, err)
	assert.Equal(t, "invalid UUID format", err.Error())
}

func TestValidateRequiredFields_AllPresent(t *testing.T) {
	// Test with all required fields present
	fields := map[string]string{
		"field1": "value1",
		"field2": "value2",
	}

	// Call the function
	errors := apputils.ValidateRequiredFields(fields)

	// Assertions
	assert.Empty(t, errors)
}

func TestValidateRequiredFields_Missing(t *testing.T) {
	// Test with missing required fields
	fields := map[string]string{
		"field1": "value1",
		"field2": "", // Missing value
	}

	// Call the function
	errors := apputils.ValidateRequiredFields(fields)

	// Assertions
	assert.NotEmpty(t, errors)
	assert.Len(t, errors, 1)
	assert.Equal(t, "field2", errors[0].Field)
	assert.Equal(t, "field is required", errors[0].Message)
}
