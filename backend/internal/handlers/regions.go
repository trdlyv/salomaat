package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
)

// ListRegions returns active regions (or all regions when ?all=true for admins).
func (e *Env) ListRegions(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	includeInactive := authUser != nil && authUser.Role == "admin" && r.URL.Query().Get("all") == "true"

	query := `SELECT id, name, slug, description, center_lat, center_lng, radius_km, polygon_geojson, is_active, created_by, created_at, updated_at FROM regions`
	if !includeInactive {
		query += ` WHERE is_active = 1`
	}
	query += ` ORDER BY id ASC`

	rows, err := e.DB.Query(query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Hududlarni yuklashda xatolik")
		return
	}
	defer rows.Close()

	regions := []models.Region{}
	for rows.Next() {
		reg, err := scanRegion(rows)
		if err == nil {
			regions = append(regions, reg)
		}
	}
	writeJSON(w, http.StatusOK, regions)
}

// GetRegion returns a single region by ID.
func (e *Env) GetRegion(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri hudud ID")
		return
	}

	row := e.DB.QueryRow(`SELECT id, name, slug, description, center_lat, center_lng, radius_km, polygon_geojson, is_active, created_by, created_at, updated_at FROM regions WHERE id = ?`, id)
	reg, err := scanRegion(row)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Hudud topilmadi")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Hududni olishda xatolik")
		return
	}
	writeJSON(w, http.StatusOK, reg)
}

type regionRequest struct {
	Name           string  `json:"name"`
	Slug           string  `json:"slug"`
	Description    string  `json:"description"`
	CenterLat      float64 `json:"center_lat"`
	CenterLng      float64 `json:"center_lng"`
	RadiusKm       float64 `json:"radius_km"`
	PolygonGeoJSON string  `json:"polygon_geojson"`
	IsActive       *bool   `json:"is_active"`
}

// CreateRegion lets an admin define and add a new region.
func (e *Env) CreateRegion(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	var req regionRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Hudud nomi kiritilishi shart")
		return
	}
	if req.Slug == "" {
		req.Slug = slugify(req.Name)
	}
	if req.RadiusKm <= 0 {
		req.RadiusKm = 5.0
	}

	res, err := e.DB.Exec(`
		INSERT INTO regions (name, slug, description, center_lat, center_lng, radius_km, polygon_geojson, is_active, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?)
	`, req.Name, req.Slug, strings.TrimSpace(req.Description), req.CenterLat, req.CenterLng, req.RadiusKm, strings.TrimSpace(req.PolygonGeoJSON), authUser.ID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "REGION_EXISTS", "Bunday nomli yoki slugli hudud mavjud")
			return
		}
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Hudud yaratilmadi")
		return
	}

	id, _ := res.LastInsertId()
	row := e.DB.QueryRow(`SELECT id, name, slug, description, center_lat, center_lng, radius_km, polygon_geojson, is_active, created_by, created_at, updated_at FROM regions WHERE id = ?`, id)
	reg, _ := scanRegion(row)
	writeJSON(w, http.StatusCreated, reg)
}

// UpdateRegion updates an existing region (admin only).
func (e *Env) UpdateRegion(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri hudud ID")
		return
	}

	var req regionRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	isActive := 1
	if req.IsActive != nil && !*req.IsActive {
		isActive = 0
	}
	if req.RadiusKm <= 0 {
		req.RadiusKm = 5.0
	}
	if req.Slug == "" && req.Name != "" {
		req.Slug = slugify(req.Name)
	}

	res, err := e.DB.Exec(`
		UPDATE regions
		SET name = ?, slug = ?, description = ?, center_lat = ?, center_lng = ?, radius_km = ?, polygon_geojson = ?, is_active = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?
	`, strings.TrimSpace(req.Name), strings.TrimSpace(req.Slug), strings.TrimSpace(req.Description), req.CenterLat, req.CenterLng, req.RadiusKm, strings.TrimSpace(req.PolygonGeoJSON), isActive, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Hudud yangilanmadi")
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Hudud topilmadi")
		return
	}

	row := e.DB.QueryRow(`SELECT id, name, slug, description, center_lat, center_lng, radius_km, polygon_geojson, is_active, created_by, created_at, updated_at FROM regions WHERE id = ?`, id)
	reg, _ := scanRegion(row)
	writeJSON(w, http.StatusOK, reg)
}

// DeleteRegion deletes a region by ID (admin only).
func (e *Env) DeleteRegion(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri hudud ID")
		return
	}
	res, err := e.DB.Exec(`DELETE FROM regions WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Hudud o'chirilmadi")
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Hudud topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

func scanRegion(scanner interface{ Scan(...any) error }) (models.Region, error) {
	var reg models.Region
	var active int
	var createdBy sql.NullInt64
	err := scanner.Scan(
		&reg.ID, &reg.Name, &reg.Slug, &reg.Description,
		&reg.CenterLat, &reg.CenterLng, &reg.RadiusKm,
		&reg.PolygonGeoJSON, &active, &createdBy, &reg.CreatedAt, &reg.UpdatedAt,
	)
	reg.IsActive = active == 1
	if createdBy.Valid {
		v := createdBy.Int64
		reg.CreatedBy = &v
	}
	return reg, err
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, ch := range s {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			b.WriteRune(ch)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
