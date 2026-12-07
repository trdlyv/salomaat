package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cyberstay/internal/config"
	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
	"cyberstay/internal/security"
	"cyberstay/internal/services"
)

// ListProperties returns filtered rental apartments and hotels with optional geo distance sorting.
func (e *Env) ListProperties(w http.ResponseWriter, r *http.Request) {
	items, err := e.queryFilteredProperties(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Obyektlarni yuklashda xatolik")
		return
	}

	page := parseIntQuery(r, "page", 1)
	if page < 1 {
		page = 1
	}
	limit := parseIntQuery(r, "limit", 50)
	if limit < 1 || limit > 200 {
		limit = 50
	}

	total := len(items)
	start := (page - 1) * limit
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}

	writeJSON(w, http.StatusOK, items[start:end], map[string]int{
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

// ListMapMarkers returns lightweight coordinates and summary for map rendering.
func (e *Env) ListMapMarkers(w http.ResponseWriter, r *http.Request) {
	items, err := e.queryFilteredProperties(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Xarita nuqtalarini yuklashda xatolik")
		return
	}
	markers := make([]models.MapMarker, 0, len(items))
	for _, p := range items {
		markers = append(markers, models.MapMarker{
			ID:            p.ID,
			Type:          p.Type,
			Title:         p.Title,
			Latitude:      p.Latitude,
			Longitude:     p.Longitude,
			PriceAmount:   p.PriceAmount,
			PriceCurrency: p.PriceCurrency,
			PricePeriod:   p.PricePeriod,
			RatingAvg:     p.RatingAvg,
			CoverImage:    p.CoverImage,
		})
	}
	writeJSON(w, http.StatusOK, markers)
}

func (e *Env) queryFilteredProperties(r *http.Request) ([]models.Property, error) {
	authUser := middleware.FromContext(r.Context())
	includeUnpublished := authUser != nil && authUser.Role == "admin" && r.URL.Query().Get("include_unpublished") == "true"

	var where []string
	var args []any

	if !includeUnpublished {
		where = append(where, "p.is_published = 1")
		where = append(where, "(u.id IS NULL OR u.is_blocked = 0)")
	}

	if pType := strings.TrimSpace(r.URL.Query().Get("type")); pType == "apartment" || pType == "hotel" {
		where = append(where, "p.type = ?")
		args = append(args, pType)
	}
	if regID, ok := parseFloatQuery(r, "region_id"); ok && regID > 0 {
		where = append(where, "p.region_id = ?")
		args = append(args, int64(regID))
	}
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		like := "%" + q + "%"
		where = append(where, "(p.title LIKE ? OR p.address LIKE ? OR p.description LIKE ?)")
		args = append(args, like, like, like)
	}
	if minP, ok := parseFloatQuery(r, "min_price"); ok {
		where = append(where, "p.price_amount >= ?")
		args = append(args, minP)
	}
	if maxP, ok := parseFloatQuery(r, "max_price"); ok && maxP > 0 {
		where = append(where, "p.price_amount <= ?")
		args = append(args, maxP)
	}

	userLat, hasLat := parseFloatQuery(r, "lat")
	userLng, hasLng := parseFloatQuery(r, "lng")
	radiusKm, hasRadius := parseFloatQuery(r, "radius_km")
	if !hasRadius || radiusKm <= 0 {
		radiusKm = 10.0
	}
	if hasLat && hasLng {
		box := services.BoundingBox(userLat, userLng, radiusKm)
		where = append(where, "p.latitude BETWEEN ? AND ? AND p.longitude BETWEEN ? AND ?")
		args = append(args, box.MinLat, box.MaxLat, box.MinLng, box.MaxLng)
	}

	if featRaw := strings.TrimSpace(r.URL.Query().Get("features")); featRaw != "" {
		keys := strings.Split(featRaw, ",")
		for _, k := range keys {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			where = append(where, `EXISTS (
				SELECT 1 FROM property_features pf
				JOIN features f ON f.id = pf.feature_id
				WHERE pf.property_id = p.id AND f.key = ? AND f.is_active = 1
			)`)
			args = append(args, k)
		}
	}

	sqlQuery := `
		SELECT p.id, p.region_id, COALESCE(rg.name, ''), p.owner_id, p.created_by,
		       p.type, p.title, p.description, p.address, p.latitude, p.longitude,
		       p.price_amount, p.price_currency, p.price_period, p.rooms_count, p.max_guests,
		       p.contact_phone, p.is_available, p.is_published, p.rating_avg, p.rating_count,
		       p.extra_data, p.created_at, p.updated_at,
		       u.id, u.login, u.full_name, u.rating_avg, u.rating_count,
		       EXISTS (SELECT 1 FROM user_privileges up WHERE up.user_id = u.id AND up.privilege_key = 'verified_host')
		FROM properties p
		LEFT JOIN regions rg ON rg.id = p.region_id
		LEFT JOIN users u ON u.id = p.owner_id
	`
	if len(where) > 0 {
		sqlQuery += " WHERE " + strings.Join(where, " AND ")
	}
	sqlQuery += " ORDER BY p.rating_avg DESC, p.id DESC"

	rows, err := e.DB.Query(sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Property
	for rows.Next() {
		p, err := scanPropertyWithOwner(rows)
		if err != nil {
			continue
		}
		if hasLat && hasLng {
			d := services.HaversineKm(userLat, userLng, p.Latitude, p.Longitude)
			if d > radiusKm {
				continue
			}
			p.DistanceKm = &d
		}
		result = append(result, p)
	}
	rows.Close()

	// Load child relations after closing rows so single-connection SQLite pools do not deadlock.
	for i := range result {
		result[i].Media = e.loadPropertyMedia(result[i].ID)
		for _, m := range result[i].Media {
			if m.IsCover || result[i].CoverImage == "" {
				if m.MediaType == "image" {
					result[i].CoverImage = m.URL
					if m.IsCover {
						break
					}
				}
			}
		}
		result[i].Features = e.loadPropertyFeatures(result[i].ID)
	}

	if hasLat && hasLng {
		sort.Slice(result, func(i, j int) bool {
			return *result[i].DistanceKm < *result[j].DistanceKm
		})
	}
	if result == nil {
		result = []models.Property{}
	}
	return result, nil
}

// GetProperty returns full public details for a single property.
func (e *Env) GetProperty(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri obyekt ID")
		return
	}
	p, err := e.fetchPropertyByID(id)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Obyekt topilmadi")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Obyekt o'qishda xatolik")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type propertyRequest struct {
	RegionID      *int64 `json:"region_id"`
	OwnerID       *int64 `json:"owner_id"`
	Type          string `json:"type"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Address       string `json:"address"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	PriceAmount   float64 `json:"price_amount"`
	PriceCurrency string `json:"price_currency"`
	PricePeriod   string `json:"price_period"`
	RoomsCount    int    `json:"rooms_count"`
	MaxGuests     int    `json:"max_guests"`
	ContactPhone  string `json:"contact_phone"`
	IsAvailable   *bool  `json:"is_available"`
	IsPublished   *bool  `json:"is_published"`
	ExtraData     string `json:"extra_data"`
	Features      []struct {
		FeatureID int64  `json:"feature_id"`
		Key       string `json:"key"`
		Value     string `json:"value"`
	} `json:"features"`
}

// CreateProperty creates a rental apartment or hotel (admin or can_list_property user).
func (e *Env) CreateProperty(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	if !authUser.HasPrivilege("can_list_property") {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Obyekt qo'shish uchun admin ruxsati yoki imtiyoz kerak")
		return
	}

	var req propertyRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	if req.Type != "apartment" && req.Type != "hotel" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "type faqat 'apartment' yoki 'hotel' bo'lishi kerak")
		return
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Address) == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Sarlavha va manzil kiritilishi shart")
		return
	}

	ownerID := req.OwnerID
	if authUser.Role != "admin" || ownerID == nil {
		uid := authUser.ID
		ownerID = &uid
	}
	if req.PriceCurrency == "" {
		req.PriceCurrency = "UZS"
	}
	if req.PricePeriod == "" {
		req.PricePeriod = "night"
	}
	if req.RoomsCount <= 0 {
		req.RoomsCount = 1
	}
	if req.MaxGuests <= 0 {
		req.MaxGuests = 2
	}
	if strings.TrimSpace(req.ExtraData) == "" {
		req.ExtraData = "{}"
	}

	res, err := e.DB.Exec(`
		INSERT INTO properties (
			region_id, owner_id, created_by, type, title, description, address,
			latitude, longitude, price_amount, price_currency, price_period,
			rooms_count, max_guests, contact_phone, is_available, is_published, extra_data
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 1, ?)
	`, req.RegionID, ownerID, authUser.ID, req.Type, strings.TrimSpace(req.Title), strings.TrimSpace(req.Description),
		strings.TrimSpace(req.Address), req.Latitude, req.Longitude, req.PriceAmount, req.PriceCurrency, req.PricePeriod,
		req.RoomsCount, req.MaxGuests, strings.TrimSpace(req.ContactPhone), req.ExtraData)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Obyekt saqlanmadi: "+err.Error())
		return
	}

	propID, _ := res.LastInsertId()
	e.syncPropertyFeatures(propID, req.Features)

	prop, _ := e.fetchPropertyByID(propID)
	writeJSON(w, http.StatusCreated, prop)
}

// UpdateProperty updates an existing property (admin or property owner with privilege).
func (e *Env) UpdateProperty(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri obyekt ID")
		return
	}
	authUser := middleware.FromContext(r.Context())
	if !e.canManageProperty(authUser, id) {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Ushbu obyektni tahrirlashga ruxsatingiz yo'q")
		return
	}

	var req propertyRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}
	if req.Type != "apartment" && req.Type != "hotel" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "type faqat 'apartment' yoki 'hotel' bo'lishi kerak")
		return
	}

	isAvail := 1
	if req.IsAvailable != nil && !*req.IsAvailable {
		isAvail = 0
	}
	isPub := 1
	if req.IsPublished != nil && !*req.IsPublished {
		isPub = 0
	}
	if req.PriceCurrency == "" {
		req.PriceCurrency = "UZS"
	}
	if req.PricePeriod == "" {
		req.PricePeriod = "night"
	}
	if strings.TrimSpace(req.ExtraData) == "" {
		req.ExtraData = "{}"
	}

	_, err := e.DB.Exec(`
		UPDATE properties
		SET region_id = ?, owner_id = COALESCE(?, owner_id), type = ?, title = ?, description = ?,
		    address = ?, latitude = ?, longitude = ?, price_amount = ?, price_currency = ?, price_period = ?,
		    rooms_count = ?, max_guests = ?, contact_phone = ?, is_available = ?, is_published = ?, extra_data = ?,
		    updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?
	`, req.RegionID, req.OwnerID, req.Type, strings.TrimSpace(req.Title), strings.TrimSpace(req.Description),
		strings.TrimSpace(req.Address), req.Latitude, req.Longitude, req.PriceAmount, req.PriceCurrency, req.PricePeriod,
		req.RoomsCount, req.MaxGuests, strings.TrimSpace(req.ContactPhone), isAvail, isPub, req.ExtraData, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Obyekt yangilanmadi")
		return
	}

	if req.Features != nil {
		e.syncPropertyFeatures(id, req.Features)
	}
	prop, _ := e.fetchPropertyByID(id)
	writeJSON(w, http.StatusOK, prop)
}

// DeleteProperty removes a property and its media files (admin only).
func (e *Env) DeleteProperty(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri obyekt ID")
		return
	}
	res, err := e.DB.Exec(`DELETE FROM properties WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Obyekt o'chirilmadi")
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Obyekt topilmadi")
		return
	}
	_ = os.RemoveAll(filepath.Join(e.Cfg.UploadDir, "properties", fmt.Sprintf("%d", id)))
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

// UploadPropertyMedia handles multipart image/video uploads for a property.
func (e *Env) UploadPropertyMedia(w http.ResponseWriter, r *http.Request) {
	propID, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri obyekt ID")
		return
	}
	authUser := middleware.FromContext(r.Context())
	if !e.canManageProperty(authUser, propID) {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Media yuklashga ruxsatingiz yo'q")
		return
	}

	var exists int
	if err := e.DB.QueryRow(`SELECT COUNT(*) FROM properties WHERE id = ?`, propID).Scan(&exists); err != nil || exists == 0 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Obyekt topilmadi")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, e.Cfg.MaxVideoSizeBytes*2)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "UPLOAD_ERROR", "Fayl hajmi juda katta yoki format noto'g'ri")
		return
	}

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		files = r.MultipartForm.File["file"]
	}
	if len(files) == 0 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Kamida bitta fayl (files) yuboring")
		return
	}

	destDir := filepath.Join(e.Cfg.UploadDir, "properties", fmt.Sprintf("%d", propID))
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "FS_ERROR", "Media papkasi yaratilmadi")
		return
	}

	var hasCover int
	_ = e.DB.QueryRow(`SELECT COUNT(*) FROM property_media WHERE property_id = ? AND is_cover = 1`, propID).Scan(&hasCover)

	var uploaded []models.PropertyMedia
	for idx, fh := range files {
		file, err := fh.Open()
		if err != nil {
			continue
		}

		head := make([]byte, 512)
		n, _ := file.Read(head)
		mime := http.DetectContentType(head[:n])
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			file.Close()
			continue
		}

		mediaType, ext, maxBytes := classifyMedia(mime, fh.Filename, e.Cfg)
		if mediaType == "" {
			file.Close()
			writeError(w, http.StatusBadRequest, "INVALID_MEDIA", "Faqat JPEG, PNG, WEBP rasm yoki MP4, WEBM video ruxsat etiladi")
			return
		}
		if fh.Size > maxBytes {
			file.Close()
			writeError(w, http.StatusBadRequest, "FILE_TOO_LARGE", "Fayl hajmi belgilangan limitdan oshib ketdi")
			return
		}

		randName, _ := security.RandomHex(12)
		diskName := randName + ext
		diskPath := filepath.Join(destDir, diskName)
		out, err := os.Create(diskPath)
		if err != nil {
			file.Close()
			writeError(w, http.StatusInternalServerError, "FS_ERROR", "Faylni saqlashda xatolik")
			return
		}
		written, err := io.Copy(out, file)
		out.Close()
		file.Close()
		if err != nil {
			continue
		}

		relPath := filepath.ToSlash(filepath.Join("properties", fmt.Sprintf("%d", propID), diskName))
		isCover := 0
		if mediaType == "image" && hasCover == 0 {
			isCover = 1
			hasCover = 1
		}

		res, err := e.DB.Exec(`
			INSERT INTO property_media (property_id, media_type, file_path, original_name, mime_type, file_size, sort_order, is_cover, uploaded_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, propID, mediaType, relPath, fh.Filename, mime, written, idx, isCover, authUser.ID)
		if err != nil {
			continue
		}
		mID, _ := res.LastInsertId()
		uploaded = append(uploaded, models.PropertyMedia{
			ID:           mID,
			PropertyID:   propID,
			MediaType:    mediaType,
			FilePath:     relPath,
			URL:          "/media/" + relPath,
			OriginalName: fh.Filename,
			MimeType:     mime,
			FileSize:     written,
			SortOrder:    idx,
			IsCover:      isCover == 1,
		})
	}

	writeJSON(w, http.StatusCreated, uploaded)
}

// DeletePropertyMedia deletes a single media record and its file on disk.
func (e *Env) DeletePropertyMedia(w http.ResponseWriter, r *http.Request) {
	propID, ok1 := parseInt64Path(r, "id")
	mediaID, ok2 := parseInt64Path(r, "mediaId")
	if !ok1 || !ok2 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri ID")
		return
	}
	authUser := middleware.FromContext(r.Context())
	if !e.canManageProperty(authUser, propID) {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Media o'chirishga ruxsatingiz yo'q")
		return
	}

	var relPath string
	err := e.DB.QueryRow(`SELECT file_path FROM property_media WHERE id = ? AND property_id = ?`, mediaID, propID).Scan(&relPath)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Media topilmadi")
		return
	}
	_, _ = e.DB.Exec(`DELETE FROM property_media WHERE id = ?`, mediaID)
	_ = os.Remove(filepath.Join(e.Cfg.UploadDir, filepath.FromSlash(relPath)))
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": mediaID})
}

func (e *Env) canManageProperty(user *middleware.AuthUser, propID int64) bool {
	if user == nil {
		return false
	}
	if user.Role == "admin" {
		return true
	}
	if !user.HasPrivilege("can_list_property") {
		return false
	}
	var ownerID sql.NullInt64
	if err := e.DB.QueryRow(`SELECT owner_id FROM properties WHERE id = ?`, propID).Scan(&ownerID); err != nil {
		return false
	}
	return ownerID.Valid && ownerID.Int64 == user.ID
}

func (e *Env) fetchPropertyByID(id int64) (*models.Property, error) {
	row := e.DB.QueryRow(`
		SELECT p.id, p.region_id, COALESCE(rg.name, ''), p.owner_id, p.created_by,
		       p.type, p.title, p.description, p.address, p.latitude, p.longitude,
		       p.price_amount, p.price_currency, p.price_period, p.rooms_count, p.max_guests,
		       p.contact_phone, p.is_available, p.is_published, p.rating_avg, p.rating_count,
		       p.extra_data, p.created_at, p.updated_at,
		       u.id, u.login, u.full_name, u.rating_avg, u.rating_count,
		       EXISTS (SELECT 1 FROM user_privileges up WHERE up.user_id = u.id AND up.privilege_key = 'verified_host')
		FROM properties p
		LEFT JOIN regions rg ON rg.id = p.region_id
		LEFT JOIN users u ON u.id = p.owner_id
		WHERE p.id = ?
	`, id)

	p, err := scanPropertyWithOwner(row)
	if err != nil {
		return nil, err
	}
	p.Media = e.loadPropertyMedia(p.ID)
	for _, m := range p.Media {
		if m.MediaType == "image" && (m.IsCover || p.CoverImage == "") {
			p.CoverImage = m.URL
			if m.IsCover {
				break
			}
		}
	}
	p.Features = e.loadPropertyFeatures(p.ID)
	return &p, nil
}

func scanPropertyWithOwner(scanner interface{ Scan(...any) error }) (models.Property, error) {
	var p models.Property
	var regID, ownerID, uID sql.NullInt64
	var uLogin, uFullName sql.NullString
	var uRatingAvg sql.NullFloat64
	var uRatingCount sql.NullInt64
	var uVerified int
	var isAvail, isPub int

	err := scanner.Scan(
		&p.ID, &regID, &p.RegionName, &ownerID, &p.CreatedBy,
		&p.Type, &p.Title, &p.Description, &p.Address, &p.Latitude, &p.Longitude,
		&p.PriceAmount, &p.PriceCurrency, &p.PricePeriod, &p.RoomsCount, &p.MaxGuests,
		&p.ContactPhone, &isAvail, &isPub, &p.RatingAvg, &p.RatingCount,
		&p.ExtraData, &p.CreatedAt, &p.UpdatedAt,
		&uID, &uLogin, &uFullName, &uRatingAvg, &uRatingCount, &uVerified,
	)
	if err != nil {
		return p, err
	}
	if regID.Valid {
		v := regID.Int64
		p.RegionID = &v
	}
	if ownerID.Valid {
		v := ownerID.Int64
		p.OwnerID = &v
	}
	p.IsAvailable = isAvail == 1
	p.IsPublished = isPub == 1

	if uID.Valid {
		p.Owner = &models.PropertyOwnerSummary{
			ID:          uID.Int64,
			Login:       uLogin.String,
			FullName:    uFullName.String,
			RatingAvg:   uRatingAvg.Float64,
			RatingCount: int(uRatingCount.Int64),
			Verified:    uVerified == 1,
		}
	}
	return p, nil
}

func (e *Env) loadPropertyMedia(propID int64) []models.PropertyMedia {
	rows, err := e.DB.Query(`
		SELECT id, property_id, media_type, file_path, original_name, mime_type, file_size, sort_order, is_cover, created_at
		FROM property_media WHERE property_id = ? ORDER BY is_cover DESC, sort_order ASC, id ASC
	`, propID)
	if err != nil {
		return []models.PropertyMedia{}
	}
	defer rows.Close()

	list := []models.PropertyMedia{}
	for rows.Next() {
		var m models.PropertyMedia
		var isCover int
		if rows.Scan(&m.ID, &m.PropertyID, &m.MediaType, &m.FilePath, &m.OriginalName, &m.MimeType, &m.FileSize, &m.SortOrder, &isCover, &m.CreatedAt) == nil {
			m.IsCover = isCover == 1
			m.URL = "/media/" + m.FilePath
			list = append(list, m)
		}
	}
	return list
}

func (e *Env) loadPropertyFeatures(propID int64) []models.Feature {
	rows, err := e.DB.Query(`
		SELECT f.id, f.key, f.name, f.icon, f.category, f.value_type, f.is_active, pf.value
		FROM property_features pf
		JOIN features f ON f.id = pf.feature_id
		WHERE pf.property_id = ? AND f.is_active = 1
		ORDER BY f.id ASC
	`, propID)
	if err != nil {
		return []models.Feature{}
	}
	defer rows.Close()

	list := []models.Feature{}
	for rows.Next() {
		var f models.Feature
		var active int
		if rows.Scan(&f.ID, &f.Key, &f.Name, &f.Icon, &f.Category, &f.ValueType, &active, &f.Value) == nil {
			f.IsActive = active == 1
			list = append(list, f)
		}
	}
	return list
}

func (e *Env) syncPropertyFeatures(propID int64, features []struct {
	FeatureID int64  `json:"feature_id"`
	Key       string `json:"key"`
	Value     string `json:"value"`
}) {
	_, _ = e.DB.Exec(`DELETE FROM property_features WHERE property_id = ?`, propID)
	for _, f := range features {
		fID := f.FeatureID
		if fID == 0 && f.Key != "" {
			_ = e.DB.QueryRow(`SELECT id FROM features WHERE key = ?`, f.Key).Scan(&fID)
		}
		if fID > 0 {
			val := f.Value
			if val == "" {
				val = "true"
			}
			_, _ = e.DB.Exec(`INSERT OR IGNORE INTO property_features (property_id, feature_id, value) VALUES (?, ?, ?)`, propID, fID, val)
		}
	}
}

func classifyMedia(mime, filename string, cfg config.Config) (string, string, int64) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch mime {
	case "image/jpeg":
		return "image", ".jpg", cfg.MaxImageSizeBytes
	case "image/png":
		return "image", ".png", cfg.MaxImageSizeBytes
	case "image/webp":
		return "image", ".webp", cfg.MaxImageSizeBytes
	case "video/mp4":
		return "video", ".mp4", cfg.MaxVideoSizeBytes
	case "video/webm":
		return "video", ".webm", cfg.MaxVideoSizeBytes
	}
	// Fallback for mp4/webm containers when DetectContentType returns application/octet-stream
	if mime == "application/octet-stream" {
		if ext == ".mp4" {
			return "video", ".mp4", cfg.MaxVideoSizeBytes
		}
		if ext == ".webm" {
			return "video", ".webm", cfg.MaxVideoSizeBytes
		}
	}
	return "", "", 0
}
