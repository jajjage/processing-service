package store

import (
	"gorm.io/gorm"
)

// TestSubmissionStore is a special implementation for testing
type TestSubmissionStore struct {
	SubmissionStore
}

// NewTestSubmissionStore creates a store with a specific DB connection for testing
func NewTestSubmissionStore(db *gorm.DB) *TestSubmissionStore {
	return &TestSubmissionStore{
		SubmissionStore: SubmissionStore{
			db: db,
		},
	}
}
