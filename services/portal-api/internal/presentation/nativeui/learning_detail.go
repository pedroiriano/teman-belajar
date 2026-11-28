package nativeui

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

type learningDetail struct {
	Original, Format, Audience, Eligibility, Media, Video string
	JPLabel, JPChannelLabel                               string
	AcademyName, OrganizerName, LocationName              string
	DeliveryMode, DeliveryLabel                           string
	ProgramYear                                           int
	RegistrationOpen                                      bool
	PrerequisiteProgramSlugs                              []string
	HasProgress                                           bool
	ProgressPercent                                       int
	CompletedItems                                        int
	TotalItems                                            int
	BoundVersion                                          int
	NextStepLabel                                         string
	HasOpenCohorts                                        bool
	Cohorts                                               []cohortView
	Steps                                                 []stepView
}

type cohortView struct {
	ID, Label, Status, Starts, Ends, Opens, Closes string
	Capacity                                       int
	Selectable                                     bool
}

type stepView struct {
	Title, Summary, Kind, Availability, StateLabel, URL string
	Required, Milestone, Locked, External               bool
}

type programDetailResponse struct {
	Program struct {
		content
		Audience    string `json:"audience"`
		Eligibility string `json:"eligibility_text"`
		Cohorts     []struct {
			ID       string     `json:"id"`
			Label    string     `json:"label"`
			Status   string     `json:"status"`
			Starts   *time.Time `json:"starts_at"`
			Ends     *time.Time `json:"ends_at"`
			Opens    *time.Time `json:"enrollment_opens_at"`
			Closes   *time.Time `json:"enrollment_closes_at"`
			Capacity int        `json:"capacity"`
		} `json:"cohorts"`
	} `json:"program"`
	Courses []struct {
		MoodleCourseID int    `json:"moodle_course_id"`
		Title          string `json:"full_name"`
		Required       bool   `json:"required"`
		Availability   string `json:"availability"`
		StartURL       string `json:"start_url"`
	} `json:"courses"`
}

type pathDetailResponse struct {
	JPCredits *float64 `json:"jp_credits"`
	JPMode    string   `json:"jp_mode"`
	Version   struct {
		content
		Items []struct {
			Label     string   `json:"label"`
			Summary   string   `json:"summary"`
			Kind      string   `json:"kind"`
			SourceRef string   `json:"source_ref"`
			URL       string   `json:"url"`
			State     string   `json:"source_state"`
			Required  bool     `json:"required"`
			Milestone bool     `json:"milestone"`
			DependsOn []string `json:"prerequisite_keys"`
		} `json:"items"`
	} `json:"version"`
}

func (s *site) learningDetail(section learningSection) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		if len(slug) > 100 || !slugPattern.MatchString(slug) {
			s.render(w, http.StatusNotFound, "error", page{Title: "Materi tidak ditemukan"})
			return
		}
		p := page{Active: "catalog", Section: section.Title, SectionPath: section.Path, Example: s.api == ""}
		detail := &learningDetail{}
		var item content
		var status int
		var err error
		if s.api == "" {
			for _, sample := range section.Fixtures {
				if sample.Slug == slug {
					item = sample
					detail.Format = learningFormatName(sample.Format)
					switch section.Path {
					case "/learning-paths":
						detail.Steps = []stepView{
							{Title: "Kenali tanggung jawab pemilik dokumen", Kind: "Pengetahuan", Required: true, Availability: "Tersedia"},
							{Title: "Latihan membagi akses", Kind: "Pembelajaran singkat", Milestone: true, Locked: true, Availability: "Belum Memenuhi Syarat", StateLabel: "Belum Memenuhi Syarat"},
						}
					case "/training-programs":
						detail.Audience, detail.Eligibility = "Pengelola layanan digital", "Pahami dasar pengelolaan dokumen."
						detail.AcademyName, detail.OrganizerName = sample.AcademyName, sample.OrganizerName
						detail.LocationName, detail.ProgramYear = sample.LocationName, sample.ProgramYear
						detail.DeliveryMode, detail.DeliveryLabel = sample.DeliveryMode, deliveryModeLabel(sample.DeliveryMode)
						detail.RegistrationOpen = sample.RegistrationOpen
						detail.PrerequisiteProgramSlugs = sample.PrerequisiteProgramSlugs
						detail.HasOpenCohorts = true
						detail.Cohorts = []cohortView{{Label: "Gelombang contoh", Status: "Terjadwal", Starts: "7 Desember 2026, 09.00 WIB", Capacity: 24, Selectable: true}}
						detail.Steps = []stepView{{Title: "Prinsip tata kelola", Kind: "Kursus Moodle", Required: true, Availability: "Tersedia"}}
					default:
						item.Body = "Mulai dengan memisahkan dokumen berdasarkan siapa yang perlu melihatnya. Tinjau kembali akses saat peran seseorang berubah."
					}
					break
				}
			}
		} else {
			path := "/api/v1" + section.Path + "/" + slug
			detail.Original = s.portal + section.Path + "/" + slug
			switch section.Path {
			case "/training-programs":
				var response programDetailResponse
				status, _, err = s.fetch(r.Context(), path, &response)
				item, detail.Audience, detail.Eligibility = response.Program.content, response.Program.Audience, response.Program.Eligibility
				detail.AcademyName = item.AcademyName
				detail.OrganizerName = item.OrganizerName
				detail.ProgramYear = item.ProgramYear
				detail.LocationName = item.LocationName
				detail.DeliveryMode = item.DeliveryMode
				detail.DeliveryLabel = deliveryModeLabel(item.DeliveryMode)
				detail.RegistrationOpen = item.RegistrationOpen
				detail.PrerequisiteProgramSlugs = item.PrerequisiteProgramSlugs
				for _, cohort := range response.Program.Cohorts {
					stLow := strings.ToLower(strings.TrimSpace(cohort.Status))
					selectable := stLow != "cancelled" && stLow != "completed"
					if selectable {
						detail.HasOpenCohorts = true
					}
					detail.Cohorts = append(detail.Cohorts, cohortView{
						ID: cohort.ID, Label: cohort.Label, Status: cohortLabel(cohort.Status),
						Starts: optionalTime(cohort.Starts), Ends: optionalTime(cohort.Ends),
						Opens: optionalTime(cohort.Opens), Closes: optionalTime(cohort.Closes),
						Capacity: cohort.Capacity, Selectable: selectable,
					})
				}
				for _, course := range response.Courses {
					title := course.Title
					if title == "" {
						title = "Kursus Moodle"
					}
					courseURL := strings.TrimSpace(course.StartURL)
					if courseURL == "" && s.auth.MoodleURL != "" && course.MoodleCourseID > 0 {
						courseURL = strings.TrimRight(s.auth.MoodleURL, "/") + "/course/view.php?id=" + strconv.Itoa(course.MoodleCourseID)
					}
					ext := strings.HasPrefix(courseURL, "http://") || strings.HasPrefix(courseURL, "https://")
					detail.Steps = append(detail.Steps, stepView{Title: title, Kind: "Kursus Moodle", URL: courseURL, External: ext,
						Required: course.Required, Availability: availabilityLabel(course.Availability)})
				}
			case "/learning-paths":
				var response pathDetailResponse
				status, _, err = s.fetch(r.Context(), path, &response)
				item = response.Version.content
				item.JPCredits = response.JPCredits
				item.JPMode = response.JPMode
				for _, step := range response.Version.Items {
					stepURL, ext := resolveStepURL(step.Kind, step.SourceRef, step.URL, s.auth.MoodleURL)
					view := stepView{Title: step.Label, Summary: step.Summary, Kind: typeLabel(step.Kind), URL: stepURL, External: ext,
						Required: step.Required, Milestone: step.Milestone, Availability: availabilityLabel(step.State)}
					if len(step.DependsOn) > 0 && step.State == "available" {
						view.Locked = true
						view.Availability = "Belum Memenuhi Syarat"
						view.StateLabel = "Belum Memenuhi Syarat"
					}
					// Read-only overview. The signed-in path applies availability and prerequisites.
					detail.Steps = append(detail.Steps, view)
				}
			default:
				var response struct {
					content
					Media string `json:"featured_media_url"`
					Video string `json:"video_url"`
				}
				status, _, err = s.fetch(r.Context(), path, &response)
				item, detail.Media = response.content, previewImage(response.Media)
				detail.Format = learningFormatName(item.Format)
				if v := strings.TrimSpace(response.Video); strings.HasPrefix(v, "https://") || strings.HasPrefix(v, "http://") {
					detail.Video = v
				}
			}
		}
		if err != nil && status != http.StatusNotFound {
			s.render(w, http.StatusServiceUnavailable, "error", page{Title: "Materi belum dapat dimuat", Error: "Coba kembali beberapa saat lagi."})
			return
		}
		if item.Title == "" {
			s.render(w, http.StatusNotFound, "error", page{Title: "Materi tidak ditemukan"})
			return
		}
		detail.JPLabel, detail.JPChannelLabel = formatCatalogJPLabels(item.JPCredits, item.JPChannel, section.Path, item.Minutes)
		p.Title, p.Description, p.Article, p.Learning = item.Title, editorialSummary(item), item, detail
		sess := s.currentSession(r)
		if section.Path == "/training-programs" {
			p.Reviews = s.programReviews(r.Context(), slug)
			p.Mentors = s.loadProgramMentors(r.Context(), slug)
			p.Enrollment, p.MyReview = s.loadEnrollmentAndMyReview(r.Context(), sess, slug)
			p.MySurvey, p.MyMentorFeedbacks = s.loadMySurveyAndMentorFeedbacks(r.Context(), sess, slug)
			if item.ID != "" {
				p.Engagement = s.loadBookmarkOnlyState(r.Context(), sess, "training_program", item.ID)
			}
			if sess != nil && s.api != "" {
				var tpProg struct {
					CompletedCourses int     `json:"completed_courses"`
					TotalCourses     int     `json:"total_courses"`
					ProgressPercent  float64 `json:"progress_percent"`
				}
				if st, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/training-programs/"+slug, nil, &tpProg); err == nil && st == http.StatusOK && tpProg.TotalCourses > 0 {
					detail.HasProgress = true
					detail.CompletedItems = tpProg.CompletedCourses
					detail.TotalItems = tpProg.TotalCourses
					detail.ProgressPercent = int(tpProg.ProgressPercent + 0.5)
				}
			}
		}
		if section.Path == "/learning-paths" && sess != nil && s.api != "" {
			var lpProg struct {
				BoundVersion    int     `json:"bound_version"`
				ProgressPercent float64 `json:"progress_percent"`
				CompletedItems  int     `json:"completed_items"`
				TotalItems      int     `json:"total_items"`
				NextStep        *struct {
					Label string `json:"label"`
				} `json:"next_step"`
				Items []struct {
					Label     string  `json:"label"`
					Summary   string  `json:"summary"`
					Kind      string  `json:"kind"`
					Required  bool    `json:"required"`
					Milestone bool    `json:"milestone"`
					State     string  `json:"state"`
					Locked    bool    `json:"locked"`
					Progress  float64 `json:"progress"`
				} `json:"items"`
			}
			if st, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/learning/me/learning-paths/"+slug, nil, &lpProg); err == nil && st == http.StatusOK {
				detail.HasProgress = true
				detail.BoundVersion = lpProg.BoundVersion
				detail.ProgressPercent = int(lpProg.ProgressPercent + 0.5)
				detail.CompletedItems = lpProg.CompletedItems
				detail.TotalItems = lpProg.TotalItems
				if lpProg.NextStep != nil {
					detail.NextStepLabel = lpProg.NextStep.Label
				}
				if len(lpProg.Items) > 0 {
					urlByTitle := make(map[string]stepView, len(detail.Steps))
					for _, prev := range detail.Steps {
						urlByTitle[prev.Title] = prev
					}
					detail.Steps = nil
					for _, stItem := range lpProg.Items {
						stateLbl := "Tersedia"
						if stItem.Locked {
							stateLbl = "Belum Memenuhi Syarat"
						} else if stItem.State == "completed" || stItem.Progress >= 100 {
							stateLbl = "Selesai"
						} else if stItem.State == "in_progress" || stItem.Progress > 0 {
							stateLbl = "Berjalan"
						}
						prev := urlByTitle[stItem.Label]
						detail.Steps = append(detail.Steps, stepView{
							Title:        stItem.Label,
							Summary:      stItem.Summary,
							Kind:         typeLabel(stItem.Kind),
							URL:          prev.URL,
							External:     prev.External,
							Required:     stItem.Required,
							Milestone:    stItem.Milestone,
							Locked:       stItem.Locked,
							Availability: stateLbl,
							StateLabel:   stateLbl,
						})
					}
				}
			}
		}
		if section.Path == "/microlearning" && item.ID != "" {
			p.MicroProgress = s.loadMicroProgress(r.Context(), sess, item.ID)
			p.Engagement = s.loadEngagementState(r.Context(), sess, "microlearning", item.ID)
		}
		p.Canonical = s.portal + section.Path + "/" + slug
		p.Article.Artwork = bannerArtwork(section.Path, 0)
		if p.Article.Artwork != "" {
			p.OGImage = s.portal + "/assets/visuals/" + p.Article.Artwork + "-1536.webp"
		}
		p.Blocks = articleBlocks(strings.TrimSpace(item.Body + "\n" + item.Description))
		s.render(w, http.StatusOK, "learning", p)
	}
}

func optionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return timeLabel(value.Format(time.RFC3339))
}

func learningFormatName(value string) string {
	for _, option := range learningFormats {
		if value == option.Value && value != "" {
			return option.Label
		}
	}
	return ""
}

func cohortLabel(status string) string {
	switch status {
	case "scheduled":
		return "Terjadwal"
	case "completed":
		return "Selesai"
	case "cancelled":
		return "Dibatalkan"
	default:
		return "Periksa status di pendaftaran"
	}
}

func availabilityLabel(status string) string {
	switch status {
	case "available":
		return "Tersedia"
	case "unavailable":
		return "Belum tersedia"
	case "degraded":
		return "Status perlu diperiksa"
	default:
		return "Periksa ketersediaan"
	}
}

func resolveStepURL(kind, sourceRef, rawURL, moodleBase string) (string, bool) {
	u := strings.TrimSpace(rawURL)
	if strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//") {
		return u, false
	}
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		return u, true
	}
	ref := strings.TrimSpace(sourceRef)
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "webinar":
		if _, err := strconv.Atoi(ref); err == nil {
			return "/webinars/" + ref, false
		}
	case "course":
		if moodleBase != "" && ref != "" {
			if _, err := strconv.Atoi(ref); err == nil {
				return strings.TrimRight(moodleBase, "/") + "/course/view.php?id=" + ref, true
			}
		}
	}
	return "", false
}
