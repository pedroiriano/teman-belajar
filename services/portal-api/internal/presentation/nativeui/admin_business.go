package nativeui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type adminHierarchyNode struct {
	ID           string               `json:"id"`
	ParentID     string               `json:"parent_id"`
	Type         string               `json:"type"`
	Slug         string               `json:"slug"`
	Title        string               `json:"title"`
	Description  string               `json:"description"`
	SortOrder    int                  `json:"sort_order"`
	Status       string               `json:"status"`
	Version      int                  `json:"version"`
	Depth        int                  `json:"depth"`
	ArticleCount int                  `json:"article_count"`
	Children     []adminHierarchyNode `json:"children"`
}

type adminHierarchyFlatRow struct {
	ID             string
	ParentID       string
	Type           string
	TypeLabel      string
	Slug           string
	Title          string
	Indented       string
	Description    string
	SortOrder      int
	Status         string
	StatusText     string
	Version        int
	Depth          int
	ArticleCount   int
	IsFirstSibling bool
	IsLastSibling  bool
}

type adminHierarchyData struct {
	Rows     []adminHierarchyFlatRow
	MaxDepth int
	Error    string
}

type adminScheduleRow struct {
	ID                string `json:"id"`
	EntityType        string `json:"entity_type"`
	EntityID          string `json:"entity_id"`
	Title             string `json:"title"`
	Module            string `json:"module"`
	TargetDate        string `json:"target_date"`
	TargetTime        string `json:"target_time"`
	Status            string `json:"status"`
	StatusLabel       string `json:"status_label"`
	Owner             string `json:"owner"`
	CohortLabel       string `json:"cohort_label"`
	ParticipantsCount int    `json:"participants_count"`
	Description       string `json:"description"`
	HasConflict       bool   `json:"has_conflict"`
	ConflictDetails   string `json:"conflict_details"`
	CanPublishNow     bool   `json:"-"`
	CanCancel         bool   `json:"-"`
	Href              string `json:"-"`
}

type adminScheduleCandidate struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	EntityType string `json:"entity_type"`
	Module     string `json:"module"`
	Status     string `json:"status"`
}

type adminPinRow struct {
	ID         string `json:"id"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Title      string `json:"title"`
	Weight     int    `json:"weight"`
	PinnedBy   string `json:"pinned_by"`
	UpdatedAt  string `json:"updated_at"`
}

type adminPinOption struct {
	TargetType string
	TargetID   string
	Title      string
	TypeLabel  string
}

type adminSchedulesData struct {
	Events        []adminScheduleRow
	Candidates    []adminScheduleCandidate
	Pins          []adminPinRow
	PinOptions    []adminPinOption
	Calendar      *calendarMonthView
	ModuleFilter  string
	ModuleOptions []option
	ConflictCount int
	Error         string
}

type adminChangeRequestRow struct {
	ID              string `json:"id"`
	EntityType      string `json:"entity_type"`
	EntityID        string `json:"entity_id"`
	ContentTitle    string `json:"content_title"`
	RequestedFields string `json:"requested_fields"`
	ProposedChange  string `json:"proposed_change"`
	Reason          string `json:"reason"`
	RequesterName   string `json:"requester_name"`
	Status          string `json:"status"`
	StatusText      string
	Version         int    `json:"version"`
	UpdatedAt       string `json:"updated_at"`
}

type adminChangeRequestsData struct {
	Rows      []adminChangeRequestRow
	CanDecide bool
	Error     string
}

func hierarchyTypeLabel(t string) string {
	switch t {
	case "collection":
		return "Koleksi"
	case "aspect":
		return "Aspek"
	case "indicator":
		return "Indikator"
	case "sub_indicator":
		return "Sub-Indikator"
	case "topic":
		return "Topik"
	case "section":
		return "Bagian"
	default:
		return t
	}
}

func flattenHierarchyNodes(nodes []adminHierarchyNode, out *[]adminHierarchyFlatRow) {
	for i, n := range nodes {
		prefix := ""
		if n.Depth > 1 {
			prefix = strings.Repeat("— ", n.Depth-1)
		}
		*out = append(*out, adminHierarchyFlatRow{
			ID:             n.ID,
			ParentID:       n.ParentID,
			Type:           n.Type,
			TypeLabel:      hierarchyTypeLabel(n.Type),
			Slug:           n.Slug,
			Title:          n.Title,
			Indented:       prefix + n.Title,
			Description:    n.Description,
			SortOrder:      n.SortOrder,
			Status:         n.Status,
			StatusText:     adminStatusLabel(n.Status),
			Version:        n.Version,
			Depth:          n.Depth,
			ArticleCount:   n.ArticleCount,
			IsFirstSibling: i == 0,
			IsLastSibling:  i == len(nodes)-1,
		})
		if len(n.Children) > 0 {
			flattenHierarchyNodes(n.Children, out)
		}
	}
}

func findHierarchySiblings(nodes []adminHierarchyNode, targetID string, parentID *string) (*string, []adminHierarchyNode, int, bool) {
	for i, n := range nodes {
		if n.ID == targetID {
			return parentID, nodes, i, true
		}
		if len(n.Children) > 0 {
			pid := n.ID
			if p, sibs, idx, ok := findHierarchySiblings(n.Children, targetID, &pid); ok {
				return p, sibs, idx, true
			}
		}
	}
	return nil, nil, -1, false
}

func (s *site) adminKnowledgeHierarchy(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	hd := &adminHierarchyData{MaxDepth: 8}
	if s.api != "" && sess != nil {
		var res struct {
			Data     []adminHierarchyNode `json:"data"`
			MaxDepth int                  `json:"max_depth"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/knowledge-hierarchy/nodes?include_archived=false", nil, &res); err != nil {
			hd.Error = fallbackMsg(msg, "Pohon topik pengetahuan belum dapat dimuat.")
		} else {
			if res.MaxDepth > 0 {
				hd.MaxDepth = res.MaxDepth
			}
			flattenHierarchyNodes(res.Data, &hd.Rows)
		}
	}
	s.render(w, http.StatusOK, "admin_hierarchy", page{
		Title: "Pohon Topik Pengetahuan", Description: "Kelola struktur hierarki koleksi, aspek, indikator, dan topik Pusat Pengetahuan hingga 8 tingkat.",
		Active: "knowledge-hierarchy", IsAdmin: true, Example: s.api == "", AdminHierarchy: hd,
	})
}

func (s *site) adminKnowledgeHierarchyCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	title := strings.TrimSpace(r.PostFormValue("title"))
	slug := firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(title))
	nodeType := firstNonEmpty(strings.TrimSpace(r.PostFormValue("type")), "topic")
	order, _ := strconv.Atoi(r.PostFormValue("sort_order"))
	payload := map[string]any{
		"type":       nodeType,
		"slug":       slug,
		"title":      title,
		"sort_order": order,
	}
	if parentID := strings.TrimSpace(r.PostFormValue("parent_id")); parentID != "" {
		payload["parent_id"] = parentID
	}
	if desc := strings.TrimSpace(r.PostFormValue("description")); desc != "" {
		payload["description"] = desc
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/knowledge-hierarchy/nodes", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menambahkan simpul pohon topik."))
	} else {
		s.setFlash(w, "success", "Simpul pohon topik pengetahuan berhasil ditambahkan.")
	}
	http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
}

func (s *site) adminKnowledgeHierarchyUpdate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	title := strings.TrimSpace(r.PostFormValue("title"))
	slug := firstNonEmpty(strings.TrimSpace(r.PostFormValue("slug")), slugifyTitle(title))
	nodeType := firstNonEmpty(strings.TrimSpace(r.PostFormValue("type")), "topic")
	ver, _ := strconv.Atoi(r.PostFormValue("version"))
	payload := map[string]any{
		"type":    nodeType,
		"slug":    slug,
		"title":   title,
		"version": ver,
	}
	if desc := strings.TrimSpace(r.PostFormValue("description")); desc != "" {
		payload["description"] = desc
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/knowledge-hierarchy/nodes/"+url.PathEscape(id), payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui simpul topik."))
	} else {
		s.setFlash(w, "success", "Simpul pohon topik berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
}

func (s *site) adminKnowledgeHierarchyArchive(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ver, _ := strconv.Atoi(r.PostFormValue("version"))
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/knowledge-hierarchy/nodes/"+url.PathEscape(id)+"/archive", map[string]any{"version": ver}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengarsipkan simpul topik."))
	} else {
		s.setFlash(w, "success", "Simpul topik berhasil diarsipkan.")
	}
	http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
}

func (s *site) adminKnowledgeHierarchyMove(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	parentRaw := strings.TrimSpace(r.PostFormValue("parent_id"))
	if parentRaw == id {
		s.setFlash(w, "error", "Simpul tidak dapat dipindahkan ke dirinya sendiri.")
		http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
		return
	}
	var parentPtr *string
	if parentRaw != "" {
		parentPtr = &parentRaw
	}
	sortOrder, _ := strconv.Atoi(r.PostFormValue("sort_order"))
	ver, _ := strconv.Atoi(r.PostFormValue("version"))
	payload := struct {
		ParentID  *string `json:"parent_id"`
		SortOrder int     `json:"sort_order"`
		Version   int     `json:"version"`
	}{
		ParentID:  parentPtr,
		SortOrder: sortOrder,
		Version:   ver,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/knowledge-hierarchy/nodes/"+url.PathEscape(id)+"/move", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memindahkan induk simpul topik."))
	} else {
		s.setFlash(w, "success", "Posisi induk simpul pohon topik berhasil dipindahkan.")
	}
	http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
}

func (s *site) adminKnowledgeHierarchyReorder(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	dir := strings.ToLower(strings.TrimSpace(r.PostFormValue("direction")))
	if dir != "up" && dir != "down" {
		s.setFlash(w, "error", "Arah pengurutan tidak valid.")
		http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
		return
	}
	var treeRes struct {
		Data []adminHierarchyNode `json:"data"`
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/knowledge-hierarchy/nodes?include_archived=false", nil, &treeRes); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal membaca urutan simpul saat ini."))
		http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
		return
	}
	parentPtr, sibs, idx, found := findHierarchySiblings(treeRes.Data, id, nil)
	if !found || len(sibs) < 2 {
		s.setFlash(w, "error", "Simpul tidak memiliki saudara untuk diurutkan ulang.")
		http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
		return
	}
	swapIdx := idx - 1
	if dir == "down" {
		swapIdx = idx + 1
	}
	if swapIdx < 0 || swapIdx >= len(sibs) {
		http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
		return
	}
	orderedIDs := make([]string, len(sibs))
	for i, n := range sibs {
		orderedIDs[i] = n.ID
	}
	orderedIDs[idx], orderedIDs[swapIdx] = orderedIDs[swapIdx], orderedIDs[idx]

	payload := struct {
		ParentID   *string  `json:"parent_id"`
		OrderedIDs []string `json:"ordered_ids"`
	}{
		ParentID:   parentPtr,
		OrderedIDs: orderedIDs,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/knowledge-hierarchy/nodes/reorder", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengubah urutan simpul pohon topik."))
	} else {
		s.setFlash(w, "success", "Urutan simpul pohon topik berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/knowledge-hierarchy", http.StatusSeeOther)
}

func (s *site) adminKnowledgePrimaryNode(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	nodeID := strings.TrimSpace(r.PostFormValue("node_id"))
	if nodeID == "" {
		s.setFlash(w, "error", "Pilih simpul pohon topik terlebih dahulu.")
		http.Redirect(w, r, "/admin/knowledge/"+id, http.StatusSeeOther)
		return
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/admin/knowledge/"+url.PathEscape(id)+"/primary-node", map[string]string{"node_id": nodeID}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menetapkan simpul topik utama."))
	} else {
		s.setFlash(w, "success", "Simpul topik utama artikel berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/knowledge/"+id, http.StatusSeeOther)
}

func scheduleToneAndHref(ev adminScheduleRow) (string, string) {
	if strings.HasPrefix(ev.EntityID, "auto-") {
		return "internal", ""
	}
	switch ev.EntityType {
	case "training_programs", "training":
		return "primary", "/admin/training-programs"
	case "webinars", "webinar":
		return "webinar", "/admin/webinars"
	case "announcements", "announcement":
		return "warn", "/admin/announcements"
	case "knowledge":
		return "editorial", "/admin/knowledge"
	case "news":
		return "editorial", "/admin/news"
	case "microlearning":
		return "editorial", "/admin/microlearning"
	case "learning_paths":
		return "editorial", "/admin/learning-paths"
	case "faqs":
		return "editorial", "/admin/faqs"
	default:
		return "editorial", ""
	}
}

func (s *site) adminSchedulesPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	now := time.Now().In(jakartaLoc())
	month := normalizeMonthParam(r.URL.Query().Get("month"), now)
	dateParam := r.URL.Query().Get("date")
	moduleFilter := strings.TrimSpace(r.URL.Query().Get("module"))
	allowedModules := []option{
		{"", "Semua Modul"},
		{"training_programs", "Pelatihan"},
		{"webinars", "Webinar"},
		{"announcements", "Pengumuman"},
		{"knowledge", "Pengetahuan"},
		{"news", "Berita"},
		{"microlearning", "Microlearning"},
		{"learning_paths", "Jalur Belajar"},
		{"faqs", "FAQ"},
	}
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

	sd := &adminSchedulesData{
		ModuleFilter:  moduleFilter,
		ModuleOptions: allowedModules,
	}
	if s.api == "" {
		today := now.Format("2006-01-02")
		sd.Events = []adminScheduleRow{
			{ID: "ev-1", EntityType: "training_programs", EntityID: "auto-1", Title: "Kick-off Pelatihan Manajemen Pengetahuan ASN", Module: "Pelatihan", TargetDate: today, TargetTime: "09:00", Status: "scheduled", StatusLabel: "Agenda internal", Owner: "Tim Kurasi", CohortLabel: "Gelombang 1", ParticipantsCount: 40, Description: "Pembukaan dan pengarahan peserta di ruang daring."},
			{ID: "ev-2", EntityType: "webinars", EntityID: "web-1", Title: "Webinar Praktik Baik Tata Kelola SPBE", Module: "Webinar", TargetDate: today, TargetTime: "13:30", Status: "scheduled", StatusLabel: "Akan dimulai", Owner: "Narasumber SPBE", CohortLabel: "Webinar · Live", ParticipantsCount: 120},
		}
	} else if sess != nil {
		q := url.Values{"month": {month}}
		if moduleFilter != "" {
			q.Set("module", moduleFilter)
		}
		var schedRes struct {
			Data          []adminScheduleRow `json:"data"`
			ConflictCount int                `json:"conflict_count"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/schedules?"+q.Encode(), nil, &schedRes); err != nil {
			sd.Error = fallbackMsg(msg, "Jadwal publikasi & kalender event belum dapat dimuat.")
		} else {
			sd.Events = schedRes.Data
			sd.ConflictCount = schedRes.ConflictCount
		}
		var candRes struct {
			Data []adminScheduleCandidate `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/schedules/candidates", nil, &candRes); err == nil {
			sd.Candidates = candRes.Data
		}
		var pinRes struct {
			Data []adminPinRow `json:"data"`
		}
		if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/recommendations/pins?limit=50", nil, &pinRes); err == nil {
			sd.Pins = pinRes.Data
		}
		// Load published content options for the Pin Recommendation picker (avoid raw UUID typing)
		type pubPickRes struct {
			Data []struct {
				ID     string `json:"id"`
				Slug   string `json:"slug"`
				Title  string `json:"title"`
				Status string `json:"status"`
			} `json:"data"`
		}
		for _, src := range []struct {
			api, targetType, label string
		}{
			{"/api/v1/admin/knowledge?page=1&page_size=30", "knowledge", "Pengetahuan"},
			{"/api/v1/admin/microlearning?page=1&page_size=30", "microlearning", "Microlearning"},
			{"/api/v1/admin/training-programs?page=1&page_size=30", "training_program", "Pelatihan"},
		} {
			var pr pubPickRes
			if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, src.api, nil, &pr); err == nil {
				for _, it := range pr.Data {
					if it.Status != "" && it.Status != "published" {
						continue
					}
					tid := firstNonEmpty(it.ID, it.Slug)
					if tid != "" && it.Title != "" {
						sd.PinOptions = append(sd.PinOptions, adminPinOption{
							TargetType: src.targetType,
							TargetID:   tid,
							Title:      it.Title,
							TypeLabel:  src.label,
						})
					}
				}
			}
		}
	}

	calEvents := make([]calendarEventItem, 0, len(sd.Events))
	for i := range sd.Events {
		ev := &sd.Events[i]
		tone, href := scheduleToneAndHref(*ev)
		isDerived := strings.HasPrefix(ev.ID, "webinar-") || strings.HasPrefix(ev.ID, "cohort-") || strings.HasPrefix(ev.ID, "announcement-")
		isInternal := strings.HasPrefix(ev.EntityID, "auto-")
		ev.CanPublishNow = !isDerived && !isInternal && (ev.Status == "scheduled" || ev.Status == "failed")
		ev.CanCancel = !isDerived && ev.Status == "scheduled"
		ev.Href = href
		metaParts := []string{}
		if ev.Owner != "" {
			metaParts = append(metaParts, ev.Owner)
		}
		if ev.CohortLabel != "" {
			metaParts = append(metaParts, ev.CohortLabel)
		}
		if ev.ParticipantsCount > 0 {
			metaParts = append(metaParts, fmt.Sprintf("%d peserta", ev.ParticipantsCount))
		}
		calEvents = append(calEvents, calendarEventItem{
			ID:              ev.ID,
			Title:           ev.Title,
			Category:        ev.EntityType,
			CategoryLabel:   firstNonEmpty(ev.Module, ev.EntityType),
			Tone:            tone,
			Date:            ev.TargetDate,
			Time:            firstNonEmpty(ev.TargetTime, "09:00"),
			DateLabel:       formatIndoFullDate(ev.TargetDate),
			Status:          ev.Status,
			StatusLabel:     firstNonEmpty(ev.StatusLabel, ev.Status),
			Summary:         ev.Description,
			Meta:            strings.Join(metaParts, " · "),
			Href:            href,
			HasConflict:     ev.HasConflict,
			ConflictDetails: ev.ConflictDetails,
			CanPublishNow:   ev.CanPublishNow,
			CanCancel:       ev.CanCancel,
		})
	}
	sd.Calendar = buildCalendarMonth("/admin/schedules", "module", moduleFilter, month, dateParam, calEvents)

	s.render(w, http.StatusOK, "admin_schedules", page{
		Title: "Kalender Event & Jadwal Publikasi", Description: "Kelola kalender kegiatan pelatihan, webinar, agenda internal, jadwal rilis konten lintas modul, deteksi konflik slot WIB, dan pin rekomendasi editorial.",
		Active: "schedules", IsAdmin: true, Example: s.api == "", AdminSchedules: sd,
	})
}

func (s *site) adminScheduleCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	candRaw := strings.TrimSpace(r.PostFormValue("candidate"))
	entityType := strings.TrimSpace(r.PostFormValue("entity_type"))
	entityID := strings.TrimSpace(r.PostFormValue("entity_id"))
	module := strings.TrimSpace(r.PostFormValue("module"))
	title := strings.TrimSpace(r.PostFormValue("title"))
	targetDate := strings.TrimSpace(r.PostFormValue("target_date"))
	if candRaw != "" {
		parts := strings.SplitN(candRaw, "|", 4)
		if len(parts) >= 4 {
			entityType = parts[0]
			entityID = parts[1]
			module = parts[2]
			if title == "" {
				title = parts[3]
			}
		}
	}
	ownerFallback := "Pengelola Editorial"
	if sess != nil && strings.TrimSpace(sess.Name) != "" {
		ownerFallback = sess.Name
	}
	payload := map[string]any{
		"entity_type": entityType,
		"entity_id":   entityID,
		"title":       title,
		"module":      firstNonEmpty(module, entityType),
		"target_date": targetDate,
		"target_time": firstNonEmpty(strings.TrimSpace(r.PostFormValue("target_time")), "09:00"),
		"owner":       firstNonEmpty(strings.TrimSpace(r.PostFormValue("owner")), ownerFallback),
	}
	if cl := strings.TrimSpace(r.PostFormValue("cohort_label")); cl != "" {
		payload["cohort_label"] = cl
	}
	if pc, err := strconv.Atoi(strings.TrimSpace(r.PostFormValue("participants_count"))); err == nil && pc > 0 {
		payload["participants_count"] = pc
	}
	if desc := strings.TrimSpace(r.PostFormValue("description")); desc != "" {
		payload["description"] = desc
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/schedules", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan jadwal atau agenda event."))
	} else {
		if entityID == "" {
			s.setFlash(w, "success", "Agenda event internal berhasil ditambahkan ke kalender.")
		} else {
			s.setFlash(w, "success", "Jadwal publikasi baru berhasil disimpan.")
		}
	}
	dest := "/admin/schedules"
	if len(targetDate) == 10 {
		dest += "?month=" + url.QueryEscape(targetDate[:7]) + "&date=" + url.QueryEscape(targetDate)
	}
	http.Redirect(w, r, dest, http.StatusSeeOther)
}

func (s *site) adminScheduleAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		id := r.PathValue("id")
		okMsg := "Jadwal publikasi dibatalkan."
		if action == "publish-now" {
			okMsg = "Konten terjadwal berhasil diterbitkan sekarang."
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/schedules/"+url.PathEscape(id)+"/"+action, nil, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Aksi jadwal publikasi gagal diproses."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		next := safeLocalRedirect(r.PostFormValue("next"), "/admin/schedules")
		http.Redirect(w, r, next, http.StatusSeeOther)
	}
}

func (s *site) adminPinCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	weight, _ := strconv.Atoi(r.PostFormValue("weight"))
	if weight <= 0 {
		weight = 10
	}
	targetType := firstNonEmpty(strings.TrimSpace(r.PostFormValue("target_type")), "knowledge")
	targetID := strings.TrimSpace(r.PostFormValue("target_id"))
	title := strings.TrimSpace(r.PostFormValue("title"))
	if pick := strings.TrimSpace(r.PostFormValue("pin_pick")); pick != "" {
		parts := strings.SplitN(pick, "|", 3)
		if len(parts) == 3 {
			targetType = parts[0]
			targetID = parts[1]
			if title == "" {
				title = parts[2]
			}
		}
	}
	payload := map[string]any{
		"target_type": targetType,
		"target_id":   targetID,
		"title":       title,
		"weight":      weight,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/recommendations/pins", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyematkan rekomendasi editorial."))
	} else {
		s.setFlash(w, "success", "Pin rekomendasi editorial berhasil ditambahkan.")
	}
	http.Redirect(w, r, "/admin/schedules", http.StatusSeeOther)
}

func (s *site) adminPinDelete(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodDelete, "/api/v1/admin/recommendations/pins/"+url.PathEscape(id), nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal melepas pin rekomendasi."))
	} else {
		s.setFlash(w, "success", "Pin rekomendasi berhasil dilepas.")
	}
	http.Redirect(w, r, "/admin/schedules", http.StatusSeeOther)
}

func (s *site) adminChangeRequestsPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}
	pageNum := parsePositiveInt(r.URL.Query().Get("page"), 1)
	const pageSize = 50
	cd := &adminChangeRequestsData{}
	if s.api != "" && sess != nil {
		var res struct {
			Data      []adminChangeRequestRow `json:"data"`
			CanDecide bool                    `json:"can_decide"`
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, fmt.Sprintf("/api/v1/admin/content-change-requests?page=%d&page_size=%d", pageNum, pageSize), nil, &res); err != nil {
			cd.Error = fallbackMsg(msg, "Daftar permintaan perubahan konten belum dapat dimuat.")
		} else {
			cd.CanDecide = res.CanDecide
			for _, row := range res.Data {
				row.StatusText = adminStatusLabel(row.Status)
				cd.Rows = append(cd.Rows, row)
			}
		}
	}
	prev, next := adminServerPager("/admin/change-requests", pageNum, len(cd.Rows), pageSize)
	s.render(w, http.StatusOK, "admin_change_requests", page{
		Title: "Permintaan Perubahan Konten", Description: "Ajukan, tinjau, dan putuskan permintaan revisi terstruktur pada konten terbit tanpa menyunting langsung.",
		Active: "change-requests", IsAdmin: true, Example: s.api == "", AdminChangeRequests: cd, Previous: prev, Next: next,
	})
}

func (s *site) adminChangeRequestCreate(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	payload := map[string]any{
		"entity_type":      strings.TrimSpace(r.PostFormValue("entity_type")),
		"entity_id":        strings.TrimSpace(r.PostFormValue("entity_id")),
		"requested_fields": strings.TrimSpace(r.PostFormValue("requested_fields")),
		"proposed_change":  strings.TrimSpace(r.PostFormValue("proposed_change")),
		"reason":           strings.TrimSpace(r.PostFormValue("reason")),
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/content-change-requests", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengajukan permintaan perubahan konten."))
	} else {
		s.setFlash(w, "success", "Permintaan perubahan konten berhasil dikirim ke antrean persetujuan.")
	}
	http.Redirect(w, r, "/admin/change-requests", http.StatusSeeOther)
}

func (s *site) adminChangeRequestDecision(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ver, _ := strconv.Atoi(r.PostFormValue("expected_version"))
	payload := map[string]any{
		"action":           strings.TrimSpace(r.PostFormValue("action")),
		"note":             strings.TrimSpace(r.PostFormValue("note")),
		"expected_version": ver,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/content-change-requests/"+url.PathEscape(id)+"/decision", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Keputusan permintaan perubahan ditolak."))
	} else {
		s.setFlash(w, "success", "Keputusan permintaan perubahan berhasil dicatat.")
	}
	http.Redirect(w, r, "/admin/change-requests", http.StatusSeeOther)
}

func (s *site) adminDiscoverabilitySave(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	ctype := r.PathValue("contentType")
	id := r.PathValue("id")
	next := safeLocalRedirect(r.PostFormValue("next"), "/admin")
	payload := map[string]any{
		"slug":               strings.TrimSpace(r.PostFormValue("slug")),
		"seo_title":          strings.TrimSpace(r.PostFormValue("seo_title")),
		"meta_description":   strings.TrimSpace(r.PostFormValue("meta_description")),
		"social_title":       strings.TrimSpace(r.PostFormValue("social_title")),
		"social_description": strings.TrimSpace(r.PostFormValue("social_description")),
		"indexable":          r.PostFormValue("indexable") == "true" || r.PostFormValue("indexable") == "on",
		"tag_ids":            []string{},
	}
	if catID := strings.TrimSpace(r.PostFormValue("category_id")); catID != "" {
		payload["category_id"] = catID
	}
	if smID := strings.TrimSpace(r.PostFormValue("social_media_id")); smID != "" {
		payload["social_media_id"] = smID
	}
	if cp := strings.TrimSpace(r.PostFormValue("canonical_path")); cp != "" {
		payload["canonical_path"] = cp
	}
	var tagIDs []string
	for _, t := range r.PostForm["tag_ids"] {
		if v := strings.TrimSpace(t); v != "" {
			tagIDs = append(tagIDs, v)
		}
	}
	if len(tagIDs) > 0 {
		payload["tag_ids"] = tagIDs
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/admin/discoverability/"+url.PathEscape(ctype)+"/"+url.PathEscape(id), payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui profil SEO & taksonomi."))
	} else {
		s.setFlash(w, "success", "Profil SEO, OpenGraph, dan taksonomi berhasil disimpan.")
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *site) adminCMSRollback(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		id := r.PathValue("id")
		revNo, _ := strconv.Atoi(r.PostFormValue("target_revision_no"))
		if revNo <= 0 {
			s.setFlash(w, "error", "Nomor revisi tujuan tidak valid.")
			http.Redirect(w, r, "/admin/"+kind, http.StatusSeeOther)
			return
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/"+kind+"/"+url.PathEscape(id)+"/rollback", map[string]int{"target_revision_no": revNo}, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengembalikan revisi konten."))
		} else {
			s.setFlash(w, "success", fmt.Sprintf("Konten berhasil dikembalikan ke revisi #%d.", revNo))
		}
		http.Redirect(w, r, "/admin/"+kind, http.StatusSeeOther)
	}
}

func (s *site) adminFAQCategoryArchive(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/faqs/categories/"+url.PathEscape(id)+"/archive", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengarsipkan kategori FAQ."))
	} else {
		s.setFlash(w, "success", "Kategori FAQ berhasil diarsipkan.")
	}
	http.Redirect(w, r, "/admin/faqs", http.StatusSeeOther)
}

func (s *site) adminLearningPathNewRevision(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	ver, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/learning-paths/"+url.PathEscape(id)+"/revisions", map[string]int64{"expected_row_version": ver}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal membuat draf revisi baru jalur belajar."))
	} else {
		s.setFlash(w, "success", "Draf revisi baru jalur belajar berhasil dibuka tanpa mengganggu peserta aktif.")
	}
	http.Redirect(w, r, "/admin/learning-paths", http.StatusSeeOther)
}

func (s *site) adminWebinarAttendance(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	payload := map[string]string{
		"attendee_id": strings.TrimSpace(r.PostFormValue("attendee_id")),
		"status":      strings.TrimSpace(r.PostFormValue("status")),
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/webinars/"+url.PathEscape(id)+"/attendance", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui status kehadiran peserta webinar."))
	} else {
		s.setFlash(w, "success", "Kehadiran peserta webinar berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/webinars", http.StatusSeeOther)
}

func (s *site) adminWebinarAttendanceAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	sess := s.currentSession(r)
	if s.auth.Enabled() && (sess == nil || !isAdminRoleList(sess.Roles) || !s.verifyCSRFHeaderOrForm(r, sess)) {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Akses pembaruan kehadiran ditolak."})
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		AttendeeID string   `json:"attendee_id"`
		AttendeeIDs []string `json:"attendee_ids"`
		Status     string   `json:"status"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Payload kehadiran tidak valid."})
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "attended"
	}
	ids := req.AttendeeIDs
	if len(ids) == 0 && strings.TrimSpace(req.AttendeeID) != "" {
		ids = []string{strings.TrimSpace(req.AttendeeID)}
	}
	if len(ids) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Pilih minimal satu peserta."})
		return
	}
	updated := 0
	var lastErr string
	for _, aid := range ids {
		payload := map[string]string{"attendee_id": aid, "status": status}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/webinars/"+url.PathEscape(id)+"/attendance", payload, nil); err != nil {
			lastErr = fallbackMsg(msg, "Gagal memperbarui kehadiran.")
		} else {
			updated++
		}
	}
	if updated == 0 && lastErr != "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": lastErr})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "updated": updated, "status": status})
}

func (s *site) adminMoodleEventRequeue(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	next := safeLocalRedirect(r.PostFormValue("next"), "/admin/integration-health")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/moodle/events/"+url.PathEscape(id)+"/requeue", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengantrekan ulang peristiwa Moodle."))
	} else {
		s.setFlash(w, "success", "Peristiwa Moodle berhasil dimasukkan kembali ke antrean pemrosesan.")
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *site) adminSettingsRollback(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	srcVer, _ := strconv.ParseInt(r.PostFormValue("source_version"), 10, 64)
	expVer, _ := strconv.ParseInt(r.PostFormValue("expected_version"), 10, 64)
	if srcVer <= 0 {
		s.setFlash(w, "error", "Versi sumber rollback tidak valid.")
		http.Redirect(w, r, "/admin/settings", http.StatusSeeOther)
		return
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/platform-configuration/rollback", map[string]int64{
		"source_version": srcVer, "expected_version": expVer,
	}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal mengembalikan versi konfigurasi platform."))
	} else {
		s.setFlash(w, "success", fmt.Sprintf("Konfigurasi platform berhasil dikembalikan ke versi v%d.", srcVer))
	}
	http.Redirect(w, r, "/admin/settings", http.StatusSeeOther)
}
