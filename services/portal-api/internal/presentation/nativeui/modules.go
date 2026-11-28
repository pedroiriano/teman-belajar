package nativeui

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type taxonomyTerm struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	UsageCount  int    `json:"usage_count"`
}

type galleryAsset struct {
	ID              string `json:"id"`
	MediaID         string `json:"media_id"`
	Caption         string `json:"caption"`
	AltText         string `json:"alt_text"`
	Decorative      bool   `json:"decorative"`
	Transcript      string `json:"transcript"`
	MimeType        string `json:"mime_type"`
	DisplayFilename string `json:"display_filename"`
	ImageURL        string `json:"-"`
	IsVideo         bool   `json:"-"`
}

type galleryDetailView struct {
	Title, Slug, Summary, KindLabel, Artwork, PublishedAt string
	Items                                                 []galleryAsset
}

type certificateView struct {
	Queried          bool
	Valid            bool
	Unavailable      bool
	Code             string
	Message          string
	RecipientName    string
	CourseName       string
	CertificateName  string
	Issuer           string
	IssuedAt         string
	VerificationURL  string
	PublicVerifyURL  string
	LinkedInAddURL   string
	LinkedInShareURL string
}

type webinarItem struct {
	ID, Title, Speaker, Schedule, Format, Status, Summary, URL string
}

type reviewItem struct {
	AuthorName string `json:"author_name"`
	Rating     int    `json:"rating"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	CreatedAt  string `json:"created_at"`
}

type reviewSummaryView struct {
	AverageRating string
	TotalReviews  int
	Reviews       []reviewItem
}

type staticSection struct {
	ID, Title string
	Paragraphs []string
	Bullets    []string
}

type staticDocView struct {
	Eyebrow, UpdatedLabel, Badge string
	Sections                     []staticSection
	Pillars                      []pillarItem
}

type pillarItem struct {
	Number, Title, Description string
}

type learnerPortalView struct {
	Eyebrow, Badge, TargetURL, PrimaryLabel string
	Highlights                              []string
}

var categoryFixtures = []taxonomyTerm{
	{ID: "cat-1", Kind: "category", Slug: "tata-kelola-digital", Name: "Tata Kelola Digital", Description: "Standar SPBE, keamanan informasi, dan pengelolaan dokumen lintas unit.", UsageCount: 4},
	{ID: "cat-2", Kind: "category", Slug: "pengembangan-kompetensi", Name: "Pengembangan Kompetensi", Description: "Kebiasaan belajar efektif, jalur kompetensi, dan sertifikasi resmi.", UsageCount: 3},
	{ID: "cat-3", Kind: "category", Slug: "manajemen-pengetahuan", Name: "Manajemen Pengetahuan", Description: "Kurasi pengetahuan tacit-eksplisit sesuai PerBRIN 2/2024.", UsageCount: 3},
}

var tagFixtures = []taxonomyTerm{
	{ID: "tag-1", Kind: "tag", Slug: "spbe", Name: "SPBE", Description: "Sistem Pemerintahan Berbasis Elektronik.", UsageCount: 3},
	{ID: "tag-2", Kind: "tag", Slug: "uu-pdp", Name: "UU PDP", Description: "Pelindungan Data Pribadi & klasifikasi informasi.", UsageCount: 2},
	{ID: "tag-3", Kind: "tag", Slug: "kms", Name: "KMS", Description: "Knowledge Management System & Paspor Pengetahuan.", UsageCount: 3},
	{ID: "tag-4", Kind: "tag", Slug: "moodle", Name: "Moodle LMS", Description: "Pelatihan formal, evaluasi, dan sertifikasi.", UsageCount: 2},
}

var webinarFixtures = []webinarItem{
	{
		ID:       "webinar-kms-spbe",
		Title:    "Membangun Budaya Berbagi Pengetahuan Lintas Unit Kerja",
		Speaker:  "Tim Kurasi & Walidata Pengetahuan",
		Schedule: "Kamis, 3 Desember 2026 · 09.30–11.00 WIB",
		Format:   "Sesi Langsung · Interaktif",
		Status:   "Pendaftaran dibuka",
		Summary:  "Praktik langsung menyusun Paspor Pengetahuan, memetakan domain SPBE, dan menjaga mutu informasi sebelum publikasi.",
	},
	{
		ID:       "webinar-uu-pdp",
		Title:    "Klinik Kepatuhan UU PDP & UU KIP untuk Kontributor Konten",
		Speaker:  "Pejabat Pengelola Informasi & Keamanan Data",
		Schedule: "Selasa, 8 Desember 2026 · 13.30–15.00 WIB",
		Format:   "Sesi Langsung · Tanya Jawab",
		Status:   "Terjadwal",
		Summary:  "Cara mengenali data pribadi sensitif, menerapkan klasifikasi informasi, serta memanfaatkan pemindai pra-terbit.",
	},
}

func (s *site) homeAnnouncements(ctx context.Context) []content {
	if s.api == "" {
		items := make([]content, 0, len(announcementFixtures))
		for _, item := range announcementFixtures {
			item.URL = "/announcements/" + item.Slug
			item.Excerpt = editorialSummary(item)
			item.Artwork = "pengumuman"
			items = append(items, item)
		}
		return items
	}
	var res result
	if _, _, err := s.fetch(ctx, "/api/v1/announcements", &res); err != nil {
		return nil
	}
	items := make([]content, 0, 3)
	for _, item := range res.Data {
		if item.Title == "" || !slugPattern.MatchString(item.Slug) {
			continue
		}
		item.URL = "/announcements/" + item.Slug
		item.Excerpt = editorialSummary(item)
		item.Artwork = "pengumuman"
		items = append(items, item)
		if len(items) == 3 {
			break
		}
	}
	return items
}

func (s *site) relatedEditorial(ctx context.Context, section editorialSection, currentSlug string) []content {
	var raw []content
	if s.api == "" {
		raw = section.Fixture
	} else {
		path := "/api/v1" + section.Path
		if section.Path != "/announcements" {
			path += "?page=1&page_size=4"
		}
		var res result
		if _, _, err := s.fetch(ctx, path, &res); err == nil {
			raw = res.Data
		}
	}
	out := make([]content, 0, 3)
	for i, item := range raw {
		if item.Title == "" || !slugPattern.MatchString(item.Slug) || item.Slug == currentSlug {
			continue
		}
		item.URL = section.Path + "/" + item.Slug
		item.Excerpt = editorialSummary(item)
		switch section.Path {
		case "/knowledge":
			item.Artwork = knowledgeArtwork(i)
		case "/announcements":
			item.Artwork = "pengumuman"
		default:
			item.Artwork = newsArtwork(i)
		}
		item.Image = bannerPreviewImage(item.SEO.Image, s.api, s.portal)
		out = append(out, item)
		if len(out) == 3 {
			break
		}
	}
	return out
}

func (s *site) programReviews(ctx context.Context, slug string) *reviewSummaryView {
	if s.api == "" {
		return &reviewSummaryView{
			AverageRating: "4,8",
			TotalReviews:  2,
			Reviews: []reviewItem{
				{AuthorName: "Rina Pratama", Rating: 5, Title: "Sangat aplikatif untuk tim unit", Content: "Struktur modul dan studi kasus tata kelola digital langsung membantu penataan dokumen kerja kami.", CreatedAt: "2026-11-18"},
				{AuthorName: "Budi Santoso", Rating: 5, Title: "Alur belajar dan jadwal jelas", Content: "Pendampingan gelombang dan latihan terintegrasi membuat materi mudah diikuti di sela pekerjaan.", CreatedAt: "2026-11-12"},
			},
		}
	}
	var res struct {
		Summary struct {
			AverageRating float64 `json:"average_rating"`
			TotalReviews  int     `json:"total_reviews"`
		} `json:"summary"`
		Reviews []reviewItem `json:"reviews"`
	}
	if _, _, err := s.fetch(ctx, "/api/v1/training-programs/"+slug+"/reviews?page=1&page_size=5", &res); err != nil {
		return nil
	}
	if res.Summary.TotalReviews == 0 && len(res.Reviews) == 0 {
		return nil
	}
	avg := strings.ReplaceAll(strconv.FormatFloat(res.Summary.AverageRating, 'f', 1, 64), ".", ",")
	return &reviewSummaryView{
		AverageRating: avg,
		TotalReviews:  res.Summary.TotalReviews,
		Reviews:       res.Reviews,
	}
}

func (s *site) galleryDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if len(slug) > 100 || !slugPattern.MatchString(slug) {
		s.render(w, http.StatusNotFound, "error", page{Title: "Koleksi media tidak ditemukan", Error: "Alamat koleksi tidak valid atau sudah berubah."})
		return
	}
	p := page{Active: "gallery", Section: "Galeri media", SectionPath: "/media-gallery", Example: s.api == ""}
	if s.api == "" {
		for _, sample := range galleryFixtures {
			if sample.Slug == slug {
				art := sample.Artwork
				if art == "" {
					art = "pengetahuan"
				}
				p.Title = sample.Title
				p.Description = sample.Body
				p.Canonical = s.portal + "/media-gallery/" + slug
				p.GalleryDetail = &galleryDetailView{
					Title:     sample.Title,
					Slug:      slug,
					Summary:   sample.Body,
					KindLabel: sample.Excerpt,
					Artwork:   art,
					Items: []galleryAsset{
						{
							ID:              "sample-1",
							Caption:         sample.Title + " — Tampilan utama",
							AltText:         sample.Title,
							DisplayFilename: sample.Title,
							ImageURL:        "/assets/visuals/" + art + "-1536.webp",
						},
					},
				}
				s.render(w, http.StatusOK, "gallery_detail", p)
				return
			}
		}
		s.render(w, http.StatusNotFound, "error", page{Title: "Koleksi media tidak ditemukan", Error: "Koleksi yang Anda cari tidak tersedia."})
		return
	}
	var res struct {
		Data struct {
			Title       string `json:"title"`
			Slug        string `json:"slug"`
			Summary     string `json:"summary"`
			Kind        string `json:"kind"`
			PublishedAt string `json:"published_at"`
			Items       []struct {
				ID              string `json:"id"`
				MediaID         string `json:"media_id"`
				Caption         string `json:"caption"`
				AltText         string `json:"alt_text"`
				Decorative      bool   `json:"decorative"`
				Transcript      string `json:"transcript"`
				MimeType        string `json:"mime_type"`
				DisplayFilename string `json:"display_filename"`
			} `json:"items"`
		} `json:"data"`
	}
	status, _, err := s.fetch(r.Context(), "/api/v1/media-collections/"+slug, &res)
	if err != nil && status != http.StatusNotFound {
		s.render(w, http.StatusServiceUnavailable, "error", page{Title: "Koleksi media belum dapat dimuat", Error: "Coba kembali beberapa saat lagi."})
		return
	}
	if res.Data.Title == "" {
		s.render(w, http.StatusNotFound, "error", page{Title: "Koleksi media tidak ditemukan", Error: "Koleksi mungkin sudah ditarik atau alamatnya telah berubah."})
		return
	}
	kindLabel, art := "Galeri gambar", "pengetahuan"
	if res.Data.Kind == "video_hub" {
		kindLabel, art = "Koleksi video", "webinar"
	}
	detail := &galleryDetailView{
		Title:       res.Data.Title,
		Slug:        slug,
		Summary:     res.Data.Summary,
		KindLabel:   kindLabel,
		Artwork:     art,
		PublishedAt: res.Data.PublishedAt,
	}
	for _, it := range res.Data.Items {
		asset := galleryAsset{
			ID:              it.ID,
			MediaID:         it.MediaID,
			Caption:         it.Caption,
			AltText:         it.AltText,
			Decorative:      it.Decorative,
			Transcript:      it.Transcript,
			MimeType:        it.MimeType,
			DisplayFilename: it.DisplayFilename,
			IsVideo:         strings.HasPrefix(it.MimeType, "video/"),
		}
		if slugPattern.MatchString(it.MediaID) {
			asset.ImageURL = "/preview/media/" + it.MediaID
		}
		if asset.Decorative {
			asset.AltText = ""
		}
		detail.Items = append(detail.Items, asset)
	}
	p.Title = detail.Title
	p.Description = detail.Summary
	p.Canonical = s.portal + "/media-gallery/" + slug
	p.GalleryDetail = detail
	s.render(w, http.StatusOK, "gallery_detail", p)
}

func (s *site) taxonomyList(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		isTag := kind == "tags"
		title := "Kategori konten"
		desc := "Telusuri berita, pengumuman, dan artikel pengetahuan berdasarkan kategori utama."
		sectionPath := "/categories"
		if isTag {
			title = "Tag topik"
			desc = "Temukan kumpulan materi lintas format berdasarkan tag kata kunci yang paling relevan."
			sectionPath = "/tags"
		}
		p := page{Title: title, Description: desc, Active: "knowledge", Section: title, SectionPath: sectionPath, Example: s.api == ""}
		if s.api == "" {
			if isTag {
				p.Terms = tagFixtures
			} else {
				p.Terms = categoryFixtures
			}
			s.render(w, http.StatusOK, "taxonomy", p)
			return
		}
		var res struct {
			Data []taxonomyTerm `json:"data"`
		}
		if _, _, err := s.fetch(r.Context(), "/api/v1/discovery/"+kind, &res); err != nil {
			p.Error = "Daftar taksonomi belum dapat dimuat saat ini."
			s.render(w, http.StatusServiceUnavailable, "taxonomy", p)
			return
		}
		for _, t := range res.Data {
			if t.Name != "" && slugPattern.MatchString(t.Slug) {
				p.Terms = append(p.Terms, t)
			}
		}
		s.render(w, http.StatusOK, "taxonomy", p)
	}
}

func (s *site) taxonomyDetail(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		isTag := kind == "tags"
		sectionLabel, sectionPath := "Kategori konten", "/categories"
		if isTag {
			sectionLabel, sectionPath = "Tag topik", "/tags"
		}
		if len(slug) > 100 || !slugPattern.MatchString(slug) {
			s.render(w, http.StatusNotFound, "error", page{Title: sectionLabel + " tidak ditemukan"})
			return
		}
		p := page{Active: "knowledge", Section: sectionLabel, SectionPath: sectionPath, Example: s.api == ""}
		if s.api == "" {
			source := categoryFixtures
			if isTag {
				source = tagFixtures
			}
			for _, term := range source {
				if term.Slug == slug {
					p.Term = &term
					p.Title = term.Name
					if isTag {
						p.Title = "#" + term.Name
					}
					p.Description = term.Description
					p.Canonical = s.portal + sectionPath + "/" + slug
					for i, item := range knowledgeFixtures {
						item.URL = "/knowledge/" + item.Slug
						item.Excerpt = editorialSummary(item)
						item.Artwork = knowledgeArtwork(i)
						p.Items = append(p.Items, item)
					}
					s.render(w, http.StatusOK, "taxonomy", p)
					return
				}
			}
			s.render(w, http.StatusNotFound, "error", page{Title: sectionLabel + " tidak ditemukan"})
			return
		}
		var res struct {
			Term  taxonomyTerm `json:"term"`
			Items []struct {
				ContentType string `json:"content_type"`
				Slug        string `json:"slug"`
				Title       string `json:"title"`
				Summary     string `json:"summary"`
				URL         string `json:"url"`
				UpdatedAt   string `json:"updated_at"`
			} `json:"items"`
		}
		status, _, err := s.fetch(r.Context(), "/api/v1/discovery/"+kind+"/"+slug, &res)
		if err != nil && status != http.StatusNotFound {
			s.render(w, http.StatusServiceUnavailable, "error", page{Title: sectionLabel + " belum dapat dimuat", Error: "Coba kembali beberapa saat lagi."})
			return
		}
		if res.Term.Name == "" {
			s.render(w, http.StatusNotFound, "error", page{Title: sectionLabel + " tidak ditemukan", Error: "Topik yang Anda cari tidak tersedia atau telah diarsipkan."})
			return
		}
		p.Term = &res.Term
		p.Title = res.Term.Name
		if isTag {
			p.Title = "#" + res.Term.Name
		}
		p.Description = res.Term.Description
		p.Canonical = s.portal + sectionPath + "/" + slug
		for i, it := range res.Items {
			dest := s.nextDestination(it.URL)
			if dest == "" && slugPattern.MatchString(it.Slug) {
				switch it.ContentType {
				case "news":
					dest = "/news/" + it.Slug
				case "announcement":
					dest = "/announcements/" + it.Slug
				default:
					dest = "/knowledge/" + it.Slug
				}
			}
			art := knowledgeArtwork(i)
			if it.ContentType == "news" {
				art = newsArtwork(i)
			} else if it.ContentType == "announcement" {
				art = "pengumuman"
			}
			p.Items = append(p.Items, content{
				Title:       it.Title,
				Slug:        it.Slug,
				Excerpt:     it.Summary,
				Type:        it.ContentType,
				Meta:        typeLabel(it.ContentType),
				URL:         dest,
				PublishedAt: it.UpdatedAt,
				Artwork:     art,
			})
		}
		s.render(w, http.StatusOK, "taxonomy", p)
	}
}

func (s *site) verifyCertificate(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	p := page{
		Title:       "Verifikasi sertifikat resmi",
		Description: "Validasi keaslian sertifikat kelulusan dan kredensial kompetensi yang diterbitkan secara resmi oleh Teman Belajar.",
		Active:      "help",
		Section:     "Verifikasi Sertifikat",
		SectionPath: "/certificates/verify",
		Example:     s.api == "",
		Certificate: &certificateView{Code: code},
	}
	if code == "" {
		s.render(w, http.StatusOK, "verify", p)
		return
	}
	p.Certificate.Queried = true
	if len(code) > 64 {
		p.Certificate.Message = "Kode sertifikat maksimal 64 karakter."
		s.render(w, http.StatusUnprocessableEntity, "verify", p)
		return
	}
	if s.api == "" {
		if strings.EqualFold(code, "TB-2026-DEMO01") {
			p.Certificate.Valid = true
			p.Certificate.Code = "TB-2026-DEMO01"
			p.Certificate.RecipientName = "Peserta Contoh Teman Belajar"
			p.Certificate.CourseName = "Manajemen Pengetahuan Instansi Pemerintah"
			p.Certificate.CertificateName = "Sertifikat Kelulusan Resmi"
			p.Certificate.Issuer = "Teman Belajar · LMS Formal"
			p.Certificate.IssuedAt = "18 November 2026"
			p.Certificate.PublicVerifyURL = s.portal + "/certificates/verify?code=TB-2026-DEMO01"
			demoUnix := time.Date(2026, 11, 18, 9, 0, 0, 0, jakartaLoc()).Unix()
			p.Certificate.LinkedInAddURL, p.Certificate.LinkedInShareURL = buildLinkedInCertLinks(p.Certificate.CertificateName, p.Certificate.CourseName, p.Certificate.Issuer, p.Certificate.Code, p.Certificate.PublicVerifyURL, demoUnix)
		} else {
			p.Certificate.Message = "Sertifikat dengan kode tersebut tidak ditemukan. Pada mode contoh, coba kode TB-2026-DEMO01."
		}
		s.render(w, http.StatusOK, "verify", p)
		return
	}
	var res struct {
		Valid       bool   `json:"valid"`
		Message     string `json:"message"`
		Certificate *struct {
			Code            string `json:"code"`
			RecipientName   string `json:"recipient_name"`
			CourseName      string `json:"course_name"`
			CertificateName string `json:"certificate_name"`
			IssuedAt        int64  `json:"issued_at"`
			Issuer          string `json:"issuer"`
			VerificationURL string `json:"verification_url"`
		} `json:"certificate"`
	}
	status, _, err := s.fetch(r.Context(), "/api/v1/certificates/verify?code="+url.QueryEscape(code), &res)
	switch {
	case err == nil && res.Valid && res.Certificate != nil:
		p.Certificate.Valid = true
		p.Certificate.Code = res.Certificate.Code
		p.Certificate.RecipientName = res.Certificate.RecipientName
		p.Certificate.CourseName = res.Certificate.CourseName
		p.Certificate.CertificateName = res.Certificate.CertificateName
		p.Certificate.Issuer = firstNonEmpty(res.Certificate.Issuer, "Teman Belajar")
		p.Certificate.VerificationURL = res.Certificate.VerificationURL
		p.Certificate.PublicVerifyURL = s.portal + "/certificates/verify?code=" + url.QueryEscape(res.Certificate.Code)
		if res.Certificate.IssuedAt > 0 {
			issued := time.Unix(res.Certificate.IssuedAt, 0).In(time.FixedZone("WIB", 7*60*60))
			p.Certificate.IssuedAt = dateLabel(issued.Format("2006-01-02"))
		}
		p.Certificate.LinkedInAddURL, p.Certificate.LinkedInShareURL = buildLinkedInCertLinks(p.Certificate.CertificateName, p.Certificate.CourseName, p.Certificate.Issuer, p.Certificate.Code, p.Certificate.PublicVerifyURL, res.Certificate.IssuedAt)
		s.render(w, http.StatusOK, "verify", p)
	case status == http.StatusNotFound:
		p.Certificate.Valid = false
		p.Certificate.Message = "Sertifikat dengan kode tersebut tidak ditemukan atau tidak valid. Pastikan huruf besar, angka, dan tanda hubung sudah sesuai."
		s.render(w, http.StatusOK, "verify", p)
	default:
		p.Certificate.Unavailable = true
		p.Certificate.Message = "Layanan verifikasi sertifikat sedang tidak dapat dijangkau. Coba kembali beberapa saat lagi."
		s.render(w, http.StatusServiceUnavailable, "verify", p)
	}
}

func webinarStatusLabel(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "upcoming":
		return "Akan Datang"
	case "scheduled":
		return "Terjadwal"
	case "live", "ongoing":
		return "Sedang Berlangsung"
	case "completed", "ended":
		return "Selesai"
	case "cancelled", "canceled":
		return "Dibatalkan"
	case "draft":
		return "Draf"
	default:
		return strings.TrimSpace(status)
	}
}

func webinarAttendanceLabel(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "registered":
		return "Terdaftar"
	case "attended", "present":
		return "Hadir"
	case "absent":
		return "Tidak Hadir"
	case "cancelled", "canceled":
		return "Dibatalkan"
	case "", "not_registered":
		return ""
	default:
		return strings.TrimSpace(state)
	}
}

func (s *site) webinars(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p := page{
		Title:       "Webinar & sesi langsung",
		Description: "Ikuti sesi berbagi interaktif bersama narasumber praktisi, diskusi langsung, dan akses rekaman pembelajaran.",
		Active:      "catalog",
		Section:     "Webinar & Live",
		SectionPath: "/webinars",
		Example:     s.api == "",
		Webinars:    webinarFixtures,
	}
	qText := strings.TrimSpace(r.URL.Query().Get("q"))
	qStatus := strings.TrimSpace(r.URL.Query().Get("status"))
	if id != "" {
		p.Query = id
	} else {
		p.Query = qText
		p.Category = qStatus
	}
	sess := s.currentSession(r)
	if s.api != "" {
		if id != "" {
			if _, err := strconv.Atoi(id); err == nil {
				var single liveWebinarView
				var status int
				var err error
				if sess != nil {
					status, _, err = s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/webinars/"+id, nil, &single)
				} else {
					status, _, err = s.fetch(r.Context(), "/api/v1/public/webinars/"+id, &single)
				}
				if err == nil && status == http.StatusOK && single.ID > 0 {
					single.SpeakersText = strings.Join(single.Speakers, ", ")
					single.ScheduleLabel = timeLabel(single.StartsAt)
					single.StatusLabel = webinarStatusLabel(single.Status)
					single.AttendanceLabel = webinarAttendanceLabel(single.AttendanceState)
					single.CoverImageURL = bannerPreviewImage(single.CoverImageURL, s.api, s.portal)
					p.LiveWebinar = &single
					p.Title = single.Title
				}
			}
			if p.LiveWebinar == nil {
				s.render(w, http.StatusNotFound, "error", page{
					Title:       "Webinar tidak ditemukan",
					Description: "Sesi webinar yang Anda cari tidak tersedia atau telah dihapus.",
					Active:      "catalog",
					Section:     "Webinar & Live",
					SectionPath: "/webinars",
				})
				return
			}
		}
		vals := url.Values{"page": {"1"}, "page_size": {"24"}}
		if qText != "" {
			vals.Set("q", qText)
		}
		if qStatus != "" {
			vals.Set("status", qStatus)
		}
		var listRes struct {
			Data []liveWebinarView `json:"data"`
		}
		var status int
		var err error
		if sess != nil {
			status, _, err = s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/webinars?"+vals.Encode(), nil, &listRes)
		} else {
			status, _, err = s.fetch(r.Context(), "/api/v1/public/webinars?"+vals.Encode(), &listRes)
		}
		if err == nil && status == http.StatusOK {
			for _, wv := range listRes.Data {
				wv.SpeakersText = strings.Join(wv.Speakers, ", ")
				wv.ScheduleLabel = timeLabel(wv.StartsAt)
				wv.StatusLabel = webinarStatusLabel(wv.Status)
				wv.AttendanceLabel = webinarAttendanceLabel(wv.AttendanceState)
				wv.CoverImageURL = bannerPreviewImage(wv.CoverImageURL, s.api, s.portal)
				p.LiveWebinars = append(p.LiveWebinars, wv)
			}
		}
	}
	for i := range p.Webinars {
		p.Webinars[i].URL = s.loginLink("/webinars")
	}
	s.render(w, http.StatusOK, "webinars", p)
}

func (s *site) aboutPage(w http.ResponseWriter, _ *http.Request) {
	p := page{
		Title:       "Tentang Teman Belajar",
		Description: "Mengenal Teman Belajar — Platform Pengalaman Belajar Digital (LXP + Moodle LMS + KMS) untuk akselerasi kompetensi organisasi.",
		Active:      "help",
		Section:     "Tentang Kami",
		SectionPath: "/about",
		Example:     s.api == "",
		StaticDoc: &staticDocView{
			Eyebrow:      "Profil Platform · LXP + LMS + KMS",
			UpdatedLabel: "Arsitektur Terpadu Teman Belajar",
			Badge:        "Enterprise Digital Learning",
			Pillars: []pillarItem{
				{Number: "01", Title: "Discovery & Editorial LXP Modern", Description: "Katalog pelatihan intuitif, pembelajaran singkat (microlearning), kurasi Pusat Pengetahuan berstandar PerBRIN 2/2024, dan berita organisasi dalam satu portal terpadu."},
				{Number: "02", Title: "Manajemen Pembelajaran Formal Moodle", Description: "Penilaian terstruktur, penugasan, pelacakan kompetensi gelombang, serta penerbitan sertifikat resmi yang dapat diverifikasi secara publik."},
				{Number: "03", Title: "Identitas Terpusat & Keamanan Tinggi", Description: "Autentikasi tunggal (SSO) berbasis Keycloak OpenID Connect, tata kelola akses berbasis peran (RBAC), dan perlindungan data pribadi sesuai UU PDP."},
				{Number: "04", Title: "Analitik & Jalur Belajar Berkelanjutan", Description: "Pemetaan tahapan belajar berjenjang dengan prasyarat terukur, pemantauan progres mandiri, dan rekomendasi materi relevan."},
			},
			Sections: []staticSection{
				{
					ID:    "visi-misi",
					Title: "Visi & Misi Ekosistem Belajar",
					Paragraphs: []string{
						"Teman Belajar hadir sebagai jembatan transformasi digital dalam pengembangan kapasitas SDM dan pengelolaan pengetahuan institusi. Platform ini memadukan kenyamanan eksplorasi materi mandiri dengan ketatnya standar pembelajaran formal.",
						"Seluruh materi pengetahuan dilengkapi Paspor Pengetahuan, klasifikasi KIP, dan siklus tinjau berkala sehingga informasi yang digunakan pegawai selalu akurat, mutakhir, dan dapat dipertanggungjawabkan.",
					},
				},
				{
					ID:    "fondasi-teknologi",
					Title: "Sinergi Portal Modern, KMS & Moodle LMS",
					Paragraphs: []string{
						"Di balik antarmuka yang cepat dan aksesibel, Teman Belajar dibangun di atas arsitektur modular dengan pemisahan batas layanan yang tegas: Portal mengelola pengalaman dan pengetahuan, Moodle mengelola pembelajaran formal, dan Keycloak mengelola identitas terpusat.",
					},
				},
			},
		},
	}
	s.render(w, http.StatusOK, "static_doc", p)
}

func (s *site) privacyPage(w http.ResponseWriter, _ *http.Request) {
	p := page{
		Title:       "Kebijakan privasi",
		Description: "Transparansi dan tata kelola pelindungan data pribadi dalam ekosistem Teman Belajar sesuai UU No. 27 Tahun 2022 (UU PDP).",
		Active:      "help",
		Section:     "Kebijakan Privasi",
		SectionPath: "/privacy",
		Example:     s.api == "",
		StaticDoc: &staticDocView{
			Eyebrow:      "Tata Kelola Data · UU PDP",
			UpdatedLabel: "Pembaruan terakhir: 14 September 2026",
			Badge:        "UU No. 27 Tahun 2022",
			Sections: []staticSection{
				{
					ID:    "landasan-hukum",
					Title: "1. Landasan Hukum dan Prinsip",
					Paragraphs: []string{
						"Teman Belajar berkomitmen melindungi hak privasi setiap pembelajar, instruktur, dan administrator sesuai Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi (UU PDP), standar keamanan informasi ISO/IEC 27001, serta prinsip tata kelola SPBE.",
						"Kami menerapkan prinsip keterbatasan tujuan, keabsahan pemrosesan, akurasi, transparansi, pembatasan penyimpanan, serta integritas dan kerahasiaan data dalam seluruh siklus layanan.",
					},
				},
				{
					ID:    "data-dikumpulkan",
					Title: "2. Data Pribadi yang Dikelola",
					Bullets: []string{
						"Data Identitas Akun: nama lengkap, alamat surel resmi, nama pengguna, unit kerja, dan peran yang disinkronkan melalui identitas terpusat (Keycloak SSO).",
						"Data Riwayat dan Aktivitas Belajar: pendaftaran program pelatihan, progres pembelajaran singkat, nilai/kelulusan pada Moodle LMS, dan penanda bacaan.",
						"Data Kredensial dan Capaian: sertifikat kelulusan resmi, kode verifikasi publik, serta transkrip kompetensi.",
						"Data Teknis dan Log Keamanan: jejak audit akses dan pencegahan insiden keamanan informasi.",
					},
				},
				{
					ID:    "tujuan-pemrosesan",
					Title: "3. Tujuan Pemrosesan Data",
					Bullets: []string{
						"Menyediakan akses autentikasi tunggal (Single Sign-On) yang aman ke layanan Portal dan Moodle LMS.",
						"Mencatat kemajuan belajar, menerbitkan transkrip, serta memungkinkan verifikasi keaslian sertifikat.",
						"Meningkatkan mutu kurikulum dan ketersediaan layanan melalui analitik agregat tanpa mengekspos data pribadi.",
					},
				},
				{
					ID:    "keamanan-penyimpanan",
					Title: "4. Keamanan dan Penyimpanan Data",
					Paragraphs: []string{
						"Seluruh pertukaran data dilindungi melalui enkripsi transport, pembatasan hak akses berbasis peran, validasi ketat sisi server, dan pemindai pra-terbit untuk mencegah kebocoran data pribadi pada konten publik.",
					},
				},
				{
					ID:    "hak-pemilik-data",
					Title: "5. Hak Pemilik Data Pribadi",
					Paragraphs: []string{
						"Pengguna berhak memperoleh kejelasan informasi pemrosesan data, melakukan pembaruan data profil melalui sistem identitas resmi organisasi, serta mengajukan pertanyaan atau keberatan melalui kanal bantuan resmi.",
					},
				},
			},
		},
	}
	s.render(w, http.StatusOK, "static_doc", p)
}

func (s *site) termsPage(w http.ResponseWriter, _ *http.Request) {
	p := page{
		Title:       "Syarat & ketentuan layanan",
		Description: "Pedoman hak, kewajiban, integritas akademik, dan tata tertib penggunaan platform Teman Belajar.",
		Active:      "help",
		Section:     "Syarat & Ketentuan",
		SectionPath: "/terms",
		Example:     s.api == "",
		StaticDoc: &staticDocView{
			Eyebrow:      "Pedoman Layanan",
			UpdatedLabel: "Berlaku efektif: 14 September 2026",
			Badge:        "Integritas & Tata Tertib",
			Sections: []staticSection{
				{
					ID:    "ketentuan-umum",
					Title: "1. Ketentuan Umum dan Akun",
					Paragraphs: []string{
						"Dengan mengakses Teman Belajar, Anda menyetujui pedoman penggunaan layanan bagi pegawai, pembelajar resmi, dan mitra organisasi terdaftar.",
						"Setiap pengguna bertanggung jawab menjaga kerahasiaan kredensial akun dan dilarang memindahtangankan atau menyalahgunakan akses kepada pihak lain.",
					},
				},
				{
					ID:    "kode-etik",
					Title: "2. Kode Etik dan Integritas Belajar",
					Bullets: []string{
						"Mengerjakan evaluasi, kuis, dan tugas pelatihan secara mandiri dan jujur.",
						"Tidak menyebarluaskan soal ujian, kunci jawaban, atau informasi terbatas ke luar platform.",
						"Berinteraksi secara santun dan konstruktif dalam ulasan pelatihan maupun sesi webinar.",
					},
				},
				{
					ID:    "hak-cipta",
					Title: "3. Hak Kekayaan Intelektual",
					Paragraphs: []string{
						"Seluruh kurikulum, modul baca, panduan pengetahuan, video, dan ilustrasi di Teman Belajar digunakan untuk kepentingan peningkatan kompetensi organisasi. Penggandaan komersial tanpa izin tertulis dilarang.",
					},
				},
				{
					ID:    "sertifikasi",
					Title: "4. Penerbitan dan Verifikasi Sertifikat",
					Paragraphs: []string{
						"Sertifikat kelulusan resmi diterbitkan setelah pembelajar memenuhi seluruh syarat kelulusan pada Moodle LMS. Keabsahan setiap sertifikat dapat diperiksa secara terbuka melalui layanan Verifikasi Sertifikat.",
					},
				},
				{
					ID:    "ketersediaan",
					Title: "5. Ketersediaan Layanan dan Pembaruan",
					Paragraphs: []string{
						"Pengelola berupaya menjaga ketersediaan layanan secara berkelanjutan dan berhak melakukan pemeliharaan terjadwal serta pembaruan ketentuan demi keamanan dan kualitas ekosistem pembelajaran.",
					},
				},
			},
		},
	}
	s.render(w, http.StatusOK, "static_doc", p)
}

func (s *site) learnerSpace(path, title, description, eyebrow, badge, primaryLabel string, highlights []string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		p := page{
			Title:       title,
			Description: description,
			Active:      "catalog",
			Section:     title,
			SectionPath: path,
			Example:     s.api == "",
			LearnerPortal: &learnerPortalView{
				Eyebrow:      eyebrow,
				Badge:        badge,
				TargetURL:    s.loginLink(path),
				PrimaryLabel: primaryLabel,
				Highlights:   highlights,
			},
		}
		s.render(w, http.StatusOK, "learner_space", p)
	}
}
