package nativeui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var markdownImage = regexp.MustCompile(`^!\[([^\]]*)\]\(([^ )]+)\)$`)
var markdownOrderedItem = regexp.MustCompile(`^\d+\.\s+(.+)$`)
var markdownTableSep = regexp.MustCompile(`^\|?(\s*:?-{3,}:?\s*\|)+\s*:?-{3,}:?\s*\|?$`)
var markdownInlineCode = regexp.MustCompile("`([^`]+)`")
var markdownInlineLink = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
var markdownInlineBold = regexp.MustCompile(`\*\*([^*]+)\*\*`)
var markdownInlineItalic = regexp.MustCompile(`\*([^*\n]+)\*`)

type result struct {
	Data       []content `json:"data"`
	Pagination struct {
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"pagination"`
}

func (s *site) fetch(ctx context.Context, path string, dest any) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.api+path, nil) // #nosec G704 -- fixed internal s.api origin configured at startup
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Accept", "application/json")
	res, err := s.client.Do(req) // #nosec G704 -- fixed internal s.api origin configured at startup
	if err != nil {
		return 0, "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return res.StatusCode, res.Header.Get("Location"), errors.New("public content unavailable")
	}
	return res.StatusCode, "", json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(dest)
}

func boundedPage(r *http.Request) int {
	number, _ := strconv.Atoi(r.URL.Query().Get("page"))
	return min(max(number, 1), 10_000)
}

func newsArtwork(index int) string {
	keys := [...]string{"berita", "pengumuman", "webinar", "artikel"}
	return keys[index%len(keys)]
}

func (s *site) listNews(ctx context.Context, number int) (result, error) {
	var out result
	if s.api == "" {
		out.Data = append([]content(nil), newsFixtures...)
		for i := range out.Data {
			out.Data[i].Artwork = newsArtwork(i)
		}
		out.Pagination.TotalPages = 1
		out.Pagination.Total = len(out.Data)
		if number > 1 {
			out.Data = nil
		}
		return out, nil
	}
	_, _, err := s.fetch(ctx, "/api/v1/news?page_size=9&page="+strconv.Itoa(number), &out)
	valid := out.Data[:0]
	for i, item := range out.Data {
		if slugPattern.MatchString(item.Slug) {
			item.URL = "/news/" + item.Slug
			item.Type = "news"
			item.Artwork = newsArtwork(i)
			item.Image = contentPreviewImage(item, s.api, s.portal)
			valid = append(valid, item)
		}
	}
	out.Data = valid
	return out, err
}

func (s *site) news(w http.ResponseWriter, r *http.Request) {
	number := boundedPage(r)
	p := page{Title: "Berita pembelajaran", Description: "Ikuti kabar dan perkembangan terbaru Teman Belajar.", Active: "news", SectionPath: "/news", Example: s.api == ""}
	out, err := s.listNews(r.Context(), number)
	if err != nil {
		p.Error = "Berita belum dapat dimuat. Coba kembali beberapa saat lagi."
		s.render(w, http.StatusServiceUnavailable, "news", p)
		return
	}
	p.Items, p.Total = out.Data, out.Pagination.Total
	paginate(&p, "/news", nil, number, out.Pagination.TotalPages)
	s.render(w, http.StatusOK, "news", p)
}

func paginate(p *page, path string, values url.Values, number, last int) {
	if values == nil {
		values = make(url.Values)
	}
	if number > 1 {
		values.Set("page", strconv.Itoa(number-1))
		p.Previous = path + "?" + values.Encode()
	}
	if number < last {
		values.Set("page", strconv.Itoa(number+1))
		p.Next = path + "?" + values.Encode()
	}
}

type editorialSection struct {
	Path, Label, Description string
	Fixture                  []content
	Paginated                bool
}

var newsSection = editorialSection{Path: "/news", Label: "Berita", Fixture: newsFixtures}
var knowledgeSection = editorialSection{
	Path: "/knowledge", Label: "Pusat Pengetahuan", Description: "Temukan panduan dan rujukan untuk membantu pekerjaan Anda.",
	Fixture: knowledgeFixtures, Paginated: true,
}
var announcementsSection = editorialSection{
	Path: "/announcements", Label: "Pengumuman", Description: "Lihat pemberitahuan yang sedang berlaku.",
	Fixture: announcementFixtures,
}

func (s *site) editorialList(section editorialSection) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := page{Title: section.Label, Description: section.Description, Active: strings.TrimPrefix(section.Path, "/"), SectionPath: section.Path, Example: s.api == ""}
		var out result
		number := boundedPage(r)
		if s.api == "" {
			out.Data = append([]content(nil), section.Fixture...)
		} else {
			path := "/api/v1" + section.Path
			if section.Paginated {
				path += "?page_size=9&page=" + strconv.Itoa(number)
			}
			if _, _, err := s.fetch(r.Context(), path, &out); err != nil {
				p.Error = "Konten belum dapat dimuat. Coba kembali beberapa saat lagi."
				s.render(w, http.StatusServiceUnavailable, "news", p)
				return
			}
		}
		for _, item := range out.Data {
			if !slugPattern.MatchString(item.Slug) {
				continue
			}
			item.URL, item.Excerpt = section.Path+"/"+item.Slug, editorialSummary(item)
			item.Artwork = "berita"
			if section.Path == "/announcements" {
				item.Artwork = "pengumuman"
			}
			item.Image = contentPreviewImage(item, s.api, s.portal)
			p.Items = append(p.Items, item)
		}
		if section.Paginated {
			paginate(&p, section.Path, nil, number, out.Pagination.TotalPages)
		}
		s.render(w, http.StatusOK, "news", p)
	}
}

func editorialSummary(item content) string {
	if item.Excerpt != "" {
		return item.Excerpt
	}
	if item.Summary != "" {
		return item.Summary
	}
	runes := []rune(strings.Join(strings.Fields(item.Body), " "))
	if len(runes) > 180 {
		return string(runes[:180]) + "…"
	}
	return string(runes)
}

func (s *site) editorialDetail(section editorialSection) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		if !slugPattern.MatchString(slug) || len(slug) > 100 {
			s.render(w, http.StatusNotFound, "error", page{Title: section.Label + " tidak ditemukan"})
			return
		}
		var item content
		if s.api == "" {
			for _, sample := range section.Fixture {
				if sample.Slug == slug {
					item = sample
					break
				}
			}
		} else {
			status, location, err := s.fetch(r.Context(), "/api/v1"+section.Path+"/"+slug, &item)
			if status == http.StatusMovedPermanently || status == http.StatusPermanentRedirect {
				destination, ok := strings.CutPrefix(location, section.Path+"/")
				if ok && slugPattern.MatchString(destination) && destination != slug {
					http.Redirect(w, r, location, http.StatusPermanentRedirect)
					return
				}
			}
			if err != nil && status != http.StatusNotFound {
				s.render(w, http.StatusServiceUnavailable, "error", page{Title: section.Label + " belum dapat dimuat", Error: "Coba kembali beberapa saat lagi."})
				return
			}
		}
		if item.Title == "" {
			s.render(w, http.StatusNotFound, "error", page{Title: section.Label + " tidak ditemukan", Error: "Konten mungkin sudah ditarik atau alamatnya telah berubah."})
			return
		}
		blocks := articleBlocks(item.Body)
		item.Artwork = "berita"
		item.Image = contentPreviewImage(item, s.api, s.portal)
		switch section.Path {
		case "/knowledge":
			item.Artwork = "artikel"
		case "/announcements":
			item.Artwork = "pengumuman"
		}
		for _, block := range blocks {
			if block.Kind == "media" {
				item.Artwork = ""
				item.Image = ""
				break
			}
		}
		headings := articleHeadings(blocks)
		var passport *knowledgePassport
		if section.Path == "/knowledge" {
			passport = buildKnowledgePassport(item, blocks, headings)
		}
		canonicalPath := section.Path + "/" + slug
		if cp := strings.TrimSpace(item.SEO.CanonicalPath); strings.HasPrefix(cp, "/") && !strings.HasPrefix(cp, "//") {
			canonicalPath = cp
		}
		ogImage := ""
		if item.Image != "" {
			if strings.HasPrefix(item.Image, "/") {
				ogImage = s.portal + item.Image
			} else {
				ogImage = item.Image
			}
		} else if item.Artwork != "" {
			ogImage = s.portal + "/assets/visuals/" + item.Artwork + "-1536.webp"
		}
		var engagement *engagementState
		if section.Path == "/knowledge" && item.ID != "" {
			sess := s.currentSession(r)
			if sess != nil && s.api != "" {
				// Record persistent reading proof for Learning Path knowledge prerequisites
				_, _, _ = s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/me/recent-views/knowledge/"+url.PathEscape(item.ID), nil, nil)
			}
			engagement = s.loadEngagementState(r.Context(), sess, "knowledge", item.ID)
		}
		s.render(w, http.StatusOK, "article", page{
			Title: item.Title, Description: editorialSummary(item), Active: strings.TrimPrefix(section.Path, "/"), Example: s.api == "",
			Section: section.Label, SectionPath: section.Path,
			Canonical: s.portal + canonicalPath, OGType: "article", OGImage: ogImage,
			Article: item, Blocks: blocks, Headings: headings,
			Passport: passport, ReadMinutes: estimateReadMinutes(item.Body),
			Related: s.relatedEditorial(r.Context(), section, slug),
			Engagement: engagement,
		})
	}
}

func estimateReadMinutes(body string) int {
	words := len(strings.Fields(body))
	if words < 180 {
		return 1
	}
	return (words + 179) / 180
}

func buildKnowledgePassport(item content, blocks, headings []block) *knowledgePassport {
	if p := item.Passport; p != nil {
		kind := "Eksplisit · SOP & Panduan"
		if p.KnowledgeKind == "tacit" {
			kind = "Tacit · Praktik Baik & Pengalaman"
		}
		kip := "Informasi Publik (UU KIP)"
		switch p.KIPClassification {
		case "internal":
			kip = "Internal Instansi"
		case "restricted":
			kip = "Dikecualikan / Terbatas"
		}
		validity := "Berlaku & Terverifikasi"
		switch p.ValidityStatus {
		case "review_due":
			validity = "Jadwal Tinjau Tiba"
		case "superseded":
			validity = "Digantikan Versi Baru"
		}
		domain := strings.TrimSpace(p.SPBEDomain)
		if domain == "" {
			domain = "Manajemen Pengetahuan SPBE"
		}
		owner := strings.TrimSpace(p.OwnerOPDName)
		if owner == "" {
			owner = "Tim Kurasi & Walidata Pengetahuan"
		}
		if code := strings.TrimSpace(p.OwnerOPDCode); code != "" {
			owner = owner + " (" + code + ")"
		}
		cycleMonths := p.ReviewCycleMonths
		if cycleMonths == 0 {
			cycleMonths = 12
		}
		cycle := "Tinjau berkala · " + strconv.Itoa(cycleMonths) + " bulan"
		if due := dateLabel(p.ReviewDueAt); due != "" {
			cycle = "Tinjau sebelum " + due
		}
		takeaways := make([]string, 0, 4)
		if tldr := strings.TrimSpace(p.TLDRSummary); tldr != "" {
			takeaways = append(takeaways, tldr)
		}
		for _, pt := range p.TLDRPoints {
			if t := strings.TrimSpace(pt); t != "" {
				takeaways = append(takeaways, t)
			}
		}
		if len(takeaways) == 0 {
			if summary := strings.TrimSpace(editorialSummary(item)); summary != "" {
				takeaways = append(takeaways, summary)
			}
			for _, h := range headings {
				if len(takeaways) >= 3 {
					break
				}
				if text := strings.TrimSpace(h.Text); text != "" {
					takeaways = append(takeaways, text)
				}
			}
		}
		return &knowledgePassport{
			Kind:           kind,
			Domain:         domain,
			Owner:          owner,
			Classification: kip,
			Validity:       validity,
			ReviewCycle:    cycle,
			Takeaways:      takeaways,
		}
	}
	kind := "Eksplisit · SOP & Panduan"
	domain := "Manajemen Pengetahuan SPBE"
	owner := "Tim Kurasi & Walidata Pengetahuan"
	metaLower := strings.ToLower(item.Meta + " " + item.Title)
	switch {
	case strings.Contains(metaLower, "tacit") || strings.Contains(metaLower, "mutasi") || strings.Contains(metaLower, "serah terima"):
		kind = "Tacit · Praktik Baik & Pengalaman"
		domain = "Alih Pengetahuan Jabatan (PerBRIN 2/2024)"
	case strings.Contains(metaLower, "metadata") || strings.Contains(metaLower, "spbe") || strings.Contains(metaLower, "tata kelola"):
		kind = "Eksplisit · Standar & Tata Kelola"
		domain = "Arsitektur & Tata Kelola SPBE"
	}
	takeaways := make([]string, 0, 3)
	if summary := strings.TrimSpace(editorialSummary(item)); summary != "" {
		takeaways = append(takeaways, summary)
	}
	for _, h := range headings {
		if len(takeaways) >= 3 {
			break
		}
		if text := strings.TrimSpace(h.Text); text != "" {
			takeaways = append(takeaways, text)
		}
	}
	if len(takeaways) < 2 {
		for _, b := range blocks {
			if len(takeaways) >= 3 {
				break
			}
			if b.Kind == "paragraph" {
				snippet := strings.TrimSpace(b.Text)
				if runes := []rune(snippet); len(runes) > 130 {
					snippet = string(runes[:130]) + "…"
				}
				if snippet != "" && (len(takeaways) == 0 || snippet != takeaways[0]) {
					takeaways = append(takeaways, snippet)
				}
			}
		}
	}
	return &knowledgePassport{
		Kind:           kind,
		Domain:         domain,
		Owner:          owner,
		Classification: "Informasi Publik (UU KIP)",
		Validity:       "Berlaku & Terverifikasi",
		ReviewCycle:    "Tinjau berkala · 12 bulan",
		Takeaways:      takeaways,
	}
}

func safeMarkdownURL(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "\r\n\t\"'<>") {
		return "", false
	}
	if p := previewImage(raw); p != "" {
		return p, false
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return raw, false
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", false
	}
	return u.String(), true
}

func renderInlineMarkdown(raw string) template.HTML {
	// Escape ALL raw HTML first so no untrusted tags/attributes can ever pass through.
	s := html.EscapeString(raw)
	// Protect inline code spans first so markers inside code are not formatted.
	var codes []string
	s = markdownInlineCode.ReplaceAllStringFunc(s, func(m string) string {
		sub := markdownInlineCode.FindStringSubmatch(m)
		idx := len(codes)
		codes = append(codes, "<code>"+sub[1]+"</code>")
		return "\x00CODE" + strconv.Itoa(idx) + "\x00"
	})
	// Links [label](url) — validate against allowlisted schemes/paths.
	s = markdownInlineLink.ReplaceAllStringFunc(s, func(m string) string {
		sub := markdownInlineLink.FindStringSubmatch(m)
		label := sub[1]
		rawURL := html.UnescapeString(sub[2])
		safeURL, external := safeMarkdownURL(rawURL)
		if safeURL == "" {
			return label
		}
		if external {
			return `<a href="` + html.EscapeString(safeURL) + `" target="_blank" rel="noopener noreferrer">` + label + `</a>`
		}
		return `<a href="` + html.EscapeString(safeURL) + `">` + label + `</a>`
	})
	s = markdownInlineBold.ReplaceAllString(s, "<strong>$1</strong>")
	s = markdownInlineItalic.ReplaceAllString(s, "<em>$1</em>")
	for i, c := range codes {
		s = strings.ReplaceAll(s, "\x00CODE"+strconv.Itoa(i)+"\x00", c)
	}
	return template.HTML(s) // #nosec G203 -- input is strictly html.EscapeString-escaped first and only allowlisted tags/URLs are emitted
}

func splitTableRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = strings.TrimSpace(p)
	}
	return out
}

func articleBlocks(body string) []block {
	var blocks []block
	section := 0
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		raw := lines[i]
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "```") {
			var codeLines []string
			for i++; i < len(lines); i++ {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
					break
				}
				codeLines = append(codeLines, lines[i])
			}
			blocks = append(blocks, block{Kind: "code", Text: strings.Join(codeLines, "\n")})
			continue
		}
		if match := markdownImage.FindStringSubmatch(line); match != nil {
			if source := previewImage(match[2]); source != "" {
				blocks = append(blocks, block{Kind: "media", Text: match[1], URL: source})
				continue
			}
		}
		if line == "---" || line == "***" || line == "___" {
			blocks = append(blocks, block{Kind: "hr"})
			continue
		}
		if strings.HasPrefix(line, "#### ") {
			blocks = append(blocks, block{Kind: "h4", Text: strings.TrimSpace(strings.TrimPrefix(line, "#### "))})
			continue
		}
		if strings.HasPrefix(line, "### ") {
			blocks = append(blocks, block{Kind: "subheading", Text: strings.TrimSpace(strings.TrimPrefix(line, "### "))})
			continue
		}
		if strings.HasPrefix(line, "## ") {
			section++
			blocks = append(blocks, block{Kind: "heading", Text: strings.TrimSpace(strings.TrimPrefix(line, "## ")), ID: "bagian-" + strconv.Itoa(section)})
			continue
		}
		if strings.HasPrefix(line, "> ") || line == ">" {
			var qParts []string
			for ; i < len(lines); i++ {
				t := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(t, ">") {
					i--
					break
				}
				qParts = append(qParts, string(renderInlineMarkdown(strings.TrimSpace(strings.TrimPrefix(t, ">")))))
			}
			blocks = append(blocks, block{Kind: "quote", HTML: template.HTML(strings.Join(qParts, "<br>"))}) // #nosec G203 -- generated exclusively from renderInlineMarkdown
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			var items []string
			for ; i < len(lines); i++ {
				t := strings.TrimSpace(lines[i])
				if strings.HasPrefix(t, "- ") {
					items = append(items, "<li>"+string(renderInlineMarkdown(strings.TrimPrefix(t, "- ")))+"</li>")
				} else if strings.HasPrefix(t, "* ") {
					items = append(items, "<li>"+string(renderInlineMarkdown(strings.TrimPrefix(t, "* ")))+"</li>")
				} else {
					i--
					break
				}
			}
			blocks = append(blocks, block{Kind: "ul", HTML: template.HTML(strings.Join(items, ""))}) // #nosec G203 -- generated exclusively from renderInlineMarkdown
			continue
		}
		if markdownOrderedItem.MatchString(line) {
			var items []string
			for ; i < len(lines); i++ {
				t := strings.TrimSpace(lines[i])
				m := markdownOrderedItem.FindStringSubmatch(t)
				if m == nil {
					i--
					break
				}
				items = append(items, "<li>"+string(renderInlineMarkdown(m[1]))+"</li>")
			}
			blocks = append(blocks, block{Kind: "ol", HTML: template.HTML(strings.Join(items, ""))}) // #nosec G203 -- generated exclusively from renderInlineMarkdown
			continue
		}
		if strings.Contains(line, "|") && i+1 < len(lines) && markdownTableSep.MatchString(strings.TrimSpace(lines[i+1])) {
			headers := splitTableRow(line)
			var buf strings.Builder
			buf.WriteString("<thead><tr>")
			for _, h := range headers {
				buf.WriteString("<th>")
				buf.WriteString(string(renderInlineMarkdown(h)))
				buf.WriteString("</th>")
			}
			buf.WriteString("</tr></thead><tbody>")
			i += 2
			for ; i < len(lines); i++ {
				t := strings.TrimSpace(lines[i])
				if t == "" || !strings.Contains(t, "|") {
					i--
					break
				}
				cols := splitTableRow(t)
				buf.WriteString("<tr>")
				for _, c := range cols {
					buf.WriteString("<td>")
					buf.WriteString(string(renderInlineMarkdown(c)))
					buf.WriteString("</td>")
				}
				buf.WriteString("</tr>")
			}
			buf.WriteString("</tbody>")
			blocks = append(blocks, block{Kind: "table", HTML: template.HTML(buf.String())}) // #nosec G203 -- generated exclusively from renderInlineMarkdown
			continue
		}
		blocks = append(blocks, block{Kind: "paragraph", Text: line, HTML: renderInlineMarkdown(line)})
	}
	return blocks
}

func articleHeadings(blocks []block) []block {
	var headings []block
	for _, item := range blocks {
		if item.Kind == "heading" {
			headings = append(headings, item)
		}
	}
	return headings
}

func previewImage(value string) string {
	u, err := url.Parse(value)
	if err != nil || u.Host != "" || u.Scheme != "" || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	p := strings.Split(u.Path, "/")
	if len(p) == 6 && p[0] == "" && p[1] == "api" && p[2] == "v1" &&
		p[3] == "media" && slugPattern.MatchString(p[4]) && p[5] == "content" {
		return "/preview/media/" + p[4]
	}
	return ""
}

// contentPreviewImage resolves the real database-backed cover image for news,
// knowledge, or announcements: first SEO OG image, then featured_media_id,
// then the first embedded Markdown media image inside body.
func contentPreviewImage(item content, origins ...string) string {
	if img := bannerPreviewImage(item.SEO.Image, origins...); img != "" {
		return img
	}
	if mid := strings.TrimSpace(item.FeaturedMediaID); slugPattern.MatchString(mid) {
		return "/preview/media/" + mid
	}
	for _, line := range strings.Split(item.Body, "\n") {
		if m := markdownImage.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			if src := previewImage(m[2]); src != "" {
				return src
			}
		}
	}
	return ""
}

func (s *site) nextDestination(value string) string {
	u, err := url.Parse(value)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(value, "/") ||
		strings.HasPrefix(value, "//") || strings.ContainsAny(u.Path, "\\\r\n") {
		return ""
	}
	for _, section := range []editorialSection{newsSection, knowledgeSection, announcementsSection} {
		if slug, ok := strings.CutPrefix(u.Path, section.Path+"/"); ok && slugPattern.MatchString(slug) {
			return u.Path
		}
	}
	for _, section := range learningSections {
		if slug, ok := strings.CutPrefix(u.Path, section.Path+"/"); ok && len(slug) <= 100 && slugPattern.MatchString(slug) {
			return u.RequestURI()
		}
	}
	for _, prefix := range []string{"/media-gallery/", "/categories/", "/tags/", "/webinars/"} {
		if slug, ok := strings.CutPrefix(u.Path, prefix); ok && len(slug) <= 100 && slugPattern.MatchString(slug) {
			return u.RequestURI()
		}
	}
	switch u.Path {
	case "/", "/catalog", "/news", "/knowledge", "/announcements", "/help", "/media-gallery", "/microlearning", "/learning-paths", "/training-programs", "/webinars", "/events", "/calendar", "/categories", "/tags", "/certificates/verify", "/about", "/privacy", "/terms", "/my-learning", "/dashboard", "/profile", "/profile/transcript", "/notifications":
		return u.RequestURI()
	}
	return s.portal + u.RequestURI()
}

func (s *site) getSearch(ctx context.Context, query, category string, number, size int) (result, error) {
	var out result
	if s.api == "" {
		words := strings.Fields(strings.ToLower(query))
		for _, item := range searchFixtures {
			if category != "" && item.Type != category {
				continue
			}
			haystack := strings.ToLower(item.Title + " " + item.Snippet + " " + editorialSummary(item))
			matches := true
			for _, word := range words {
				matches = matches && strings.Contains(haystack, word)
			}
			if matches {
				out.Data = append(out.Data, item)
			}
		}
		out.Pagination.Total = len(out.Data)
		out.Pagination.TotalPages = (len(out.Data) + size - 1) / size
		start := min((number-1)*size, len(out.Data))
		out.Data = out.Data[start:min(start+size, len(out.Data))]
	} else {
		params := url.Values{"q": {query}, "page": {strconv.Itoa(number)}, "page_size": {strconv.Itoa(size)}}
		if category != "" {
			params.Set("content_type", category)
		}
		if _, _, err := s.fetch(ctx, "/api/v1/search?"+params.Encode(), &out); err != nil {
			return out, err
		}
	}
	for i := range out.Data {
		out.Data[i].URL = s.nextDestination(out.Data[i].URL)
	}
	return out, nil
}

func allowedCategory(value string) bool {
	for _, category := range categories {
		if category.Value == value {
			return true
		}
	}
	return false
}

func (s *site) search(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	category := r.URL.Query().Get("content_type")
	p := page{Title: "Cari sesuatu untuk dipelajari", Description: "Telusuri materi, pengetahuan, dan kabar dari satu tempat.", Active: "search", Query: query, Category: category, Categories: categories, Example: s.api == ""}
	switch {
	case utf8.RuneCountInString(query) > 120 || !allowedCategory(category):
		p.Error = "Gunakan kata kunci sampai 120 karakter dan pilih kategori yang tersedia."
		s.render(w, http.StatusUnprocessableEntity, "search", p)
		return
	case query == "":
		s.render(w, http.StatusOK, "search", p)
		return
	}
	number := boundedPage(r)
	out, err := s.getSearch(r.Context(), query, category, number, 12)
	if err != nil {
		p.Error = "Pencarian belum dapat dimuat. Coba kembali beberapa saat lagi."
		s.render(w, http.StatusServiceUnavailable, "search", p)
		return
	}
	p.Items, p.Total = out.Data, out.Pagination.Total
	paginate(&p, "/search", url.Values{"q": {query}, "content_type": {category}}, number, out.Pagination.TotalPages)
	s.render(w, http.StatusOK, "search", p)
}

func (s *site) suggestions(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	w.Header().Set("Content-Type", "application/json")
	if n := utf8.RuneCountInString(query); n < 2 || n > 120 {
		_ = json.NewEncoder(w).Encode([]content{})
		return
	}
	out, err := s.getSearch(r.Context(), query, "", 1, 5)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode([]content{})
		return
	}
	type suggestion struct {
		Title string `json:"title"`
		Type  string `json:"content_type"`
		URL   string `json:"url"`
	}
	matches := make([]suggestion, 0, len(out.Data))
	for _, item := range out.Data {
		if item.Title != "" && item.URL != "" {
			matches = append(matches, suggestion{Title: item.Title, Type: item.Type, URL: item.URL})
		}
	}
	_ = json.NewEncoder(w).Encode(matches)
}

var publicNavShortcuts = []adminSearchHit{
	{Title: "Beranda Teman Belajar", Subtitle: "Sorotan pelatihan, pengetahuan & pengumuman terbaru", Category: "nav", Status: "Halaman", Href: "/"},
	{Title: "Katalog Pembelajaran", Subtitle: "Pilih format belajar: Pelatihan, Singkat, Jalur & Webinar", Category: "nav", Status: "Halaman", Href: "/catalog"},
	{Title: "Pelatihan Penuh", Subtitle: "Program terstruktur dengan gelombang jadwal & kursus Moodle", Category: "nav", Status: "Halaman", Href: "/training-programs"},
	{Title: "Pembelajaran Singkat (Microlearning)", Subtitle: "Materi ringkas 5–15 menit siap praktik", Category: "nav", Status: "Halaman", Href: "/microlearning"},
	{Title: "Jalur Belajar (Learning Paths)", Subtitle: "Kompetensi bertahap dengan prasyarat & tonggak", Category: "nav", Status: "Halaman", Href: "/learning-paths"},
	{Title: "Webinar & Sesi Live", Subtitle: "Sesi daring bersama narasumber & rekaman", Category: "nav", Status: "Halaman", Href: "/webinars"},
	{Title: "Pusat Pengetahuan (KMS)", Subtitle: "Panduan, SOP & praktik baik lintas unit kerja", Category: "nav", Status: "Halaman", Href: "/knowledge"},
	{Title: "Berita Resmi", Subtitle: "Kabar terbaru seputar pengembangan kompetensi", Category: "nav", Status: "Halaman", Href: "/news"},
	{Title: "Pengumuman Operasional", Subtitle: "Informasi jadwal & pemberitahuan resmi", Category: "nav", Status: "Halaman", Href: "/announcements"},
	{Title: "Galeri Media", Subtitle: "Dokumentasi foto & video pembelajaran", Category: "nav", Status: "Halaman", Href: "/media-gallery"},
	{Title: "Kategori & Tag Topik", Subtitle: "Jelajahi materi berdasarkan taksonomi topik", Category: "nav", Status: "Halaman", Href: "/categories"},
	{Title: "Verifikasi Sertifikat", Subtitle: "Cek keaslian kode sertifikat resmi Teman Belajar", Category: "nav", Status: "Layanan", Href: "/certificates/verify"},
	{Title: "Pusat Bantuan & FAQ", Subtitle: "Jawaban pertanyaan umum & panduan penggunaan", Category: "nav", Status: "Layanan", Href: "/help"},
	{Title: "Koleksi Saya (My Learning)", Subtitle: "Lanjutkan kursus Moodle, bookmark & riwayat baca", Category: "nav", Status: "Akun", Href: "/my-learning"},
	{Title: "Transkrip & Sertifikat Saya", Subtitle: "Rekap nilai, kelulusan & unduh sertifikat", Category: "nav", Status: "Akun", Href: "/profile/transcript"},
	{Title: "Tentang Teman Belajar", Subtitle: "Visi, arsitektur & tata kelola layanan", Category: "nav", Status: "Info", Href: "/about"},
}

func mapPublicSearchCategory(rawType string) string {
	switch strings.ToLower(strings.TrimSpace(rawType)) {
	case "course", "training_program", "microlearning", "learning_path", "webinar":
		return "learning"
	case "knowledge":
		return "knowledge"
	case "news", "announcement":
		return "news"
	case "faq", "media", "media_collection":
		return "media"
	default:
		return "learning"
	}
}

func (s *site) publicGlobalSearchAPI(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tab := strings.TrimSpace(r.URL.Query().Get("tab"))
	if tab == "" {
		tab = "all"
	}
	needle := strings.ToLower(q)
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

	var hits []adminSearchHit
	seen := make(map[string]struct{})
	addHit := func(h adminSearchHit) {
		if h.Title == "" || h.Href == "" {
			return
		}
		if tab != "all" && h.Category != tab {
			return
		}
		key := h.Href + "|" + strings.ToLower(h.Title)
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		hits = append(hits, h)
	}

	// 1. Live Meilisearch / Portal Search when query is provided
	if q != "" && utf8.RuneCountInString(q) <= 120 && s.api != "" {
		if out, err := s.getSearch(r.Context(), q, "", 1, 20); err == nil {
			for _, item := range out.Data {
				cat := mapPublicSearchCategory(item.Type)
				addHit(adminSearchHit{
					Title:    item.Title,
					Subtitle: firstNonEmpty(item.Snippet, item.Excerpt, item.Summary, item.URL),
					Category: cat,
					Status:   typeLabel(item.Type),
					Href:     item.URL,
				})
			}
		}
	}

	// 2. Live public catalogs (also powers instant discovery when q == "" or browsing category tabs)
	if s.api != "" {
		type pubSrc struct {
			cat, label, apiPath, hrefPrefix string
		}
		sources := []pubSrc{
			{"learning", "Pelatihan", "/api/v1/training-programs?page=1&page_size=8", "/training-programs/"},
			{"learning", "Jalur Belajar", "/api/v1/learning-paths?page=1&page_size=8", "/learning-paths/"},
			{"learning", "Singkat", "/api/v1/microlearning?page=1&page_size=8", "/microlearning/"},
			{"knowledge", "Pengetahuan", "/api/v1/knowledge?page=1&page_size=8", "/knowledge/"},
			{"news", "Berita", "/api/v1/news?page=1&page_size=8", "/news/"},
			{"news", "Pengumuman", "/api/v1/announcements", "/announcements/"},
			{"media", "Galeri Media", "/api/v1/media-collections?page=1&page_size=8", "/media-gallery/"},
		}
		for _, src := range sources {
			if tab != "all" && tab != src.cat {
				continue
			}
			var raw struct {
				Data []map[string]any `json:"data"`
			}
			if st, _, err := s.fetch(r.Context(), src.apiPath, &raw); err != nil || st >= 400 {
				continue
			}
			for _, m := range raw.Data {
				title := firstNonEmpty(strField(m, "title"), strField(m, "name"))
				slug := strField(m, "slug")
				sub := firstNonEmpty(strField(m, "summary"), strField(m, "excerpt"), strField(m, "description"), slug)
				if title == "" {
					if ver, ok := m["version"].(map[string]any); ok {
						title = strField(ver, "title")
						sub = firstNonEmpty(strField(ver, "summary"), slug)
					}
				}
				if title == "" || slug == "" || !match(title, sub, slug) {
					continue
				}
				addHit(adminSearchHit{
					Title:    title,
					Subtitle: sub,
					Category: src.cat,
					Status:   src.label,
					Href:     src.hrefPrefix + slug,
				})
				if len(hits) >= 30 {
					break
				}
			}
		}
		if (tab == "all" || tab == "media") && len(hits) < 30 {
			faqPath := "/api/v1/faqs"
			if q != "" {
				faqPath += "?q=" + url.QueryEscape(q)
			}
			var faqRes struct {
				Data []struct {
					Category struct {
						Name string `json:"name"`
					} `json:"category"`
					Items []struct {
						Question string `json:"question"`
						Answer   string `json:"answer"`
					} `json:"items"`
				} `json:"data"`
			}
			if st, _, err := s.fetch(r.Context(), faqPath, &faqRes); err == nil && st == http.StatusOK {
				for _, g := range faqRes.Data {
					for _, it := range g.Items {
						if !match(it.Question, it.Answer, g.Category.Name) {
							continue
						}
						addHit(adminSearchHit{
							Title:    it.Question,
							Subtitle: firstNonEmpty(g.Category.Name, "Pusat Bantuan & FAQ"),
							Category: "media",
							Status:   "FAQ",
							Href:     "/help?q=" + url.QueryEscape(it.Question),
						})
					}
				}
			}
		}
	} else {
		// Fixture / preview fallback
		for _, k := range knowledgeFixtures {
			if match(k.Title, k.Summary, k.Slug) {
				addHit(adminSearchHit{Title: k.Title, Subtitle: k.Summary, Category: "knowledge", Status: "Pengetahuan", Href: "/knowledge/" + k.Slug})
			}
		}
		for _, n := range newsFixtures {
			if match(n.Title, n.Excerpt, n.Slug) {
				addHit(adminSearchHit{Title: n.Title, Subtitle: n.Excerpt, Category: "news", Status: "Berita", Href: "/news/" + n.Slug})
			}
		}
		for _, a := range announcementFixtures {
			if match(a.Title, a.Summary, a.Slug) {
				addHit(adminSearchHit{Title: a.Title, Subtitle: a.Summary, Category: "news", Status: "Pengumuman", Href: "/announcements/" + a.Slug})
			}
		}
		for _, sec := range learningSections {
			for _, it := range sec.Fixtures {
				if match(it.Title, it.Summary, it.Slug) {
					addHit(adminSearchHit{Title: it.Title, Subtitle: it.Summary, Category: "learning", Status: sec.Title, Href: sec.Path + "/" + it.Slug})
				}
			}
		}
	}

	// 3. Public Navigation & Services index
	if tab == "all" || tab == "nav" {
		for _, nav := range publicNavShortcuts {
			if match(nav.Title, nav.Subtitle) {
				addHit(nav)
			}
		}
	}

	if len(hits) > 36 {
		hits = hits[:36]
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"query": q, "tab": tab, "results": hits})
}

func (s *site) publicTelemetryProxy(w http.ResponseWriter, r *http.Request) {
	if s.api == "" || s.auth.AdminMode {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 16<<10))
	if err != nil || len(body) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.api+"/api/v1/analytics/events", bytes.NewReader(body))
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if ua := r.Header.Get("User-Agent"); ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	if ck, err := r.Cookie("analytics_visitor_id"); err == nil && ck.Value != "" {
		req.AddCookie(ck)
	}
	res, err := s.client.Do(req)
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	defer res.Body.Close()
	for _, ck := range res.Cookies() {
		if ck.Name == "analytics_visitor_id" {
			http.SetCookie(w, ck)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func sniffSafePublicMediaMIME(head []byte, upstreamCT string) string {
	detected := http.DetectContentType(head)
	switch detected {
	case "image/jpeg", "image/png", "image/webp", "image/gif", "application/pdf", "video/mp4", "video/webm":
		return detected
	}
	if len(head) >= 5 && bytes.HasPrefix(head, []byte("%PDF-")) {
		return "application/pdf"
	}
	if len(head) >= 12 && bytes.Equal(head[4:8], []byte("ftyp")) {
		return "video/mp4"
	}
	if len(head) >= 4 && bytes.Equal(head[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}) {
		return "video/webm"
	}
	if len(head) >= 4 && bytes.Equal(head[:4], []byte("OggS")) {
		return "video/ogg"
	}
	ct := strings.ToLower(strings.TrimSpace(strings.Split(upstreamCT, ";")[0]))
	switch ct {
	case "video/mp4", "video/webm", "video/ogg":
		return ct
	}
	return ""
}

func (s *site) media(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if s.api == "" || !slugPattern.MatchString(id) || len(id) > 100 {
		http.NotFound(w, r)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.api+"/api/v1/media/"+id+"/content", nil)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if rng := strings.TrimSpace(r.Header.Get("Range")); rng != "" {
		req.Header.Set("Range", rng)
	}
	res, err := s.client.Do(req)
	if err != nil {
		http.Error(w, "Media belum tersedia", http.StatusServiceUnavailable)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusPartialContent {
		http.NotFound(w, r)
		return
	}
	head := make([]byte, 512)
	n, readErr := io.ReadFull(res.Body, head)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		http.Error(w, "Media gagal dibaca", http.StatusBadGateway)
		return
	}
	head = head[:n]
	mime := sniffSafePublicMediaMIME(head, res.Header.Get("Content-Type"))
	if mime == "" {
		http.Error(w, "Format media belum didukung untuk pratinjau", http.StatusUnsupportedMediaType)
		return
	}
	maxBytes := int64(15 << 20)
	if mime == "application/pdf" {
		maxBytes = 25 << 20
	} else if strings.HasPrefix(mime, "video/") {
		maxBytes = 64 << 20
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if disp := res.Header.Get("Content-Disposition"); disp != "" {
		w.Header().Set("Content-Disposition", disp)
	}
	for _, hdr := range []string{"Accept-Ranges", "Content-Range", "Content-Length", "ETag"} {
		if v := res.Header.Get(hdr); v != "" {
			w.Header().Set(hdr, v)
		}
	}
	w.WriteHeader(res.StatusCode)
	_, _ = w.Write(head)
	if remaining := maxBytes - int64(len(head)); remaining > 0 {
		_, _ = io.Copy(w, io.LimitReader(res.Body, remaining))
	}
}
