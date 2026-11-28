package nativeui

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type adminLearningRow struct {
	ID              string
	Slug            string
	Title           string
	Subtitle        string
	Body            string
	Meta            string
	Status          string
	StatusText      string
	UpdatedAt       string
	Format          string
	Duration        int
	Rating          int
	VideoURL        string
	FeaturedMediaID string
	Audience        string
	EligibilityText string
	Category          string
	Level             string
	AcademyName       string
	OrganizerName     string
	ProgramYear       int
	LocationName      string
	DeliveryMode      string
	PrerequisiteSlugs string
	Tags              string
	ProgramSlug     string
	UserEmail       string
	Speaker         string
	Provider        string
	CoverImageURL   string
	StartsAt        string
	EndsAt          string
	JoinURL         string
	RecordingURL    string
	Capacity        int
	RegisteredCount int
	Version         int64
	JPCredits       float64
	HasJPCredits    bool
	JPCreditsInput  string
	JPChannel         string
	JPMode            string
	DocumentStatus    string
	DocumentURL       string
	DocumentFilename  string
	SubstanceScore    string
	SubstancePassed   string
	WaitlistPosition  int
}

type adminProgramOption struct {
	Slug    string
	Title   string
	Cohorts []struct {
		ID    string `json:"id"`
		Label string `json:"label"`
	}
}

type adminPathOption struct {
	ID    string
	Slug  string
	Title string
}

type adminLearningData struct {
	Kind           string // "training_programs", "enrollments", "course_reviews", "microlearning", "learning_paths", "learning_journeys", "webinars"
	ModuleKey      string
	Rows           []adminLearningRow
	ProgramOptions []adminProgramOption
	PathOptions    []adminPathOption
	Error          string
}

func (s *site) adminLearningList(kind, title, description, apiPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, handled := s.requireAdmin(w, r)
		if handled {
			return
		}
		pageNum := parsePositiveInt(r.URL.Query().Get("page"), 1)
		const pageSize = 50
		ld := &adminLearningData{Kind: kind, ModuleKey: kind}
		if s.api != "" && sess != nil {
			var raw map[string]any
			if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, adminWithPageQuery(apiPath, pageNum), nil, &raw); err != nil {
				ld.Error = fallbackMsg(msg, "Data modul pembelajaran belum dapat dimuat.")
			} else {
				var list []any
				if d, ok := raw["data"].([]any); ok {
					list = d
				} else if d, ok := raw["reviews"].([]any); ok {
					list = d
				}
				for _, entry := range list {
					m, ok := entry.(map[string]any)
					if !ok {
						continue
					}
					speaker := strField(m, "speaker")
					if speaker == "" {
						if sps, ok := m["speakers"].([]any); ok {
							var names []string
							for _, sp := range sps {
								if sVal, ok := sp.(string); ok && strings.TrimSpace(sVal) != "" {
									names = append(names, strings.TrimSpace(sVal))
								}
							}
							speaker = strings.Join(names, ", ")
						}
					}
					var tagNames []string
					if tg, ok := m["tags"].([]any); ok {
						for _, t := range tg {
							if ts, ok := t.(string); ok && strings.TrimSpace(ts) != "" {
								tagNames = append(tagNames, strings.TrimSpace(ts))
							}
						}
					}
					var prereqSlugs []string
					if ps, ok := m["prerequisite_program_slugs"].([]any); ok {
						for _, p := range ps {
							if sVal, ok := p.(string); ok && strings.TrimSpace(sVal) != "" {
								prereqSlugs = append(prereqSlugs, strings.TrimSpace(sVal))
							}
						}
					}
					row := adminLearningRow{
						ID:                idString(m["id"]),
						Slug:              firstNonEmpty(strField(m, "slug"), strField(m, "program_slug")),
						Title:             firstNonEmpty(strField(m, "title"), strField(m, "program_title"), strField(m, "user_name"), strField(m, "author_name")),
						Subtitle:          firstNonEmpty(strField(m, "summary"), strField(m, "content"), strField(m, "cohort_label"), speaker),
						Body:              firstNonEmpty(strField(m, "body"), strField(m, "description"), strField(m, "summary")),
						Meta:              firstNonEmpty(strField(m, "academy_name"), strField(m, "user_email"), strField(m, "program_slug"), strField(m, "format"), strField(m, "slug")),
						Status:            strField(m, "status"),
						UpdatedAt:         firstNonEmpty(strField(m, "updated_at"), strField(m, "applied_at"), strField(m, "created_at"), strField(m, "starts_at")),
						Format:            strField(m, "format"),
						Duration:          intField(m, "duration_minutes"),
						Rating:            intField(m, "rating"),
						VideoURL:          strField(m, "video_url"),
						FeaturedMediaID:   strField(m, "featured_media_id"),
						Audience:          strField(m, "audience"),
						EligibilityText:   strField(m, "eligibility_text"),
						Category:          strField(m, "category"),
						Level:             strField(m, "level"),
						AcademyName:       strField(m, "academy_name"),
						OrganizerName:     strField(m, "organizer_name"),
						ProgramYear:       intField(m, "program_year"),
						LocationName:      strField(m, "location_name"),
						DeliveryMode:      firstNonEmpty(strField(m, "delivery_mode"), "online"),
						PrerequisiteSlugs: strings.Join(prereqSlugs, ", "),
						Tags:              strings.Join(tagNames, ", "),
						ProgramSlug:     strField(m, "program_slug"),
						UserEmail:       strField(m, "user_email"),
						Speaker:         speaker,
						Provider:        strField(m, "provider"),
						CoverImageURL:   strField(m, "cover_image_url"),
						StartsAt:        strField(m, "starts_at"),
						EndsAt:          strField(m, "ends_at"),
						JoinURL:         strField(m, "join_url"),
						RecordingURL:    strField(m, "recording_url"),
						Capacity:        intField(m, "capacity"),
						RegisteredCount: intField(m, "registered_count"),
						Version:         int64(firstPositive(intField(m, "version"), intField(m, "row_version"))),
						JPChannel:         strField(m, "jp_channel"),
						JPMode:            strField(m, "jp_mode"),
						DocumentStatus:    strField(m, "document_status"),
						DocumentURL:       strField(m, "document_url"),
						DocumentFilename:  strField(m, "document_filename"),
						WaitlistPosition:  intField(m, "waitlist_position"),
					}
					if sc, ok := floatFieldOK(m, "substance_score"); ok {
						row.SubstanceScore = fmt.Sprintf("%.1f", sc)
					}
					if sp, ok := m["substance_passed"].(bool); ok {
						if sp {
							row.SubstancePassed = "Lulus"
						} else {
							row.SubstancePassed = "Tidak Lulus"
						}
					}
					if v, ok := floatFieldOK(m, "jp_credits"); ok {
						row.JPCredits = v
						row.HasJPCredits = true
						row.JPCreditsInput = fmt.Sprintf("%.2f", v)
						row.JPCreditsInput = strings.TrimRight(strings.TrimRight(row.JPCreditsInput, "0"), ".")
					} else if kind == "training_programs" {
						row.JPCredits = 8
						row.HasJPCredits = true
						row.JPCreditsInput = "8"
					} else if kind == "webinars" {
						row.JPCredits = 2
						row.HasJPCredits = true
						row.JPCreditsInput = "2"
					} else if kind == "learning_paths" {
						row.JPCredits = 4
						row.HasJPCredits = true
						row.JPCreditsInput = "4"
					}
					if row.JPChannel == "" && kind == "training_programs" {
						row.JPChannel = "klasikal"
					}
					if row.JPMode == "" && kind == "learning_paths" {
						row.JPMode = "additive_non_moodle"
					}
					if row.Title == "" {
						if ver, ok := m["version"].(map[string]any); ok {
							row.Title = strField(ver, "title")
							row.Subtitle = strField(ver, "summary")
							row.Body = strField(ver, "description")
							if row.Status == "" {
								row.Status = strField(ver, "status")
							}
						}
					}
					row.StatusText = adminStatusLabel(row.Status)
					ld.Rows = append(ld.Rows, row)
				}
			}
			if kind == "enrollments" {
				var tpRes struct {
					Data []struct {
						Slug    string `json:"slug"`
						Title   string `json:"title"`
						Cohorts []struct {
							ID    string `json:"id"`
							Label string `json:"label"`
						} `json:"cohorts"`
					} `json:"data"`
				}
				if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/training-programs?page=1&page_size=50", nil, &tpRes); err == nil {
					for _, tp := range tpRes.Data {
						ld.ProgramOptions = append(ld.ProgramOptions, adminProgramOption{Slug: tp.Slug, Title: tp.Title, Cohorts: tp.Cohorts})
					}
				}
			}
			if kind == "learning_journeys" {
				var lpRes struct {
					Data []struct {
						ID      string `json:"id"`
						Slug    string `json:"slug"`
						Version struct {
							Title string `json:"title"`
						} `json:"version"`
					} `json:"data"`
				}
				if _, _, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/learning-paths?page=1&page_size=50", nil, &lpRes); err == nil {
					for _, lp := range lpRes.Data {
						ld.PathOptions = append(ld.PathOptions, adminPathOption{ID: lp.ID, Slug: lp.Slug, Title: firstNonEmpty(lp.Version.Title, lp.Slug)})
					}
				}
			}
		}
		prev, next := adminServerPager(r.URL.Path, pageNum, len(ld.Rows), pageSize)
		s.render(w, http.StatusOK, "admin_learning_list", page{
			Title: title, Description: description, Active: kind, IsAdmin: true, Example: s.api == "", AdminLearning: ld, Previous: prev, Next: next,
		})
	}
}

func firstPositive(vals ...int) int {
	for _, v := range vals {
		if v > 0 {
			return v
		}
	}
	return 0
}

func (s *site) adminEnrollmentDecision(confirm bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		id := r.PathValue("id")
		action := "confirm"
		okMsg := "Pendaftaran peserta berhasil dikonfirmasi dan disinkronkan."
		var body any
		if !confirm {
			action = "reject"
			okMsg = "Pendaftaran peserta telah ditolak."
			reason := strings.TrimSpace(r.PostFormValue("reason"))
			if reason == "" {
				reason = "Belum memenuhi persyaratan gelombang saat ini."
			}
			body = map[string]string{"reason": reason}
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/enrollments/"+url.PathEscape(id)+"/"+action, body, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Keputusan pendaftaran gagal diproses."))
		} else {
			s.setFlash(w, "success", okMsg)
		}
		http.Redirect(w, r, "/admin/enrollments", http.StatusSeeOther)
	}
}

func (s *site) adminCourseReviewStatus(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	status := strings.TrimSpace(r.PostFormValue("status"))
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPatch, "/api/v1/admin/training-programs/reviews/"+url.PathEscape(id)+"/status", map[string]string{"status": status}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memperbarui status ulasan."))
	} else {
		s.setFlash(w, "success", "Status moderasi ulasan berhasil diperbarui.")
	}
	http.Redirect(w, r, "/admin/course-reviews", http.StatusSeeOther)
}

func idString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%.0f", t)
	default:
		return ""
	}
}

func floatFieldOK(m map[string]any, key string) (float64, bool) {
	if m == nil {
		return 0, false
	}
	v, exists := m[key]
	if !exists || v == nil {
		return 0, false
	}
	switch t := v.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	default:
		return 0, false
	}
}
