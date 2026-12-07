package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
)

// LookupUser finds a user by ?id= or ?login= (or ?query=).
func (e *Env) LookupUser(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	isAdmin := authUser != nil && authUser.Role == "admin"

	idStr := strings.TrimSpace(r.URL.Query().Get("id"))
	loginStr := strings.TrimSpace(r.URL.Query().Get("login"))
	queryStr := strings.TrimSpace(r.URL.Query().Get("query"))

	var targetID int64
	if idStr != "" {
		parsed, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID musbat butun son bo'lishi kerak")
			return
		}
		targetID = parsed
	} else if loginStr != "" {
		err := e.DB.QueryRow(`SELECT id FROM users WHERE LOWER(login) = LOWER(?)`, loginStr).Scan(&targetID)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Foydalanuvchi topilmadi")
			return
		}
	} else if queryStr != "" {
		if parsed, err := strconv.ParseInt(queryStr, 10, 64); err == nil && parsed > 0 {
			err := e.DB.QueryRow(`SELECT id FROM users WHERE id = ?`, parsed).Scan(&targetID)
			if err == sql.ErrNoRows {
				_ = e.DB.QueryRow(`SELECT id FROM users WHERE LOWER(login) = LOWER(?)`, queryStr).Scan(&targetID)
			}
		} else {
			_ = e.DB.QueryRow(`SELECT id FROM users WHERE LOWER(login) = LOWER(?)`, queryStr).Scan(&targetID)
		}
		if targetID == 0 {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Foydalanuvchi topilmadi")
			return
		}
	} else {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "id, login yoki query parametrini kiriting")
		return
	}

	user, err := e.fetchUserByID(targetID, isAdmin || (authUser != nil && authUser.ID == targetID))
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Foydalanuvchi topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// GetUser returns a user profile by path id.
func (e *Env) GetUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri foydalanuvchi ID")
		return
	}
	authUser := middleware.FromContext(r.Context())
	includePrivate := authUser != nil && (authUser.Role == "admin" || authUser.ID == id)

	user, err := e.fetchUserByID(id, includePrivate)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Foydalanuvchi topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// UpdateMe updates the authenticated user's full_name and phone.
func (e *Env) UpdateMe(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	var req struct {
		FullName string `json:"full_name"`
		Phone    string `json:"phone"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	_, err := e.DB.Exec(
		`UPDATE users SET full_name = ?, phone = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?`,
		strings.TrimSpace(req.FullName), strings.TrimSpace(req.Phone), authUser.ID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Profil yangilanmadi")
		return
	}

	user, _ := e.fetchUserByID(authUser.ID, true)
	writeJSON(w, http.StatusOK, user)
}

func scanUserRow(scanner interface{ Scan(...any) error }) (models.User, error) {
	var u models.User
	var blocked int
	err := scanner.Scan(
		&u.ID, &u.Login, &u.FullName, &u.Phone, &u.Role,
		&blocked, &u.BlockReason, &u.RatingAvg, &u.RatingCount,
		&u.ExtraData, &u.CreatedAt, &u.UpdatedAt,
	)
	u.IsBlocked = blocked == 1
	return u, err
}
