package apputils

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"
)

// ExifData represents the extracted EXIF data from an image
type ExifData struct {
	Latitude         *float64
	Longitude        *float64
	DateTimeOriginal *time.Time
	DateTimeModified *time.Time
	DateTimeCreated  *time.Time
	Make             *string
	Model            *string
}

// ExtractExifData extracts EXIF data from an image file
func ExtractExifData(reader io.Reader) (*ExifData, error) {
	exifData, err := exif.Decode(reader)
	if err != nil {
		if errors.Is(err, io.EOF) || strings.Contains(err.Error(), "no EXIF data") {
			return &ExifData{}, nil
		}

		return nil, fmt.Errorf("unable to decode EXIF data: %w", err)
	}

	result := &ExifData{}
	extractGpsData(exifData, result)
	extractDateTimeData(exifData, result)
	extractCameraData(exifData, result)

	return result, nil
}

func extractGpsData(exifData *exif.Exif, result *ExifData) {
	if lat, lon, err := exifData.LatLong(); err == nil {
		result.Latitude = &lat
		result.Longitude = &lon
	}
}

func extractDateTimeData(exifData *exif.Exif, result *ExifData) {
	referenceLocation := time.UTC

	if dateTimeOriginal, err := exifData.DateTime(); err == nil {
		result.DateTimeOriginal = &dateTimeOriginal
		referenceLocation = dateTimeOriginal.Location()
	}

	if dtDigitized, err := exifData.Get(exif.DateTimeDigitized); err == nil {
		if dtStr, err := dtDigitized.StringVal(); err == nil {
			if parsed, err := time.ParseInLocation("2006:01:02 15:04:05", dtStr, referenceLocation); err == nil {
				result.DateTimeCreated = &parsed
			}
		}
	}

	if modifyDate, err := exifData.Get(exif.DateTime); err == nil {
		if modifyStr, err := modifyDate.StringVal(); err == nil {
			if parsed, err := time.ParseInLocation("2006:01:02 15:04:05", modifyStr, referenceLocation); err == nil {
				result.DateTimeModified = &parsed
			}
		}
	}
}

func extractCameraData(exifData *exif.Exif, result *ExifData) {
	if makeTag, err := exifData.Get(exif.Make); err == nil {
		if makeStr, err := makeTag.StringVal(); err == nil {
			cleanMake := cleanString(makeStr)
			if cleanMake != "" {
				result.Make = &cleanMake
			}
		}
	}

	if modelTag, err := exifData.Get(exif.Model); err == nil {
		if modelStr, err := modelTag.StringVal(); err == nil {
			cleanModel := cleanString(modelStr)
			if cleanModel != "" {
				result.Model = &cleanModel
			}
		}
	}
}

// ValidateGpsConsistency checks if provided GPS coordinates are consistent with EXIF GPS coordinates
func ValidateGpsConsistency(
	providedLat, providedLon, exifLat, exifLon *float64,
	tolerance float64,
) bool {
	// If we don't have both sets of coordinates, we can't validate
	if (providedLat == nil || providedLon == nil) || (exifLat == nil || exifLon == nil) {
		return true // No validation possible, so we consider it consistent
	}

	// Calculate distance between the two points using haversine formula
	distance := HaversineDistance(*providedLat, *providedLon, *exifLat, *exifLon)

	// Check if distance is within tolerance (in kilometers)
	return distance <= tolerance
}

// HaversineDistance calculates the great circle distance between two points on Earth
func HaversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371.0 // Earth's radius in kilometers

	// Convert degrees to radians
	lat1Rad := lat1 * math.Pi / 180
	lon1Rad := lon1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	lon2Rad := lon2 * math.Pi / 180

	// Haversine formula
	dLat := lat2Rad - lat1Rad
	dLon := lon2Rad - lon1Rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

func cleanString(s string) string {
	// Remove null bytes and trim whitespace
	result := ""

	for _, r := range s {
		if r != 0 {
			result += string(r)
		}
	}

	return strings.TrimSpace(result)
}
