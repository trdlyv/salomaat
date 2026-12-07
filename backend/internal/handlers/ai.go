package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"cyberstay/internal/middleware"
	"cyberstay/internal/models"
)

// AskAI resolves user questions using live SQLite platform data and smart intent routing.
func (e *Env) AskAI(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Question string `json:"question"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "So'rov JSON formati noto'g'ri")
		return
	}
	q := strings.TrimSpace(req.Question)
	if q == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Savolingizni yozing")
		return
	}

	ql := strings.ToLower(q)
	resp := e.buildAIResponse(ql, q)

	authUser := middleware.FromContext(r.Context())
	var uid any
	if authUser != nil {
		uid = authUser.ID
	}
	_, _ = e.DB.Exec(
		`INSERT INTO ai_logs (user_id, question, answer, intent) VALUES (?, ?, ?, ?)`,
		uid, q, resp.Answer, resp.Intent,
	)

	writeJSON(w, http.StatusOK, resp)
}

func (e *Env) buildAIResponse(ql, original string) models.AIAskResponse {
	// 1. Region / City search (Namangan, Farg'ona, Toshkent, Samarqand)
	cityKeywords := []struct {
		match string
		like  string
		label string
	}{
		{"namangan", "%namangan%", "Namangan"},
		{"farg", "%farg%", "Farg'ona"},
		{"fergana", "%farg%", "Farg'ona"},
		{"samarqand", "%samarqand%", "Samarqand"},
		{"toshkent", "%toshkent%", "Toshkent"},
		{"chilonzor", "%chilonzor%", "Chilonzor"},
	}

	for _, c := range cityKeywords {
		if strings.Contains(ql, c.match) {
			suggestions := e.findAIProperties(`(LOWER(p.title) LIKE ? OR LOWER(p.address) LIKE ? OR LOWER(COALESCE(rg.name, '')) LIKE ?)`, c.like, c.like, c.like)
			if len(suggestions) > 0 {
				var b strings.Builder
				fmt.Fprintf(&b, "%s hududi bo'yicha platformada %d ta faol obyekt topildi:\n", c.label, len(suggestions))
				for i, s := range suggestions {
					fmt.Fprintf(&b, "%d. %s — %s (%s)\n", i+1, s.Title, s.Subtitle, s.Badge)
				}
				b.WriteString("\nPastdagi kartalardan birini bosib xaritada yoki batafsil sahifasida ko'rishingiz, shuningdek to'g'ridan-to'g'ri Taxi chaqirishingiz mumkin.")
				return models.AIAskResponse{
					Answer:      b.String(),
					Intent:      "region_search",
					Suggestions: suggestions,
				}
			}
		}
	}

	// 2. Taxi questions
	if strings.Contains(ql, "taxi") || strings.Contains(ql, "taksi") || strings.Contains(ql, "mashina") || strings.Contains(ql, "yetib") || strings.Contains(ql, "transfer") {
		return models.AIAskResponse{
			Answer: "CyberStay Taxi xizmati orqali siz turgan joyingizdan xonadon yoki hotelgacha (yoki aksincha) bir necha soniyada mashina chaqira olasiz:\n" +
				"• Start tarifi: 5 000 so'mdan (+2 200 so'm/km)\n" +
				"• Comfort tarifi: 8 000 so'mdan (+3 000 so'm/km)\n" +
				"• Cyber VIP: 15 000 so'mdan (+4 800 so'm/km)\n" +
				"• Turist Van (keng oilaviy): 18 000 so'mdan (+5 200 so'm/km)\n\n" +
				"Taxi panelida xaritadan manzil tanlab darhol buyurtma bering!",
			Intent: "taxi",
			Suggestions: []models.AISuggestionLink{
				{Title: "Taxi Xizmati Paneli", Subtitle: "Tarif tanlash va mashina chaqirish", Route: "/taxi", Badge: "TAXI"},
			},
		}
	}

	// 3. Cheapest / Price / Budget questions
	if strings.Contains(ql, "arzon") || strings.Contains(ql, "narx") || strings.Contains(ql, "budjet") || strings.Contains(ql, "qancha") || strings.Contains(ql, "chegirma") {
		suggestions := e.findAIPropertiesOrder(`ORDER BY p.price_amount ASC LIMIT 4`)
		var b strings.Builder
		b.WriteString("Eng hamyonbop ijara xonadon va hotellar ro'yxati:\n")
		for i, s := range suggestions {
			fmt.Fprintf(&b, "%d. %s — %s\n", i+1, s.Title, s.Subtitle)
		}
		b.WriteString("\nBosh sahifadagi 'Maks. narx' filtri orqali o'z byudjetingizga mos joylarni ajratib olishingiz mumkin.")
		return models.AIAskResponse{
			Answer:      b.String(),
			Intent:      "price_search",
			Suggestions: suggestions,
		}
	}

	// 4. Top rated / Best / Hotel / Apartment questions
	if strings.Contains(ql, "yaxshi") || strings.Contains(ql, "reyting") || strings.Contains(ql, "baho") || strings.Contains(ql, "hotel") || strings.Contains(ql, "xonadon") || strings.Contains(ql, "ijara") {
		filter := `ORDER BY p.rating_avg DESC, p.rating_count DESC LIMIT 4`
		if strings.Contains(ql, "hotel") || strings.Contains(ql, "mehmonxona") {
			filter = `AND p.type = 'hotel' ORDER BY p.rating_avg DESC LIMIT 4`
		} else if strings.Contains(ql, "xonadon") || strings.Contains(ql, "kvartira") {
			filter = `AND p.type = 'apartment' ORDER BY p.rating_avg DESC LIMIT 4`
		}
		suggestions := e.findAIPropertiesOrder(filter)
		var b strings.Builder
		b.WriteString("Foydalanuvchilar bahosiga ko'ra eng yuqori reytingli takliflar:\n")
		for i, s := range suggestions {
			fmt.Fprintf(&b, "%d. %s — %s\n", i+1, s.Title, s.Subtitle)
		}
		return models.AIAskResponse{
			Answer:      b.String(),
			Intent:      "top_rated",
			Suggestions: suggestions,
		}
	}

	// 5. Admin / Support / Listing permission / Blocking / Registration help
	if strings.Contains(ql, "admin") || strings.Contains(ql, "bog'lan") || strings.Contains(ql, "aloqa") || strings.Contains(ql, "yordam") || strings.Contains(ql, "shikoyat") || strings.Contains(ql, "e'lon") || strings.Contains(ql, "joyla") || strings.Contains(ql, "imtiyoz") {
		return models.AIAskResponse{
			Answer: "Platforma administratsiyasi bilan bog'lanish yoki ijarachi imtiyozini ('can_list_property') olish uchun:\n" +
				"1. 'Admin bilan aloqa' paneliga o'ting.\n" +
				"2. Murojaat turini tanlab, savol yoki so'rovingizni yozing.\n" +
				"3. Shuningdek telefon (+998900000001) va Telegram (@cyberstay_admin) orqali ham murojaat qilishingiz mumkin.",
			Intent: "support",
			Suggestions: []models.AISuggestionLink{
				{Title: "Admin bilan bog'lanish", Subtitle: "Murojaat yuborish va tezkor aloqa", Route: "/contact-admin", Badge: "SUPPORT"},
			},
		}
	}

	// 6. Platform stats & smart fallback
	var propCount, regCount int
	_ = e.DB.QueryRow(`SELECT COUNT(*) FROM properties WHERE is_published = 1`).Scan(&propCount)
	_ = e.DB.QueryRow(`SELECT COUNT(*) FROM regions WHERE is_active = 1`).Scan(&regCount)

	return models.AIAskResponse{
		Answer: fmt.Sprintf(
			"Savolingiz qabul qilindi: \"%s\".\n\nHozirda CyberStay tizimida %d ta hudud (Toshkent, Samarqand, Namangan, Farg'ona) va %d ta faol obyekt mavjud.\n"+
				"Mendan quyidagilarni so'rashingiz mumkin:\n"+
				"• \"Namangan yoki Farg'onada qanday xonadonlar bor?\"\n"+
				"• \"Eng arzon xonadon va hotellar qaysi?\"\n"+
				"• \"Taxi xizmati narxlari qancha?\"\n"+
				"• \"Admin bilan qanday bog'lanaman?\"",
			original, regCount, propCount,
		),
		Intent: "general",
		Suggestions: []models.AISuggestionLink{
			{Title: "Leaflet Xaritani Ochish", Subtitle: "Barcha hududlar va obyektlarni ko'rish", Route: "/", Badge: "MAP"},
			{Title: "Taxi Chaqirish", Subtitle: "Manzilga tezkor yetib borish", Route: "/taxi", Badge: "TAXI"},
			{Title: "Admin bilan aloqa", Subtitle: "Savol yoki murojaat qoldirish", Route: "/contact-admin", Badge: "ADMIN"},
		},
	}
}

func (e *Env) findAIProperties(where string, args ...any) []models.AISuggestionLink {
	query := `
		SELECT p.id, p.title, p.address, p.price_amount, p.price_currency, p.rating_avg, p.type
		FROM properties p
		LEFT JOIN regions rg ON rg.id = p.region_id
		WHERE p.is_published = 1 AND ` + where + `
		ORDER BY p.rating_avg DESC LIMIT 4
	`
	rows, err := e.DB.Query(query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return scanAISuggestions(rows)
}

func (e *Env) findAIPropertiesOrder(orderClause string) []models.AISuggestionLink {
	query := `
		SELECT p.id, p.title, p.address, p.price_amount, p.price_currency, p.rating_avg, p.type
		FROM properties p
		WHERE p.is_published = 1 ` + orderClause
	rows, err := e.DB.Query(query)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return scanAISuggestions(rows)
}

func scanAISuggestions(rows interface {
	Next() bool
	Scan(...any) error
}) []models.AISuggestionLink {
	var out []models.AISuggestionLink
	for rows.Next() {
		var id int64
		var title, addr, curr, pType string
		var price, rating float64
		if rows.Scan(&id, &title, &addr, &price, &curr, &rating, &pType) == nil {
			badge := "IJARA"
			if pType == "hotel" {
				badge = "HOTEL"
			}
			out = append(out, models.AISuggestionLink{
				Title:    title,
				Subtitle: fmt.Sprintf("%.0f %s · ★ %.1f · %s", price, curr, rating, addr),
				Route:    fmt.Sprintf("/property/%d", id),
				Badge:    badge,
			})
		}
	}
	return out
}
