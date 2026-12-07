package middleware

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"cyberstay/internal/security"
)

type contextKey string

const userContextKey contextKey = "auth_user"

// AuthUser holds verified request identity loaded from JWT + DB.
type AuthUser struct {
	ID         int64
	Login      string
	Role       string
	Privileges map[string]bool
}

// HasPrivilege checks if the user is admin or holds a specific active privilege.
func (u *AuthUser) HasPrivilege(key string) bool {
	if u == nil {
		return false
	}
	if u.Role == "admin" {
		return true
	}
	return u.Privileges[key]
}

// FromContext extracts the authenticated user from request context.
func FromContext(ctx context.Context) *AuthUser {
	u, _ := ctx.Value(userContextKey).(*AuthUser)
	return u
}

// CORS wraps a handler with CORS headers.
func CORS(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := allowedOrigin
			if origin == "" {
				origin = "*"
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Logger logs HTTP method, path, and duration.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

// AuthRequired enforces a valid JWT and verifies the user is not blocked.
func AuthRequired(db *sql.DB, jwtSecret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, errCode, errMsg := authenticate(r, db, jwtSecret)
		if user == nil {
			status := http.StatusUnauthorized
			if errCode == "USER_BLOCKED" {
				status = http.StatusForbidden
			}
			writeAuthError(w, status, errCode, errMsg)
			return
		}
		ctx := context.WithValue(r.Context(), userContextKey, user)
		next(w, r.WithContext(ctx))
	}
}

// AuthOptional attaches AuthUser to context when a valid token is present.
func AuthOptional(db *sql.DB, jwtSecret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, _, _ := authenticate(r, db, jwtSecret)
		if user != nil {
			ctx := context.WithValue(r.Context(), userContextKey, user)
			r = r.WithContext(ctx)
		}
		next(w, r)
	}
}

// AdminRequired restricts endpoint access to non-blocked admins.
func AdminRequired(db *sql.DB, jwtSecret string, next http.HandlerFunc) http.HandlerFunc {
	return AuthRequired(db, jwtSecret, func(w http.ResponseWriter, r *http.Request) {
		user := FromContext(r.Context())
		if user == nil || user.Role != "admin" {
			writeAuthError(w, http.StatusForbidden, "FORBIDDEN", "Faqat adminlar uchun ruxsat etilgan")
			return
		}
		next(w, r)
	})
}

func authenticate(r *http.Request, db *sql.DB, jwtSecret string) (*AuthUser, string, string) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, "UNAUTHORIZED", "Avtorizatsiya tokeni talab qilinadi"
	}
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	claims, err := security.ParseJWT(token, jwtSecret)
	if err != nil {
		return nil, "UNAUTHORIZED", err.Error()
	}

	var login, role, blockReason string
	var isBlocked int
	err = db.QueryRow(
		`SELECT login, role, is_blocked, block_reason FROM users WHERE id = ?`,
		claims.UserID,
	).Scan(&login, &role, &isBlocked, &blockReason)
	if err != nil {
		return nil, "UNAUTHORIZED", "Foydalanuvchi topilmadi"
	}
	if isBlocked == 1 {
		msg := "Foydalanuvchi bloklangan"
		if blockReason != "" {
			msg += ": " + blockReason
		}
		return nil, "USER_BLOCKED", msg
	}

	privs := map[string]bool{}
	rows, err := db.Query(
		`SELECT privilege_key FROM user_privileges
		 WHERE user_id = ? AND (expires_at IS NULL OR expires_at > strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))`,
		claims.UserID,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var key string
			if rows.Scan(&key) == nil {
				privs[key] = true
			}
		}
	}

	return &AuthUser{
		ID:         claims.UserID,
		Login:      login,
		Role:       role,
		Privileges: privs,
	}, "", ""
}

func writeAuthError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false,
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}
