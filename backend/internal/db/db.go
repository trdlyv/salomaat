package db

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"cyberstay/internal/config"
	"cyberstay/internal/security"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Open opens SQLite with WAL mode, runs migrations, and seeds initial data if empty.
func Open(cfg config.Config) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}

	conn, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	journalMode := cfg.DBJournalMode
	if journalMode == "" {
		journalMode = "WAL"
	}
	pragmas := []string{
		fmt.Sprintf("PRAGMA journal_mode = %s;", journalMode),
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
	}
	for _, p := range pragmas {
		if _, err := conn.Exec(p); err != nil {
			conn.Close()
			return nil, fmt.Errorf("apply pragma %q: %w", p, err)
		}
	}

	if err := runMigrations(conn); err != nil {
		conn.Close()
		return nil, err
	}

	if err := seedInitialData(conn, cfg); err != nil {
		conn.Close()
		return nil, err
	}

	if err := ensureNamanganAndFergana(conn); err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
}

func runMigrations(conn *sql.DB) error {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		sqlBytes, err := migrationFS.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		if _, err := conn.Exec(string(sqlBytes)); err != nil {
			return fmt.Errorf("exec migration %s: %w", entry.Name(), err)
		}
	}
	return nil
}

func seedInitialData(conn *sql.DB, cfg config.Config) error {
	var userCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		return err
	}
	if userCount > 0 {
		return nil
	}

	adminHash, err := security.HashPassword(cfg.AdminInitPassword)
	if err != nil {
		return err
	}
	res, err := conn.Exec(
		`INSERT INTO users (login, password_hash, full_name, phone, role, extra_data) VALUES (?, ?, ?, ?, 'admin', '{"badge":"SYSTEM_ROOT"}')`,
		cfg.AdminInitLogin, adminHash, "Bosh Admin", "+998900000001",
	)
	if err != nil {
		return err
	}
	adminID, _ := res.LastInsertId()

	hostHash, err := security.HashPassword("host12345")
	if err != nil {
		return err
	}
	hostRes, err := conn.Exec(
		`INSERT INTO users (login, password_hash, full_name, phone, role, rating_avg, rating_count, extra_data) VALUES (?, ?, ?, ?, 'user', 4.8, 12, ?)`,
		"cyber_host", hostHash, "Kamronbek Ijarachi", "+998901112233", `{"languages":"O'zbek, Rus, English"}`,
	)
	if err != nil {
		return err
	}
	hostID, _ := hostRes.LastInsertId()

	_, _ = conn.Exec(
		`INSERT INTO user_privileges (user_id, privilege_key, granted_by, note) VALUES (?, 'can_list_property', ?, 'Tasdiqlangan ijarachi'), (?, 'verified_host', ?, 'Cyber tasdiqlash belgisi')`,
		hostID, adminID, hostID, adminID,
	)

	guestHash, _ := security.HashPassword("guest12345")
	_, _ = conn.Exec(
		`INSERT INTO users (login, password_hash, full_name, phone, role, rating_avg, rating_count) VALUES ('turist_01', ?, 'Azizbek Turist', '+998905556677', 'user', 4.9, 5)`,
		guestHash,
	)

	regions := []struct {
		name, slug, desc string
		lat, lng, radius float64
	}{
		{"Toshkent — Amir Temur", "toshkent-amir-temur", "Shahar markazi, metro va diqqatga sazovor joylarga yaqin", 41.311081, 69.279737, 5.0},
		{"Toshkent — Chilonzor", "toshkent-chilonzor", "Qulay transport va oilaviy ijara xonadonlar hududi", 41.275300, 69.203600, 4.5},
		{"Samarqand — Registon", "samarqand-registon", "Turistlar uchun tarixiy markaz yaqinidagi hotellar", 39.654800, 66.975700, 4.0},
	}
	var regionIDs []int64
	for _, r := range regions {
		rRes, err := conn.Exec(
			`INSERT INTO regions (name, slug, description, center_lat, center_lng, radius_km, created_by) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.name, r.slug, r.desc, r.lat, r.lng, r.radius, adminID,
		)
		if err != nil {
			return err
		}
		id, _ := rRes.LastInsertId()
		regionIDs = append(regionIDs, id)
	}

	features := []struct {
		key, name, icon, category string
	}{
		{"wifi", "Bepul Wi-Fi", "wifi", "amenity"},
		{"ac", "Konditsioner", "wind", "amenity"},
		{"breakfast", "Nonushta", "coffee", "service"},
		{"parking", "Avtoturargoh", "car", "amenity"},
		{"24_7", "24/7 Kirish", "clock", "service"},
		{"kitchen", "Oshxona", "utensils", "amenity"},
	}
	var featureIDs []int64
	for _, f := range features {
		fRes, err := conn.Exec(
			`INSERT INTO features (key, name, icon, category, value_type, created_by) VALUES (?, ?, ?, ?, 'boolean', ?)`,
			f.key, f.name, f.icon, f.category, adminID,
		)
		if err != nil {
			return err
		}
		id, _ := fRes.LastInsertId()
		featureIDs = append(featureIDs, id)
	}

	properties := []struct {
		regionIdx int
		pType     string
		title     string
		desc      string
		address   string
		lat, lng  float64
		price     float64
		period    string
		rooms     int
		guests    int
		rating    float64
		rCount    int
	}{
		{0, "hotel", "NeoMatrix Boutique Hotel", "Shahar markazidagi zamonaviy cyber-uslubdagi hotel. Metroga 3 daqiqa.", "Amir Temur shoh ko'chasi 18", 41.3129, 69.2814, 520000, "night", 1, 2, 4.8, 19},
		{0, "apartment", "Skyline Cyber Loft #404", "Panoramali derazalar, tezkor optik internet va to'liq jihozlangan xonadon.", "Oybek ko'chasi 42", 41.2965, 69.2741, 380000, "night", 2, 4, 4.6, 11},
		{1, "apartment", "Chilonzor Neon Studio", "Tinch mahalla, metro Novza yaqinida shinam 1 xonali ijara xonadon.", "Bunyodkor ko'chasi 12", 41.2812, 69.2185, 250000, "night", 1, 2, 4.4, 8},
		{2, "hotel", "Registon Horizon Inn", "Registon maydonidan 400 metr masofada, turistlar uchun qulay mehmonxona.", "Registon ko'chasi 7", 39.6562, 66.9731, 460000, "night", 1, 3, 4.9, 27},
	}

	for idx, p := range properties {
		pRes, err := conn.Exec(
			`INSERT INTO properties (region_id, owner_id, created_by, type, title, description, address, latitude, longitude, price_amount, price_currency, price_period, rooms_count, max_guests, contact_phone, rating_avg, rating_count, extra_data)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'UZS', ?, ?, ?, '+998901112233', ?, ?, '{"check_in":"14:00","check_out":"12:00"}')`,
			regionIDs[p.regionIdx], hostID, adminID, p.pType, p.title, p.desc, p.address, p.lat, p.lng, p.price, p.period, p.rooms, p.guests, p.rating, p.rCount,
		)
		if err != nil {
			return err
		}
		propID, _ := pRes.LastInsertId()
		for fIdx, fID := range featureIDs {
			if (idx+fIdx)%2 == 0 || fIdx < 2 {
				_, _ = conn.Exec(`INSERT OR IGNORE INTO property_features (property_id, feature_id, value) VALUES (?, ?, 'true')`, propID, fID)
			}
		}
	}

	return nil
}

func ensureNamanganAndFergana(conn *sql.DB) error {
	var adminID, hostID int64
	_ = conn.QueryRow(`SELECT id FROM users WHERE role = 'admin' ORDER BY id ASC LIMIT 1`).Scan(&adminID)
	if adminID == 0 {
		return nil
	}
	_ = conn.QueryRow(`SELECT id FROM users WHERE login = 'cyber_host' LIMIT 1`).Scan(&hostID)
	if hostID == 0 {
		hostID = adminID
	}

	extraRegions := []struct {
		name, slug, desc string
		lat, lng, radius float64
	}{
		{"Namangan — Markaz", "namangan-markaz", "Bobur bog'i, Chorsu va Namangan shahar markazidagi shinam xonadon va hotellar", 40.998300, 71.672600, 6.0},
		{"Farg'ona — Markaz", "fargona-markaz", "Al-Farg'oniy bog'i, markaziy xiyobon va aeroportga yaqin turar joylar", 40.386400, 71.786400, 6.0},
	}

	regionIDMap := map[string]int64{}
	for _, r := range extraRegions {
		_, err := conn.Exec(
			`INSERT OR IGNORE INTO regions (name, slug, description, center_lat, center_lng, radius_km, created_by) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r.name, r.slug, r.desc, r.lat, r.lng, r.radius, adminID,
		)
		if err != nil {
			return err
		}
		var rid int64
		if err := conn.QueryRow(`SELECT id FROM regions WHERE slug = ?`, r.slug).Scan(&rid); err == nil {
			regionIDMap[r.slug] = rid
		}
	}

	extraProps := []struct {
		slug      string
		pType     string
		title     string
		desc      string
		address   string
		lat, lng  float64
		price     float64
		rooms     int
		guests    int
		rating    float64
		rCount    int
	}{
		{"namangan-markaz", "hotel", "Namangan Cyber Grand Hotel", "Bobur bog'i yaqinidagi zamonaviy hotel, tezkor Wi-Fi va nonushta bilan.", "Namangan, Bobur shoh ko'chasi 25", 41.0012, 71.6684, 390000, 1, 2, 4.7, 14},
		{"namangan-markaz", "apartment", "Chorsu Smart Studio Namangan", "Markaziy Chorsu hududida toza va qulay 2 xonali ijara xonadon.", "Namangan, Navoiy ko'chasi 14", 40.9945, 71.6789, 260000, 2, 4, 4.6, 9},
		{"fargona-markaz", "hotel", "Farg'ona Neon Palace Hotel", "Al-Farg'oniy bog'i yonida, sayyohlar va biznes mehmonlar uchun premium xonalar.", "Farg'ona, Mustaqillik ko'chasi 19", 40.3891, 71.7832, 430000, 1, 3, 4.8, 21},
		{"fargona-markaz", "apartment", "Farg'ona Oasis Loft #12", "Yashil xiyobon va aeroportga 10 daqiqalik masofada zamonaviy ijara xonadon.", "Farg'ona, Al-Farg'oniy ko'chasi 88", 40.3822, 71.7921, 280000, 2, 4, 4.7, 12},
	}

	for _, p := range extraProps {
		var exists int
		_ = conn.QueryRow(`SELECT COUNT(*) FROM properties WHERE title = ?`, p.title).Scan(&exists)
		if exists > 0 {
			continue
		}
		rid := regionIDMap[p.slug]
		if rid == 0 {
			continue
		}
		res, err := conn.Exec(
			`INSERT INTO properties (region_id, owner_id, created_by, type, title, description, address, latitude, longitude, price_amount, price_currency, price_period, rooms_count, max_guests, contact_phone, rating_avg, rating_count, extra_data)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'UZS', 'night', ?, ?, '+998901112233', ?, ?, '{"check_in":"14:00","check_out":"12:00"}')`,
			rid, hostID, adminID, p.pType, p.title, p.desc, p.address, p.lat, p.lng, p.price, p.rooms, p.guests, p.rating, p.rCount,
		)
		if err != nil {
			return err
		}
		propID, _ := res.LastInsertId()
		_, _ = conn.Exec(
			`INSERT OR IGNORE INTO property_features (property_id, feature_id, value)
			 SELECT ?, id, 'true' FROM features WHERE key IN ('wifi', 'ac', 'parking')`,
			propID,
		)
	}

	return nil
}
