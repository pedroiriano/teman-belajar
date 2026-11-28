package nativeui

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func slugifyTitle(title string) string {
	s := strings.ToLower(strings.TrimSpace(title))
	s = nonSlugChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "item-" + randomToken(3)
	}
	if len(s) > 80 {
		s = strings.Trim(s[:80], "-")
	}
	return s
}

type adminKnowledgeItem struct {
	ID          string       `json:"id"`
	Slug        string       `json:"slug"`
	Title       string       `json:"title"`
	Summary     string       `json:"summary"`
	Body        string       `json:"body"`
	Status      string       `json:"status"`
	RevisionNo  int          `json:"current_revision_no"`
	UpdatedAt   string       `json:"updated_at"`
	Passport    *apiPassport `json:"passport,omitempty"`
	Hierarchy   *struct {
		NodeID string `json:"node_id"`
	} `json:"hierarchy,omitempty"`
}

type adminKnowledgeRevisionRow struct {
	ID         string `json:"id"`
	RevisionNo int    `json:"revision_no"`
	CreatedBy  string `json:"created_by"`
	CreatedAt  string `json:"created_at"`
}

type adminComplianceLogRow struct {
	ID                string          `json:"id"`
	RevisionNo        int             `json:"revision_no"`
	KIPClassification string          `json:"kip_classification"`
	FindingsCount     int             `json:"findings_count"`
	BlockingCount     int             `json:"blocking_count"`
	Findings          []shieldFinding `json:"findings"`
	Decision          string          `json:"decision"`
	ActorUserID       string          `json:"actor_user_id"`
	Status            string          `json:"status"`
	HighCount         int             `json:"high_count"`
	MedCount          int             `json:"medium_count"`
	CheckedAt         string          `json:"checked_at"`
	DecisionLabel     string          `json:"-"`
	Tone              string          `json:"-"`
}

type shieldFinding struct {
	RuleCode   string `json:"rule_code"`
	Category   string `json:"category"`
	Severity   string `json:"severity"`
	Field      string `json:"field"`
	MaskedHit  string `json:"masked_excerpt"`
	Suggestion string `json:"suggestion"`
}

type shieldScanView struct {
	Scanned  bool
	Status   string `json:"status"`
	Blocked  bool   `json:"blocked"`
	HighCnt  int    `json:"high_count"`
	MedCnt   int    `json:"medium_count"`
	Findings []shieldFinding `json:"findings"`
}

type adminKnowledgeData struct {
	Items          []adminKnowledgeItem
	Detail         *adminKnowledgeItem
	Revisions      []adminKnowledgeRevisionRow
	ComplianceLogs []adminComplianceLogRow
	HierarchyNodes []adminHierarchyFlatRow
	PrimaryNodeID  string
	Scan           *shieldScanView
	Error          string
}

type adminGenericRow struct {
	ID              string
	Slug            string
	Title           string
	Subtitle        string
	Body            string
	Status          string
	StatusText      string
	Active          bool
	Featured        bool
	UpdatedAt       string
	StartAt         string
	EndAt           string
	Extra           string
	CategoryID      string
	CategoryName    string
	ImageURL        string
	CTALabel        string
	CTAHref         string
	Align           string
	SortOrder       int
	UsageCount      int
	Domain          string
	SEOTitle        string
	MetaDescription string
	Version         int64
	MimeType        string
	MediaKind       string
	AltText         string
	Caption         string
	ThumbURL        string
	KindLabel       string
	ItemCount       int
	TaxKind         string
}

type adminEditorialData struct {
	Kind            string // "news", "announcements", "faqs", "banners", "taxonomy", "media_gallery", "media"
	CreatePath      string
	ModuleKey       string
	FAQCategories   []option
	FAQCategoryRows []adminGenericRow
	Rows            []adminGenericRow
	Error           string
}

func parsePositiveInt(raw string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 1 {
		return def
	}
	return n
}

func adminServerPager(basePath string, pageNum, got, pageSize int) (string, string) {
	var prev, next string
	if pageNum > 1 {
		prev = fmt.Sprintf("%s?page=%d", basePath, pageNum-1)
	}
	if got >= pageSize {
		next = fmt.Sprintf("%s?page=%d", basePath, pageNum+1)
	}
	return prev, next
}

func adminWithPageQuery(apiPath string, pageNum int) string {
	if pageNum <= 1 {
		return apiPath
	}
	if strings.Contains(apiPath, "page=1") {
		return strings.Replace(apiPath, "page=1", fmt.Sprintf("page=%d", pageNum), 1)
	}
	sep := "?"
	if strings.Contains(apiPath, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%spage=%d", apiPath, sep, pageNum)
}

func (s *site) adminKnowledgeList(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	pageNum := parsePositiveInt(r.URL.Query().Get("page"), 1)
	const pageSize = 50
	kd := &adminKnowledgeData{}
	if s.api != "" && sess != nil {
		var res struct {
			Data []adminKnowledgeItem `json:"data"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/admin/knowledge?page=%d&page_size=%d", pageNum, pageSize), nil, &res); err != nil {
			kd.Error = fallbackMsg(msg, "Daftar artikel pengetahuan belum dapat dimuat.")
		} else {
			kd.Items = res.Data
		}
	} else {
		for i, k := range knowledgeFixtures {
			kd.Items = append(kd.Items, adminKnowledgeItem{
				ID: "fixture-" + strconv.Itoa(i+1), Slug: k.Slug, Title: k.Title, Summary: k.Summary, Status: "published", UpdatedAt: k.PublishedAt,
			})
		}
	}
	prev, next := adminServerPager("/admin/knowledge", pageNum, len(kd.Items), pageSize)
	s.render(w, http.StatusOK, "admin_knowledge", page{
		Title: "Pusat Pengetahuan (Wizard 3-Langkah & Paspor)", Description: "Kelola panduan kerja, Paspor Pengetahuan (PerBRIN 2/2024 & UU KIP), dan pemindai KIP/PDP pra-terbit.",
		Active: "knowledge", IsAdmin: true, Example: s.api == "", AdminKnowledge: kd, Previous: prev, Next: next,
	})
}

func (s *site) adminKnowledgeCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	title := strings.TrimSpace(r.PostFormValue("title"))
	slug := strings.TrimSpace(r.PostFormValue("slug"))
	if slug == "" {
		slug = slugifyTitle(title)
	}
	summary := strings.TrimSpace(r.PostFormValue("summary"))
	body := strings.TrimSpace(r.PostFormValue("body"))
	if title == "" || body == "" {
		s.setFlash(w, "error", "Judul dan isi panduan wajib diisi.")
		http.Redirect(w, r, "/admin/knowledge", http.StatusSeeOther)
		return
	}
	payload := map[string]any{
		"title": title, "slug": slug, "body": body,
	}
	if summary != "" {
		payload["summary"] = summary
	}
	var created adminKnowledgeItem
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/knowledge", payload, &created); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal membuat draf artikel pengetahuan."))
		http.Redirect(w, r, "/admin/knowledge", http.StatusSeeOther)
		return
	}
	// Save optional Step-2 Knowledge Passport immediately if provided
	if created.ID != "" {
		kind := strings.TrimSpace(r.PostFormValue("knowledge_kind"))
		if kind == "" {
			kind = "explicit"
		}
		kip := strings.TrimSpace(r.PostFormValue("kip_classification"))
		if kip == "" {
			kip = "public"
		}
		cycle, _ := strconv.Atoi(r.PostFormValue("review_cycle_months"))
		if cycle <= 0 {
			cycle = 12
		}
		var tldrPoints []string
		for _, ln := range strings.Split(r.PostFormValue("tldr_points"), "\n") {
			if t := strings.TrimSpace(ln); t != "" {
				tldrPoints = append(tldrPoints, t)
			}
		}
		passportPayload := map[string]any{
			"knowledge_kind":      kind,
			"spbe_domain":         strings.TrimSpace(r.PostFormValue("spbe_domain")),
			"owner_opd_code":      strings.TrimSpace(r.PostFormValue("owner_opd_code")),
			"owner_opd_name":      strings.TrimSpace(r.PostFormValue("owner_opd_name")),
			"kip_classification":  kip,
			"review_cycle_months": cycle,
			"tldr_summary":        strings.TrimSpace(r.PostFormValue("tldr_summary")),
			"tldr_points":         tldrPoints,
		}
		_, _, _ = s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/admin/knowledge/"+url.PathEscape(created.ID)+"/passport", passportPayload, nil)
		s.attachFeaturedMedia(r, sess, "knowledge", created.ID, r.PostFormValue("featured_media_id"))
		s.setFlash(w, "success", "Draf artikel & Paspor Pengetahuan berhasil dibuat. Lanjutkan ke pemindaian KIP/PDP atau peninjauan.")
		http.Redirect(w, r, "/admin/knowledge/"+created.ID, http.StatusSeeOther)
		return
	}
	s.setFlash(w, "success", "Draf artikel pengetahuan berhasil dibuat.")
	http.Redirect(w, r, "/admin/knowledge", http.StatusSeeOther)
}

func (s *site) loadAdminKnowledgeDetail(r *http.Request, sess *authSession, id string) *adminKnowledgeData {
	kd := &adminKnowledgeData{}
	if s.api != "" && sess != nil {
		var art adminKnowledgeItem
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/knowledge/"+url.PathEscape(id), nil, &art); err != nil {
			kd.Error = fallbackMsg(msg, "Detail artikel pengetahuan tidak ditemukan.")
		} else {
			kd.Detail = &art
			if art.Hierarchy != nil {
				kd.PrimaryNodeID = art.Hierarchy.NodeID
			}
			var revRes struct {
				Data []adminKnowledgeRevisionRow `json:"data"`
			}
			if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/knowledge/"+url.PathEscape(id)+"/revisions", nil, &revRes); err == nil {
				kd.Revisions = revRes.Data
				for _, rv := range revRes.Data {
					if rv.RevisionNo > kd.Detail.RevisionNo {
						kd.Detail.RevisionNo = rv.RevisionNo
					}
				}
			}
			var logRes struct {
				Data []adminComplianceLogRow `json:"data"`
			}
			if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/knowledge/"+url.PathEscape(id)+"/compliance-logs", nil, &logRes); err == nil {
				for i := range logRes.Data {
					row := &logRes.Data[i]
					dec := strings.ToLower(strings.TrimSpace(firstNonEmpty(row.Decision, row.Status)))
					if row.BlockingCount == 0 && row.HighCount > 0 {
						row.BlockingCount = row.HighCount
					}
					if row.FindingsCount == 0 && (row.HighCount > 0 || row.MedCount > 0) {
						row.FindingsCount = row.HighCount + row.MedCount
					}
					if row.KIPClassification == "" {
						row.KIPClassification = "public"
					}
					switch {
					case dec == "blocked" || dec == "fail" || dec == "failed" || row.BlockingCount > 0:
						row.DecisionLabel = "Diblokir (Risiko Tinggi)"
						row.Tone = "breached"
					case dec == "warning" || dec == "warn" || row.FindingsCount > 0:
						row.DecisionLabel = "Peringatan"
						row.Tone = "warning"
					default:
						row.DecisionLabel = "Lolos KIP/PDP"
						row.Tone = "ok"
					}
				}
				kd.ComplianceLogs = logRes.Data
			}
			var treeRes struct {
				Data []adminHierarchyNode `json:"data"`
			}
			if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/knowledge-hierarchy/nodes?include_archived=false", nil, &treeRes); err == nil {
				flattenHierarchyNodes(treeRes.Data, &kd.HierarchyNodes)
			}
		}
	}
	return kd
}

func (s *site) adminKnowledgeDetail(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	id := r.PathValue("id")
	var kd *adminKnowledgeData
	if s.api != "" && sess != nil {
		kd = s.loadAdminKnowledgeDetail(r, sess, id)
	} else {
		kd = &adminKnowledgeData{}
		for i, k := range knowledgeFixtures {
			if id == "fixture-"+strconv.Itoa(i+1) || id == k.Slug {
				kd.Detail = &adminKnowledgeItem{
					ID: "fixture-" + strconv.Itoa(i+1), Slug: k.Slug, Title: k.Title, Summary: k.Summary, Body: k.Body, Status: "published", RevisionNo: 1, UpdatedAt: k.PublishedAt,
					Passport: &apiPassport{
						KnowledgeKind: "explicit", SPBEDomain: "Layanan Pembelajaran & KMS", OwnerOPDCode: "PUSDIKLAT", OwnerOPDName: "Pusat Pengembangan Kompetensi",
						KIPClassification: "public", ValidityStatus: "active", ReviewCycleMonths: 12, TLDRSummary: k.Summary,
					},
				}
				break
			}
		}
		if kd.Detail == nil {
			for _, q := range queueFixtures {
				if id == q.ID {
					sample := knowledgeFixtures[0]
					kd.Detail = &adminKnowledgeItem{
						ID: q.ID, Slug: sample.Slug, Title: q.Title, Summary: sample.Summary, Body: sample.Body, Status: "in_review", RevisionNo: 1, UpdatedAt: q.Date,
						Passport: &apiPassport{
							KnowledgeKind: "explicit", SPBEDomain: "Layanan Pembelajaran & KMS", OwnerOPDCode: "PUSDIKLAT", OwnerOPDName: "Pusat Pengembangan Kompetensi",
							KIPClassification: "public", ValidityStatus: "active", ReviewCycleMonths: 12, TLDRSummary: sample.Summary,
						},
					}
					break
				}
			}
		}
	}
	if kd.Detail == nil {
		s.render(w, http.StatusNotFound, "error", page{Title: "Artikel pengetahuan tidak ditemukan", IsAdmin: true, Error: kd.Error})
		return
	}
	s.render(w, http.StatusOK, "admin_knowledge_detail", page{
		Title: kd.Detail.Title, Description: "Kelola Paspor Pengetahuan, pindai kepatuhan KIP/PDP (UU 27/2022), dan alur publikasi.",
		Active: "knowledge", IsAdmin: true, AdminKnowledge: kd,
	})
}

func (s *site) adminKnowledgePassport(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	cycle, _ := strconv.Atoi(r.PostFormValue("review_cycle_months"))
	if cycle <= 0 {
		cycle = 12
	}
	var points []string
	for _, ln := range strings.Split(r.PostFormValue("tldr_points"), "\n") {
		if t := strings.TrimSpace(ln); t != "" {
			points = append(points, t)
		}
	}
	payload := map[string]any{
		"knowledge_kind":      strings.TrimSpace(r.PostFormValue("knowledge_kind")),
		"spbe_domain":         strings.TrimSpace(r.PostFormValue("spbe_domain")),
		"owner_opd_code":      strings.TrimSpace(r.PostFormValue("owner_opd_code")),
		"owner_opd_name":      strings.TrimSpace(r.PostFormValue("owner_opd_name")),
		"kip_classification":  strings.TrimSpace(r.PostFormValue("kip_classification")),
		"review_cycle_months": cycle,
		"tldr_summary":        strings.TrimSpace(r.PostFormValue("tldr_summary")),
		"tldr_points":         points,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/admin/knowledge/"+url.PathEscape(id)+"/passport", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui Paspor Pengetahuan."))
	} else {
		s.setFlash(w, "success", "Paspor Pengetahuan berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/knowledge/"+id, http.StatusSeeOther)
}

func (s *site) adminKnowledgeScan(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	var art adminKnowledgeItem
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/knowledge/"+url.PathEscape(id), nil, &art); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memuat artikel untuk pemindaian."))
		http.Redirect(w, r, "/admin/knowledge/"+id, http.StatusSeeOther)
		return
	}
	kip := "public"
	tldr := ""
	if art.Passport != nil {
		if art.Passport.KIPClassification != "" {
			kip = art.Passport.KIPClassification
		}
		tldr = art.Passport.TLDRSummary
	}
	scanPayload := map[string]string{
		"title": art.Title, "summary": art.Summary, "tldr_summary": tldr, "body": art.Body, "kip_classification": kip,
	}
	var scanRes shieldScanView
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/knowledge/compliance-scan", scanPayload, &scanRes); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Pemindaian KIP/PDP gagal dijalankan."))
		http.Redirect(w, r, "/admin/knowledge/"+id, http.StatusSeeOther)
		return
	}
	scanRes.Scanned = true
	kd := s.loadAdminKnowledgeDetail(r, sess, id)
	if kd.Detail == nil {
		kd.Detail = &art
	}
	kd.Scan = &scanRes
	s.render(w, http.StatusOK, "admin_knowledge_detail", page{
		Title: art.Title, Description: "Hasil pemindaian KIP & PDP Pre-Publish Shield (UU 27/2022).",
		Active: "knowledge", IsAdmin: true,
		AdminKnowledge: kd,
	})
}

func (s *site) adminKnowledgeTransition(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	status := strings.TrimSpace(r.PostFormValue("status"))
	next := safeLocalRedirect(r.PostFormValue("next"), "/admin/knowledge/"+id)
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/knowledge/"+url.PathEscape(id)+"/transition", map[string]string{"status": status}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Transisi status artikel ditolak."))
	} else {
		s.setFlash(w, "success", "Status artikel diperbarui menjadi "+adminStatusLabel(status)+".")
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *site) adminEditorialList(kind, title, description, apiPath, createPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, handled := s.requireAdmin(w, r)
		if handled {
			return
		}
		moduleKey := kind
		if kind == "media_gallery" {
			moduleKey = "media_collections"
		}
		ed := &adminEditorialData{Kind: kind, CreatePath: createPath, ModuleKey: moduleKey}
		parseRows := func(list []map[string]any, taxKind string) {
			for _, m := range list {
				row := adminGenericRow{
					ID:              idString(m["id"]),
					Slug:            strField(m, "slug"),
					Title:           firstNonEmpty(strField(m, "title"), strField(m, "question"), strField(m, "name"), strField(m, "display_filename")),
					Subtitle:        firstNonEmpty(strField(m, "excerpt"), strField(m, "summary"), strField(m, "description"), strField(m, "answer"), strField(m, "detected_mime_type"), strField(m, "mime_type")),
					Body:            firstNonEmpty(strField(m, "body"), strField(m, "answer"), strField(m, "description"), strField(m, "summary")),
					Status:          strField(m, "status"),
					UpdatedAt:       firstNonEmpty(strField(m, "updated_at"), strField(m, "created_at")),
					StartAt:         strField(m, "start_at"),
					EndAt:           strField(m, "end_at"),
					Extra:           firstNonEmpty(strField(m, "kind"), strField(m, "category_name"), strField(m, "cta_href"), taxKind),
					CategoryID:      strField(m, "category_id"),
					CategoryName:    strField(m, "category_name"),
					ImageURL:        strField(m, "image_url"),
					CTALabel:        strField(m, "cta_label"),
					CTAHref:         strField(m, "cta_href"),
					Align:           firstNonEmpty(strField(m, "align"), "left"),
					SortOrder:       intField(m, "sort_order"),
					UsageCount:      intField(m, "usage_count"),
					Domain:          strField(m, "domain"),
					SEOTitle:        strField(m, "seo_title"),
					MetaDescription: firstNonEmpty(strField(m, "meta_description"), strField(m, "seo_description")),
					Version:         int64(intField(m, "version")),
					MimeType:        firstNonEmpty(strField(m, "detected_mime_type"), strField(m, "mime_type")),
					AltText:         strField(m, "alt_text"),
					Caption:         strField(m, "caption"),
					TaxKind:         taxKind,
				}
				if b, ok := m["featured"].(bool); ok {
					row.Featured = b
				}
				if kind == "media" && row.ID != "" && (strings.HasPrefix(row.MimeType, "image/") || row.MimeType == "") {
					row.ThumbURL = "/admin/media/" + row.ID + "/content"
				}
				if kind == "banners" && row.ImageURL != "" {
					row.ThumbURL = adminMediaThumbURL(row.ImageURL, s.api, s.portal)
				}
				if kind == "media_gallery" {
					switch strings.ToLower(strings.TrimSpace(row.Extra)) {
					case "video_hub", "video":
						row.KindLabel = "Hub Video"
					default:
						row.KindLabel = "Galeri Foto"
					}
					row.ItemCount = intField(m, "item_count")
					coverID := firstNonEmpty(strField(m, "cover_media_id"), strField(m, "featured_media_id"))
					if coverID == "" {
						if items, ok := m["items"].([]any); ok {
							if row.ItemCount == 0 {
								row.ItemCount = len(items)
							}
							for _, rawIt := range items {
								if itMap, ok := rawIt.(map[string]any); ok {
									if mid := strField(itMap, "media_id"); mid != "" {
										coverID = mid
										break
									}
								}
							}
						}
					}
					if coverID != "" {
						row.ThumbURL = "/admin/media/" + coverID + "/content"
					} else if row.ImageURL != "" {
						row.ThumbURL = adminMediaThumbURL(row.ImageURL, s.api, s.portal)
					}
				}
				if b, ok := m["is_active"].(bool); ok {
					row.Active = b
					if b {
						row.StatusText = "Aktif"
					} else {
						row.StatusText = "Nonaktif"
					}
				} else {
					row.StatusText = adminStatusLabel(row.Status)
				}
				if kind == "media" {
					mt := strings.ToLower(strings.TrimSpace(row.MimeType))
					switch {
					case strings.HasPrefix(mt, "image/"):
						row.MediaKind = "image"
					case mt == "application/pdf" || strings.Contains(mt, "document") || strings.Contains(mt, "msword") || strings.Contains(mt, "spreadsheet"):
						row.MediaKind = "pdf"
					case strings.HasPrefix(mt, "video/"):
						row.MediaKind = "video"
					default:
						row.MediaKind = "other"
					}
				}
				ed.Rows = append(ed.Rows, row)
			}
		}
		pageNum := parsePositiveInt(r.URL.Query().Get("page"), 1)
		const pageSize = 50
		if s.api != "" && sess != nil {
			if kind == "faqs" {
				var cats struct {
					Data []struct {
						ID          string `json:"id"`
						Name        string `json:"name"`
						Slug        string `json:"slug"`
						Description string `json:"description"`
						SortOrder   int    `json:"sort_order"`
						Status      string `json:"status"`
					} `json:"data"`
				}
				if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/faqs/categories", nil, &cats); err == nil {
					for _, c := range cats.Data {
						ed.FAQCategories = append(ed.FAQCategories, option{Value: c.ID, Label: c.Name})
						ed.FAQCategoryRows = append(ed.FAQCategoryRows, adminGenericRow{
							ID: c.ID, Title: c.Name, Slug: c.Slug, Subtitle: c.Description, SortOrder: c.SortOrder, Status: c.Status, StatusText: adminStatusLabel(firstNonEmpty(c.Status, "active")),
						})
					}
				}
			}
			var res struct {
				Data []map[string]any `json:"data"`
			}
			if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, adminWithPageQuery(apiPath, pageNum), nil, &res); err != nil {
				ed.Error = fallbackMsg(msg, "Daftar data belum dapat dimuat dari Portal API.")
			} else {
				defaultTax := ""
				if kind == "taxonomy" {
					defaultTax = "categories"
				}
				parseRows(res.Data, defaultTax)
			}
			if kind == "taxonomy" {
				var tagsRes struct {
					Data []map[string]any `json:"data"`
				}
				if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/admin/taxonomy/tags?page=%d&page_size=50", pageNum), nil, &tagsRes); err == nil {
					parseRows(tagsRes.Data, "tags")
				}
			}
		}
		prev, next := adminServerPager(r.URL.Path, pageNum, len(ed.Rows), pageSize)
		s.render(w, http.StatusOK, "admin_editorial_list", page{
			Title: title, Description: description, Active: kind, IsAdmin: true, Example: s.api == "", AdminEditorial: ed, Previous: prev, Next: next,
		})
	}
}

func (s *site) adminNewsCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	title := strings.TrimSpace(r.PostFormValue("title"))
	slug := strings.TrimSpace(r.PostFormValue("slug"))
	if slug == "" {
		slug = slugifyTitle(title)
	}
	payload := map[string]string{
		"title": title, "slug": slug,
		"excerpt": strings.TrimSpace(r.PostFormValue("excerpt")),
		"body":    strings.TrimSpace(r.PostFormValue("body")),
	}
	var created struct {
		ID string `json:"id"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/news", payload, &created); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal membuat draf berita."))
	} else {
		s.attachFeaturedMedia(r, sess, "news", created.ID, r.PostFormValue("featured_media_id"))
		s.setFlash(w, "success", "Draf berita berhasil disimpan.")
	}
	http.Redirect(w, r, "/admin/news", http.StatusSeeOther)
}

func (s *site) adminAnnouncementCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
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
		payload["start_at"] = t.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	if t := parseOptionalLocalDateTime(r.PostFormValue("end_at")); t != nil {
		payload["end_at"] = t.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	var created struct {
		ID string `json:"id"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/announcements", payload, &created); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal membuat draf pengumuman."))
	} else {
		s.attachFeaturedMedia(r, sess, "announcement", created.ID, r.PostFormValue("featured_media_id"))
		s.setFlash(w, "success", "Draf pengumuman berhasil disimpan.")
	}
	http.Redirect(w, r, "/admin/announcements", http.StatusSeeOther)
}

func (s *site) adminSimpleTransition(apiPrefix, redirectPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		id := r.PathValue("id")
		status := strings.TrimSpace(r.PostFormValue("status"))
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, apiPrefix+"/"+url.PathEscape(id)+"/transition", map[string]string{"status": status}, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengubah status konten."))
		} else {
			s.setFlash(w, "success", "Status berhasil diperbarui menjadi "+adminStatusLabel(status)+".")
		}
		http.Redirect(w, r, redirectPath, http.StatusSeeOther)
	}
}

func (s *site) adminBannerToggle(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/banners/"+url.PathEscape(id)+"/toggle-active", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengubah status aktif banner."))
	} else {
		s.setFlash(w, "success", "Status tayang banner berhasil diubah.")
	}
	http.Redirect(w, r, "/admin/banners", http.StatusSeeOther)
}

func (s *site) adminTaxonomyCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	kind := strings.TrimSpace(r.PostFormValue("kind"))
	if kind != "tags" {
		kind = "categories"
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	slug := firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(name))
	payload := map[string]string{
		"name":        name,
		"slug":        slug,
		"description": strings.TrimSpace(r.PostFormValue("description")),
	}
	if dom := strings.TrimSpace(r.PostFormValue("domain")); dom != "" {
		payload["domain"] = dom
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/taxonomy/"+kind, payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menambah istilah taksonomi."))
	} else {
		s.setFlash(w, "success", "Kategori/tag baru berhasil ditambahkan.")
	}
	http.Redirect(w, r, "/admin/taxonomy", http.StatusSeeOther)
}

func intField(m map[string]any, key string) int {
	if v, ok := m[key]; ok && v != nil {
		if f, ok := v.(float64); ok {
			return int(f)
		}
	}
	return 0
}

func strField(m map[string]any, key string) string {
	if v, ok := m[key]; ok && v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// adminMediaThumbURL normalizes stored banner/gallery image URLs (such as
// /api/v1/media/{id}/content) to same-origin Admin Studio proxy URLs so
// thumbnails load cleanly under strict CSP (img-src 'self' blob:).
func adminMediaThumbURL(source string, origins ...string) string {
	raw := strings.TrimSpace(source)
	if raw == "" {
		return ""
	}
	if p := bannerPreviewImage(raw, origins...); strings.HasPrefix(p, "/preview/media/") {
		id := strings.TrimPrefix(p, "/preview/media/")
		if id != "" {
			return "/admin/media/" + id + "/content"
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return ""
	}
	if u.Host == "" && u.Scheme == "" {
		if strings.HasPrefix(u.Path, "/admin/media/") || strings.HasPrefix(u.Path, "/preview/media/") || strings.HasPrefix(u.Path, "/assets/") {
			return u.Path
		}
	}
	return ""
}
