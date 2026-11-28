package nativeui

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"
)

func (s *site) validateEditor(w http.ResponseWriter, r *http.Request) {
	if s.auth.Enabled() {
		if _, ok := s.requireAdminMutation(w, r); !ok {
			return
		}
	}
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "Permintaan lintas situs ditolak", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 192<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Data formulir tidak valid atau terlalu besar", http.StatusBadRequest)
		return
	}
	fields := map[string]string{}
	title := strings.TrimSpace(r.PostForm.Get("title"))
	body := strings.TrimSpace(r.PostForm.Get("body"))
	switch {
	case title == "":
		fields["title"] = "Isi judul artikel."
	case utf8.RuneCountInString(title) > 120:
		fields["title"] = "Judul paling panjang 120 karakter."
	}
	switch {
	case body == "":
		fields["body"] = "Isi badan artikel."
	case utf8.RuneCountInString(body) > 10000:
		fields["body"] = "Isi paling panjang 10.000 karakter."
	}
	switch r.PostForm.Get("category") {
	case "pengembangan", "teknologi", "pelayanan":
	default:
		fields["category"] = "Pilih salah satu kategori."
	}
	status := http.StatusOK
	message := "Isian lolos validasi."
	if len(fields) > 0 {
		status, message = http.StatusUnprocessableEntity, "Periksa isian yang ditandai."
	}
	if r.Header.Get("Accept") != "application/json" {
		s.render(w, status, "error", page{Title: message, IsAdmin: true, Example: true})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Message string            `json:"message"`
		Fields  map[string]string `json:"fields"`
	}{message, fields})
}
