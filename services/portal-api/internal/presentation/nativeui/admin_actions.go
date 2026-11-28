package nativeui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type adminSearchHit struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Category string `json:"category"`
	Status   string `json:"status"`
	Href     string `json:"href"`
}

type adminSearchData struct {
	Query string
	Tab   string
	Hits  []adminSearchHit
}

var adminNavShortcuts = []adminSearchHit{
	{Title: "Dasbor Eksekutif Admin", Subtitle: "KPI publikasi, grafik distribusi & antrean SLA", Category: "nav", Status: "Modul", Href: "/admin"},
	{Title: "Antrean Peninjauan (Work Inbox & SLA)", Subtitle: "Tinjauan lintas modul & aksi massal SLA 48 jam", Category: "nav", Status: "Modul", Href: "/admin/review-queue"},
	{Title: "Papan Alur Kerja Editorial (Kanban)", Subtitle: "Kanban 5 tahap Draf–Arsip, SLA & catatan tinjauan", Category: "nav", Status: "Modul", Href: "/admin/workflow"},
	{Title: "Pusat Pengetahuan (Wizard & Paspor)", Subtitle: "KMS PerBRIN 2/2024 & Pemindai KIP/PDP", Category: "nav", Status: "Modul", Href: "/admin/knowledge"},
	{Title: "Pohon Topik KMS (Hierarki Pengetahuan)", Subtitle: "Struktur koleksi, aspek, indikator & topik hingga 8 tingkat", Category: "nav", Status: "Modul", Href: "/admin/knowledge-hierarchy"},
	{Title: "Berita", Subtitle: "Buat, ubah, dan terbitkan berita resmi", Category: "nav", Status: "Modul", Href: "/admin/news"},
	{Title: "Pengumuman", Subtitle: "Jadwal operasional & pengumuman resmi", Category: "nav", Status: "Modul", Href: "/admin/announcements"},
	{Title: "FAQ & Bantuan", Subtitle: "Kategori & daftar pertanyaan interaktif", Category: "nav", Status: "Modul", Href: "/admin/faqs"},
	{Title: "Banner Beranda", Subtitle: "Kelola slide visual utama portal", Category: "nav", Status: "Modul", Href: "/admin/banners"},
	{Title: "Kategori & Tag (Taksonomi)", Subtitle: "Struktur taksonomi & topik katalog", Category: "nav", Status: "Modul", Href: "/admin/taxonomy"},
	{Title: "Jadwal Publikasi & Pin Rekomendasi", Subtitle: "Antrean tayang terencana & sematan rekomendasi", Category: "nav", Status: "Modul", Href: "/admin/schedules"},
	{Title: "Permintaan Perubahan Konten", Subtitle: "Pengajuan & persetujuan revisi konten terbit", Category: "nav", Status: "Modul", Href: "/admin/change-requests"},
	{Title: "Pelatihan Penuh", Subtitle: "Program pelatihan, gelombang & kursus Moodle", Category: "nav", Status: "Modul", Href: "/admin/training-programs"},
	{Title: "Pendaftaran Peserta", Subtitle: "Verifikasi, konfirmasi, tolak & daftar manual", Category: "nav", Status: "Modul", Href: "/admin/enrollments"},
	{Title: "Moderasi Ulasan Peserta", Subtitle: "Moderasi ulasan pelatihan peserta", Category: "nav", Status: "Modul", Href: "/admin/course-reviews"},
	{Title: "Pembelajaran Singkat (Microlearning)", Subtitle: "Materi ringkas 5–15 menit siap praktik", Category: "nav", Status: "Modul", Href: "/admin/microlearning"},
	{Title: "Jalur Belajar (Learning Paths)", Subtitle: "Rangkaian kompetensi bertahap", Category: "nav", Status: "Modul", Href: "/admin/learning-paths"},
	{Title: "Webinar & Sesi Live", Subtitle: "Jadwal webinar, narasumber & rekaman", Category: "nav", Status: "Modul", Href: "/admin/webinars"},
	{Title: "Target & Kepatuhan JP Tahunan ASN", Subtitle: "Kepatuhan 20/24 JP per OPD, verifikasi klaim eksternal & kebijakan", Category: "nav", Status: "Modul", Href: "/admin/jp"},
	{Title: "Galeri Media", Subtitle: "Koleksi foto & video dokumentasi", Category: "nav", Status: "Modul", Href: "/admin/media-gallery"},
	{Title: "Pustaka Media (Dropzone)", Subtitle: "Unggah, ubah nama & arsipkan aset media", Category: "nav", Status: "Modul", Href: "/admin/media"},
	{Title: "Statistik & Kinerja SLA", Subtitle: "Grafik publikasi & kepatuhan SLA editorial", Category: "nav", Status: "Modul", Href: "/admin/statistics"},
	{Title: "Pusat Pelaporan & Ekspor Eksekutif", Subtitle: "Laporan 5 dimensi pimpinan, cetak PDF, CSV & JSON", Category: "nav", Status: "Modul", Href: "/admin/reports"},
	{Title: "Kesehatan Integrasi & SLA", Subtitle: "Status Moodle, Keycloak, DB, Redis, MinIO & Search", Category: "nav", Status: "Modul", Href: "/admin/integration-health"},
	{Title: "Inspektor & Antrean Peristiwa Moodle", Subtitle: "Inspeksi payload webhook Moodle & pemulihan dead-letter", Category: "nav", Status: "Modul", Href: "/admin/moodle-events"},
	{Title: "Pusat Jejak Audit", Subtitle: "Log aktivitas keamanan & ekspor CSV", Category: "nav", Status: "Modul", Href: "/admin/audit"},
	{Title: "Pengaturan Platform", Subtitle: "Identitas layanan, draf & publikasi konfigurasi", Category: "nav", Status: "Modul", Href: "/admin/settings"},
	{Title: "Peran & Matriks RBAC", Subtitle: "Ringkasan peran kanonis Keycloak", Category: "nav", Status: "Modul", Href: "/admin/roles"},
}

func (s *site) collectAdminSearchHits(r *http.Request, sess *authSession, q, tab string) []adminSearchHit {
	needle := strings.ToLower(strings.TrimSpace(q))
	var hits []adminSearchHit
	match := func(texts ...string) bool {
		if needle == "" {
			return true
		}
		for _, t := range texts {
			if strings.Contains(strings.ToLower(t), needle) {
				return true
			}
		}
		return false
	}
	if tab == "" || tab == "all" || tab == "nav" {
		for _, nav := range adminNavShortcuts {
			if match(nav.Title, nav.Subtitle) {
				hits = append(hits, nav)
			}
		}
	}
	if s.api == "" || sess == nil {
		return hits
	}
	type source struct {
		cat, apiPath, hrefPrefix string
	}
	sources := []source{
		{"knowledge", "/api/v1/admin/knowledge?page=1&page_size=15", "/admin/knowledge/"},
		{"news", "/api/v1/admin/news?page=1&page_size=15", "/admin/news"},
		{"news", "/api/v1/admin/announcements?page=1&page_size=15", "/admin/announcements"},
		{"learning", "/api/v1/admin/training-programs?page=1&page_size=15", "/admin/training-programs"},
		{"learning", "/api/v1/admin/microlearning?page=1&page_size=15", "/admin/microlearning"},
		{"learning", "/api/v1/admin/learning-paths?page=1&page_size=15", "/admin/learning-paths"},
		{"learning", "/api/v1/admin/webinars?page=1&page_size=15", "/admin/webinars"},
		{"media", "/api/v1/admin/media?page=1&page_size=15", "/admin/media"},
		{"media", "/api/v1/admin/faqs/items?page=1&page_size=15", "/admin/faqs"},
	}
	for _, src := range sources {
		if tab != "" && tab != "all" && tab != src.cat {
			continue
		}
		var raw struct {
			Data []map[string]any `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, src.apiPath, nil, &raw); err != nil {
			continue
		}
		for _, m := range raw.Data {
			title := firstNonEmpty(strField(m, "title"), strField(m, "question"), strField(m, "display_filename"), strField(m, "name"))
			sub := firstNonEmpty(strField(m, "summary"), strField(m, "excerpt"), strField(m, "slug"), strField(m, "mime_type"))
			if title == "" || !match(title, sub, strField(m, "slug")) {
				continue
			}
			href := src.hrefPrefix
			if strings.HasSuffix(href, "/") {
				href += idString(m["id"])
			}
			hits = append(hits, adminSearchHit{
				Title:    title,
				Subtitle: sub,
				Category: src.cat,
				Status:   adminStatusLabel(firstNonEmpty(strField(m, "status"), "active")),
				Href:     href,
			})
			if len(hits) >= 40 {
				return hits
			}
		}
	}
	return hits
}

func (s *site) adminGlobalSearchAPI(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tab := strings.TrimSpace(r.URL.Query().Get("tab"))
	hits := s.collectAdminSearchHits(r, sess, q, tab)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"query": q, "tab": tab, "results": hits})
}

func (s *site) adminGlobalSearchPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tab := strings.TrimSpace(r.URL.Query().Get("tab"))
	if tab == "" {
		tab = "all"
	}
	hits := s.collectAdminSearchHits(r, sess, q, tab)
	s.render(w, http.StatusOK, "admin_search", page{
		Title:       "Pencarian Global Admin",
		Description: "Temukan konten, pelatihan, aset media, dan modul pengelolaan lintas ekosistem Teman Belajar.",
		Active:      "admin-search",
		IsAdmin:     true,
		Example:     s.api == "",
		AdminSearch: &adminSearchData{Query: q, Tab: tab, Hits: hits},
	})
}

func (s *site) adminBulkTransition(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	_ = r.ParseForm()
	action := strings.TrimSpace(r.PostFormValue("action"))
	switch action {
	case "submit_for_review":
		action = "in_review"
	case "return_to_draft":
		action = "draft"
	}
	next := safeLocalRedirect(r.PostFormValue("next"), "/admin/review-queue")
	rawItems := r.PostForm["items"]
	var items []map[string]string
	for _, entry := range rawItems {
		for _, tok := range strings.Split(entry, ",") {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			parts := strings.SplitN(tok, ":", 2)
			if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
				items = append(items, map[string]string{"module": parts[0], "id": parts[1]})
			}
		}
	}
	if action == "" || len(items) == 0 {
		s.setFlash(w, "error", "Pilih minimal satu baris dan aksi massal terlebih dahulu.")
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	var batchRes struct {
		Total     int `json:"total"`
		Succeeded int `json:"succeeded"`
		Failed    int `json:"failed"`
		Errors    []struct {
			ID    string `json:"id"`
			Error string `json:"error"`
		} `json:"errors"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/batch-transitions", map[string]any{
		"action": action, "items": items,
	}, &batchRes); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Aksi massal belum dapat diproses oleh Portal API."))
	} else if batchRes.Failed > 0 {
		detail := ""
		if len(batchRes.Errors) > 0 && batchRes.Errors[0].Error != "" {
			detail = " (" + batchRes.Errors[0].Error + ")"
		}
		if batchRes.Succeeded == 0 {
			s.setFlash(w, "error", fmt.Sprintf("Aksi massal ditolak untuk %d item%s.", batchRes.Failed, detail))
		} else {
			s.setFlash(w, "error", fmt.Sprintf("%d item berhasil, namun %d item gagal diproses%s.", batchRes.Succeeded, batchRes.Failed, detail))
		}
	} else {
		okCount := batchRes.Succeeded
		if okCount == 0 {
			okCount = len(items)
		}
		s.setFlash(w, "success", strconv.Itoa(okCount)+" item berhasil diproses dengan aksi "+adminStatusLabel(action)+".")
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *site) adminDraftProxy(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	key := strings.TrimSpace(r.PathValue("key"))
	if key == "" || len(key) > 120 {
		http.Error(w, "Draft key invalid", http.StatusBadRequest)
		return
	}
	if r.Method != http.MethodGet && !s.verifyCSRFHeaderOrForm(r, sess) {
		http.Error(w, "CSRF invalid", http.StatusForbidden)
		return
	}
	if s.api == "" || sess == nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"ok":true,"local_only":true}`))
		return
	}
	var payload any
	if r.Method == http.MethodPut {
		var body map[string]any
		if err := json.NewDecoder(io.LimitReader(r.Body, 256*1024)).Decode(&body); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		payload = body
	}
	var out any
	code, msg, err := s.fetchAuth(r.Context(), sess, r.Method, "/api/v1/admin/form-drafts/"+url.PathEscape(key), payload, &out)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		if code == 0 {
			code = http.StatusBadGateway
		}
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": fallbackMsg(msg, "Gagal menyinkronkan draf.")})
		return
	}
	w.WriteHeader(http.StatusOK)
	if out != nil {
		_ = json.NewEncoder(w).Encode(out)
	} else {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}
}

func (s *site) verifyCSRFHeaderOrForm(r *http.Request, sess *authSession) bool {
	if sess == nil {
		return !s.auth.Enabled()
	}
	tok := strings.TrimSpace(r.Header.Get("X-CSRF-Token"))
	if tok != "" && tok == sess.CSRFToken {
		return true
	}
	return s.verifyCSRF(r, sess)
}

func (s *site) adminMediaPolicyAPI(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if s.api == "" || sess == nil {
		_, _ = w.Write([]byte(`{"max_bytes":10485760,"allowed_extensions":[".jpg",".jpeg",".png",".webp",".pdf"]}`))
		return
	}
	var policy any
	code, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/media/policy", nil, &policy)
	if err != nil {
		if code == 0 {
			code = http.StatusBadGateway
		}
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": fallbackMsg(msg, "Kebijakan media tidak tersedia.")})
		return
	}
	_ = json.NewEncoder(w).Encode(policy)
}

func (s *site) adminMediaUpload(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		s.setFlash(w, "error", "Akses unggah media memerlukan akun Admin yang sah.")
		http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 25<<20)
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		s.setFlash(w, "error", "Berkas gagal dibaca atau melebihi batas unggah sementara.")
		http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
		return
	}
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		s.setFlash(w, "error", "Pilih minimal satu berkas untuk diunggah.")
		http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
		return
	}
	defer func() { _ = file.Close() }()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", header.Filename)
	if err != nil {
		s.setFlash(w, "error", "Gagal menyiapkan unggahan berkas.")
		http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
		return
	}
	if _, err := io.Copy(part, io.LimitReader(file, 25<<20)); err != nil {
		s.setFlash(w, "error", "Gagal membaca isi berkas.")
		http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
		return
	}
	for _, field := range []string{"title", "alt_text", "caption"} {
		if v := strings.TrimSpace(r.FormValue(field)); v != "" {
			_ = mw.WriteField(field, v)
		}
	}
	_ = mw.Close()

	if s.api == "" || sess == nil {
		s.setFlash(w, "success", "Mode pratinjau: berkas "+header.Filename+" siap diunggah.")
		http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.api+"/api/v1/admin/media", &buf)
	if err != nil {
		s.setFlash(w, "error", "Gagal membuat permintaan unggah media.")
		http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
		return
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+sess.AccessToken)
	resp, err := s.client.Do(req)
	if err != nil {
		s.setFlash(w, "error", "Portal API tidak dapat dijangkau saat mengunggah media.")
		http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		var e struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &e)
		s.setFlash(w, "error", fallbackMsg(firstNonEmpty(e.Message, e.Error), "Unggahan ditolak oleh validasi server (periksa tipe dan ukuran berkas)."))
	} else {
		s.setFlash(w, "success", "Berkas "+header.Filename+" berhasil diunggah ke Pustaka Media.")
	}
	http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
}

// adminMediaUploadAPI handles inline AJAX direct upload from any Admin form or Masterpiece Editor.
// Preserves Rule 9A: forwards raw multipart stream to Portal API for server-side magic-byte, MIME, size, and RBAC validation.
func (s *site) adminMediaUploadAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Akses unggah media ditolak."})
		return
	}
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Berkas gagal dibaca atau melebihi batas unggah sementara."})
		return
	}
	if !s.verifyCSRFHeaderOrForm(r, sess) {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Token keamanan (CSRF) tidak valid. Muat ulang halaman."})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Pilih berkas terlebih dahulu."})
		return
	}
	defer func() { _ = file.Close() }()

	if s.api == "" || sess == nil {
		mockID := "preview-" + randomToken(4)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":                 mockID,
			"display_filename":   header.Filename,
			"title":              firstNonEmpty(strings.TrimSpace(r.FormValue("title")), header.Filename),
			"detected_mime_type": header.Header.Get("Content-Type"),
			"alt_text":           strings.TrimSpace(r.FormValue("alt_text")),
			"caption":            strings.TrimSpace(r.FormValue("caption")),
			"url":                "/api/v1/media/" + mockID + "/content",
			"admin_thumb":        "/admin/media/" + mockID + "/content",
		})
		return
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", header.Filename)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Gagal menyiapkan berkas unggahan."})
		return
	}
	if _, err := io.Copy(part, io.LimitReader(file, 25<<20)); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Gagal membaca isi berkas."})
		return
	}
	for _, field := range []string{"title", "alt_text", "caption"} {
		if v := strings.TrimSpace(r.FormValue(field)); v != "" {
			_ = mw.WriteField(field, v)
		}
	}
	_ = mw.Close()

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.api+"/api/v1/admin/media", &buf)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Gagal menyiapkan permintaan unggah ke Portal API."})
		return
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+sess.AccessToken)
	resp, err := s.client.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Portal API tidak dapat dijangkau saat mengunggah media."})
		return
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		var e struct {
			Error   string `json:"error"`
			Message string `json:"message"`
			Detail  string `json:"detail"`
		}
		_ = json.Unmarshal(raw, &e)
		w.WriteHeader(resp.StatusCode)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": fallbackMsg(firstNonEmpty(e.Detail, e.Message, e.Error), "Unggahan ditolak oleh validasi server (periksa tipe, ukuran, atau hak akses)."),
		})
		return
	}
	var created map[string]any
	_ = json.Unmarshal(raw, &created)
	if inner, ok := created["data"].(map[string]any); ok {
		created = inner
	}
	mid := idString(created["id"])
	mime := firstNonEmpty(strField(created, "detected_mime_type"), strField(created, "mime_type"), header.Header.Get("Content-Type"))
	disp := firstNonEmpty(strField(created, "display_filename"), header.Filename)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":                 mid,
		"display_filename":   disp,
		"title":              firstNonEmpty(strField(created, "title"), strings.TrimSpace(r.FormValue("title")), disp),
		"detected_mime_type": mime,
		"alt_text":           firstNonEmpty(strField(created, "alt_text"), strings.TrimSpace(r.FormValue("alt_text"))),
		"caption":            firstNonEmpty(strField(created, "caption"), strings.TrimSpace(r.FormValue("caption"))),
		"url":                "/api/v1/media/" + mid + "/content",
		"admin_thumb":        "/admin/media/" + mid + "/content",
	})
}

func (s *site) attachFeaturedMedia(r *http.Request, sess *authSession, entityType, entityID, mediaID string) {
	mediaID = strings.TrimSpace(mediaID)
	entityID = strings.TrimSpace(entityID)
	if mediaID == "" || entityID == "" || s.api == "" || sess == nil {
		return
	}
	_, _, _ = s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/media/"+url.PathEscape(mediaID)+"/attach", map[string]any{
		"entity_type": entityType,
		"entity_id":   entityID,
		"usage_role":  "featured",
		"sort_order":  1,
	}, nil)
}

func (s *site) adminMediaContentProxy(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if s.api == "" || sess == nil || id == "" {
		http.NotFound(w, r)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.api+"/api/v1/admin/media/"+url.PathEscape(id)+"/content", nil)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	req.Header.Set("Authorization", "Bearer "+sess.AccessToken)
	resp, err := s.client.Do(req)
	if err != nil || resp.StatusCode >= 400 {
		if resp != nil {
			_ = resp.Body.Close()
		}
		http.NotFound(w, r)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, 15<<20))
}

func (s *site) adminMediaRename(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	payload := map[string]any{}
	if v := strings.TrimSpace(r.PostFormValue("display_filename")); v != "" {
		payload["display_filename"] = v
	}
	if v := strings.TrimSpace(r.PostFormValue("title")); v != "" {
		payload["title"] = v
	}
	if r.PostForm.Has("alt_text") {
		payload["alt_text"] = strings.TrimSpace(r.PostFormValue("alt_text"))
	}
	if r.PostForm.Has("caption") {
		payload["caption"] = strings.TrimSpace(r.PostFormValue("caption"))
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/media/"+url.PathEscape(id), payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui metadata media."))
	} else {
		s.setFlash(w, "success", "Metadata media (nama tampilan & teks alternatif) berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
}

func (s *site) adminMediaDetach(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	wantsJSON := strings.Contains(r.Header.Get("Accept"), "application/json") || r.Header.Get("X-Requested-With") == "fetch"
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles) || !s.verifyCSRFHeaderOrForm(r, sess)) {
		if wantsJSON {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "Akses lepas tautan media ditolak."})
			return
		}
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	entityType := strings.TrimSpace(r.PostFormValue("entity_type"))
	entityID := strings.TrimSpace(r.PostFormValue("entity_id"))
	usageRole := strings.TrimSpace(r.PostFormValue("usage_role"))
	if entityType == "" {
		entityType = strings.TrimSpace(r.URL.Query().Get("entity_type"))
	}
	if entityID == "" {
		entityID = strings.TrimSpace(r.URL.Query().Get("entity_id"))
	}
	if usageRole == "" {
		usageRole = strings.TrimSpace(r.URL.Query().Get("usage_role"))
	}
	if usageRole == "" {
		usageRole = "featured"
	}
	q := url.Values{"entity_type": {entityType}, "entity_id": {entityID}, "usage_role": {usageRole}}
	_, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/media/"+url.PathEscape(id)+"/detach?"+q.Encode(), nil, nil)
	if wantsJSON {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": fallbackMsg(msg, "Gagal melepas tautan media.")})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		return
	}
	if err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal melepas tautan media."))
	} else {
		s.setFlash(w, "success", "Tautan penggunaan aset media berhasil dilepas.")
	}
	http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
}

func (s *site) adminMediaArchive(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/media/"+url.PathEscape(id)+"/archive", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengarsipkan media."))
	} else {
		s.setFlash(w, "success", "Aset media berhasil diarsipkan.")
	}
	http.Redirect(w, r, "/admin/media", http.StatusSeeOther)
}

func (s *site) adminNewsUpdate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
	title := strings.TrimSpace(r.PostFormValue("title"))
	slug := strings.TrimSpace(r.PostFormValue("slug"))
	if slug == "" {
		slug = slugifyTitle(title)
	}
	payload := map[string]any{
		"title": title, "slug": slug,
		"excerpt": strings.TrimSpace(r.PostFormValue("excerpt")),
		"body":    strings.TrimSpace(r.PostFormValue("body")),
	}
	if ver > 0 {
		payload["expected_version"] = ver
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/news/"+url.PathEscape(id), payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui berita."))
	} else {
		s.attachFeaturedMedia(r, sess, "news", id, r.PostFormValue("featured_media_id"))
		s.setFlash(w, "success", "Perubahan berita berhasil disimpan.")
	}
	http.Redirect(w, r, "/admin/news", http.StatusSeeOther)
}

func (s *site) adminAnnouncementUpdate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
	title := strings.TrimSpace(r.PostFormValue("title"))
	slug := strings.TrimSpace(r.PostFormValue("slug"))
	if slug == "" {
		slug = slugifyTitle(title)
	}
	payload := map[string]any{
		"title": title, "slug": slug,
		"body": strings.TrimSpace(r.PostFormValue("body")),
	}
	if t := parseOptionalLocalDateTime(r.PostFormValue("start_at")); t != nil {
		payload["start_at"] = t.UTC().Format(time.RFC3339)
	}
	if t := parseOptionalLocalDateTime(r.PostFormValue("end_at")); t != nil {
		payload["end_at"] = t.UTC().Format(time.RFC3339)
	}
	if ver > 0 {
		payload["expected_version"] = ver
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/announcements/"+url.PathEscape(id), payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui pengumuman."))
	} else {
		s.attachFeaturedMedia(r, sess, "announcement", id, r.PostFormValue("featured_media_id"))
		s.setFlash(w, "success", "Perubahan pengumuman berhasil disimpan.")
	}
	http.Redirect(w, r, "/admin/announcements", http.StatusSeeOther)
}

func (s *site) adminKnowledgeRevision(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	revNo, _ := strconv.Atoi(r.PostFormValue("expected_revision_no"))
	payload := map[string]any{
		"body":                 strings.TrimSpace(r.PostFormValue("body")),
		"expected_revision_no": revNo,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/knowledge/"+url.PathEscape(id)+"/revisions", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan revisi baru naskah."))
	} else {
		s.setFlash(w, "success", "Revisi baru naskah Pusat Pengetahuan berhasil disimpan.")
	}
	http.Redirect(w, r, "/admin/knowledge/"+id, http.StatusSeeOther)
}

func (s *site) adminFAQCategoryCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	order, _ := strconv.Atoi(r.PostFormValue("sort_order"))
	if order <= 0 {
		order = 1
	}
	payload := map[string]any{
		"name": name, "slug": slugifyTitle(name),
		"description": strings.TrimSpace(r.PostFormValue("description")),
		"sort_order":  order,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/faqs/categories", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menambahkan kategori FAQ."))
	} else {
		s.setFlash(w, "success", "Kategori FAQ baru berhasil dibuat.")
	}
	http.Redirect(w, r, "/admin/faqs", http.StatusSeeOther)
}

func (s *site) adminFAQItemCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	q := strings.TrimSpace(r.PostFormValue("question"))
	order, _ := strconv.Atoi(r.PostFormValue("sort_order"))
	if order <= 0 {
		order = 1
	}
	payload := map[string]any{
		"category_id":      strings.TrimSpace(r.PostFormValue("category_id")),
		"slug":             slugifyTitle(q),
		"question":         q,
		"answer":           strings.TrimSpace(r.PostFormValue("answer")),
		"sort_order":       order,
		"seo_title":        strings.TrimSpace(r.PostFormValue("seo_title")),
		"meta_description": strings.TrimSpace(r.PostFormValue("meta_description")),
		"indexable":        r.PostFormValue("indexable") != "false",
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/faqs/items", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan item FAQ."))
	} else {
		s.setFlash(w, "success", "Item FAQ baru berhasil ditambahkan.")
	}
	http.Redirect(w, r, "/admin/faqs", http.StatusSeeOther)
}

func (s *site) adminFAQItemUpdate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	q := strings.TrimSpace(r.PostFormValue("question"))
	order, _ := strconv.Atoi(r.PostFormValue("sort_order"))
	if order <= 0 {
		order = 1
	}
	ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
	payload := map[string]any{
		"category_id":      strings.TrimSpace(r.PostFormValue("category_id")),
		"slug":             firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(q)),
		"question":         q,
		"answer":           strings.TrimSpace(r.PostFormValue("answer")),
		"sort_order":       order,
		"seo_title":        strings.TrimSpace(r.PostFormValue("seo_title")),
		"meta_description": strings.TrimSpace(r.PostFormValue("meta_description")),
		"indexable":        r.PostFormValue("indexable") != "false",
		"expected_version": ver,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/faqs/items/"+url.PathEscape(id), payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui item FAQ."))
	} else {
		s.setFlash(w, "success", "Item FAQ berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/faqs", http.StatusSeeOther)
}

func (s *site) adminBannerCreateOrUpdate(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		order, _ := strconv.Atoi(r.PostFormValue("sort_order"))
		align := strings.TrimSpace(r.PostFormValue("align"))
		if align == "" {
			align = "left"
		}
		payload := map[string]any{
			"title":       strings.TrimSpace(r.PostFormValue("title")),
			"description": strings.TrimSpace(r.PostFormValue("description")),
			"image_url":   strings.TrimSpace(r.PostFormValue("image_url")),
			"cta_label":   strings.TrimSpace(r.PostFormValue("cta_label")),
			"cta_href":    strings.TrimSpace(r.PostFormValue("cta_href")),
			"align":       align,
			"sort_order":  order,
			"is_active":   r.PostFormValue("is_active") == "true" || r.PostFormValue("is_active") == "on",
		}
		method := http.MethodPost
		path := "/api/v1/admin/banners"
		okMsg := "Banner beranda baru berhasil ditambahkan."
		if isUpdate {
			method = http.MethodPut
			path = "/api/v1/admin/banners/" + url.PathEscape(r.PathValue("id"))
			okMsg = "Banner beranda berhasil diperbarui."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, path, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan banner beranda."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/banners", http.StatusSeeOther)
	}
}

func (s *site) adminBannerDelete(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodDelete, "/api/v1/admin/banners/"+url.PathEscape(id), nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menghapus banner."))
	} else {
		s.setFlash(w, "success", "Banner berhasil dihapus.")
	}
	http.Redirect(w, r, "/admin/banners", http.StatusSeeOther)
}

func (s *site) adminBannerMove(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	dir := strings.ToLower(strings.TrimSpace(r.PostFormValue("direction")))
	if s.api == "" || sess == nil || (dir != "up" && dir != "down") {
		http.Redirect(w, r, "/admin/banners", http.StatusSeeOther)
		return
	}
	var listRes struct {
		Data []struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			ImageURL    string `json:"image_url"`
			CTALabel    string `json:"cta_label"`
			CTAHref     string `json:"cta_href"`
			Align       string `json:"align"`
			SortOrder   int    `json:"sort_order"`
			IsActive    bool   `json:"is_active"`
		} `json:"data"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/banners?page=1&page_size=50", nil, &listRes); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memuat urutan banner."))
		http.Redirect(w, r, "/admin/banners", http.StatusSeeOther)
		return
	}
	idx := -1
	for i, b := range listRes.Data {
		if b.ID == id {
			idx = i
			break
		}
	}
	swapIdx := idx - 1
	if dir == "down" {
		swapIdx = idx + 1
	}
	if idx < 0 || swapIdx < 0 || swapIdx >= len(listRes.Data) {
		http.Redirect(w, r, "/admin/banners", http.StatusSeeOther)
		return
	}
	a := listRes.Data[idx]
	b := listRes.Data[swapIdx]
	orderA, orderB := b.SortOrder, a.SortOrder
	if orderA == orderB {
		if dir == "up" {
			orderA = max(0, orderB-1)
		} else {
			orderA = orderB + 1
		}
	}
	putBanner := func(itemID, title, desc, img, ctaLbl, ctaHref, align string, sortOrd int, active bool) error {
		if align == "" {
			align = "left"
		}
		_, _, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/admin/banners/"+url.PathEscape(itemID), map[string]any{
			"title": title, "description": desc, "image_url": img,
			"cta_label": ctaLbl, "cta_href": ctaHref, "align": align,
			"sort_order": sortOrd, "is_active": active,
		}, nil)
		return err
	}
	if err := putBanner(a.ID, a.Title, a.Description, a.ImageURL, a.CTALabel, a.CTAHref, a.Align, orderA, a.IsActive); err != nil {
		s.setFlash(w, "error", "Gagal mengubah urutan banner.")
	} else {
		_ = putBanner(b.ID, b.Title, b.Description, b.ImageURL, b.CTALabel, b.CTAHref, b.Align, orderB, b.IsActive)
		s.setFlash(w, "success", "Urutan tampilan banner berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/banners", http.StatusSeeOther)
}

func (s *site) adminTaxonomyArchive(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	kind := r.PathValue("kind")
	if kind != "tags" {
		kind = "categories"
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/taxonomy/"+kind+"/"+url.PathEscape(id)+"/archive", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengarsipkan istilah taksonomi."))
	} else {
		s.setFlash(w, "success", "Istilah taksonomi berhasil diarsipkan.")
	}
	http.Redirect(w, r, "/admin/taxonomy", http.StatusSeeOther)
}

func normalizeGalleryKind(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "video_hub", "video":
		return "video_hub"
	default:
		return "image_gallery"
	}
}

func (s *site) adminMediaGalleryCreateOrUpdate(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		title := strings.TrimSpace(r.PostFormValue("title"))
		slug := firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(title))
		kind := normalizeGalleryKind(r.PostFormValue("kind"))
		items := parseGalleryItemsJSON(r.PostFormValue("items_json"))
		collection := map[string]any{
			"slug":            slug,
			"title":           title,
			"summary":         strings.TrimSpace(r.PostFormValue("summary")),
			"kind":            kind,
			"featured":        r.PostFormValue("featured") == "on" || r.PostFormValue("featured") == "true",
			"seo_title":       strings.TrimSpace(r.PostFormValue("seo_title")),
			"seo_description": strings.TrimSpace(r.PostFormValue("seo_description")),
			"indexable":       r.PostFormValue("indexable") != "false",
			"items":           items,
		}
		method := http.MethodPost
		path := "/api/v1/admin/media-collections"
		var payload any = collection
		okMsg := "Koleksi galeri media baru berhasil dibuat."
		if isUpdate {
			method = http.MethodPatch
			path = "/api/v1/admin/media-collections/" + url.PathEscape(r.PathValue("id"))
			ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
			payload = map[string]any{"expected_version": ver, "collection": collection}
			okMsg = "Koleksi galeri media beserta asetnya berhasil diperbarui."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, path, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan koleksi galeri media."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/media-gallery", http.StatusSeeOther)
	}
}

func (s *site) adminMediaGalleryTransition(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	status := strings.TrimSpace(r.PostFormValue("status"))
	ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/media-collections/"+url.PathEscape(id)+"/transition", map[string]any{
		"expected_version": ver,
		"status":           status,
	}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengubah status koleksi galeri media."))
	} else {
		s.setFlash(w, "success", "Status koleksi galeri diperbarui menjadi "+adminStatusLabel(status)+".")
	}
	http.Redirect(w, r, "/admin/media-gallery", http.StatusSeeOther)
}

func parseGalleryItemsJSON(raw string) []map[string]any {
	out := make([]map[string]any, 0)
	var list []struct {
		MediaID    string `json:"media_id"`
		SortOrder  int    `json:"sort_order"`
		Featured   bool   `json:"featured"`
		Caption    string `json:"caption"`
		AltText    string `json:"alt_text"`
		Decorative bool   `json:"decorative"`
		Transcript string `json:"transcript"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &list); err != nil {
		return out
	}
	for i, it := range list {
		if strings.TrimSpace(it.MediaID) == "" {
			continue
		}
		order := it.SortOrder
		if order <= 0 {
			order = (i + 1) * 10
		}
		entry := map[string]any{
			"media_id":   strings.TrimSpace(it.MediaID),
			"sort_order": order,
			"featured":   it.Featured,
			"decorative": it.Decorative,
		}
		if v := strings.TrimSpace(it.Caption); v != "" {
			entry["caption"] = v
		}
		if v := strings.TrimSpace(it.AltText); v != "" {
			entry["alt_text"] = v
		}
		if v := strings.TrimSpace(it.Transcript); v != "" {
			entry["transcript"] = v
		}
		out = append(out, entry)
	}
	return out
}

func parseTrainingCoursesJSON(raw string) []map[string]any {
	out := make([]map[string]any, 0)
	var list []struct {
		MoodleCourseID int  `json:"moodle_course_id"`
		Required       bool `json:"required"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &list); err != nil {
		return out
	}
	for _, c := range list {
		if c.MoodleCourseID <= 1 {
			continue
		}
		out = append(out, map[string]any{
			"moodle_course_id": c.MoodleCourseID,
			"required":         c.Required,
		})
	}
	return out
}

func parseTrainingCohortsJSON(raw string) []map[string]any {
	out := make([]map[string]any, 0)
	var list []struct {
		ID                 string `json:"id"`
		Label              string `json:"label"`
		StartsAt           string `json:"starts_at"`
		EndsAt             string `json:"ends_at"`
		EnrollmentOpensAt  string `json:"enrollment_opens_at"`
		EnrollmentClosesAt string `json:"enrollment_closes_at"`
		Status             string `json:"status"`
		Capacity           int    `json:"capacity"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &list); err != nil {
		return out
	}
	for _, c := range list {
		lbl := strings.TrimSpace(c.Label)
		if lbl == "" {
			continue
		}
		st := strings.ToLower(strings.TrimSpace(c.Status))
		switch st {
		case "cancelled", "completed", "scheduled":
		case "closed":
			st = "completed"
		default:
			st = "scheduled"
		}
		capVal := c.Capacity
		if capVal < 0 {
			capVal = 0
		}
		entry := map[string]any{
			"label":    lbl,
			"status":   st,
			"capacity": capVal,
		}
		if strings.TrimSpace(c.ID) != "" {
			entry["id"] = strings.TrimSpace(c.ID)
		}
		if t := parseOptionalLocalDateTime(c.StartsAt); t != nil {
			entry["starts_at"] = t.UTC().Format(time.RFC3339)
		}
		if t := parseOptionalLocalDateTime(c.EndsAt); t != nil {
			entry["ends_at"] = t.UTC().Format(time.RFC3339)
		}
		if t := parseOptionalLocalDateTime(c.EnrollmentOpensAt); t != nil {
			entry["enrollment_opens_at"] = t.UTC().Format(time.RFC3339)
		}
		if t := parseOptionalLocalDateTime(c.EnrollmentClosesAt); t != nil {
			entry["enrollment_closes_at"] = t.UTC().Format(time.RFC3339)
		}
		out = append(out, entry)
	}
	return out
}

func parseOptionalLocalDateTime(raw string) *time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	t := parseLocalDateTime(raw, time.Time{})
	if t.IsZero() {
		return nil
	}
	return &t
}

func parseLearningPathItemsJSON(raw string) []map[string]any {
	out := make([]map[string]any, 0)
	var list []struct {
		Key              string   `json:"key"`
		Kind             string   `json:"kind"`
		SourceRef        string   `json:"source_ref"`
		Label            string   `json:"label"`
		Summary          string   `json:"summary"`
		Required         bool     `json:"required"`
		Milestone        bool     `json:"milestone"`
		PrerequisiteKeys []string `json:"prerequisite_keys"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &list); err != nil {
		return out
	}
	for i, it := range list {
		kind := strings.TrimSpace(it.Kind)
		src := strings.TrimSpace(it.SourceRef)
		if kind == "" || src == "" {
			continue
		}
		key := strings.TrimSpace(it.Key)
		if key == "" {
			key = "step-" + strconv.Itoa(i+1)
		}
		prereqs := it.PrerequisiteKeys
		if prereqs == nil {
			prereqs = []string{}
		}
		out = append(out, map[string]any{
			"key":               key,
			"kind":              kind,
			"source_ref":        src,
			"label":             firstNonEmpty(strings.TrimSpace(it.Label), src),
			"summary":           strings.TrimSpace(it.Summary),
			"required":          it.Required,
			"milestone":         it.Milestone,
			"prerequisite_keys": prereqs,
		})
	}
	return out
}

func (s *site) adminJSONProxy(apiPathBuilder func(r *http.Request) string, fallbackJSON string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.currentSession(r)
		if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if s.api == "" || sess == nil {
			_, _ = w.Write([]byte(fallbackJSON))
			return
		}
		var out any
		code, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, apiPathBuilder(r), nil, &out)
		if err != nil {
			if code == 0 {
				code = http.StatusBadGateway
			}
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": fallbackMsg(msg, "Data belum tersedia dari Portal API.")})
			return
		}
		_ = json.NewEncoder(w).Encode(out)
	}
}

func (s *site) adminTrainingCreateOrUpdate(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		title := strings.TrimSpace(r.PostFormValue("title"))
		slug := firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(title))
		ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
		var tags []string
		for _, tok := range strings.Split(r.PostFormValue("tags"), ",") {
			if t := strings.TrimSpace(tok); t != "" {
				tags = append(tags, t)
			}
		}
		levelVal := strings.TrimSpace(r.PostFormValue("level"))
		switch strings.ToLower(levelVal) {
		case "beginner", "dasar", "pemula":
			levelVal = "Pemula"
		case "advanced", "lanjutan", "mahir":
			levelVal = "Mahir"
		default:
			levelVal = "Menengah"
		}
		var prereqSlugs []string
		for _, tok := range strings.Split(r.PostFormValue("prerequisite_program_slugs"), ",") {
			if ps := strings.ToLower(strings.TrimSpace(tok)); ps != "" {
				prereqSlugs = append(prereqSlugs, ps)
			}
		}
		deliveryMode := strings.ToLower(strings.TrimSpace(r.PostFormValue("delivery_mode")))
		if deliveryMode != "online" && deliveryMode != "offline" && deliveryMode != "hybrid" {
			deliveryMode = "online"
		}
		payload := map[string]any{
			"slug":                       slug,
			"title":                      title,
			"summary":                    strings.TrimSpace(r.PostFormValue("summary")),
			"description":                strings.TrimSpace(r.PostFormValue("description")),
			"audience":                   firstNonEmpty(strings.TrimSpace(r.PostFormValue("audience")), "ASN dan Pegawai Instansi"),
			"eligibility_text":           firstNonEmpty(strings.TrimSpace(r.PostFormValue("eligibility_text")), "Terbuka bagi peserta terdaftar Teman Belajar."),
			"category":                   strings.TrimSpace(r.PostFormValue("category")),
			"level":                      levelVal,
			"academy_name":               strings.TrimSpace(r.PostFormValue("academy_name")),
			"organizer_name":             strings.TrimSpace(r.PostFormValue("organizer_name")),
			"location_name":              firstNonEmpty(strings.TrimSpace(r.PostFormValue("location_name")), "Daring / Nasional"),
			"delivery_mode":              deliveryMode,
			"prerequisite_program_slugs": prereqSlugs,
			"tags":                       tags,
			"courses":                    parseTrainingCoursesJSON(r.PostFormValue("courses_json")),
			"cohorts":                    parseTrainingCohortsJSON(r.PostFormValue("cohorts_json")),
		}
		if rawYear := strings.TrimSpace(r.PostFormValue("program_year")); rawYear != "" {
			if yVal, err := strconv.Atoi(rawYear); err == nil && yVal >= 2000 && yVal <= 2100 {
				payload["program_year"] = yVal
			}
		}
		if rawJP := strings.TrimSpace(r.PostFormValue("jp_credits")); rawJP != "" {
			if jpVal, err := strconv.ParseFloat(strings.ReplaceAll(rawJP, ",", "."), 64); err == nil && jpVal >= 0 && jpVal <= 200 {
				payload["jp_credits"] = jpVal
			}
		}
		if jpCh := strings.ToLower(strings.TrimSpace(r.PostFormValue("jp_channel"))); jpCh == "klasikal" || jpCh == "nonklasikal" {
			payload["jp_channel"] = jpCh
		}
		if ver > 0 {
			payload["expected_version"] = ver
		}
		method := http.MethodPost
		path := "/api/v1/admin/training-programs"
		okMsg := "Program pelatihan beserta kurikulum Moodle & gelombang berhasil dibuat."
		if isUpdate {
			method = http.MethodPatch
			path = "/api/v1/admin/training-programs/" + url.PathEscape(r.PathValue("id"))
			okMsg = "Program pelatihan beserta kurikulum & gelombang berhasil diperbarui."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, path, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan program pelatihan."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/training-programs", http.StatusSeeOther)
	}
}

func (s *site) adminEnrollmentManual(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	email := strings.TrimSpace(r.PostFormValue("user_email"))
	subject := firstNonEmpty(strings.TrimSpace(r.PostFormValue("user_subject")), email)
	payload := map[string]any{
		"user_subject":    subject,
		"user_name":       strings.TrimSpace(r.PostFormValue("user_name")),
		"user_email":      email,
		"program_slug":    strings.TrimSpace(r.PostFormValue("program_slug")),
		"cohort_id":       strings.TrimSpace(r.PostFormValue("cohort_id")),
		"cohort_label":    strings.TrimSpace(r.PostFormValue("cohort_label")),
		"notes":           strings.TrimSpace(r.PostFormValue("notes")),
		"override_reason": firstNonEmpty(strings.TrimSpace(r.PostFormValue("override_reason")), "Penugasan manual oleh pengelola pelatihan."),
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/enrollments/manual", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Pendaftaran manual peserta ditolak."))
	} else {
		s.setFlash(w, "success", "Peserta berhasil didaftarkan secara manual.")
	}
	http.Redirect(w, r, "/admin/enrollments", http.StatusSeeOther)
}

func (s *site) adminMicrolearningCreateOrUpdate(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		title := strings.TrimSpace(r.PostFormValue("title"))
		slug := firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(title))
		dur, _ := strconv.Atoi(r.PostFormValue("duration_minutes"))
		if dur <= 0 {
			dur = 10
		}
		formatVal := strings.ToLower(strings.TrimSpace(r.PostFormValue("format")))
		switch formatVal {
		case "article", "video", "quick":
		case "infographic":
			formatVal = "quick"
		default:
			formatVal = "article"
		}
		ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
		payload := map[string]any{
			"slug":             slug,
			"title":            title,
			"summary":          strings.TrimSpace(r.PostFormValue("summary")),
			"body":             strings.TrimSpace(r.PostFormValue("body")),
			"format":           formatVal,
			"duration_minutes": dur,
			"video_url":        strings.TrimSpace(r.PostFormValue("video_url")),
			"seo_title":        strings.TrimSpace(r.PostFormValue("seo_title")),
			"seo_description":  strings.TrimSpace(r.PostFormValue("seo_description")),
			"indexable":        r.PostFormValue("indexable") != "false",
		}
		if fm := strings.TrimSpace(r.PostFormValue("featured_media_id")); fm != "" {
			payload["featured_media_id"] = fm
		}
		if rawJP := strings.TrimSpace(r.PostFormValue("jp_credits")); rawJP != "" {
			if jpVal, err := strconv.ParseFloat(strings.ReplaceAll(rawJP, ",", "."), 64); err == nil && jpVal >= 0 && jpVal <= 40 {
				payload["jp_credits"] = jpVal
			}
		}
		if ver > 0 {
			payload["expected_version"] = ver
		}
		method := http.MethodPost
		path := "/api/v1/admin/microlearning"
		okMsg := "Modul pembelajaran singkat baru berhasil disimpan."
		if isUpdate {
			method = http.MethodPatch
			path = "/api/v1/admin/microlearning/" + url.PathEscape(r.PathValue("id"))
			okMsg = "Modul pembelajaran singkat berhasil diperbarui."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, path, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan modul microlearning."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/microlearning", http.StatusSeeOther)
	}
}

func (s *site) adminLearningPathCreateOrUpdate(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		title := strings.TrimSpace(r.PostFormValue("title"))
		slug := firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(title))
		ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
		payload := map[string]any{
			"slug":        slug,
			"title":       title,
			"summary":     strings.TrimSpace(r.PostFormValue("summary")),
			"description": strings.TrimSpace(r.PostFormValue("description")),
			"items":       parseLearningPathItemsJSON(r.PostFormValue("items_json")),
		}
		if rawJP := strings.TrimSpace(r.PostFormValue("jp_credits")); rawJP != "" {
			if jpVal, err := strconv.ParseFloat(strings.ReplaceAll(rawJP, ",", "."), 64); err == nil && jpVal >= 0 && jpVal <= 200 {
				payload["jp_credits"] = jpVal
			}
		}
		if jpMode := strings.ToLower(strings.TrimSpace(r.PostFormValue("jp_mode"))); jpMode == "additive_non_moodle" || jpMode == "fixed_path_jp" || jpMode == "sum_children" {
			payload["jp_mode"] = jpMode
		}
		if ver > 0 {
			payload["expected_row_version"] = ver
		}
		method := http.MethodPost
		path := "/api/v1/admin/learning-paths"
		okMsg := "Jalur belajar beserta rangkaian tahapannya berhasil dibuat."
		if isUpdate {
			method = http.MethodPatch
			path = "/api/v1/admin/learning-paths/" + url.PathEscape(r.PathValue("id"))
			okMsg = "Jalur belajar beserta rangkaian tahapannya berhasil diperbarui."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, path, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan jalur belajar."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/learning-paths", http.StatusSeeOther)
	}
}

func (s *site) adminWebinarCreateOrUpdate(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		title := strings.TrimSpace(r.PostFormValue("title"))
		capVal, _ := strconv.Atoi(r.PostFormValue("capacity"))
		payload := map[string]any{
			"title":       title,
			"summary":     strings.TrimSpace(r.PostFormValue("summary")),
			"description": strings.TrimSpace(r.PostFormValue("description")),
			"timezone":    "Asia/Jakarta",
		}
		if sp := strings.TrimSpace(r.PostFormValue("speaker")); sp != "" || !isUpdate {
			payload["speaker"] = firstNonEmpty(sp, "Narasumber Teman Belajar")
		}
		if capVal > 0 || !isUpdate {
			if capVal <= 0 {
				capVal = 100
			}
			payload["capacity"] = capVal
		}
		if jurl := strings.TrimSpace(r.PostFormValue("join_url")); jurl != "" || !isUpdate {
			payload["join_url"] = firstNonEmpty(jurl, "https://meet.teman-belajar.local/sesi")
		}
		if prov := strings.TrimSpace(r.PostFormValue("provider")); prov != "" || !isUpdate {
			payload["provider"] = firstNonEmpty(prov, "zoom")
		}
		if rec := strings.TrimSpace(r.PostFormValue("recording_url")); rec != "" {
			payload["recording_url"] = rec
		}
		if cov := strings.TrimSpace(r.PostFormValue("cover_image_url")); cov != "" {
			payload["cover_image_url"] = cov
		}
		if rawJP := strings.TrimSpace(r.PostFormValue("jp_credits")); rawJP != "" {
			if jpVal, err := strconv.ParseFloat(strings.ReplaceAll(rawJP, ",", "."), 64); err == nil && jpVal >= 0 && jpVal <= 200 {
				payload["jp_credits"] = jpVal
			}
		}
		method := http.MethodPost
		path := "/api/v1/admin/webinars"
		okMsg := "Jadwal webinar baru berhasil dibuat."
		if isUpdate {
			method = http.MethodPatch
			path = "/api/v1/admin/webinars/" + url.PathEscape(r.PathValue("id"))
			if t := parseOptionalLocalDateTime(r.PostFormValue("starts_at")); t != nil {
				payload["starts_at"] = t.UTC().Format(time.RFC3339)
			}
			if t := parseOptionalLocalDateTime(r.PostFormValue("ends_at")); t != nil {
				payload["ends_at"] = t.UTC().Format(time.RFC3339)
			}
			if st := strings.TrimSpace(r.PostFormValue("status")); st != "" {
				payload["status"] = st
			}
			okMsg = "Jadwal webinar berhasil diperbarui."
		} else {
			startsAt := parseLocalDateTime(r.PostFormValue("starts_at"), time.Now().Add(48*time.Hour))
			endsAt := parseLocalDateTime(r.PostFormValue("ends_at"), startsAt.Add(90*time.Minute))
			payload["starts_at"] = startsAt.UTC().Format(time.RFC3339)
			payload["ends_at"] = endsAt.UTC().Format(time.RFC3339)
			payload["slug"] = firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(title))
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, path, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan jadwal webinar."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/webinars", http.StatusSeeOther)
	}
}

func (s *site) adminWebinarDelete(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodDelete, "/api/v1/admin/webinars/"+url.PathEscape(id), nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menghapus webinar."))
	} else {
		s.setFlash(w, "success", "Webinar berhasil dihapus.")
	}
	http.Redirect(w, r, "/admin/webinars", http.StatusSeeOther)
}

func (s *site) adminSettingsSave(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
	// Load current full platformconfig.State so untouched fields (navigation, homepage, features, footer links) are preserved
	var state struct {
		HeadVersion int64 `json:"head_version"`
		Draft       *struct {
			Version int64          `json:"version"`
			Config  map[string]any `json:"config"`
		} `json:"draft"`
		Published *struct {
			Version int64          `json:"version"`
			Config  map[string]any `json:"config"`
		} `json:"published"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/platform-configuration", nil, &state); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memuat konfigurasi aktif."))
		http.Redirect(w, r, "/admin/settings", http.StatusSeeOther)
		return
	}
	var cfg map[string]any
	if state.Draft != nil && state.Draft.Config != nil {
		cfg = state.Draft.Config
	} else if state.Published != nil && state.Published.Config != nil {
		cfg = state.Published.Config
	} else {
		cfg = map[string]any{}
	}
	ensureObj := func(key string) map[string]any {
		m, _ := cfg[key].(map[string]any)
		if m == nil {
			m = map[string]any{}
		}
		cfg[key] = m
		return m
	}
	ident := ensureObj("identity")
	ident["tagline"] = strings.TrimSpace(r.PostFormValue("tagline"))
	if r.PostForm.Has("logo_media_id") {
		ident["logo_media_id"] = strings.TrimSpace(r.PostFormValue("logo_media_id"))
	}
	foot := ensureObj("footer")
	foot["summary"] = strings.TrimSpace(r.PostFormValue("summary"))

	banner := ensureObj("banner")
	banner["enabled"] = r.PostFormValue("banner_enabled") == "true" || r.PostFormValue("banner_enabled") == "on"
	banner["title"] = strings.TrimSpace(r.PostFormValue("banner_title"))
	banner["body"] = strings.TrimSpace(r.PostFormValue("banner_body"))
	banner["href"] = strings.TrimSpace(r.PostFormValue("banner_href"))

	contact := ensureObj("contact")
	if v := strings.TrimSpace(r.PostFormValue("contact_help_label")); v != "" {
		contact["help_label"] = v
	}
	if v := strings.TrimSpace(r.PostFormValue("contact_help_href")); v != "" {
		contact["help_href"] = v
	}
	contact["email"] = strings.TrimSpace(r.PostFormValue("contact_email"))

	seo := ensureObj("seo")
	if v := strings.TrimSpace(r.PostFormValue("seo_default_title")); v != "" {
		seo["default_title"] = v
	}
	if v := strings.TrimSpace(r.PostFormValue("seo_default_description")); v != "" {
		seo["default_description"] = v
	}

	if ver == 0 {
		ver = state.HeadVersion
	}
	var saved struct {
		Version int64 `json:"version"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/admin/platform-configuration/draft", map[string]any{
		"expected_version": ver, "config": cfg,
	}, &saved); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan draf pengaturan platform."))
		http.Redirect(w, r, "/admin/settings", http.StatusSeeOther)
		return
	}
	if r.PostFormValue("publish_now") == "true" {
		pubVer := saved.Version
		if pubVer == 0 {
			pubVer = ver + 1
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/platform-configuration/publish", map[string]any{
			"version": pubVer,
		}, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Draf tersimpan tetapi publikasi konfigurasi gagal."))
			http.Redirect(w, r, "/admin/settings", http.StatusSeeOther)
			return
		}
		s.setFlash(w, "success", "Pengaturan platform berhasil disimpan dan langsung diterbitkan.")
	} else {
		s.setFlash(w, "success", "Draf pengaturan platform berhasil disimpan.")
	}
	http.Redirect(w, r, "/admin/settings", http.StatusSeeOther)
}

func (s *site) adminAuditExport(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	vals, _, _, valErr := normalizeAuditFilterParams(r, true)
	if valErr != "" {
		http.Error(w, valErr, http.StatusUnprocessableEntity)
		return
	}
	if s.api == "" || sess == nil {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="audit-teman-belajar.csv"`)
		_, _ = w.Write([]byte("id,actor_user_id,event,module,target_type,target_id,occurred_at,ip_masked,result,correlation_id\n"))
		return
	}
	doExport := func(params url.Values) (*http.Response, error) {
		targetURL := s.api + "/api/v1/admin/audit-events/export"
		if encoded := params.Encode(); encoded != "" {
			targetURL += "?" + encoded
		}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, targetURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+sess.AccessToken)
		return s.client.Do(req)
	}
	resp, err := doExport(vals)
	if err != nil {
		http.Error(w, "Layanan ekspor audit sedang tidak dapat dijangkau.", http.StatusBadGateway)
		return
	}
	// If default unfiltered 7-day window still exceeds 10,000 rows, auto-narrow once to today UTC so export succeeds cleanly
	if resp.StatusCode == http.StatusUnprocessableEntity && strings.TrimSpace(r.URL.Query().Get("from")) == "" && strings.TrimSpace(r.URL.Query().Get("to")) == "" {
		_ = resp.Body.Close()
		today := time.Now().UTC().Format("2006-01-02")
		vals.Set("from", today)
		vals.Set("to", today)
		resp, err = doExport(vals)
		if err != nil {
			http.Error(w, "Layanan ekspor audit sedang tidak dapat dijangkau.", http.StatusBadGateway)
			return
		}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		var prob apiProblem
		_ = json.NewDecoder(io.LimitReader(resp.Body, 32<<10)).Decode(&prob)
		msg := strings.TrimSpace(prob.Detail)
		if msg == "" {
			msg = strings.TrimSpace(prob.Error)
		}
		if strings.Contains(strings.ToLower(msg), "10000") {
			msg = "Jumlah baris melebihi batas maksimum ekspor (10.000 baris). Persempit rentang tanggal atau tambahkan filter Modul/Aksi terlebih dahulu."
		}
		if msg == "" {
			msg = "Ekspor CSV jejak audit ditolak atau tidak tersedia."
		}
		status := resp.StatusCode
		if status >= 500 {
			status = http.StatusBadGateway
		}
		http.Error(w, msg, status)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="teman-belajar-audit.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, 10<<20))
}

func parseLocalDateTime(raw string, fallback time.Time) time.Time {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	loc := time.FixedZone("WIB", 7*3600)
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return t
		}
	}
	return fallback
}
