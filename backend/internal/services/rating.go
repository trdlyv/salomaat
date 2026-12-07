package services

import (
	"database/sql"
	"math"
)

// IsValidScore validates that score is within [0.1, 5.0] in 0.1 increments.
func IsValidScore(score float64) bool {
	if math.IsNaN(score) || math.IsInf(score, 0) {
		return false
	}
	if score < 0.1-1e-9 || score > 5.0+1e-9 {
		return false
	}
	scaled := score * 10.0
	return math.Abs(math.Round(scaled)-scaled) < 1e-6
}

// NormalizeScore rounds a valid score cleanly to 1 decimal place.
func NormalizeScore(score float64) float64 {
	return math.Round(score*10.0) / 10.0
}

// RecalculateUserRating updates cached rating_avg and rating_count on users table.
func RecalculateUserRating(db *sql.DB, userID int64) error {
	_, err := db.Exec(`
		UPDATE users
		SET rating_avg = COALESCE((SELECT ROUND(AVG(score), 1) FROM ratings WHERE target_user_id = ?), 0.0),
		    rating_count = (SELECT COUNT(*) FROM ratings WHERE target_user_id = ?),
		    updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?
	`, userID, userID, userID)
	return err
}

// RecalculatePropertyRating updates cached rating_avg and rating_count on properties table.
func RecalculatePropertyRating(db *sql.DB, propertyID int64) error {
	_, err := db.Exec(`
		UPDATE properties
		SET rating_avg = COALESCE((SELECT ROUND(AVG(score), 1) FROM ratings WHERE property_id = ?), 0.0),
		    rating_count = (SELECT COUNT(*) FROM ratings WHERE property_id = ?),
		    updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?
	`, propertyID, propertyID, propertyID)
	return err
}
