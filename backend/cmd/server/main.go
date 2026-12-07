package main

import (
	"log"
	"net/http"
	"net/http/fcgi"
	"os"
	"path/filepath"
	"strings"

	"cyberstay/internal/config"
	"cyberstay/internal/db"
	"cyberstay/internal/handlers"
	"cyberstay/internal/middleware"
)

func main() {
	cfg := config.Load()

	conn, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer conn.Close()

	env := &handlers.Env{DB: conn, Cfg: cfg}
	mux := http.NewServeMux()

	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return middleware.AuthRequired(conn, cfg.JWTSecret, h)
	}
	optAuth := func(h http.HandlerFunc) http.HandlerFunc {
		return middleware.AuthOptional(conn, cfg.JWTSecret, h)
	}
	admin := func(h http.HandlerFunc) http.HandlerFunc {
		return middleware.AdminRequired(conn, cfg.JWTSecret, h)
	}

	// Health check
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"status":"ok"}}`))
	})

	// Auth
	mux.HandleFunc("POST /api/v1/auth/register", env.Register)
	mux.HandleFunc("POST /api/v1/auth/login", env.Login)
	mux.HandleFunc("GET /api/v1/auth/me", auth(env.Me))

	// Users
	mux.HandleFunc("GET /api/v1/users/lookup", auth(env.LookupUser))
	mux.HandleFunc("GET /api/v1/users/{id}", auth(env.GetUser))
	mux.HandleFunc("PATCH /api/v1/users/me", auth(env.UpdateMe))

	// Regions
	mux.HandleFunc("GET /api/v1/regions", optAuth(env.ListRegions))
	mux.HandleFunc("GET /api/v1/regions/{id}", env.GetRegion)
	mux.HandleFunc("POST /api/v1/admin/regions", admin(env.CreateRegion))
	mux.HandleFunc("PATCH /api/v1/admin/regions/{id}", admin(env.UpdateRegion))
	mux.HandleFunc("DELETE /api/v1/admin/regions/{id}", admin(env.DeleteRegion))

	// Properties & Media
	mux.HandleFunc("GET /api/v1/properties", optAuth(env.ListProperties))
	mux.HandleFunc("GET /api/v1/properties/map-markers", optAuth(env.ListMapMarkers))
	mux.HandleFunc("GET /api/v1/properties/{id}", env.GetProperty)
	mux.HandleFunc("POST /api/v1/admin/properties", auth(env.CreateProperty))
	mux.HandleFunc("PATCH /api/v1/admin/properties/{id}", auth(env.UpdateProperty))
	mux.HandleFunc("DELETE /api/v1/admin/properties/{id}", admin(env.DeleteProperty))
	mux.HandleFunc("POST /api/v1/admin/properties/{id}/media", auth(env.UploadPropertyMedia))
	mux.HandleFunc("DELETE /api/v1/admin/properties/{id}/media/{mediaId}", auth(env.DeletePropertyMedia))

	// Features
	mux.HandleFunc("GET /api/v1/features", env.ListPublicFeatures)
	mux.HandleFunc("GET /api/v1/admin/features", admin(env.AdminListFeatures))
	mux.HandleFunc("POST /api/v1/admin/features", admin(env.AdminCreateFeature))
	mux.HandleFunc("PATCH /api/v1/admin/features/{id}", admin(env.AdminUpdateFeature))

	// Ratings (0.1 - 5.0)
	mux.HandleFunc("POST /api/v1/ratings", auth(env.SubmitRating))
	mux.HandleFunc("GET /api/v1/ratings/user/{id}", env.GetUserRatings)
	mux.HandleFunc("GET /api/v1/ratings/property/{id}", env.GetPropertyRatings)

	// Support / Contact Admin
	mux.HandleFunc("GET /api/v1/support/info", env.GetSupportInfo)
	mux.HandleFunc("POST /api/v1/support/messages", optAuth(env.CreateSupportMessage))
	mux.HandleFunc("GET /api/v1/support/my", auth(env.ListMySupportMessages))
	mux.HandleFunc("GET /api/v1/admin/support/messages", admin(env.AdminListSupportMessages))
	mux.HandleFunc("PATCH /api/v1/admin/support/messages/{id}", admin(env.AdminReplySupportMessage))

	// Taxi Service
	mux.HandleFunc("POST /api/v1/taxi/rides", optAuth(env.CreateTaxiRide))
	mux.HandleFunc("GET /api/v1/taxi/my", auth(env.ListMyTaxiRides))
	mux.HandleFunc("GET /api/v1/admin/taxi/rides", admin(env.AdminListTaxiRides))
	mux.HandleFunc("PATCH /api/v1/admin/taxi/rides/{id}", admin(env.AdminUpdateTaxiRide))

	// AI Assistant
	mux.HandleFunc("POST /api/v1/ai/ask", optAuth(env.AskAI))

	// Admin Users Management
	mux.HandleFunc("GET /api/v1/admin/users", admin(env.AdminListUsers))
	mux.HandleFunc("GET /api/v1/admin/users/find", admin(env.AdminFindUser))
	mux.HandleFunc("POST /api/v1/admin/users/{id}/privileges", admin(env.AdminGrantPrivilege))
	mux.HandleFunc("DELETE /api/v1/admin/users/{id}/privileges/{key}", admin(env.AdminRevokePrivilege))
	mux.HandleFunc("PATCH /api/v1/admin/users/{id}/block", admin(env.AdminBlockUser))
	mux.HandleFunc("PATCH /api/v1/admin/users/{id}/extra-data", admin(env.AdminUpdateUserExtraData))

	// Uploaded media files
	mediaFS := http.StripPrefix("/media/", http.FileServer(http.Dir(cfg.UploadDir)))
	mux.Handle("GET /media/", mediaFS)

	// Optional SPA static frontend serving in production
	if info, err := os.Stat(cfg.StaticDir); err == nil && info.IsDir() {
		mux.HandleFunc("/", spaHandler(cfg.StaticDir))
	}

	handler := middleware.Logger(middleware.CORS(cfg.CORSAllowedOrigin)(mux))
	if strings.HasSuffix(os.Args[0], ".fcgi") || os.Getenv("USE_FCGI") == "1" {
		log.Printf("CyberStay backend serving via FastCGI")
		if err := fcgi.Serve(nil, handler); err != nil {
			log.Fatal(err)
		}
		return
	}
	addr := ":" + cfg.AppPort
	log.Printf("CyberStay backend listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

func spaHandler(distDir string) http.HandlerFunc {
	fs := http.FileServer(http.Dir(distDir))
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/media/") {
			http.NotFound(w, r)
			return
		}
		base := filepath.Base(filepath.Clean(r.URL.Path))
		if strings.HasSuffix(base, ".fcgi") || strings.HasPrefix(base, ".") {
			http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
			return
		}
		target := filepath.Join(distDir, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
	}
}
