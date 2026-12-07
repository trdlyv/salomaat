package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"cyberstay/internal/config"
	"cyberstay/internal/models"
)

// Env groups shared handler dependencies.
type Env struct {
	DB  *sql.DB
	Cfg config.Config
}

type apiResponse struct {
	Success bool `json:"success"`
	Data    any  `json:"data,omitempty"`
	Meta    any  `json:"meta,omitempty"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data any, meta ...any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	resp := apiResponse{Success: true, Data: data}
	if len(meta) > 0 && meta[0] != nil {
		resp.Meta = meta[0]
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	resp := apiResponse{
		Success: false,
		Error: &struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}{Code: code, Message: message},
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func readJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}

func parseInt64Path(r *http.Request, name string) (int64, bool) {
	val, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return val, err == nil && val > 0
}

func parseIntQuery(r *http.Request, key string, fallback int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

func parseFloatQuery(r *http.Request, key string) (float64, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(raw, 64)
	return v, err == nil
}

func loadUserPrivileges(db *sql.DB, userID int64) []models.Privilege {
	rows, err := db.Query(`
		SELECT id, user_id, privilege_key, granted_by, note, expires_at, created_at
		FROM user_privileges
		WHERE user_id = ? AND (expires_at IS NULL OR expires_at > strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var list []models.Privilege
	for rows.Next() {
		var p models.Privilege
		var grantedBy sql.NullInt64
		var expiresAt sql.NullString
		if rows.Scan(&p.ID, &p.UserID, &p.PrivilegeKey, &grantedBy, &p.Note, &expiresAt, &p.CreatedAt) == nil {
			if grantedBy.Valid {
				v := grantedBy.Int64
				p.GrantedBy = &v
			}
			if expiresAt.Valid {
				v := expiresAt.String
				p.ExpiresAt = &v
			}
			list = append(list, p)
		}
	}
	return list
}
