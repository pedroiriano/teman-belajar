package nativeui

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type banner struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image_url"`
	Action      string `json:"cta_label"`
	Destination string `json:"cta_href"`
	Order       int    `json:"sort_order"`
	Active      bool   `json:"is_active"`
	Artwork     string `json:"-"`
	Kicker      string `json:"-"`
}

func (s *site) heroSlides(ctx context.Context) []banner {
	home := banner{
		Kicker: "Teman Belajar · LXP & KMS",
		Title:  "Ruang untuk terus belajar.", Description: "Temukan pengetahuan yang bisa langsung dipakai dan pelatihan yang membantu Anda berkembang.",
		Artwork: "pelatihan", Action: "Jelajahi katalog", Destination: "/catalog",
	}
	if s.api != "" {
		if managed := s.activeBanners(ctx); len(managed) > 0 {
			return managed
		}
	}
	return []banner{
		home,
		{Kicker: "Pembelajaran Singkat", Title: "Belajar di sela pekerjaan.", Description: "Luangkan beberapa menit untuk satu keterampilan yang bisa dicoba hari ini.",
			Artwork: "microlearning", Action: "Temukan materi singkat", Destination: "/microlearning"},
		{Kicker: "Pusat Pengetahuan", Title: "Temukan panduan yang tepat.", Description: "Telusuri topik dan praktik yang berguna untuk keputusan serta pekerjaan Anda.",
			Artwork: "pengetahuan", Action: "Buka Pusat Pengetahuan", Destination: "/knowledge"},
	}
}

func (s *site) activeBanners(ctx context.Context) []banner {
	var response struct {
		Data []banner `json:"data"`
	}
	if _, _, err := s.fetch(ctx, "/api/v1/banners", &response); err != nil {
		return nil
	}
	sort.SliceStable(response.Data, func(i, j int) bool { return response.Data[i].Order < response.Data[j].Order })
	selected := make([]banner, 0, 6)
	for _, item := range response.Data {
		if !item.Active || strings.TrimSpace(item.Title) == "" {
			continue
		}
		item.Image = bannerPreviewImage(item.Image, s.api, s.portal)
		item.Artwork = bannerArtwork(item.Destination, len(selected))
		item.Kicker = bannerKicker(item.Destination)
		item.Destination = s.nextDestination(item.Destination)
		if item.Destination != "" && strings.TrimSpace(item.Action) == "" {
			item.Action = "Pelajari lebih lanjut"
		}
		selected = append(selected, item)
		if len(selected) == 6 {
			break
		}
	}
	return selected
}

func bannerKicker(destination string) string {
	switch {
	case strings.Contains(destination, "/microlearning"):
		return "Pembelajaran Singkat"
	case strings.Contains(destination, "/learning-paths"):
		return "Jalur Belajar"
	case strings.Contains(destination, "/webinars"):
		return "Webinar & Live"
	case strings.Contains(destination, "/knowledge"):
		return "Pusat Pengetahuan"
	case strings.Contains(destination, "/announcements"):
		return "Pengumuman"
	case strings.Contains(destination, "/news"):
		return "Berita"
	case strings.Contains(destination, "/training-programs"), strings.Contains(destination, "/catalog"):
		return "Program Pelatihan"
	default:
		return "Sorotan Utama"
	}
}

func bannerArtwork(destination string, position int) string {
	switch {
	case strings.Contains(destination, "/microlearning"):
		return "microlearning"
	case strings.Contains(destination, "/learning-paths"):
		return "jalur"
	case strings.Contains(destination, "/webinars"):
		return "webinar"
	case strings.Contains(destination, "/announcements"):
		return "pengumuman"
	case strings.Contains(destination, "/knowledge"):
		return "pengetahuan"
	case strings.Contains(destination, "/training-programs"), strings.Contains(destination, "/catalog"):
		return "pelatihan"
	default:
		keys := [...]string{"pengetahuan", "microlearning", "pelatihan"}
		return keys[position%len(keys)]
	}
}

func bannerPreviewImage(source string, origins ...string) string {
	u, err := url.Parse(source)
	if err != nil || u.User != nil {
		return ""
	}
	if u.Host == "" {
		return previewImage(source)
	}
	for _, origin := range origins {
		if origin == u.Scheme+"://"+u.Host {
			return previewImage(u.RequestURI())
		}
	}
	return ""
}

type faqGroup struct {
	Category struct {
		Name string `json:"name"`
	} `json:"category"`
	Items []struct {
		Question string `json:"question"`
		Answer   string `json:"answer"`
	} `json:"items"`
}

func (s *site) homeFAQs(ctx context.Context) []faqGroup {
	if s.api == "" {
		return nil
	}
	var response struct {
		Data []faqGroup `json:"data"`
	}
	if _, _, err := s.fetch(ctx, "/api/v1/faqs", &response); err != nil {
		return nil
	}
	var out []faqGroup
	count := 0
	for _, g := range response.Data {
		if len(g.Items) == 0 {
			continue
		}
		trimmed := faqGroup{Category: g.Category}
		for _, it := range g.Items {
			trimmed.Items = append(trimmed.Items, it)
			count++
			if count >= 6 {
				break
			}
		}
		if len(trimmed.Items) > 0 {
			out = append(out, trimmed)
		}
		if count >= 6 {
			break
		}
	}
	return out
}

func (s *site) help(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	p := page{Title: "Bantuan pembelajaran", Description: "Jawaban untuk pertanyaan yang sering muncul.", Active: "help", Example: s.api == "", Query: query}
	if utf8.RuneCountInString(query) > 120 {
		p.Error = "Gunakan kata kunci sampai 120 karakter."
		s.render(w, http.StatusUnprocessableEntity, "help", p)
		return
	}
	if s.api != "" {
		var response struct {
			Data  []faqGroup `json:"data"`
			Total int        `json:"total"`
		}
		params := url.Values{"q": {query}}
		if _, _, err := s.fetch(r.Context(), "/api/v1/faqs?"+params.Encode(), &response); err != nil {
			p.Error = "Daftar bantuan belum dapat dimuat."
			s.render(w, http.StatusServiceUnavailable, "help", p)
			return
		}
		p.FAQ, p.Total = response.Data, response.Total
	}
	s.render(w, http.StatusOK, "help", p)
}

func (s *site) gallery(w http.ResponseWriter, r *http.Request) {
	p := page{Title: "Galeri media", Description: "Pilih cara melihat koleksi media.", Active: "gallery", Example: s.api == ""}
	if s.api == "" {
		p.Cards = galleryFixtures
		s.render(w, http.StatusOK, "gallery", p)
		return
	}
	var response struct {
		Data []struct {
			Title   string `json:"title"`
			Slug    string `json:"slug"`
			Summary string `json:"summary"`
			Kind    string `json:"kind"`
			Items   []struct {
				ID         string `json:"media_id"`
				MIME       string `json:"mime_type"`
				Alt        string `json:"alt_text"`
				Decorative bool   `json:"decorative"`
			} `json:"items"`
		} `json:"data"`
		TotalPages int `json:"total_pages"`
	}
	number := boundedPage(r)
	if _, _, err := s.fetch(r.Context(), "/api/v1/media-collections?page_size=12&page="+strconv.Itoa(number), &response); err != nil {
		p.Error = "Koleksi media belum dapat dimuat."
		s.render(w, http.StatusServiceUnavailable, "gallery", p)
		return
	}
	for _, item := range response.Data {
		if !slugPattern.MatchString(item.Slug) {
			continue
		}
		label, kind, art := "Galeri gambar", "knowledge", "pengetahuan"
		if item.Kind == "video_hub" {
			label, kind, art = "Koleksi video", "course", "webinar"
		}
		card := content{Title: item.Title, Slug: item.Slug, Excerpt: label, Type: kind, Artwork: art, Body: item.Summary, URL: "/media-gallery/" + item.Slug}
		for _, image := range item.Items {
			if strings.HasPrefix(image.MIME, "image/") && slugPattern.MatchString(image.ID) {
				card.Image = "/preview/media/" + image.ID
				if !image.Decorative {
					card.Alt = image.Alt
				}
				break
			}
		}
		p.Cards = append(p.Cards, card)
	}
	paginate(&p, "/media-gallery", nil, number, response.TotalPages)
	s.render(w, http.StatusOK, "gallery", p)
}
