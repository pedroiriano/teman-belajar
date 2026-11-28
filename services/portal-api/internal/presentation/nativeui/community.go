package nativeui

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type communityCategoryView struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type communityTopicView struct {
	ID             string `json:"id"`
	Slug           string `json:"slug"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	Category       string `json:"category"`
	CategoryLabel  string `json:"category_label"`
	AuthorName     string `json:"author_name"`
	AuthorOPD      string `json:"author_opd"`
	Status         string `json:"status"`
	ReplyCount     int    `json:"reply_count"`
	HelpfulCount   int    `json:"helpful_count"`
	LastActivityAt string `json:"last_activity_at"`
	ModeratedBy    string `json:"moderated_by"`
	ModerationNote string `json:"moderation_note"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type communityReplyView struct {
	ID               string  `json:"id"`
	TopicID          string  `json:"topic_id"`
	AuthorName       string  `json:"author_name"`
	AuthorOPD        string  `json:"author_opd"`
	Body             string  `json:"body"`
	BodyBlocks       []block `json:"-"`
	Status           string  `json:"status"`
	IsVerifiedAnswer bool    `json:"is_verified_answer"`
	HelpfulCount     int     `json:"helpful_count"`
	ModeratedBy      string  `json:"moderated_by"`
	CreatedAt        string  `json:"created_at"`
}

type communityTopicListResp struct {
	Items      []communityTopicView    `json:"items"`
	Total      int                     `json:"total"`
	Page       int                     `json:"page"`
	PageSize   int                     `json:"page_size"`
	TotalPages int                     `json:"total_pages"`
	Categories []communityCategoryView `json:"categories"`
}

type communityDetailResp struct {
	Topic   communityTopicView   `json:"topic"`
	Replies []communityReplyView `json:"replies"`
}

type communityPageData struct {
	Topics     []communityTopicView
	Categories []communityCategoryView
	Category   string
	Query      string
	Sort       string
	Total      int
	Page       int
	TotalPages int
	PrevURL    string
	NextURL    string
	Error      string
}

type communityDetailPageData struct {
	Topic      communityTopicView
	BodyBlocks []block
	Replies    []communityReplyView
	Error      string
}

type adminCommunitySummaryView struct {
	TotalTopics   int `json:"total_topics"`
	PinnedTopics  int `json:"pinned_topics"`
	LockedTopics  int `json:"locked_topics"`
	HiddenTopics  int `json:"hidden_topics"`
	TotalReplies  int `json:"total_replies"`
	VerifiedCount int `json:"verified_answers"`
}

type adminCommunityListResp struct {
	Summary adminCommunitySummaryView `json:"summary"`
	List    communityTopicListResp    `json:"list"`
}

type adminCommunityPageData struct {
	Summary         adminCommunitySummaryView
	Topics          []communityTopicView
	Categories      []communityCategoryView
	StatusFilter    string
	CategoryFilter  string
	Query           string
	SelectedTopicID string
	SelectedDetail  *communityDetailResp
	Error           string
}

var defaultCommunityCategories = []communityCategoryView{
	{Slug: "spbe", Label: "SPBE & Arsitektur Digital"},
	{Slug: "keamanan-informasi", Label: "Keamanan Informasi & UU PDP"},
	{Slug: "manajemen-pengetahuan", Label: "Manajemen Pengetahuan (KMS)"},
	{Slug: "pelayanan-publik", Label: "Inovasi Pelayanan Publik"},
	{Slug: "praktik-baik", Label: "Berbagi Praktik Baik"},
	{Slug: "tanya-jawab", Label: "Tanya Jawab Pembelajaran"},
}

func exampleCommunityTopics() []communityTopicView {
	return []communityTopicView{
		{
			ID:             "00000000-0000-0000-0000-000000000101",
			Slug:           "selamat-datang-pedoman-berbagi-praktik-baik-komunitas-belajar",
			Title:          "Selamat Datang: Pedoman Berbagi Praktik Baik di Komunitas Belajar ASN",
			Body:           "Komunitas Belajar Teman Belajar merupakan ruang kolaborasi resmi bagi ASN, widyaiswara, mentor, dan pengelola SPBE lintas perangkat daerah.\n\n## Etika dan Fokus Diskusi\n- Gunakan bahasa profesional dan sertakan konteks layanan atau regulasi yang relevan.\n- Jangan mengunggah data pribadi warga (NIK, nomor telepon pribadi, atau berkas rahasia) sesuai UU PDP.\n- Beri tanda **Membantu** pada jawaban rekan ASN yang paling aplikatif.",
			Category:       "praktik-baik",
			CategoryLabel:  "Berbagi Praktik Baik",
			AuthorName:     "Tim Pengelola Teman Belajar",
			AuthorOPD:      "BKPSDM & Diskominfo",
			Status:         "pinned",
			ReplyCount:     1,
			HelpfulCount:   5,
			LastActivityAt: "2026-11-28T08:00:00Z",
			CreatedAt:      "2026-11-28T07:00:00Z",
		},
		{
			ID:             "00000000-0000-0000-0000-000000000102",
			Slug:           "strategi-pencapaian-20-jp-tahunan-asn-lewat-microlearning-dan-webinar",
			Title:          "Strategi Pencapaian 20 JP Tahunan ASN Melalui Kombinasi Pelatihan, Webinar, dan Microlearning",
			Body:           "Banyak unit kerja menanyakan cara paling efektif membantu pegawai memenuhi kewajiban minimal 20 JP per tahun tanpa mengganggu layanan publik harian.\n\nDi unit kami, pegawai memadukan 1 pelatihan penuh (12 JP) di semester pertama, 2 webinar tematik (4 JP), dan rangkaian microlearning mandiri (4 JP). Bagaimana praktik di OPD rekan-rekan?",
			Category:       "tanya-jawab",
			CategoryLabel:  "Tanya Jawab Pembelajaran",
			AuthorName:     "Nadia Kusuma",
			AuthorOPD:      "Dinas Komunikasi dan Informatika",
			Status:         "published",
			ReplyCount:     1,
			HelpfulCount:   3,
			LastActivityAt: "2026-11-28T09:15:00Z",
			CreatedAt:      "2026-11-28T08:30:00Z",
		},
	}
}

func exampleCommunityReplies(topicID string) []communityReplyView {
	return []communityReplyView{
		{
			ID:               "00000000-0000-0000-0000-000000000201",
			TopicID:          topicID,
			AuthorName:       "Mentor Kurikulum SPBE",
			AuthorOPD:        "Tim Pengelola Teman Belajar",
			Body:             "Tips tambahan: gunakan kategori **SPBE & Arsitektur Digital** atau **Manajemen Pengetahuan (KMS)** agar tim mentor lebih cepat memverifikasi jawaban terbaik untuk direkomendasikan ke Pusat Pengetahuan.",
			BodyBlocks:       articleBlocks("Tips tambahan: gunakan kategori **SPBE & Arsitektur Digital** atau **Manajemen Pengetahuan (KMS)** agar tim mentor lebih cepat memverifikasi jawaban terbaik untuk direkomendasikan ke Pusat Pengetahuan."),
			Status:           "published",
			IsVerifiedAnswer: true,
			HelpfulCount:     4,
			CreatedAt:        "2026-11-28T09:30:00Z",
		},
	}
}

func communityPageURL(category, query, sort string, pageNum int) string {
	vals := url.Values{}
	if category != "" {
		vals.Set("category", category)
	}
	if query != "" {
		vals.Set("q", query)
	}
	if sort != "" && sort != "recent" {
		vals.Set("sort", sort)
	}
	if pageNum > 1 {
		vals.Set("page", strconv.Itoa(pageNum))
	}
	if enc := vals.Encode(); enc != "" {
		return "/community?" + enc
	}
	return "/community"
}

func (s *site) communityListPage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cat := strings.TrimSpace(q.Get("category"))
	searchQ := strings.TrimSpace(q.Get("q"))
	sortBy := strings.TrimSpace(q.Get("sort"))
	if sortBy == "" {
		sortBy = "recent"
	}
	pageNum, _ := strconv.Atoi(q.Get("page"))
	if pageNum < 1 {
		pageNum = 1
	}

	data := &communityPageData{
		Categories: defaultCommunityCategories,
		Category:   cat,
		Query:      searchQ,
		Sort:       sortBy,
		Page:       pageNum,
		TotalPages: 1,
	}

	if s.api == "" {
		data.Topics = exampleCommunityTopics()
		data.Total = len(data.Topics)
	} else {
		vals := url.Values{}
		if cat != "" {
			vals.Set("category", cat)
		}
		if searchQ != "" {
			vals.Set("q", searchQ)
		}
		if sortBy != "" {
			vals.Set("sort", sortBy)
		}
		vals.Set("page", strconv.Itoa(pageNum))
		vals.Set("page_size", "12")
		var resp communityTopicListResp
		if _, _, err := s.fetch(r.Context(), "/api/v1/community/topics?"+vals.Encode(), &resp); err != nil {
			data.Error = "Daftar diskusi Komunitas Belajar belum dapat dimuat saat ini."
		} else {
			data.Topics = resp.Items
			data.Total = resp.Total
			data.Page = resp.Page
			data.TotalPages = resp.TotalPages
			if len(resp.Categories) > 0 {
				data.Categories = resp.Categories
			}
			if data.Page > 1 {
				data.PrevURL = communityPageURL(cat, searchQ, sortBy, data.Page-1)
			}
			if data.Page < data.TotalPages {
				data.NextURL = communityPageURL(cat, searchQ, sortBy, data.Page+1)
			}
		}
	}

	s.render(w, http.StatusOK, "community", page{
		Title:       "Komunitas Belajar ASN",
		Description: "Forum diskusi resmi, berbagi praktik baik SPBE, dan tanya jawab bersama pembelajar serta mentor lintas perangkat daerah.",
		Active:      "community",
		Example:     s.api == "",
		Community:   data,
	})
}

func (s *site) communityDetailPage(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	if !slugPattern.MatchString(slug) {
		s.render(w, http.StatusNotFound, "error", page{
			Title: "Topik tidak ditemukan",
			Error: "Topik Komunitas Belajar yang Anda cari tidak valid atau tidak tersedia.",
		})
		return
	}

	data := &communityDetailPageData{}
	if s.api == "" {
		topics := exampleCommunityTopics()
		found := topics[0]
		for _, t := range topics {
			if t.Slug == slug {
				found = t
				break
			}
		}
		data.Topic = found
		data.BodyBlocks = articleBlocks(found.Body)
		data.Replies = exampleCommunityReplies(found.ID)
	} else {
		var resp communityDetailResp
		code, _, err := s.fetch(r.Context(), "/api/v1/community/topics/"+url.PathEscape(slug), &resp)
		if err != nil {
			if code == http.StatusNotFound {
				s.render(w, http.StatusNotFound, "error", page{
					Title: "Topik tidak ditemukan",
					Error: "Topik diskusi tersebut tidak ditemukan atau sedang disembunyikan moderator.",
				})
				return
			}
			data.Error = "Detail diskusi komunitas belum dapat dimuat saat ini."
		} else {
			data.Topic = resp.Topic
			data.BodyBlocks = articleBlocks(resp.Topic.Body)
			for i := range resp.Replies {
				resp.Replies[i].BodyBlocks = articleBlocks(resp.Replies[i].Body)
			}
			data.Replies = resp.Replies
		}
	}

	title := data.Topic.Title
	if title == "" {
		title = "Diskusi Komunitas Belajar"
	}
	s.render(w, http.StatusOK, "community_detail", page{
		Title:           title,
		Description:     "Diskusi Komunitas Belajar Teman Belajar — " + data.Topic.CategoryLabel,
		Active:          "community",
		Example:         s.api == "",
		CommunityDetail: data,
	})
}

func (s *site) communityCreateTopic(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	if sess == nil {
		http.Redirect(w, r, "/auth/login?next=/community", http.StatusSeeOther)
		return
	}
	payload := map[string]string{
		"title":      strings.TrimSpace(r.PostFormValue("title")),
		"category":   strings.TrimSpace(r.PostFormValue("category")),
		"author_opd": strings.TrimSpace(r.PostFormValue("author_opd")),
		"body":       strings.TrimSpace(r.PostFormValue("body")),
	}
	if s.api == "" {
		s.setFlash(w, "success", "Mode pratinjau: topik diskusi berhasil disimulasikan.")
		http.Redirect(w, r, "/community", http.StatusSeeOther)
		return
	}
	var created communityTopicView
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/community/topics", payload, &created); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Topik diskusi belum dapat diterbitkan. Periksa judul dan isi diskusi."))
		http.Redirect(w, r, "/community#mulai-diskusi", http.StatusSeeOther)
		return
	}
	s.setFlash(w, "success", "Topik diskusi baru berhasil diterbitkan ke Komunitas Belajar.")
	if slugPattern.MatchString(created.Slug) {
		http.Redirect(w, r, "/community/"+created.Slug, http.StatusSeeOther) // #nosec G710 -- slug validated against strict slugPattern
		return
	}
	http.Redirect(w, r, "/community", http.StatusSeeOther)
}

func (s *site) communityCreateReply(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	slug := strings.TrimSpace(r.PathValue("slug"))
	if !slugPattern.MatchString(slug) {
		http.Redirect(w, r, "/community", http.StatusSeeOther)
		return
	}
	targetURL := "/community/" + slug
	if sess == nil {
		http.Redirect(w, r, "/auth/login?next="+url.QueryEscape(targetURL), http.StatusSeeOther)
		return
	}
	payload := map[string]string{
		"body":       strings.TrimSpace(r.PostFormValue("body")),
		"author_opd": strings.TrimSpace(r.PostFormValue("author_opd")),
	}
	if s.api == "" {
		s.setFlash(w, "success", "Mode pratinjau: balasan Anda berhasil disimulasikan.")
		http.Redirect(w, r, targetURL+"#balasan", http.StatusSeeOther) // #nosec G710 -- slug validated against strict slugPattern
		return
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/community/topics/"+url.PathEscape(slug)+"/replies", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Balasan belum dapat dikirim."))
	} else {
		s.setFlash(w, "success", "Balasan Anda berhasil dikirim ke utas diskusi.")
	}
	http.Redirect(w, r, targetURL+"#balasan", http.StatusSeeOther) // #nosec G710 -- slug validated against strict slugPattern
}

func (s *site) communityToggleVote(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if !s.verifyCSRF(r, sess) {
		http.Error(w, "Permintaan tidak valid", http.StatusForbidden)
		return
	}
	next := safeLocalRedirect(r.PostFormValue("next"), "/community")
	if sess == nil {
		http.Redirect(w, r, "/auth/login?next="+url.QueryEscape(next), http.StatusSeeOther)
		return
	}
	payload := map[string]string{
		"target_type": strings.TrimSpace(r.PostFormValue("target_type")),
		"target_id":   strings.TrimSpace(r.PostFormValue("target_id")),
	}
	if s.api == "" {
		s.setFlash(w, "success", "Mode pratinjau: tanda membantu diperbarui.")
		http.Redirect(w, r, next, http.StatusSeeOther) // #nosec G710 -- validated via safeLocalRedirect
		return
	}
	var res struct {
		Voted        bool `json:"voted"`
		HelpfulCount int  `json:"helpful_count"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/community/votes", payload, &res); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui tanda membantu."))
	} else if res.Voted {
		s.setFlash(w, "success", fmt.Sprintf("Terima kasih! Anda menandai konten ini membantu (%d suara).", res.HelpfulCount))
	} else {
		s.setFlash(w, "success", "Tanda membantu dibatalkan.")
	}
	http.Redirect(w, r, next, http.StatusSeeOther) // #nosec G710 -- validated via safeLocalRedirect
}

func (s *site) adminCommunityPage(w http.ResponseWriter, r *http.Request) {
	var sess *authSession
	if s.auth.Enabled() {
		var handled bool
		sess, handled = s.requireAdmin(w, r)
		if handled {
			return
		}
	}
	q := r.URL.Query()
	statusFilter := strings.TrimSpace(q.Get("status"))
	catFilter := strings.TrimSpace(q.Get("category"))
	searchQ := strings.TrimSpace(q.Get("q"))
	selectedID := strings.TrimSpace(q.Get("topic_id"))

	data := &adminCommunityPageData{
		Categories:      defaultCommunityCategories,
		StatusFilter:    statusFilter,
		CategoryFilter:  catFilter,
		Query:           searchQ,
		SelectedTopicID: selectedID,
	}

	if s.api == "" || sess == nil {
		topics := exampleCommunityTopics()
		data.Topics = topics
		data.Summary = adminCommunitySummaryView{
			TotalTopics:   len(topics),
			PinnedTopics:  1,
			TotalReplies:  2,
			VerifiedCount: 1,
		}
		if selectedID != "" {
			data.SelectedDetail = &communityDetailResp{
				Topic:   topics[0],
				Replies: exampleCommunityReplies(topics[0].ID),
			}
		}
	} else {
		vals := url.Values{}
		if statusFilter != "" {
			vals.Set("status", statusFilter)
		}
		if catFilter != "" {
			vals.Set("category", catFilter)
		}
		if searchQ != "" {
			vals.Set("q", searchQ)
		}
		vals.Set("page_size", "50")
		var resp adminCommunityListResp
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/community/topics?"+vals.Encode(), nil, &resp); err != nil {
			data.Error = fallbackMsg(msg, "Gagal memuat daftar moderasi Komunitas Belajar.")
		} else {
			data.Summary = resp.Summary
			data.Topics = resp.List.Items
			if len(resp.List.Categories) > 0 {
				data.Categories = resp.List.Categories
			}
		}
		if selectedID != "" {
			var detail communityDetailResp
			if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/community/topics/"+url.PathEscape(selectedID), nil, &detail); err == nil {
				data.SelectedDetail = &detail
			}
		}
	}

	s.render(w, http.StatusOK, "admin_community", page{
		Title:          "Moderasi Komunitas Belajar",
		Description:    "Sematkan panduan penting, kunci utas yang sudah selesai, sembunyikan konten yang melanggar etika/UU PDP, serta verifikasi jawaban terbaik.",
		Active:         "community",
		IsAdmin:        true,
		Example:        s.api == "",
		AdminCommunity: data,
	})
}

func (s *site) adminCommunityModerateTopic(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	status := strings.TrimSpace(r.PostFormValue("status"))
	note := strings.TrimSpace(r.PostFormValue("moderation_note"))
	next := safeLocalRedirect(r.PostFormValue("next"), "/admin/community")
	if id == "" {
		http.Redirect(w, r, next, http.StatusSeeOther) // #nosec G710 -- validated via safeLocalRedirect
		return
	}
	payload := map[string]string{
		"status":          status,
		"moderation_note": note,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/community/topics/"+url.PathEscape(id)+"/moderate", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui status moderasi topik."))
	} else {
		s.setFlash(w, "success", "Status moderasi topik berhasil diperbarui dan dicatat pada Jejak Audit.")
	}
	http.Redirect(w, r, next, http.StatusSeeOther) // #nosec G710 -- validated via safeLocalRedirect
}

func (s *site) adminCommunityModerateReply(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	next := safeLocalRedirect(r.PostFormValue("next"), "/admin/community")
	if id == "" {
		http.Redirect(w, r, next, http.StatusSeeOther) // #nosec G710 -- validated via safeLocalRedirect
		return
	}
	payload := map[string]any{}
	if status := strings.TrimSpace(r.PostFormValue("status")); status != "" {
		payload["status"] = status
	}
	if ver := strings.TrimSpace(r.PostFormValue("is_verified_answer")); ver == "true" || ver == "false" {
		payload["is_verified_answer"] = ver == "true"
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/community/replies/"+url.PathEscape(id)+"/moderate", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memoderasi balasan."))
	} else {
		s.setFlash(w, "success", "Moderasi balasan berhasil disimpan dan dicatat pada Jejak Audit.")
	}
	http.Redirect(w, r, next, http.StatusSeeOther) // #nosec G710 -- validated via safeLocalRedirect
}
