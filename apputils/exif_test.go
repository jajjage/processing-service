package apputils_test

import (
	"testing"

	"processing_service/apputils"

	"github.com/stretchr/testify/assert"
)

func TestValidateGpsConsistency_SameLocation(t *testing.T) {
	lat := 1.23456789
	lon := 2.34567890

	// Same coordinates should be consistent
	isConsistent := apputils.ValidateGpsConsistency(&lat, &lon, &lat, &lon, 0.1)
	assert.True(t, isConsistent)
}

func TestValidateGpsConsistency_DifferentLocationWithinTolerance(t *testing.T) {
	lat1 := 1.23456789
	lon1 := 2.34567890
	lat2 := 1.23456800 // Very close to lat1
	lon2 := 2.34567900 // Very close to lon1

	// Coordinates within 1km tolerance should be consistent
	isConsistent := apputils.ValidateGpsConsistency(&lat1, &lon1, &lat2, &lon2, 1.0)
	assert.True(t, isConsistent)
}

func TestValidateGpsConsistency_DifferentLocationOutsideTolerance(t *testing.T) {
	lat1 := 1.23456789
	lon1 := 2.34567890
	lat2 := 1.24456789 // About 1.1km away
	lon2 := 2.35567890 // About 1.1km away

	// Coordinates outside 1km tolerance should not be consistent
	isConsistent := apputils.ValidateGpsConsistency(&lat1, &lon1, &lat2, &lon2, 1.0)
	assert.False(t, isConsistent)
}

func TestValidateGpsConsistency_MissingData(t *testing.T) {
	lat := 1.23456789
	lon := 2.34567890

	// Missing provided coordinates - should be considered consistent
	isConsistent := apputils.ValidateGpsConsistency(nil, nil, &lat, &lon, 1.0)
	assert.True(t, isConsistent)

	// Missing EXIF coordinates - should be considered consistent
	isConsistent = apputils.ValidateGpsConsistency(&lat, &lon, nil, nil, 1.0)
	assert.True(t, isConsistent)

	// Both missing - should be considered consistent
	isConsistent = apputils.ValidateGpsConsistency(nil, nil, nil, nil, 1.0)
	assert.True(t, isConsistent)
}

func TestHaversineDistance_SamePoint(t *testing.T) {
	lat := 1.23456789
	lon := 2.34567890

	distance := apputils.HaversineDistance(lat, lon, lat, lon)
	assert.Equal(t, 0.0, distance)
}

func TestHaversineDistance_KnownDistance(t *testing.T) {
	// Test with known coordinates
	// New York City (approx.)
	lat1, lon1 := 40.7128, -74.0060
	// Los Angeles (approx.)
	lat2, lon2 := 34.0522, -118.2437

	// Known distance is approximately 3944 km
	distance := apputils.HaversineDistance(lat1, lon1, lat2, lon2)

	// Allow for some tolerance in the calculation
	assert.InDelta(t, 3944.0, distance, 50.0) // Within 50km tolerance
}

// func TestExifDataFlow(t *testing.T) {
//     // Create test image with EXIF data
//     fileData := createTestImageWithExif()

//     reader := bytes.NewReader(fileData)
//     exifData, err := apputils.ExtractExifData(reader)

//     assert.NoError(t, err)
//     assert.NotNil(t, exifData)

//     if exifData.Latitude != nil {
//         t.Logf("Latitude: %v", *exifData.Latitude)
//     }
//     if exifData.Make != nil {
//         t.Logf("Make: %v", *exifData.Make)
//     }
// }
