package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
)

// AdminListUsers lists users with optional search/filter parameters.
func (e *Env) AdminListUsers(w http.ResponseWriter, r *http.Request) {
	var where []string
	var args []any

	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		if idVal, err := strconv.ParseInt(q, 10, 64); err == nil {
			where = append(where, "(id = ? OR login LIKE ? OR full_name LIKE ?)")
			args = append(args, idVal, "%"+q+"%", "%"+q+"%")
		} else {
			where = append(where, "(login LIKE ? OR full_name LIKE ?)")
			args = append(args, "%"+q+"%", "%"+q+"%")
		}
	}
	if role := strings.TrimSpace(r.URL.Query().Get("role")); role == "admin" || role == "user" {
		where = append(where, "role = ?")
		args = append(args, role)
	}
	if blocked := strings.TrimSpace(r.URL.Query().Get("blocked")); blocked == "true" || blocked == "false" {
		b := 0
		if blocked == "true" {
			b = 1
		}
		where = append(where, "is_blocked = ?")
		args = append(args, b)
	}

	query := `SELECT id, login, full_name, phone, role, is_blocked, block_reason, rating_avg, rating_count, extra_data, created_at, updated_at FROM users`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY id DESC LIMIT 200"

	rows, err := e.DB.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Foydalanuvchilar yuklanmadi")
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err == nil {
			users = append(users, u)
		}
	}
	rows.Close()

	// Load privileges after closing rows so single-connection SQLite pools do not deadlock.
	for i := range users {
		users[i].Privileges = loadUserPrivileges(e.DB, users[i].ID)
	}
	writeJSON(w, http.StatusOK, users)
}

// AdminFindUser finds an exact user by ID or login for admin inspection.
func (e *Env) AdminFindUser(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("query"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "query (ID yoki login) kiriting")
		return
	}
	var targetID int64
	if parsed, err := strconv.ParseInt(q, 10, 64); err == nil && parsed > 0 {
		if err := e.DB.QueryRow(`SELECT id FROM users WHERE id = ?`, parsed).Scan(&targetID); err == sql.ErrNoRows {
			_ = e.DB.QueryRow(`SELECT id FROM users WHERE LOWER(login) = LOWER(?)`, q).Scan(&targetID)
		}
	} else {
		_ = e.DB.QueryRow(`SELECT id FROM users WHERE LOWER(login) = LOWER(?)`, q).Scan(&targetID)
	}

	if targetID == 0 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Foydalanuvchi topilmadi")
		return
	}
	user, _ := e.fetchUserByID(targetID, true)
	writeJSON(w, http.StatusOK, user)
}

// AdminGrantPrivilege assigns an additional privilege to a user.
func (e *Env) AdminGrantPrivilege(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri foydalanuvchi ID")
		return
	}
	authUser := middleware.FromContext(r.Context())

	var req struct {
		PrivilegeKey string  `json:"privilege_key"`
		Note         string  `json:"note"`
		ExpiresAt    *string `json:"expires_at"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}
	req.PrivilegeKey = strings.TrimSpace(req.PrivilegeKey)
	if req.PrivilegeKey == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "privilege_key kiritilishi shart")
		return
	}

	_, err := e.DB.Exec(`
		INSERT INTO user_privileges (user_id, privilege_key, granted_by, note, expires_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(user_id, privilege_key)
		DO UPDATE SET granted_by = excluded.granted_by, note = excluded.note, expires_at = excluded.expires_at
	`, id, req.PrivilegeKey, authUser.ID, strings.TrimSpace(req.Note), req.ExpiresAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Imtiyoz berilmadi")
		return
	}

	user, _ := e.fetchUserByID(id, true)
	writeJSON(w, http.StatusOK, user)
}

// AdminRevokePrivilege removes a privilege from a user.
func (e *Env) AdminRevokePrivilege(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	key := strings.TrimSpace(r.PathValue("key"))
	if !ok || key == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri parametrlar")
		return
	}
	_, _ = e.DB.Exec(`DELETE FROM user_privileges WHERE user_id = ? AND privilege_key = ?`, id, key)
	user, _ := e.fetchUserByID(id, true)
	writeJSON(w, http.StatusOK, user)
}

// AdminBlockUser blocks or unblocks a user.
func (e *Env) AdminBlockUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri foydalanuvchi ID")
		return
	}
	authUser := middleware.FromContext(r.Context())
	if id == authUser.ID {
		writeError(w, http.StatusBadRequest, "SELF_BLOCK", "O'zingizni bloklay olmaysiz")
		return
	}

	var req struct {
		IsBlocked   bool   `json:"is_blocked"`
		BlockReason string `json:"block_reason"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	bVal := 0
	if req.IsBlocked {
		bVal = 1
	}
	_, err := e.DB.Exec(`
		UPDATE users SET is_blocked = ?, block_reason = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?
	`, bVal, strings.TrimSpace(req.BlockReason), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Foydalanuvchi holati o'zgarmadi")
		return
	}
	user, _ := e.fetchUserByID(id, true)
	writeJSON(w, http.StatusOK, user)
}

// AdminUpdateUserExtraData updates custom JSON metadata on a user.
func (e *Env) AdminUpdateUserExtraData(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri foydalanuvchi ID")
		return
	}
	var req struct {
		ExtraData string `json:"extra_data"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}
	if strings.TrimSpace(req.ExtraData) == "" {
		req.ExtraData = "{}"
	}
	_, err := e.DB.Exec(`UPDATE users SET extra_data = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?`, req.ExtraData, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Qo'shimcha ma'lumot saqlanmadi")
		return
	}
	user, _ := e.fetchUserByID(id, true)
	writeJSON(w, http.StatusOK, user)
}

// ListPublicFeatures returns active features for filter UIs.
func (e *Env) ListPublicFeatures(w http.ResponseWriter, r *http.Request) {
	e.listFeatures(w, false)
}

// AdminListFeatures returns all features (active and inactive).
func (e *Env) AdminListFeatures(w http.ResponseWriter, r *http.Request) {
	e.listFeatures(w, true)
}

func (e *Env) listFeatures(w http.ResponseWriter, includeInactive bool) {
	query := `SELECT id, key, name, icon, category, value_type, is_active FROM features`
	if !includeInactive {
		query += ` WHERE is_active = 1`
	}
	query += ` ORDER BY id ASC`

	rows, err := e.DB.Query(query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Funksiyalar yuklanmadi")
		return
	}
	defer rows.Close()

	list := []models.Feature{}
	for rows.Next() {
		var f models.Feature
		var active int
		if rows.Scan(&f.ID, &f.Key, &f.Name, &f.Icon, &f.Category, &f.ValueType, &active) == nil {
			f.IsActive = active == 1
			list = append(list, f)
		}
	}
	writeJSON(w, http.StatusOK, list)
}

// AdminCreateFeature adds a new dynamic feature/amenity to the catalog.
func (e *Env) AdminCreateFeature(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	var req struct {
		Key       string `json:"key"`
		Name      string `json:"name"`
		Icon      string `json:"icon"`
		Category  string `json:"category"`
		ValueType string `json:"value_type"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}
	req.Key = strings.TrimSpace(strings.ToLower(req.Key))
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Funksiya nomi kiritilishi shart")
		return
	}
	if req.Key == "" {
		req.Key = strings.ReplaceAll(slugify(req.Name), "-", "_")
	}
	if req.Icon == "" {
		req.Icon = "chip"
	}
	if req.Category == "" {
		req.Category = "general"
	}
	if req.ValueType != "boolean" && req.ValueType != "text" && req.ValueType != "number" {
		req.ValueType = "boolean"
	}

	res, err := e.DB.Exec(`
		INSERT INTO features (key, name, icon, category, value_type, is_active, created_by)
		VALUES (?, ?, ?, ?, ?, 1, ?)
	`, req.Key, req.Name, req.Icon, req.Category, req.ValueType, authUser.ID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "FEATURE_EXISTS", "Bu kalitli funksiya allaqachon mavjud")
			return
		}
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Funksiya qo'shilmadi")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, models.Feature{
		ID:        id,
		Key:       req.Key,
		Name:      req.Name,
		Icon:      req.Icon,
		Category:  req.Category,
		ValueType: req.ValueType,
		IsActive:  true,
	})
}

// AdminUpdateFeature toggles or edits a feature.
func (e *Env) AdminUpdateFeature(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri funksiya ID")
		return
	}
	var req struct {
		Name     string `json:"name"`
		Icon     string `json:"icon"`
		Category string `json:"category"`
		IsActive *bool  `json:"is_active"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}
	active := 1
	if req.IsActive != nil && !*req.IsActive {
		active = 0
	}
	_, err := e.DB.Exec(`UPDATE features SET name = COALESCE(NULLIF(?, ''), name), icon = COALESCE(NULLIF(?, ''), icon), category = COALESCE(NULLIF(?, ''), category), is_active = ? WHERE id = ?`,
		strings.TrimSpace(req.Name), strings.TrimSpace(req.Icon), strings.TrimSpace(req.Category), active, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Funksiya yangilanmadi")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updated": true, "id": id})
}
