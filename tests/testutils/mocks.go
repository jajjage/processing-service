package testutils

import (
	"context"
	"fmt"
	"mime/multipart"

	"processing_service/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// MockSubmissionStore is a mock implementation of SubmissionStoreInterface
type MockSubmissionStore struct {
	mock.Mock
}

func (m *MockSubmissionStore) CreateValidatedSubmission(
	ctx context.Context,
	submission *models.Submission,
) error {
	args := m.Called(ctx, submission)
	if err := args.Error(0); err != nil {
		return fmt.Errorf("mock CreateValidatedSubmission error: %w", err)
	}

	return nil
}

func (m *MockSubmissionStore) GetSubmissionByID(
	ctx context.Context,
	id uuid.UUID,
) (*models.Submission, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		if err := args.Error(1); err != nil {
			return nil, fmt.Errorf("mock GetSubmissionByID error: %w", err)
		}

		return nil, nil
	}

	submission, ok := args.Get(0).(*models.Submission)
	if !ok {
		if err := args.Error(1); err != nil {
			return nil, fmt.Errorf("mock GetSubmissionByID type assertion error: %w", err)
		}

		return nil, fmt.Errorf("mock GetSubmissionByID: unexpected type for first return value")
	}

	if err := args.Error(1); err != nil {
		return submission, fmt.Errorf("mock GetSubmissionByID error: %w", err)
	}

	return submission, nil
}

func (m *MockSubmissionStore) DeleteSubmission(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	if err := args.Error(0); err != nil {
		return fmt.Errorf("mock DeleteSubmission error: %w", err)
	}

	return nil
}

func (m *MockSubmissionStore) IsDuplicateHash(ctx context.Context, hash string) (bool, error) {
	args := m.Called(ctx, hash)
	if err := args.Error(1); err != nil {
		return args.Bool(0), fmt.Errorf("mock IsDuplicateHash error: %w", err)
	}

	return args.Bool(0), nil
}

func (m *MockSubmissionStore) CreatePendingSubmission(
	ctx context.Context,
	submission *models.Submission,
) error {
	args := m.Called(ctx, submission)
	if err := args.Error(0); err != nil {
		return fmt.Errorf("mock CreatePendingSubmission error: %w", err)
	}

	return nil
}

// MockFileHeader implements multipart.FileHeader for testing
type MockFileHeader struct {
	FilenameVal string
	SizeVal     int64
	DataVal     []byte
}

func (m *MockFileHeader) Open() (multipart.File, error) {
	return &MockFile{Data: m.DataVal, Size: m.SizeVal}, nil
}

func (m *MockFileHeader) Filename() string {
	return m.FilenameVal
}

func (m *MockFileHeader) Size() int64 {
	return m.SizeVal
}

// MockFile implements multipart.File for testing
type MockFile struct {
	Data []byte
	Size int64
	Pos  int64
}

func (m *MockFile) Read(p []byte) (n int, err error) {
	if m.Pos >= m.Size {
		return 0, fmt.Errorf("EOF")
	}

	n = copy(p, m.Data[m.Pos:])
	m.Pos += int64(n)

	if m.Pos >= m.Size {
		err = fmt.Errorf("EOF")
	}

	return n, err
}

func (m *MockFile) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case 0: // Seek from beginning
		m.Pos = offset
	case 1: // Seek from current position
		m.Pos += offset
	case 2: // Seek from end
		m.Pos = m.Size + offset
	}

	if m.Pos < 0 {
		m.Pos = 0
	} else if m.Pos > m.Size {
		m.Pos = m.Size
	}

	return m.Pos, nil
}

func (m *MockFile) Close() error {
	return nil
}

func (m *MockFile) ReadAt(p []byte, off int64) (n int, err error) {
	// Not implemented for this test
	return 0, nil
}

func (m *MockFile) ContentType() string {
	return "image/png"
}
