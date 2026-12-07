package handlers

import (
	"database/sql"
	"math"
	"net/http"
	"strings"

	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
	"cyberstay/internal/services"
)

var cyberTaxiDrivers = []struct {
	name  string
	car   string
	plate string
}{
	{"Sardorbek Neo", "Chevrolet Cobalt Cyber-Edition (Oq)", "01 A 777 CY"},
	{"Jasur Matrix", "BYD Song Plus EV (Neon Ko'k)", "01 E 404 KZ"},
	{"Dilshod Turbo", "Kia K5 GT-Line (Qora)", "60 Z 512 NM"},
	{"Umidjon Horizon", "Chevrolet Malibu XL (Kumush)", "40 V 808 FG"},
}

// CreateTaxiRide books a new taxi ride with fare estimation and cyber driver assignment.
func (e *Env) CreateTaxiRide(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PassengerName  string  `json:"passenger_name"`
		PassengerPhone string  `json:"passenger_phone"`
		PickupAddress  string  `json:"pickup_address"`
		PickupLat      float64 `json:"pickup_lat"`
		PickupLng      float64 `json:"pickup_lng"`
		DropoffAddress string  `json:"dropoff_address"`
		DropoffLat     float64 `json:"dropoff_lat"`
		DropoffLng     float64 `json:"dropoff_lng"`
		PropertyID     *int64  `json:"property_id"`
		Tariff         string  `json:"tariff"`
		Notes          string  `json:"notes"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	req.PassengerName = strings.TrimSpace(req.PassengerName)
	req.PassengerPhone = strings.TrimSpace(req.PassengerPhone)
	req.PickupAddress = strings.TrimSpace(req.PickupAddress)
	req.DropoffAddress = strings.TrimSpace(req.DropoffAddress)
	req.Tariff = strings.TrimSpace(strings.ToLower(req.Tariff))
	req.Notes = strings.TrimSpace(req.Notes)

	authUser := middleware.FromContext(r.Context())
	var userID any
	if authUser != nil {
		userID = authUser.ID
		if req.PassengerName == "" || req.PassengerPhone == "" {
			var fullName, phone string
			_ = e.DB.QueryRow(`SELECT full_name, phone FROM users WHERE id = ?`, authUser.ID).Scan(&fullName, &phone)
			if req.PassengerName == "" {
				if strings.TrimSpace(fullName) != "" {
					req.PassengerName = fullName
				} else {
					req.PassengerName = authUser.Login
				}
			}
			if req.PassengerPhone == "" {
				req.PassengerPhone = phone
			}
		}
	}

	if req.PassengerName == "" || req.PassengerPhone == "" || req.PickupAddress == "" || req.DropoffAddress == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Ism, telefon, ketish va borish manzili majburiy")
		return
	}

	if req.PickupLat == 0 && req.PickupLng == 0 {
		req.PickupLat = 41.311081
		req.PickupLng = 69.279737
	}
	if req.DropoffLat == 0 && req.DropoffLng == 0 {
		req.DropoffLat = req.PickupLat + 0.025
		req.DropoffLng = req.PickupLng + 0.025
	}

	dist := services.HaversineKm(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	if dist < 1.2 {
		dist = 2.4
	}
	dist = math.Round(dist*10) / 10

	baseFare, perKm := 7000.0, 2800.0
	switch req.Tariff {
	case "start":
		baseFare, perKm = 5000, 2200
	case "comfort":
		baseFare, perKm = 8000, 3000
	case "cyber_vip":
		baseFare, perKm = 15000, 4800
	case "van":
		baseFare, perKm = 18000, 5200
	default:
		req.Tariff = "comfort"
	}

	estPrice := math.Round((baseFare+dist*perKm)/500) * 500

	driver := cyberTaxiDrivers[int(dist*10)%len(cyberTaxiDrivers)]
	eta := 3 + (int(dist) % 5)

	var propID any
	if req.PropertyID != nil && *req.PropertyID > 0 {
		propID = *req.PropertyID
	}

	res, err := e.DB.Exec(
		`INSERT INTO taxi_rides (
			user_id, passenger_name, passenger_phone,
			pickup_address, pickup_lat, pickup_lng,
			dropoff_address, dropoff_lat, dropoff_lng,
			property_id, tariff, distance_km, estimated_price,
			driver_name, car_model, car_plate, eta_minutes, status, notes
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'assigned', ?)`,
		userID, req.PassengerName, req.PassengerPhone,
		req.PickupAddress, req.PickupLat, req.PickupLng,
		req.DropoffAddress, req.DropoffLat, req.DropoffLng,
		propID, req.Tariff, dist, estPrice,
		driver.name, driver.car, driver.plate, eta, req.Notes,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Taxi buyurtmasini saqlashda xatolik")
		return
	}

	id, _ := res.LastInsertId()
	ride, err := e.fetchTaxiRideByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Buyurtmani o'qishda xatolik")
		return
	}
	writeJSON(w, http.StatusCreated, ride)
}

// ListMyTaxiRides returns rides requested by the authenticated user.
func (e *Env) ListMyTaxiRides(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	list, err := e.queryTaxiRides(`WHERE tr.user_id = ?`, authUser.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Buyurtmalarni yuklashda xatolik")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// AdminListTaxiRides returns all taxi rides for admin dispatch management.
func (e *Env) AdminListTaxiRides(w http.ResponseWriter, r *http.Request) {
	list, err := e.queryTaxiRides(``, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Taxi buyurtmalari yuklanmadi")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// AdminUpdateTaxiRide updates ride status or driver ETA.
func (e *Env) AdminUpdateTaxiRide(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri buyurtma ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}
	switch req.Status {
	case "searching", "assigned", "arriving", "in_ride", "completed", "cancelled":
	default:
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri holat")
		return
	}

	res, err := e.DB.Exec(
		`UPDATE taxi_rides SET status = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?`,
		req.Status, id,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Holat yangilanmadi")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Buyurtma topilmadi")
		return
	}
	ride, _ := e.fetchTaxiRideByID(id)
	writeJSON(w, http.StatusOK, ride)
}

func (e *Env) fetchTaxiRideByID(id int64) (models.TaxiRide, error) {
	list, err := e.queryTaxiRides(`WHERE tr.id = ?`, id)
	if err != nil {
		return models.TaxiRide{}, err
	}
	if len(list) == 0 {
		return models.TaxiRide{}, sql.ErrNoRows
	}
	return list[0], nil
}

func (e *Env) queryTaxiRides(whereClause string, arg any) ([]models.TaxiRide, error) {
	query := `
		SELECT tr.id, tr.user_id, COALESCE(u.login, ''), tr.passenger_name, tr.passenger_phone,
		       tr.pickup_address, tr.pickup_lat, tr.pickup_lng,
		       tr.dropoff_address, tr.dropoff_lat, tr.dropoff_lng,
		       tr.property_id, tr.tariff, tr.distance_km, tr.estimated_price,
		       tr.driver_name, tr.car_model, tr.car_plate, tr.eta_minutes,
		       tr.status, tr.notes, tr.created_at, tr.updated_at
		FROM taxi_rides tr
		LEFT JOIN users u ON u.id = tr.user_id
	` + whereClause + ` ORDER BY tr.id DESC LIMIT 100`

	var (
		rows *sql.Rows
		err  error
	)
	if arg != nil {
		rows, err = e.DB.Query(query, arg)
	} else {
		rows, err = e.DB.Query(query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.TaxiRide{}
	for rows.Next() {
		var tr models.TaxiRide
		var uid, pid sql.NullInt64
		if rows.Scan(
			&tr.ID, &uid, &tr.UserLogin, &tr.PassengerName, &tr.PassengerPhone,
			&tr.PickupAddress, &tr.PickupLat, &tr.PickupLng,
			&tr.DropoffAddress, &tr.DropoffLat, &tr.DropoffLng,
			&pid, &tr.Tariff, &tr.DistanceKm, &tr.EstimatedPrice,
			&tr.DriverName, &tr.CarModel, &tr.CarPlate, &tr.EtaMinutes,
			&tr.Status, &tr.Notes, &tr.CreatedAt, &tr.UpdatedAt,
		) == nil {
			if uid.Valid {
				v := uid.Int64
				tr.UserID = &v
			}
			if pid.Valid {
				v := pid.Int64
				tr.PropertyID = &v
			}
			list = append(list, tr)
		}
	}
	return list, nil
}
