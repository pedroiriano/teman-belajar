package nativeui

import (
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

type learningSection struct {
	Path, Title, Description string
	Fixtures                 []content
}

var learningSections = []learningSection{
	{"/microlearning", "Pembelajaran singkat", "Pelajari satu keterampilan melalui materi ringkas yang langsung siap dipraktikkan.",
		[]content{
			{Title: "Dasar keamanan informasi", Slug: "dasar-keamanan-informasi", Summary: "Kenali cara menjaga kerahasiaan akun, dokumen, dan perangkat kerja sehari-hari.", Format: "article", Minutes: 8},
			{Title: "Ringkasan kepatuhan UU PDP untuk staf", Slug: "ringkasan-kepatuhan-uu-pdp", Summary: "Langkah praktis memilah data pribadi sebelum dibagikan lintas unit kerja.", Format: "quick", Minutes: 6},
			{Title: "Teknik menyusun paparan layanan publik", Slug: "teknik-paparan-layanan-publik", Summary: "Panduan video singkat merancang alur presentasi yang ringkas dan persuasif.", Format: "video", Minutes: 11},
		}},
	{"/learning-paths", "Jalur belajar", "Ikuti rangkaian pembelajaran yang tersusun bertahap dengan prasyarat dan tonggak terukur.",
		[]content{
			{Title: "Menata informasi tim", Slug: "menata-informasi-tim", Summary: "Temukan panduan dan materi terstruktur untuk mengatur akses dokumen serta repositori pengetahuan unit."},
			{Title: "Fondasi Pemerintah Digital & SPBE", Slug: "fondasi-pemerintah-digital", Summary: "Rangkaian penguasaan arsitektur layanan digital, manajemen pengetahuan, dan keamanan informasi ASN."},
		}},
	{"/training-programs", "Pelatihan penuh", "Lihat program terstruktur lintas gelombang dengan pendampingan kelas formal Moodle.",
		[]content{
			{Title: "Pengantar tata kelola digital", Slug: "pengantar-tata-kelola-digital", Summary: "Kenali tujuan, standar evaluasi, dan prinsip tata kelola layanan pemerintahan digital.", AcademyName: "Akademi Pemerintahan Digital (SPBE)", OrganizerName: "Diskominfo Kota Depok", ProgramYear: 2026, LocationName: "Daring / Nasional", DeliveryMode: "online", RegistrationOpen: true},
			{Title: "Manajemen Pengetahuan Instansi Pemerintah", Slug: "manajemen-pengetahuan-instansi", Summary: "Program kompetensi penyusunan taksonomi, kurasi tacit-eksplisit, dan evaluasi kematangan KMS.", AcademyName: "Akademi Manajemen Pengetahuan", OrganizerName: "Diskominfo Kota Depok & LAN RI", ProgramYear: 2026, LocationName: "Balai Kota Depok & Daring", DeliveryMode: "hybrid", RegistrationOpen: true, PrerequisiteProgramSlugs: []string{"pengantar-tata-kelola-digital"}},
		}},
}

type trainingCatalogFilter struct {
	Academy            string
	Organizer          string
	Year               string
	Location           string
	DeliveryMode       string
	RegistrationStatus string
	HasActiveFilters   bool
	Academies          []string
	Organizers         []string
	Years              []string
	Locations          []string
}

func deliveryModeLabel(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "offline":
		return "Offline"
	case "hybrid":
		return "Online & Offline"
	default:
		return "Online"
	}
}

var learningFormats = []option{{"", "Semua format"}, {"article", "Artikel"}, {"video", "Video"}, {"quick", "Quick Learning"}}
var trainingLevels = []option{{"", "Semua tingkat"}, {"Pemula", "Pemula / Dasar"}, {"Menengah", "Menengah"}, {"Mahir", "Mahir / Lanjutan"}}

func (s *site) catalog(w http.ResponseWriter, _ *http.Request) {
	p := page{Title: "Katalog pembelajaran", Description: "Pilih format belajar sesuai tujuan, durasi, dan kebutuhan kompetensi Anda.", Active: "catalog", Example: s.api == ""}
	metas := map[string]string{
		"/microlearning":     "5–15 Menit · Siap Praktik",
		"/learning-paths":    "Bertahap · Prasyarat Terukur",
		"/training-programs": "Terstruktur · Gelombang WIB",
	}
	for _, section := range learningSections {
		p.Cards = append(p.Cards, content{Title: section.Title, Meta: metas[section.Path], Excerpt: section.Description, URL: section.Path, Artwork: bannerArtwork(section.Path, 0)})
	}
	p.Cards = append(p.Cards, content{Title: "Learning Journey", Meta: "Gabungan Jalur · Kompetensi Utuh", Excerpt: "Rangkaian terpadu beberapa Learning Path berjenjang dengan indikator prasyarat otomatis.", URL: "/learning-journeys", Artwork: "jalur"})
	p.Cards = append(p.Cards, content{Title: "Webinar & Live", Meta: "Interaktif · Narasumber & Rekaman", Excerpt: "Lihat jadwal sesi daring bersama praktisi dan akses menggunakan akun Teman Belajar.", URL: "/webinars", Artwork: "webinar"})
	s.render(w, http.StatusOK, "catalog", p)
}

func (s *site) learningList(section learningSection) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		format := r.URL.Query().Get("format")
		level := strings.TrimSpace(r.URL.Query().Get("level"))
		sortBy := strings.TrimSpace(r.URL.Query().Get("sort"))
		if sortBy != "popular" {
			sortBy = ""
		}
		p := page{Title: section.Title, Description: section.Description, SectionPath: section.Path, Active: "catalog", Example: s.api == "", Query: query, Sort: sortBy}
		var tf *trainingCatalogFilter
		if section.Path == "/microlearning" {
			p.Categories = learningFormats
			for _, option := range learningFormats {
				if option.Value == format {
					p.Category = format
					break
				}
			}
		} else if section.Path == "/training-programs" {
			p.Categories = trainingLevels
			for _, option := range trainingLevels {
				if option.Value == level {
					p.Category = level
					break
				}
			}
			tf = &trainingCatalogFilter{
				Academy:            strings.TrimSpace(r.URL.Query().Get("academy")),
				Organizer:          strings.TrimSpace(r.URL.Query().Get("organizer")),
				Year:               strings.TrimSpace(r.URL.Query().Get("year")),
				Location:           strings.TrimSpace(r.URL.Query().Get("location")),
				DeliveryMode:       strings.ToLower(strings.TrimSpace(r.URL.Query().Get("delivery_mode"))),
				RegistrationStatus: strings.ToLower(strings.TrimSpace(r.URL.Query().Get("registration_status"))),
			}
			if tf.DeliveryMode != "online" && tf.DeliveryMode != "offline" && tf.DeliveryMode != "hybrid" {
				tf.DeliveryMode = ""
			}
			if tf.RegistrationStatus != "open" && tf.RegistrationStatus != "closed" {
				tf.RegistrationStatus = ""
			}
			if tf.Year != "" {
				if y, err := strconv.Atoi(tf.Year); err != nil || y < 2000 || y > 2100 {
					tf.Year = ""
				}
			}
			tf.HasActiveFilters = query != "" || p.Category != "" || sortBy != "" || tf.Academy != "" || tf.Organizer != "" || tf.Year != "" || tf.Location != "" || tf.DeliveryMode != "" || tf.RegistrationStatus != ""
			if s.api == "" {
				tf.Academies = []string{"Akademi Pemerintahan Digital (SPBE)", "Akademi Manajemen Pengetahuan"}
				tf.Organizers = []string{"Diskominfo Kota Depok", "Diskominfo Kota Depok & LAN RI"}
				tf.Years = []string{"2026", "2025"}
				tf.Locations = []string{"Daring / Nasional", "Balai Kota Depok & Daring"}
			} else {
				var facetsRes struct {
					Academies  []string `json:"academies"`
					Organizers []string `json:"organizers"`
					Years      []int    `json:"years"`
					Locations  []string `json:"locations"`
				}
				if _, _, err := s.fetch(r.Context(), "/api/v1/training-programs/facets", &facetsRes); err == nil {
					tf.Academies = facetsRes.Academies
					tf.Organizers = facetsRes.Organizers
					tf.Locations = facetsRes.Locations
					for _, y := range facetsRes.Years {
						tf.Years = append(tf.Years, strconv.Itoa(y))
					}
				}
			}
			p.TrainingFilter = tf
		}
		if utf8.RuneCountInString(query) > 100 {
			p.Error = "Gunakan kata kunci sampai 100 karakter."
			s.render(w, http.StatusUnprocessableEntity, "catalog", p)
			return
		}
		params := url.Values{}
		if query != "" {
			params.Set("q", query)
		}
		if p.Category != "" {
			if section.Path == "/training-programs" {
				params.Set("level", p.Category)
			} else {
				params.Set("format", p.Category)
			}
		}
		if section.Path == "/training-programs" {
			if sortBy != "" {
				params.Set("sort", sortBy)
			}
			if tf != nil {
				if tf.Academy != "" {
					params.Set("academy", tf.Academy)
				}
				if tf.Organizer != "" {
					params.Set("organizer", tf.Organizer)
				}
				if tf.Year != "" {
					params.Set("year", tf.Year)
				}
				if tf.Location != "" {
					params.Set("location", tf.Location)
				}
				if tf.DeliveryMode != "" {
					params.Set("delivery_mode", tf.DeliveryMode)
				}
				if tf.RegistrationStatus != "" {
					params.Set("registration_status", tf.RegistrationStatus)
				}
			}
		}
		number := boundedPage(r)
		var out result
		if s.api == "" {
			if number == 1 {
				for _, sample := range section.Fixtures {
					text := strings.ToLower(sample.Title + " " + sample.Summary + " " + sample.AcademyName + " " + sample.OrganizerName + " " + sample.LocationName)
					if !strings.Contains(text, strings.ToLower(query)) {
						continue
					}
					if section.Path != "/training-programs" && p.Category != "" && sample.Format != p.Category {
						continue
					}
					if tf != nil {
						if tf.Academy != "" && !strings.Contains(strings.ToLower(sample.AcademyName), strings.ToLower(tf.Academy)) {
							continue
						}
						if tf.Organizer != "" && !strings.Contains(strings.ToLower(sample.OrganizerName), strings.ToLower(tf.Organizer)) {
							continue
						}
						if tf.Year != "" && strconv.Itoa(sample.ProgramYear) != tf.Year {
							continue
						}
						if tf.Location != "" && !strings.Contains(strings.ToLower(sample.LocationName), strings.ToLower(tf.Location)) {
							continue
						}
						if tf.DeliveryMode != "" && sample.DeliveryMode != tf.DeliveryMode {
							continue
						}
						if tf.RegistrationStatus == "open" && !sample.RegistrationOpen {
							continue
						}
						if tf.RegistrationStatus == "closed" && sample.RegistrationOpen {
							continue
						}
					}
					out.Data = append(out.Data, sample)
				}
			}
			out.Pagination.TotalPages = 1
		} else {
			apiQuery := url.Values{"q": {query}, "page": {strconv.Itoa(number)}, "page_size": {"9"}}
			if p.Category != "" {
				if section.Path == "/training-programs" {
					apiQuery.Set("level", p.Category)
				} else {
					apiQuery.Set("format", p.Category)
				}
			}
			if section.Path == "/training-programs" {
				if sortBy != "" {
					apiQuery.Set("sort", sortBy)
				}
				if tf != nil {
					if tf.Academy != "" {
						apiQuery.Set("academy", tf.Academy)
					}
					if tf.Organizer != "" {
						apiQuery.Set("organizer", tf.Organizer)
					}
					if tf.Year != "" {
						apiQuery.Set("year", tf.Year)
					}
					if tf.Location != "" {
						apiQuery.Set("location", tf.Location)
					}
					if tf.DeliveryMode != "" {
						apiQuery.Set("delivery_mode", tf.DeliveryMode)
					}
					if tf.RegistrationStatus != "" {
						apiQuery.Set("registration_status", tf.RegistrationStatus)
					}
				}
			}
			path := "/api/v1" + section.Path + "?" + apiQuery.Encode()
			var response struct {
				Data []struct {
					content
					Version json.RawMessage `json:"version"`
				} `json:"data"`
				Pagination struct {
					TotalPages int `json:"total_pages"`
				} `json:"pagination"`
			}
			if _, _, err := s.fetch(r.Context(), path, &response); err != nil {
				p.Error = "Daftar belum dapat dimuat."
				s.render(w, http.StatusServiceUnavailable, "catalog", p)
				return
			}
			out.Pagination.TotalPages = response.Pagination.TotalPages
			for _, row := range response.Data {
				if section.Path == "/learning-paths" {
					var published struct {
						Title   string `json:"title"`
						Summary string `json:"summary"`
					}
					if err := json.Unmarshal(row.Version, &published); err != nil {
						p.Error = "Versi jalur belajar belum dapat dibaca."
						s.render(w, http.StatusServiceUnavailable, "catalog", p)
						return
					}
					row.Title, row.Summary = published.Title, published.Summary
				}
				out.Data = append(out.Data, row.content)
			}
		}
		for _, item := range out.Data {
			if item.Title != "" && slugPattern.MatchString(item.Slug) {
				item.Excerpt = editorialSummary(item)
				if item.Excerpt == "" {
					item.Excerpt = item.Description
				}
				item.URL = section.Path + "/" + item.Slug
				item.Artwork = bannerArtwork(section.Path, 0)
				item.Image = bannerPreviewImage(item.SEO.Image, s.api, s.portal)
				item.JPLabel, item.JPChannelLabel = formatCatalogJPLabels(item.JPCredits, item.JPChannel, section.Path, item.Minutes)
				if section.Path == "/training-programs" {
					item.DeliveryLabel = deliveryModeLabel(item.DeliveryMode)
				}
				if item.AverageRating > 0 {
					item.RatingLabel = strings.ReplaceAll(strconv.FormatFloat(item.AverageRating, 'f', 1, 64), ".", ",")
				}
				p.Items = append(p.Items, item)
			}
		}
		paginate(&p, section.Path, params, number, out.Pagination.TotalPages)
		s.render(w, http.StatusOK, "catalog", p)
	}
}

func formatCatalogJPLabels(jp *float64, channel, sectionPath string, minutes int) (string, string) {
	var jpLabel, chLabel string
	if jp != nil && *jp > 0 {
		jpLabel = jpFmt(*jp) + " JP"
	} else {
		switch sectionPath {
		case "/training-programs":
			if jp == nil {
				jpLabel = "8 JP"
			}
		case "/learning-paths":
			if jp == nil {
				jpLabel = "4 JP"
			}
		case "/microlearning":
			if jp == nil && minutes > 0 {
				est := math.Round((float64(minutes)/45.0)*4) / 4
				if est < 0.25 {
					est = 0.25
				}
				jpLabel = "≈ " + jpFmt(est) + " JP"
			}
		}
	}
	if sectionPath == "/training-programs" {
		if strings.EqualFold(channel, "nonklasikal") {
			chLabel = "Jalur Nonklasikal"
		} else {
			chLabel = "Jalur Klasikal"
		}
	}
	return jpLabel, chLabel
}
