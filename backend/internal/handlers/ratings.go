package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
	"cyberstay/internal/services"
)

type ratingRequest struct {
	TargetType   string  `json:"target_type"`
	TargetUserID *int64  `json:"target_user_id"`
	PropertyID   *int64  `json:"property_id"`
	Score        float64 `json:"score"`
	Comment      string  `json:"comment"`
}

// SubmitRating creates or updates a 0.1-5.0 rating for a user, landlord, or property.
func (e *Env) SubmitRating(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	var req ratingRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	if !services.IsValidScore(req.Score) {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Baho 0.1 dan 5.0 gacha va 0.1 qadamda bo'lishi kerak")
		return
	}
	score := services.NormalizeScore(req.Score)
	comment := strings.TrimSpace(req.Comment)

	switch req.TargetType {
	case "user", "landlord":
		if req.TargetUserID == nil || *req.TargetUserID <= 0 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "target_user_id kiritilishi shart")
			return
		}
		if *req.TargetUserID == authUser.ID {
			writeError(w, http.StatusBadRequest, "SELF_RATING", "O'zingizni baholay olmaysiz")
			return
		}
		var exists int
		if err := e.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE id = ?`, *req.TargetUserID).Scan(&exists); err != nil || exists == 0 {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Baholanayotgan foydalanuvchi topilmadi")
			return
		}

		_, err := e.DB.Exec(`
			INSERT INTO ratings (rater_id, target_type, target_user_id, score, comment)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(rater_id, target_type, target_user_id) WHERE target_user_id IS NOT NULL
			DO UPDATE SET score = excluded.score, comment = excluded.comment, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		`, authUser.ID, req.TargetType, *req.TargetUserID, score, comment)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "DB_ERROR", "Baho saqlanmadi")
			return
		}
		_ = services.RecalculateUserRating(e.DB, *req.TargetUserID)

	case "property":
		if req.PropertyID == nil || *req.PropertyID <= 0 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "property_id kiritilishi shart")
			return
		}
		var exists int
		if err := e.DB.QueryRow(`SELECT COUNT(*) FROM properties WHERE id = ?`, *req.PropertyID).Scan(&exists); err != nil || exists == 0 {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Obyekt topilmadi")
			return
		}

		_, err := e.DB.Exec(`
			INSERT INTO ratings (rater_id, target_type, property_id, score, comment)
			VALUES (?, 'property', ?, ?, ?)
			ON CONFLICT(rater_id, target_type, property_id) WHERE property_id IS NOT NULL
			DO UPDATE SET score = excluded.score, comment = excluded.comment, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		`, authUser.ID, *req.PropertyID, score, comment)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "DB_ERROR", "Baho saqlanmadi")
			return
		}
		_ = services.RecalculatePropertyRating(e.DB, *req.PropertyID)

	default:
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "target_type 'user', 'landlord' yoki 'property' bo'lishi kerak")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"saved": true,
		"score": score,
	})
}

// GetUserRatings returns ratings received by a user or landlord.
func (e *Env) GetUserRatings(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri foydalanuvchi ID")
		return
	}
	list := e.queryRatings(`WHERE r.target_user_id = ?`, id)
	writeJSON(w, http.StatusOK, list)
}

// GetPropertyRatings returns ratings submitted for a property.
func (e *Env) GetPropertyRatings(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri obyekt ID")
		return
	}
	list := e.queryRatings(`WHERE r.property_id = ?`, id)
	writeJSON(w, http.StatusOK, list)
}

func (e *Env) queryRatings(whereClause string, arg any) []models.Rating {
	rows, err := e.DB.Query(`
		SELECT r.id, r.rater_id, COALESCE(u.login, ''), r.target_type, r.target_user_id, r.property_id, r.score, r.comment, r.created_at, r.updated_at
		FROM ratings r
		LEFT JOIN users u ON u.id = r.rater_id
	`+whereClause+` ORDER BY r.updated_at DESC`, arg)
	if err != nil {
		return []models.Rating{}
	}
	defer rows.Close()

	list := []models.Rating{}
	for rows.Next() {
		var rt models.Rating
		var targetUID, propID sql.NullInt64
		if rows.Scan(&rt.ID, &rt.RaterID, &rt.RaterLogin, &rt.TargetType, &targetUID, &propID, &rt.Score, &rt.Comment, &rt.CreatedAt, &rt.UpdatedAt) == nil {
			if targetUID.Valid {
				v := targetUID.Int64
				rt.TargetUserID = &v
			}
			if propID.Valid {
				v := propID.Int64
				rt.PropertyID = &v
			}
			list = append(list, rt)
		}
	}
	return list
}
