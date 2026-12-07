package handlers

import (
	"database/sql"
	"net/http"
	"regexp"
	"strings"

	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
	"cyberstay/internal/security"
)

var loginRegex = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,32}$`)

type registerRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// Register creates a new standard user account and returns a JWT token.
func (e *Env) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	req.Login = strings.TrimSpace(req.Login)
	req.FullName = strings.TrimSpace(req.FullName)
	req.Phone = strings.TrimSpace(req.Phone)

	if !loginRegex.MatchString(req.Login) {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Login 3-32 ta harf, raqam yoki _.- belgilaridan iborat bo'lishi kerak")
		return
	}
	hash, err := security.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	res, err := e.DB.Exec(
		`INSERT INTO users (login, password_hash, full_name, phone, role) VALUES (?, ?, ?, ?, 'user')`,
		req.Login, hash, req.FullName, req.Phone,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "LOGIN_EXISTS", "Bu login allaqachon band")
			return
		}
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Ro'yxatdan o'tishda xatolik yuz berdi")
		return
	}

	userID, _ := res.LastInsertId()
	token, err := security.GenerateJWT(userID, req.Login, "user", e.Cfg.JWTSecret, e.Cfg.JWTExpiresHours)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "TOKEN_ERROR", "Token yaratilmadi")
		return
	}

	user, _ := e.fetchUserByID(userID, true)
	writeJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  user,
	})
}

// Login authenticates a user by login and password.
func (e *Env) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	login := strings.TrimSpace(req.Login)
	var userID int64
	var passwordHash, role, blockReason string
	var isBlocked int

	err := e.DB.QueryRow(
		`SELECT id, password_hash, role, is_blocked, block_reason FROM users WHERE LOWER(login) = LOWER(?)`,
		login,
	).Scan(&userID, &passwordHash, &role, &isBlocked, &blockReason)
	if err == sql.ErrNoRows || !security.VerifyPassword(req.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Login yoki parol noto'g'ri")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Kirishda xatolik")
		return
	}
	if isBlocked == 1 {
		msg := "Sizning hisobingiz bloklangan"
		if blockReason != "" {
			msg += ": " + blockReason
		}
		writeError(w, http.StatusForbidden, "USER_BLOCKED", msg)
		return
	}

	token, err := security.GenerateJWT(userID, login, role, e.Cfg.JWTSecret, e.Cfg.JWTExpiresHours)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "TOKEN_ERROR", "Token yaratilmadi")
		return
	}

	user, _ := e.fetchUserByID(userID, true)
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

// Me returns the authenticated user's profile and privileges.
func (e *Env) Me(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	user, err := e.fetchUserByID(authUser.ID, true)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Foydalanuvchi topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (e *Env) fetchUserByID(id int64, includePrivate bool) (*models.User, error) {
	var u models.User
	var blocked int
	err := e.DB.QueryRow(`
		SELECT id, login, full_name, phone, role, is_blocked, block_reason, rating_avg, rating_count, extra_data, created_at, updated_at
		FROM users WHERE id = ?
	`, id).Scan(
		&u.ID, &u.Login, &u.FullName, &u.Phone, &u.Role,
		&blocked, &u.BlockReason, &u.RatingAvg, &u.RatingCount,
		&u.ExtraData, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.IsBlocked = blocked == 1
	u.Privileges = loadUserPrivileges(e.DB, u.ID)
	if !includePrivate {
		u.Phone = ""
		u.BlockReason = ""
		u.ExtraData = ""
	}
	return &u, nil
}
