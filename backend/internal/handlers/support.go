package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
)

// GetSupportInfo returns public admin contact details for the user support panel.
func (e *Env) GetSupportInfo(w http.ResponseWriter, r *http.Request) {
	info := models.AdminContactInfo{
		AdminName:  "CyberStay Admin",
		AdminLogin: "admin",
		Phone:      "+998900000001",
		Telegram:   "@cyberstay_admin",
		Email:      "support@cyberstay.uz",
		WorkHours:  "09:00 - 22:00 (Har kuni)",
	}

	var name, login, phone string
	err := e.DB.QueryRow(`SELECT full_name, login, phone FROM users WHERE role = 'admin' AND is_blocked = 0 ORDER BY id ASC LIMIT 1`).Scan(&name, &login, &phone)
	if err == nil {
		if strings.TrimSpace(name) != "" {
			info.AdminName = name
		}
		if strings.TrimSpace(login) != "" {
			info.AdminLogin = login
		}
		if strings.TrimSpace(phone) != "" {
			info.Phone = phone
		}
	}

	writeJSON(w, http.StatusOK, info)
}

// CreateSupportMessage allows a user or guest to send a message to the admin panel.
func (e *Env) CreateSupportMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SenderName    string `json:"sender_name"`
		SenderContact string `json:"sender_contact"`
		Category      string `json:"category"`
		Subject       string `json:"subject"`
		Message       string `json:"message"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	req.SenderName = strings.TrimSpace(req.SenderName)
	req.SenderContact = strings.TrimSpace(req.SenderContact)
	req.Subject = strings.TrimSpace(req.Subject)
	req.Message = strings.TrimSpace(req.Message)
	req.Category = strings.TrimSpace(strings.ToLower(req.Category))
	switch req.Category {
	case "general", "listing", "complaint", "technical":
	default:
		req.Category = "general"
	}

	authUser := middleware.FromContext(r.Context())
	var userID any
	if authUser != nil {
		userID = authUser.ID
		if req.SenderName == "" {
			var fullName, phone string
			_ = e.DB.QueryRow(`SELECT full_name, phone FROM users WHERE id = ?`, authUser.ID).Scan(&fullName, &phone)
			if strings.TrimSpace(fullName) != "" {
				req.SenderName = fullName
			} else {
				req.SenderName = authUser.Login
			}
			if req.SenderContact == "" {
				req.SenderContact = phone
			}
		}
	}

	if req.SenderName == "" || req.SenderContact == "" || req.Subject == "" || req.Message == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Ism, aloqa ma'lumoti, mavzu va xabar matni majburiy")
		return
	}

	res, err := e.DB.Exec(
		`INSERT INTO support_messages (user_id, sender_name, sender_contact, category, subject, message)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		userID, req.SenderName, req.SenderContact, req.Category, req.Subject, req.Message,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Xabarni saqlashda xatolik")
		return
	}
	id, _ := res.LastInsertId()
	msg, err := e.fetchSupportMessageByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Xabarni o'qishda xatolik")
		return
	}
	writeJSON(w, http.StatusCreated, msg)
}

// ListMySupportMessages returns support messages submitted by the authenticated user.
func (e *Env) ListMySupportMessages(w http.ResponseWriter, r *http.Request) {
	authUser := middleware.FromContext(r.Context())
	list, err := e.querySupportMessages(`WHERE sm.user_id = ?`, authUser.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Xabarlarni yuklashda xatolik")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// AdminListSupportMessages returns all user support messages for admins.
func (e *Env) AdminListSupportMessages(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	var (
		list []models.SupportMessage
		err  error
	)
	if status != "" && (status == "new" || status == "in_progress" || status == "resolved") {
		list, err = e.querySupportMessages(`WHERE sm.status = ?`, status)
	} else {
		list, err = e.querySupportMessages(``, nil)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Murojaatlarni yuklashda xatolik")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// AdminReplySupportMessage updates status and saves an admin reply to a user message.
func (e *Env) AdminReplySupportMessage(w http.ResponseWriter, r *http.Request) {
	id, ok := parseInt64Path(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Noto'g'ri murojaat ID")
		return
	}
	authUser := middleware.FromContext(r.Context())

	var req struct {
		Status     string `json:"status"`
		AdminReply string `json:"admin_reply"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}

	req.Status = strings.TrimSpace(req.Status)
	if req.Status != "new" && req.Status != "in_progress" && req.Status != "resolved" {
		if strings.TrimSpace(req.AdminReply) != "" {
			req.Status = "resolved"
		} else {
			req.Status = "in_progress"
		}
	}

	res, err := e.DB.Exec(
		`UPDATE support_messages
		 SET status = ?,
		     admin_reply = ?,
		     replied_by = ?,
		     replied_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now'),
		     updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		 WHERE id = ?`,
		req.Status, strings.TrimSpace(req.AdminReply), authUser.ID, id,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Javobni saqlashda xatolik")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Murojaat topilmadi")
		return
	}

	msg, err := e.fetchSupportMessageByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DB_ERROR", "Murojaatni o'qishda xatolik")
		return
	}
	writeJSON(w, http.StatusOK, msg)
}

func (e *Env) fetchSupportMessageByID(id int64) (models.SupportMessage, error) {
	list, err := e.querySupportMessages(`WHERE sm.id = ?`, id)
	if err != nil {
		return models.SupportMessage{}, err
	}
	if len(list) == 0 {
		return models.SupportMessage{}, sql.ErrNoRows
	}
	return list[0], nil
}

func (e *Env) querySupportMessages(whereClause string, arg any) ([]models.SupportMessage, error) {
	query := `
		SELECT sm.id, sm.user_id, COALESCE(u.login, ''), sm.sender_name, sm.sender_contact,
		       sm.category, sm.subject, sm.message, sm.status, sm.admin_reply,
		       sm.replied_by, sm.replied_at, sm.created_at, sm.updated_at
		FROM support_messages sm
		LEFT JOIN users u ON u.id = sm.user_id
	` + whereClause + ` ORDER BY sm.id DESC LIMIT 200`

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

	list := []models.SupportMessage{}
	for rows.Next() {
		var m models.SupportMessage
		var uid, repBy sql.NullInt64
		var repAt sql.NullString
		if rows.Scan(
			&m.ID, &uid, &m.UserLogin, &m.SenderName, &m.SenderContact,
			&m.Category, &m.Subject, &m.Message, &m.Status, &m.AdminReply,
			&repBy, &repAt, &m.CreatedAt, &m.UpdatedAt,
		) == nil {
			if uid.Valid {
				v := uid.Int64
				m.UserID = &v
			}
			if repBy.Valid {
				v := repBy.Int64
				m.RepliedBy = &v
			}
			if repAt.Valid {
				v := repAt.String
				m.RepliedAt = &v
			}
			list = append(list, m)
		}
	}
	return list, nil
}
