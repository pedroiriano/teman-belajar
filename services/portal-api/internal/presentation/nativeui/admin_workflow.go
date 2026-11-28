package nativeui

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

type adminKanbanColumn struct {
	Key      string
	Title    string
	Subtitle string
	Tone     string
	Items    []adminReviewRow
	Count    int
}

type adminWorkflowData struct {
	ModuleFilter  string
	ModuleOptions []option
	Columns       []adminKanbanColumn
	AllItems      []adminReviewRow
	Total         int
	InReviewCount int
	PublishedCnt  int
	SLACompliance int
	SLAWarning    int
	SLABreached   int
	Error         string
}

func adminItemHref(module, id string) string {
	switch strings.ToLower(strings.TrimSpace(module)) {
	case "knowledge", "knowledge_article", "knowledge_articles":
		if id != "" {
			return "/admin/knowledge/" + url.PathEscape(id)
		}
		return "/admin/knowledge"
	case "news":
		return "/admin/news"
	case "announcement", "announcements":
		return "/admin/announcements"
	case "faq", "faqs":
		return "/admin/faqs"
	case "training_program", "training_programs":
		return "/admin/training-programs"
	case "microlearning":
		return "/admin/microlearning"
	case "learning_path", "learning_paths":
		return "/admin/learning-paths"
	default:
		return "/admin/review-queue"
	}
}

func (s *site) adminWorkflowKanban(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	allowedModules := []option{
		{"", "Semua Modul"},
		{"knowledge", "Pusat Pengetahuan"},
		{"news", "Berita"},
		{"announcements", "Pengumuman"},
		{"faqs", "FAQ & Bantuan"},
		{"training_programs", "Pelatihan Penuh"},
		{"microlearning", "Microlearning"},
		{"learning_paths", "Jalur Belajar"},
	}
	moduleFilter := strings.TrimSpace(r.URL.Query().Get("module"))
	validMod := false
	for _, opt := range allowedModules {
		if opt.Value == moduleFilter {
			validMod = true
			break
		}
	}
	if !validMod {
		moduleFilter = ""
	}

	cols := []adminKanbanColumn{
		{Key: "draft", Title: "Draf", Subtitle: "Sedang disusun oleh editor", Tone: "draft"},
		{Key: "in_review", Title: "Ditinjau (SLA 48j)", Subtitle: "Menunggu keputusan peninjau", Tone: "review"},
		{Key: "approved", Title: "Disetujui", Subtitle: "Siap dijadwalkan atau diterbitkan", Tone: "approved"},
		{Key: "published", Title: "Terbit", Subtitle: "Aktif tayang pada portal publik", Tone: "published"},
		{Key: "archived", Title: "Diarsipkan", Subtitle: "Disimpan sebagai arsip editorial", Tone: "archived"},
	}
	colIdx := map[string]int{
		"draft": 0, "in_review": 1, "approved": 2, "published": 3, "archived": 4,
	}

	wfData := &adminWorkflowData{
		ModuleFilter:  moduleFilter,
		ModuleOptions: allowedModules,
		SLACompliance: 100,
	}

	var rows []adminReviewRow
	if s.api != "" && sess != nil {
		params := url.Values{"limit": {"100"}}
		if moduleFilter != "" {
			params.Set("module", moduleFilter)
		}
		var wf struct {
			Data []adminReviewRow `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/workflow?"+params.Encode(), nil, &wf); err != nil {
			wfData.Error = fallbackMsg(msg, "Data papan alur kerja belum dapat dimuat dari Portal API.")
		} else {
			rows = wf.Data
		}
	} else {
		rows = []adminReviewRow{
			{ID: "fixture-1", Title: "Panduan Klasifikasi KIP & PDP", Module: "knowledge", Status: "draft", Author: "Tim Kurasi", UpdatedAt: "2026-11-25T08:00:00Z"},
			{ID: "fixture-2", Title: "SOP Evaluasi SPBE Nasional", Module: "knowledge", Status: "in_review", Author: "Editor SPBE", UpdatedAt: "2026-11-25T02:00:00Z"},
			{ID: "fixture-3", Title: "Pembukaan Pelatihan Gelombang IV", Module: "news", Status: "approved", Author: "Humas Diklat", UpdatedAt: "2026-11-24T09:30:00Z"},
			{ID: "fixture-4", Title: "Program Manajemen Pengetahuan ASN", Module: "training_programs", Status: "published", Author: "Course Manager", UpdatedAt: "2026-11-20T07:00:00Z"},
		}
		if moduleFilter != "" {
			var filtered []adminReviewRow
			for _, it := range rows {
				if it.Module == moduleFilter {
					filtered = append(filtered, it)
				}
			}
			rows = filtered
		}
	}

	inReviewWithin := 0
	for _, item := range rows {
		st := strings.ToLower(strings.TrimSpace(item.Status))
		if _, ok := colIdx[st]; !ok {
			st = "draft"
		}
		item.Status = st
		if isAuditUUID(strings.TrimSpace(item.Author)) {
			item.Author = "Akun " + strings.TrimSpace(item.Author)[:8] + "…"
		}
		item.SLA = computeEditorialSLA(item.UpdatedAt)
		if st == "in_review" {
			wfData.InReviewCount++
			switch item.SLA.State {
			case "breached":
				wfData.SLABreached++
			case "warning":
				wfData.SLAWarning++
				inReviewWithin++
			default:
				inReviewWithin++
			}
		} else if st == "published" {
			wfData.PublishedCnt++
		}
		idx := colIdx[st]
		cols[idx].Items = append(cols[idx].Items, item)
		cols[idx].Count++
		wfData.AllItems = append(wfData.AllItems, item)
	}
	wfData.Total = len(wfData.AllItems)
	if wfData.InReviewCount > 0 {
		wfData.SLACompliance = (inReviewWithin * 100) / wfData.InReviewCount
	}
	wfData.Columns = cols

	s.render(w, http.StatusOK, "admin_workflow", page{
		Title:         "Papan Alur Kerja Editorial (Kanban)",
		Description:   "Visualisasi 5 tahap siklus hidup konten (Draf hingga Arsip), pemantauan SLA 48 jam, transisi cepat, dan diskusi catatan peninjauan.",
		Active:        "workflow",
		IsAdmin:       true,
		Example:       s.api == "",
		AdminWorkflow: wfData,
	})
}

func (s *site) adminReviewNotesCreate(w http.ResponseWriter, r *http.Request) {
	wantsJSON := strings.Contains(r.Header.Get("Accept"), "application/json") ||
		strings.Contains(r.Header.Get("Content-Type"), "application/json")

	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		if wantsJSON {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"Akses ditolak"}`))
			return
		}
		http.Error(w, "Akses ditolak", http.StatusForbidden)
		return
	}
	if !s.verifyCSRFHeaderOrForm(r, sess) {
		if wantsJSON {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"Token CSRF tidak valid"}`))
			return
		}
		http.Error(w, "Token CSRF tidak valid", http.StatusForbidden)
		return
	}

	var entityType, entityID, action, notes, next string
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		var body struct {
			EntityType string `json:"entity_type"`
			EntityID   string `json:"entity_id"`
			Action     string `json:"action"`
			Notes      string `json:"notes"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"Format JSON tidak valid"}`))
			return
		}
		entityType = strings.TrimSpace(body.EntityType)
		entityID = strings.TrimSpace(body.EntityID)
		action = strings.TrimSpace(body.Action)
		notes = strings.TrimSpace(body.Notes)
	} else {
		entityType = strings.TrimSpace(r.PostFormValue("entity_type"))
		entityID = strings.TrimSpace(r.PostFormValue("entity_id"))
		action = strings.TrimSpace(r.PostFormValue("action"))
		notes = strings.TrimSpace(r.PostFormValue("notes"))
		next = safeLocalRedirect(r.PostFormValue("next"), "/admin/review-queue")
	}

	if entityType == "" || entityID == "" || notes == "" {
		if wantsJSON {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"Tipe konten, ID, dan isi catatan wajib diisi."}`))
			return
		}
		s.setFlash(w, "error", "Isi catatan peninjauan tidak boleh kosong.")
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	if action == "" {
		action = "request_changes"
	}

	reviewerID := "admin-preview"
	reviewerName := "Peninjau Editorial"
	if sess != nil {
		if sess.Subject != "" {
			reviewerID = sess.Subject
		}
		reviewerName = firstNonEmpty(sess.Name, sess.Username, "Peninjau Editorial")
	}

	payload := map[string]string{
		"entity_type":   entityType,
		"entity_id":     entityID,
		"action":        action,
		"notes":         notes,
		"reviewer_id":   reviewerID,
		"reviewer_name": reviewerName,
	}

	if s.api == "" || sess == nil {
		if wantsJSON {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": payload})
			return
		}
		s.setFlash(w, "success", "Catatan peninjauan dicatat (mode pratinjau).")
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}

	var created any
	code, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/review-notes", payload, &created)
	if err != nil {
		if wantsJSON {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			if code < 400 {
				code = http.StatusBadGateway
			}
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": fallbackMsg(msg, "Gagal menyimpan catatan peninjauan.")})
			return
		}
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan catatan peninjauan."))
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}

	if wantsJSON {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": created})
		return
	}
	s.setFlash(w, "success", "Catatan peninjauan berhasil ditambahkan.")
	http.Redirect(w, r, next, http.StatusSeeOther)
}
