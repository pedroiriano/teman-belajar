package nativeui

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type journeyStageView struct {
	LearningPathID     string   `json:"learning_path_id"`
	Slug               string   `json:"slug"`
	Title              string   `json:"title"`
	Summary            string   `json:"summary"`
	JPCredits          float64  `json:"jp_credits"`
	Required           bool     `json:"required"`
	ProgressPercent    int      `json:"-"`
	ProgressFloat      float64  `json:"progress_percent"`
	State              string   `json:"state"`
	StateLabel         string   `json:"-"`
	Locked             bool     `json:"locked"`
	WarningLabel       string   `json:"warning_label"`
	UnmetPrerequisites []string `json:"unmet_prerequisites"`
	PrerequisiteTitles []string `json:"prerequisite_titles"`
	URL                string   `json:"-"`
}

type learningJourneyView struct {
	ID              string             `json:"id"`
	Slug            string             `json:"slug"`
	Title           string             `json:"title"`
	Summary         string             `json:"summary"`
	Description     string             `json:"description"`
	AcademyName     string             `json:"academy_name"`
	TotalPaths      int                `json:"total_paths"`
	CompletedPaths  int                `json:"completed_paths"`
	ProgressPercent int                `json:"-"`
	HasProgress     bool               `json:"-"`
	NextStageTitle  string             `json:"-"`
	NextStageURL    string             `json:"-"`
	Stages          []journeyStageView `json:"-"`
	URL             string             `json:"-"`
}

var journeyFixtures = []learningJourneyView{
	{
		ID:          "5b700000-0000-4000-8000-000000000001",
		Slug:        "perjalanan-kompetensi-pemerintah-digital",
		Title:       "Perjalanan Kompetensi ASN Pemerintah Digital",
		Summary:     "Gabungan beberapa Learning Path berjenjang dari penataan informasi dasar hingga arsitektur layanan digital SPBE.",
		Description: "Learning Journey ini menyusun rangkaian Learning Path bertingkat. Tahap lanjutan hanya terbuka setelah Anda menuntaskan Learning Path prasyarat.",
		AcademyName: "Akademi Pemerintahan Digital (SPBE)",
		TotalPaths:  2,
		URL:         "/learning-journeys/perjalanan-kompetensi-pemerintah-digital",
		Stages: []journeyStageView{
			{
				LearningPathID: "lp-1", Slug: "menata-informasi-tim", Title: "Menata informasi tim",
				Summary: "Dasar penataan akses dokumen dan repositori pengetahuan unit.", JPCredits: 4,
				Required: true, State: "available", StateLabel: "Tersedia", URL: "/learning-paths/menata-informasi-tim",
			},
			{
				LearningPathID: "lp-2", Slug: "fondasi-pemerintah-digital", Title: "Fondasi Pemerintah Digital & SPBE",
				Summary: "Penguasaan arsitektur layanan digital, manajemen pengetahuan, dan keamanan informasi ASN.", JPCredits: 6,
				Required: true, State: "locked", StateLabel: "Belum Memenuhi Syarat", Locked: true,
				WarningLabel: "Belum Memenuhi Syarat", UnmetPrerequisites: []string{"Menata informasi tim"},
				PrerequisiteTitles: []string{"Menata informasi tim"}, URL: "/learning-paths/fondasi-pemerintah-digital",
			},
		},
	},
}

func (s *site) learningJourneysList(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	academy := strings.TrimSpace(r.URL.Query().Get("academy"))
	p := page{
		Title:       "Learning Journey",
		Description: "Rangkaian terpadu beberapa Learning Path berjenjang untuk membangun kompetensi utuh dari tingkat dasar hingga mahir.",
		Active:      "catalog",
		Section:     "Learning Journey",
		SectionPath: "/learning-journeys",
		Query:       q,
		Category:    academy,
		Example:     s.api == "",
	}
	if s.api == "" {
		for _, fx := range journeyFixtures {
			hay := strings.ToLower(fx.Title + " " + fx.Summary + " " + fx.AcademyName)
			if (q == "" || strings.Contains(hay, strings.ToLower(q))) && (academy == "" || strings.Contains(strings.ToLower(fx.AcademyName), strings.ToLower(academy))) {
				p.Journeys = append(p.Journeys, fx)
			}
		}
		s.render(w, http.StatusOK, "journey_list", p)
		return
	}
	number := boundedPage(r)
	apiQ := url.Values{"page": {strconv.Itoa(number)}, "page_size": {"12"}}
	if q != "" {
		apiQ.Set("q", q)
	}
	if academy != "" {
		apiQ.Set("academy", academy)
	}
	var res struct {
		Data []struct {
			ID          string `json:"id"`
			Slug        string `json:"slug"`
			Title       string `json:"title"`
			Summary     string `json:"summary"`
			AcademyName string `json:"academy_name"`
			Paths       []struct {
				Slug               string   `json:"slug"`
				Title              string   `json:"title"`
				JPCredits          float64  `json:"jp_credits"`
				PrerequisiteTitles []string `json:"prerequisite_titles"`
			} `json:"paths"`
		} `json:"data"`
		Pagination struct {
			TotalPages int `json:"total_pages"`
		} `json:"pagination"`
	}
	if _, _, err := s.fetch(r.Context(), "/api/v1/learning-journeys?"+apiQ.Encode(), &res); err != nil {
		p.Error = "Daftar Learning Journey belum dapat dimuat."
		s.render(w, http.StatusServiceUnavailable, "journey_list", p)
		return
	}
	for _, row := range res.Data {
		if !slugPattern.MatchString(row.Slug) {
			continue
		}
		jv := learningJourneyView{
			ID:          row.ID,
			Slug:        row.Slug,
			Title:       row.Title,
			Summary:     row.Summary,
			AcademyName: row.AcademyName,
			TotalPaths:  len(row.Paths),
			URL:         "/learning-journeys/" + row.Slug,
		}
		for _, st := range row.Paths {
			jv.Stages = append(jv.Stages, journeyStageView{
				Slug: st.Slug, Title: st.Title, JPCredits: st.JPCredits,
				PrerequisiteTitles: st.PrerequisiteTitles,
				URL:                "/learning-paths/" + st.Slug,
			})
		}
		p.Journeys = append(p.Journeys, jv)
	}
	params := url.Values{}
	if q != "" {
		params.Set("q", q)
	}
	if academy != "" {
		params.Set("academy", academy)
	}
	paginate(&p, "/learning-journeys", params, number, res.Pagination.TotalPages)
	s.render(w, http.StatusOK, "journey_list", p)
}

func (s *site) learningJourneyDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if len(slug) > 160 || !slugPattern.MatchString(slug) {
		s.render(w, http.StatusNotFound, "error", page{Title: "Learning Journey tidak ditemukan"})
		return
	}
	p := page{
		Active:      "catalog",
		Section:     "Learning Journey",
		SectionPath: "/learning-journeys",
		Canonical:   s.portal + "/learning-journeys/" + slug,
		Example:     s.api == "",
	}
	if s.api == "" {
		for _, fx := range journeyFixtures {
			if fx.Slug == slug {
				copied := fx
				p.Title = copied.Title
				p.Description = copied.Summary
				p.Journey = &copied
				p.Blocks = articleBlocks(copied.Description)
				s.render(w, http.StatusOK, "journey_detail", p)
				return
			}
		}
		s.render(w, http.StatusNotFound, "error", page{Title: "Learning Journey tidak ditemukan"})
		return
	}
	var pubRes struct {
		ID          string `json:"id"`
		Slug        string `json:"slug"`
		Title       string `json:"title"`
		Summary     string `json:"summary"`
		Description string `json:"description"`
		AcademyName string `json:"academy_name"`
		Paths       []struct {
			LearningPathID      string   `json:"learning_path_id"`
			Slug                string   `json:"slug"`
			Title               string   `json:"title"`
			Summary             string   `json:"summary"`
			JPCredits           float64  `json:"jp_credits"`
			Required            bool     `json:"required"`
			PrerequisitePathIDs []string `json:"prerequisite_path_ids"`
			PrerequisiteTitles  []string `json:"prerequisite_titles"`
		} `json:"paths"`
	}
	status, _, err := s.fetch(r.Context(), "/api/v1/learning-journeys/"+slug, &pubRes)
	if err != nil && status != http.StatusNotFound {
		s.render(w, http.StatusServiceUnavailable, "error", page{Title: "Learning Journey belum dapat dimuat", Error: "Coba kembali beberapa saat lagi."})
		return
	}
	if pubRes.Title == "" {
		s.render(w, http.StatusNotFound, "error", page{Title: "Learning Journey tidak ditemukan"})
		return
	}
	jv := &learningJourneyView{
		ID:          pubRes.ID,
		Slug:        pubRes.Slug,
		Title:       pubRes.Title,
		Summary:     pubRes.Summary,
		Description: pubRes.Description,
		AcademyName: pubRes.AcademyName,
		TotalPaths:  len(pubRes.Paths),
		URL:         "/learning-journeys/" + pubRes.Slug,
	}
	for _, st := range pubRes.Paths {
		stage := journeyStageView{
			LearningPathID:     st.LearningPathID,
			Slug:               st.Slug,
			Title:              st.Title,
			Summary:            st.Summary,
			JPCredits:          st.JPCredits,
			Required:           st.Required,
			State:              "available",
			StateLabel:         "Tersedia",
			PrerequisiteTitles: st.PrerequisiteTitles,
			URL:                "/learning-paths/" + st.Slug,
		}
		if len(st.PrerequisitePathIDs) > 0 {
			stage.Locked = true
			stage.State = "locked"
			stage.WarningLabel = "Belum Memenuhi Syarat"
			stage.StateLabel = "Belum Memenuhi Syarat"
			stage.UnmetPrerequisites = st.PrerequisiteTitles
		}
		jv.Stages = append(jv.Stages, stage)
	}
	if sess := s.currentSession(r); sess != nil {
		var progRes struct {
			ProgressPercent float64            `json:"progress_percent"`
			CompletedPaths  int                `json:"completed_paths"`
			TotalPaths      int                `json:"total_paths"`
			Stages          []journeyStageView `json:"stages"`
			NextStage       *journeyStageView  `json:"next_stage"`
		}
		if stCode, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/learning-journeys/"+slug, nil, &progRes); err == nil && stCode == http.StatusOK && len(progRes.Stages) > 0 {
			jv.HasProgress = true
			jv.ProgressPercent = int(progRes.ProgressPercent + 0.5)
			jv.CompletedPaths = progRes.CompletedPaths
			jv.TotalPaths = progRes.TotalPaths
			if progRes.NextStage != nil {
				jv.NextStageTitle = progRes.NextStage.Title
				jv.NextStageURL = "/learning-paths/" + progRes.NextStage.Slug
			}
			jv.Stages = nil
			for _, st := range progRes.Stages {
				st.ProgressPercent = int(st.ProgressFloat + 0.5)
				st.URL = "/learning-paths/" + st.Slug
				switch st.State {
				case "completed":
					st.StateLabel = "Selesai"
				case "in_progress":
					st.StateLabel = "Sedang berjalan"
				case "locked":
					st.Locked = true
					st.WarningLabel = "Belum Memenuhi Syarat"
					st.StateLabel = "Belum Memenuhi Syarat"
				default:
					st.StateLabel = "Tersedia"
				}
				jv.Stages = append(jv.Stages, st)
			}
		}
	}
	p.Title = jv.Title
	p.Description = jv.Summary
	p.Journey = jv
	p.Blocks = articleBlocks(jv.Description)
	s.render(w, http.StatusOK, "journey_detail", p)
}

func (s *site) adminLearningJourneyCreateOrUpdate(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		if err := r.ParseForm(); err != nil {
			s.setFlash(w, "error", "Data formulir Learning Journey tidak valid.")
			http.Redirect(w, r, "/admin/learning-journeys", http.StatusSeeOther)
			return
		}
		title := strings.TrimSpace(r.PostFormValue("title"))
		slug := firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(title))
		ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
		sequential := r.PostFormValue("sequential_prerequisites") != "false"
		selectedIDs := r.Form["path_ids"]
		paths := make([]map[string]any, 0, len(selectedIDs))
		var prevID string
		for _, pid := range selectedIDs {
			pid = strings.TrimSpace(pid)
			if pid == "" {
				continue
			}
			prereqs := []string{}
			if sequential && prevID != "" {
				prereqs = []string{prevID}
			}
			paths = append(paths, map[string]any{
				"learning_path_id":      pid,
				"required":              true,
				"prerequisite_path_ids": prereqs,
			})
			prevID = pid
		}
		if len(paths) == 0 {
			s.setFlash(w, "error", "Pilih minimal satu Learning Path untuk disusun dalam Learning Journey.")
			http.Redirect(w, r, "/admin/learning-journeys", http.StatusSeeOther)
			return
		}
		payload := map[string]any{
			"slug":         slug,
			"title":        title,
			"summary":      strings.TrimSpace(r.PostFormValue("summary")),
			"description":  strings.TrimSpace(r.PostFormValue("description")),
			"academy_name": strings.TrimSpace(r.PostFormValue("academy_name")),
			"paths":        paths,
		}
		if ver > 0 {
			payload["expected_version"] = ver
		}
		method := http.MethodPost
		path := "/api/v1/admin/learning-journeys"
		okMsg := "Learning Journey baru berhasil dibuat."
		if isUpdate {
			method = http.MethodPatch
			path = "/api/v1/admin/learning-journeys/" + url.PathEscape(r.PathValue("id"))
			okMsg = "Learning Journey berhasil diperbarui."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, path, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan Learning Journey."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/learning-journeys", http.StatusSeeOther)
	}
}
