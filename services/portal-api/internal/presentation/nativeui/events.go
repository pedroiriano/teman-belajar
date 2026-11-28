package nativeui

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type calendarEventItem struct {
	ID              string
	Title           string
	Category        string // "training", "webinar", "announcement", "editorial", "internal"
	CategoryLabel   string
	Tone            string // "primary", "webinar", "warn", "editorial", "internal"
	Date            string // YYYY-MM-DD (WIB)
	Time            string // HH:MM (WIB)
	DateLabel       string
	DayNum          string
	MonthShort      string
	EndDate         string
	Status          string
	StatusLabel     string
	Summary         string
	Meta            string // speaker / cohort / owner
	Href            string
	ICSHref         string
	HasConflict     bool
	ConflictDetails string
	CanPublishNow   bool
	CanCancel       bool
}

type calendarDayCell struct {
	Date          string
	DayNum        int
	Outside       bool
	IsToday       bool
	IsSelected    bool
	HasConflict   bool
	Href          string
	Events        []calendarEventItem
	OverflowCount int
}

type calendarMonthView struct {
	Month             string // YYYY-MM
	MonthLabel        string // "November 2026"
	PrevMonth         string
	NextMonth         string
	TodayMonth        string
	TodayDate         string
	SelectedDate      string
	SelectedDateLabel string
	PrevHref          string
	NextHref          string
	TodayHref         string
	Filter            string
	Cells             []calendarDayCell
	SelectedEvents    []calendarEventItem
	MonthEvents       []calendarEventItem
	UpcomingEvents    []calendarEventItem
	TotalMonthEvents  int
	TrainingCount     int
	WebinarCount      int
	AnnouncementCount int
}

var indonesianMonths = []string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

var indonesianWeekdays = []string{
	"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu",
}

func jakartaLoc() *time.Location {
	return time.FixedZone("WIB", 7*60*60)
}

func normalizeMonthParam(raw string, now time.Time) string {
	raw = strings.TrimSpace(raw)
	if len(raw) == 7 {
		if t, err := time.Parse("2006-01", raw); err == nil && t.Year() >= 2000 && t.Year() <= 2100 {
			return raw
		}
	}
	return now.In(jakartaLoc()).Format("2006-01")
}

func normalizeDateParam(raw, month string, now time.Time) string {
	raw = strings.TrimSpace(raw)
	if len(raw) == 10 {
		if _, err := time.Parse("2006-01-02", raw); err == nil && strings.HasPrefix(raw, month+"-") {
			return raw
		}
	}
	today := now.In(jakartaLoc()).Format("2006-01-02")
	if strings.HasPrefix(today, month+"-") {
		return today
	}
	return month + "-01"
}

func formatIndoFullDate(ymd string) string {
	t, err := time.Parse("2006-01-02", ymd)
	if err != nil {
		return ymd
	}
	return fmt.Sprintf("%s, %d %s %d", indonesianWeekdays[t.Weekday()], t.Day(), indonesianMonths[t.Month()-1], t.Year())
}

func formatIndoMonthLabel(ym string) string {
	t, err := time.Parse("2006-01", ym)
	if err != nil {
		return ym
	}
	return fmt.Sprintf("%s %d", indonesianMonths[t.Month()-1], t.Year())
}

func buildCalendarMonth(basePath, filterParam, filterVal, monthStr, selectedDateStr string, allEvents []calendarEventItem) *calendarMonthView {
	loc := jakartaLoc()
	now := time.Now().In(loc)
	todayDate := now.Format("2006-01-02")
	todayMonth := now.Format("2006-01")
	month := normalizeMonthParam(monthStr, now)
	selected := normalizeDateParam(selectedDateStr, month, now)

	firstOfMonth, _ := time.Parse("2006-01-02", month+"-01")
	prevMonth := firstOfMonth.AddDate(0, -1, 0).Format("2006-01")
	nextMonth := firstOfMonth.AddDate(0, 1, 0).Format("2006-01")

	makeHref := func(m, d string) string {
		q := url.Values{}
		if m != "" {
			q.Set("month", m)
		}
		if d != "" {
			q.Set("date", d)
		}
		if filterVal != "" && filterVal != "all" {
			q.Set(filterParam, filterVal)
		}
		if len(q) == 0 {
			return basePath
		}
		return basePath + "?" + q.Encode()
	}

	byDate := make(map[string][]calendarEventItem)
	var monthEvents, upcoming []calendarEventItem
	var trainingCnt, webinarCnt, annCnt int

	for _, ev := range allEvents {
		if strings.HasPrefix(ev.Date, month+"-") {
			byDate[ev.Date] = append(byDate[ev.Date], ev)
			monthEvents = append(monthEvents, ev)
			switch ev.Category {
			case "training":
				trainingCnt++
			case "webinar":
				webinarCnt++
			case "announcement":
				annCnt++
			}
		}
		if ev.Date >= todayDate {
			upcoming = append(upcoming, ev)
		}
	}

	sortEvents := func(xs []calendarEventItem) {
		sort.SliceStable(xs, func(i, j int) bool {
			if xs[i].Date != xs[j].Date {
				return xs[i].Date < xs[j].Date
			}
			return xs[i].Time < xs[j].Time
		})
	}
	sortEvents(monthEvents)
	sortEvents(upcoming)
	for k := range byDate {
		sortEvents(byDate[k])
	}

	// Monday-first grid: Monday=0 .. Sunday=6
	offset := (int(firstOfMonth.Weekday()) + 6) % 7
	daysInMonth := firstOfMonth.AddDate(0, 1, -1).Day()
	totalCells := 35
	if offset+daysInMonth > 35 {
		totalCells = 42
	}
	gridStart := firstOfMonth.AddDate(0, 0, -offset)
	cells := make([]calendarDayCell, 0, totalCells)
	for i := 0; i < totalCells; i++ {
		day := gridStart.AddDate(0, 0, i)
		ymd := day.Format("2006-01-02")
		outside := !strings.HasPrefix(ymd, month+"-")
		dayEvents := byDate[ymd]
		hasConflict := false
		for _, ev := range dayEvents {
			if ev.HasConflict {
				hasConflict = true
				break
			}
		}
		visible := dayEvents
		overflow := 0
		if len(dayEvents) > 3 {
			visible = dayEvents[:3]
			overflow = len(dayEvents) - 3
		}
		targetMonth := ymd[:7]
		cells = append(cells, calendarDayCell{
			Date:          ymd,
			DayNum:        day.Day(),
			Outside:       outside,
			IsToday:       ymd == todayDate,
			IsSelected:    ymd == selected,
			HasConflict:   hasConflict,
			Href:          makeHref(targetMonth, ymd),
			Events:        visible,
			OverflowCount: overflow,
		})
	}

	return &calendarMonthView{
		Month:             month,
		MonthLabel:        formatIndoMonthLabel(month),
		PrevMonth:         prevMonth,
		NextMonth:         nextMonth,
		TodayMonth:        todayMonth,
		TodayDate:         todayDate,
		SelectedDate:      selected,
		SelectedDateLabel: formatIndoFullDate(selected),
		PrevHref:          makeHref(prevMonth, ""),
		NextHref:          makeHref(nextMonth, ""),
		TodayHref:         makeHref(todayMonth, todayDate),
		Filter:            filterVal,
		Cells:             cells,
		SelectedEvents:    byDate[selected],
		MonthEvents:       monthEvents,
		UpcomingEvents:    upcoming,
		TotalMonthEvents:  len(monthEvents),
		TrainingCount:     trainingCnt,
		WebinarCount:      webinarCnt,
		AnnouncementCount: annCnt,
	}
}

func makeICSHref(title, startISO, endISO, desc, href string) string {
	q := url.Values{
		"title": {title},
		"start": {startISO},
	}
	if endISO != "" {
		q.Set("end", endISO)
	}
	if desc != "" {
		if len(desc) > 220 {
			desc = desc[:220]
		}
		q.Set("desc", desc)
	}
	if href != "" {
		q.Set("url", href)
	}
	return "/events.ics?" + q.Encode()
}

func parseWIBDateTime(raw string) (string, string, time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", time.Time{}, false
	}
	loc := jakartaLoc()
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			wib := t.In(loc)
			hhmm := wib.Format("15:04")
			if layout == "2006-01-02" {
				hhmm = "09:00"
			}
			return wib.Format("2006-01-02"), hhmm, wib, true
		}
	}
	return "", "", time.Time{}, false
}

func shortIndoMonthDay(ymd string) (string, string) {
	t, err := time.Parse("2006-01-02", ymd)
	if err != nil {
		return "", ""
	}
	shortMonths := [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	return fmt.Sprintf("%02d", t.Day()), shortMonths[t.Month()-1]
}

func (s *site) homeUpcomingEvents(r *http.Request) []calendarEventItem {
	all := s.collectPublicEvents(r)
	if len(all) == 0 {
		return nil
	}
	today := time.Now().In(jakartaLoc()).Format("2006-01-02")
	var upcoming, fallback []calendarEventItem
	for _, ev := range all {
		ev.DayNum, ev.MonthShort = shortIndoMonthDay(ev.Date)
		if ev.Date >= today {
			upcoming = append(upcoming, ev)
		} else {
			fallback = append(fallback, ev)
		}
	}
	sort.SliceStable(upcoming, func(i, j int) bool {
		if upcoming[i].Date != upcoming[j].Date {
			return upcoming[i].Date < upcoming[j].Date
		}
		return upcoming[i].Time < upcoming[j].Time
	})
	if len(upcoming) > 5 {
		return upcoming[:5]
	}
	if len(upcoming) > 0 {
		return upcoming
	}
	sort.SliceStable(fallback, func(i, j int) bool {
		if fallback[i].Date != fallback[j].Date {
			return fallback[i].Date > fallback[j].Date
		}
		return fallback[i].Time > fallback[j].Time
	})
	if len(fallback) > 4 {
		return fallback[:4]
	}
	return fallback
}

func (s *site) collectPublicEvents(r *http.Request) []calendarEventItem {
	var allEvents []calendarEventItem
	now := time.Now().In(jakartaLoc())

	if s.api == "" {
		today := now.Format("2006-01-02")
		d1 := now.AddDate(0, 0, 2).Format("2006-01-02")
		d2 := now.AddDate(0, 0, 5).Format("2006-01-02")
		allEvents = []calendarEventItem{
			{
				ID: "fx-train-1", Title: "Manajemen Pengetahuan Instansi Pemerintah (Gelombang 1)",
				Category: "training", CategoryLabel: "Pelatihan Penuh", Tone: "primary",
				Date: d1, Time: "08:30", DateLabel: formatIndoFullDate(d1),
				Status: "scheduled", StatusLabel: "Pendaftaran Dibuka",
				Summary: "Program kompetensi penyusunan taksonomi, Paspor Pengetahuan PerBRIN 2/2024, dan evaluasi kematangan KMS.",
				Meta: "Gelombang 1 · Moodle LMS", Href: "/training-programs/manajemen-pengetahuan-instansi",
				ICSHref: makeICSHref("Pelatihan: Manajemen Pengetahuan Instansi Pemerintah", d1+"T08:30:00+07:00", d1+"T16:00:00+07:00", "Gelombang 1 Teman Belajar", "/training-programs/manajemen-pengetahuan-instansi"),
			},
			{
				ID: "fx-web-1", Title: "Klinik Kepatuhan UU PDP & UU KIP untuk Kontributor",
				Category: "webinar", CategoryLabel: "Webinar & Live", Tone: "webinar",
				Date: d2, Time: "13:30", DateLabel: formatIndoFullDate(d2),
				Status: "upcoming", StatusLabel: "Terjadwal",
				Summary: "Sesi langsung tanya jawab pengenalan data pribadi sensitif dan pemindai pra-terbit.",
				Meta: "Narasumber: Tim Tata Kelola Data", Href: "/webinars",
				ICSHref: makeICSHref("Webinar: Klinik Kepatuhan UU PDP & UU KIP", d2+"T13:30:00+07:00", d2+"T15:00:00+07:00", "Sesi Live Teman Belajar", "/webinars"),
			},
			{
				ID: "fx-ann-1", Title: "Pembaruan Jadwal Gelombang Pelatihan & Sinkronisasi Sertifikat",
				Category: "announcement", CategoryLabel: "Pengumuman", Tone: "warn",
				Date: today, Time: "09:00", DateLabel: formatIndoFullDate(today),
				Status: "published", StatusLabel: "Berlaku",
				Summary: "Informasi jadwal rilis gelombang pelatihan dan verifikasi sertifikat kompetensi digital.",
				Meta: "Pengumuman Resmi", Href: "/announcements",
				ICSHref: makeICSHref("Pengumuman Teman Belajar", today+"T09:00:00+07:00", today+"T10:00:00+07:00", "Pengumuman Resmi", "/announcements"),
			},
		}
		return allEvents
	}
	// 1. Live Training Program Cohorts
	var tpList struct {
		Data []struct {
			Slug    string `json:"slug"`
			Title   string `json:"title"`
			Summary string `json:"summary"`
		} `json:"data"`
	}
	if _, _, err := s.fetch(r.Context(), "/api/v1/training-programs?page=1&page_size=12", &tpList); err == nil {
		for _, tp := range tpList.Data {
			if !slugPattern.MatchString(tp.Slug) {
				continue
			}
			var detail struct {
				Program struct {
					Title   string `json:"title"`
					Summary string `json:"summary"`
					Cohorts []struct {
						ID             string `json:"id"`
						Label          string `json:"label"`
						Status         string `json:"status"`
						StartsAt       string `json:"starts_at"`
						EndsAt         string `json:"ends_at"`
						Capacity       int    `json:"capacity"`
						ConfirmedCount int    `json:"confirmed_count"`
					} `json:"cohorts"`
				} `json:"program"`
			}
			if _, _, err := s.fetch(r.Context(), "/api/v1/training-programs/"+tp.Slug, &detail); err != nil {
				continue
			}
			for _, ch := range detail.Program.Cohorts {
				ymd, hhmm, _, ok := parseWIBDateTime(ch.StartsAt)
				if !ok {
					continue
				}
				stLabel := "Terjadwal"
				switch strings.ToLower(ch.Status) {
				case "open", "scheduled", "upcoming":
					stLabel = "Terjadwal"
				case "ongoing", "active":
					stLabel = "Berlangsung"
				case "completed":
					stLabel = "Selesai"
				case "cancelled":
					stLabel = "Dibatalkan"
				}
				meta := firstNonEmpty(ch.Label, "Gelombang Pelatihan")
				if ch.Capacity > 0 {
					meta = fmt.Sprintf("%s · Kuota %d/%d", meta, ch.ConfirmedCount, ch.Capacity)
				}
				title := tp.Title
				if ch.Label != "" {
					title = tp.Title + " (" + ch.Label + ")"
				}
				href := "/training-programs/" + tp.Slug
				allEvents = append(allEvents, calendarEventItem{
					ID:            "cohort-" + ch.ID,
					Title:         title,
					Category:      "training",
					CategoryLabel: "Pelatihan Penuh",
					Tone:          "primary",
					Date:          ymd,
					Time:          hhmm,
					DateLabel:     formatIndoFullDate(ymd),
					EndDate:       ch.EndsAt,
					Status:        ch.Status,
					StatusLabel:   stLabel,
					Summary:       firstNonEmpty(detail.Program.Summary, tp.Summary),
					Meta:          meta,
					Href:          href,
					ICSHref:       makeICSHref(title, ch.StartsAt, ch.EndsAt, firstNonEmpty(detail.Program.Summary, tp.Summary), href),
				})
			}
		}
	}

	// 2. Live Webinars (authenticated users receive personalized state; visitors receive sanitized public schedule)
	var webRes struct {
		Data []liveWebinarView `json:"data"`
	}
	webOK := false
	if sess := s.currentSession(r); sess != nil {
		if status, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/webinars?page=1&page_size=24", nil, &webRes); err == nil && status == http.StatusOK {
			webOK = true
		}
	} else {
		if status, _, err := s.fetch(r.Context(), "/api/v1/public/webinars?page=1&page_size=24", &webRes); err == nil && status == http.StatusOK {
			webOK = true
		}
	}
	if webOK {
		for _, wv := range webRes.Data {
			ymd, hhmm, _, ok := parseWIBDateTime(wv.StartsAt)
			if !ok {
				continue
			}
			stLabel := "Terjadwal"
			if wv.Registered {
				stLabel = "Anda Terdaftar"
			} else if strings.EqualFold(wv.Status, "live") {
				stLabel = "Sedang Berlangsung"
			} else if strings.EqualFold(wv.Status, "completed") {
				stLabel = "Selesai / Rekaman"
			}
			meta := strings.Join(wv.Speakers, ", ")
			if wv.Capacity > 0 {
				if meta != "" {
					meta += fmt.Sprintf(" · Kuota %d/%d", wv.RegisteredCount, wv.Capacity)
				} else {
					meta = fmt.Sprintf("Kuota %d/%d peserta", wv.RegisteredCount, wv.Capacity)
				}
			}
			href := fmt.Sprintf("/webinars/%d", wv.ID)
			allEvents = append(allEvents, calendarEventItem{
				ID:            fmt.Sprintf("webinar-%d", wv.ID),
				Title:         wv.Title,
				Category:      "webinar",
				CategoryLabel: "Webinar & Live",
				Tone:          "webinar",
				Date:          ymd,
				Time:          hhmm,
				DateLabel:     formatIndoFullDate(ymd),
				EndDate:       wv.EndsAt,
				Status:        wv.Status,
				StatusLabel:   stLabel,
				Summary:       wv.Summary,
				Meta:          meta,
				Href:          href,
				ICSHref:       makeICSHref("Webinar: "+wv.Title, wv.StartsAt, wv.EndsAt, wv.Summary, href),
			})
		}
	}

	// 3. Active Announcements with schedule/published date
	var annRes result
	if _, _, err := s.fetch(r.Context(), "/api/v1/announcements", &annRes); err == nil {
		for _, ann := range annRes.Data {
			if ann.Title == "" || !slugPattern.MatchString(ann.Slug) {
				continue
			}
			rawDate := firstNonEmpty(ann.StartAt, ann.PublishedAt)
			ymd, hhmm, _, ok := parseWIBDateTime(rawDate)
			if !ok {
				continue
			}
			href := "/announcements/" + ann.Slug
			summary := editorialSummary(ann)
			allEvents = append(allEvents, calendarEventItem{
				ID:            "ann-" + ann.ID,
				Title:         ann.Title,
				Category:      "announcement",
				CategoryLabel: "Pengumuman",
				Tone:          "warn",
				Date:          ymd,
				Time:          hhmm,
				DateLabel:     formatIndoFullDate(ymd),
				EndDate:       ann.EndAt,
				Status:        "published",
				StatusLabel:   "Pengumuman Aktif",
				Summary:       summary,
				Meta:          "Pengumuman Resmi Teman Belajar",
				Href:          href,
				ICSHref:       makeICSHref(ann.Title, rawDate, ann.EndAt, summary, href),
			})
		}
	}
	return allEvents
}

func (s *site) publicEventsPage(w http.ResponseWriter, r *http.Request) {
	kindFilter := strings.TrimSpace(r.URL.Query().Get("kind"))
	switch kindFilter {
	case "training", "webinar", "announcement":
	default:
		kindFilter = ""
	}
	monthParam := r.URL.Query().Get("month")
	dateParam := r.URL.Query().Get("date")

	allEvents := s.collectPublicEvents(r)

	filtered := make([]calendarEventItem, 0, len(allEvents))
	for _, ev := range allEvents {
		if kindFilter == "" || ev.Category == kindFilter {
			filtered = append(filtered, ev)
		}
	}

	cal := buildCalendarMonth("/events", "kind", kindFilter, monthParam, dateParam, filtered)
	// Also count totals across all categories for the active month
	cal.TrainingCount, cal.WebinarCount, cal.AnnouncementCount = 0, 0, 0
	for _, ev := range allEvents {
		if strings.HasPrefix(ev.Date, cal.Month+"-") {
			switch ev.Category {
			case "training":
				cal.TrainingCount++
			case "webinar":
				cal.WebinarCount++
			case "announcement":
				cal.AnnouncementCount++
			}
		}
	}
	cal.TotalMonthEvents = cal.TrainingCount + cal.WebinarCount + cal.AnnouncementCount

	s.render(w, http.StatusOK, "events", page{
		Title:       "Kalender Kegiatan & Event Pembelajaran",
		Description: "Pantau jadwal gelombang Pelatihan Penuh, sesi Webinar & Live, serta agenda pengumuman resmi Teman Belajar dalam tampilan kalender interaktif (WIB).",
		Active:      "catalog",
		Section:     "Kalender & Event",
		SectionPath: "/events",
		Canonical:   s.portal + "/events",
		Example:     s.api == "",
		Calendar:    cal,
	})
}

func sanitizeICSText(v string) string {
	v = strings.ReplaceAll(v, "\r\n", " ")
	v = strings.ReplaceAll(v, "\n", " ")
	v = strings.ReplaceAll(v, "\r", " ")
	v = strings.ReplaceAll(v, "\\", "\\\\")
	v = strings.ReplaceAll(v, ";", "\\;")
	v = strings.ReplaceAll(v, ",", "\\,")
	return strings.TrimSpace(v)
}

func (s *site) eventICSExport(w http.ResponseWriter, r *http.Request) {
	title := sanitizeICSText(firstNonEmpty(r.URL.Query().Get("title"), "Agenda Teman Belajar"))
	if len(title) > 160 {
		title = title[:160]
	}
	desc := sanitizeICSText(r.URL.Query().Get("desc"))
	if len(desc) > 320 {
		desc = desc[:320]
	}
	_, _, startTime, ok := parseWIBDateTime(r.URL.Query().Get("start"))
	if !ok {
		http.Error(w, "Format tanggal mulai event tidak valid.", http.StatusBadRequest)
		return
	}
	_, _, endTime, endOK := parseWIBDateTime(r.URL.Query().Get("end"))
	if !endOK || !endTime.After(startTime) {
		endTime = startTime.Add(2 * time.Hour)
	}
	targetPath := safeLocalRedirect(r.URL.Query().Get("url"), "/events")
	fullURL := sanitizeICSText(s.portal + targetPath)
	nowUTC := time.Now().UTC().Format("20060102T150405Z")
	h := sha256.Sum256([]byte(title + "|" + startTime.UTC().Format(time.RFC3339) + "|" + targetPath))
	uid := fmt.Sprintf("tb-%d-%x@teman-belajar.local", startTime.Unix(), h[:4])

	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//Teman Belajar//Kalender Pembelajaran//ID\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")
	b.WriteString("BEGIN:VEVENT\r\n")
	b.WriteString("UID:" + uid + "\r\n")
	b.WriteString("DTSTAMP:" + nowUTC + "\r\n")
	b.WriteString("DTSTART:" + startTime.UTC().Format("20060102T150405Z") + "\r\n")
	b.WriteString("DTEND:" + endTime.UTC().Format("20060102T150405Z") + "\r\n")
	b.WriteString("SUMMARY:" + title + "\r\n")
	if desc != "" {
		b.WriteString("DESCRIPTION:" + desc + "\\n" + fullURL + "\r\n")
	} else {
		b.WriteString("DESCRIPTION:" + fullURL + "\r\n")
	}
	b.WriteString("URL:" + fullURL + "\r\n")
	b.WriteString("END:VEVENT\r\n")
	b.WriteString("END:VCALENDAR\r\n")

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="teman-belajar-event.ics"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}
