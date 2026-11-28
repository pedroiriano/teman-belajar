package assistant

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

type LiveTrainingFact struct {
	Slug              string   `json:"slug"`
	Title             string   `json:"title"`
	Summary           string   `json:"summary"`
	AcademyName       string   `json:"academy_name"`
	OrganizerName     string   `json:"organizer_name"`
	ProgramYear       int      `json:"program_year"`
	LocationName      string   `json:"location_name"`
	DeliveryMode      string   `json:"delivery_mode"`
	JPCredits         float64  `json:"jp_credits"`
	EligibilityText   string   `json:"eligibility_text"`
	Prerequisites     []string `json:"prerequisites"`
	RegistrationOpen  bool     `json:"registration_open"`
	CohortSummaries   []string `json:"cohort_summaries"`
	MentorNames       []string `json:"mentor_names"`
}

type LiveJourneyFact struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`
	AcademyName string   `json:"academy_name"`
	PathTitles  []string `json:"path_titles"`
}

type LiveFAQFact struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type StructuredContext struct {
	Trainings []LiveTrainingFact
	Journeys  []LiveJourneyFact
	FAQs      []LiveFAQFact
}

type FactsProvider interface {
	FetchRelevantFacts(ctx context.Context, query string) (StructuredContext, error)
}

type PortalFactsProvider struct {
	db *sql.DB
}

func NewPortalFactsProvider(db *sql.DB) *PortalFactsProvider {
	return &PortalFactsProvider{db: db}
}

func extractKeywords(q string) []string {
	stop := map[string]bool{
		"apa": true, "yang": true, "dan": true, "atau": true, "di": true, "ke": true, "dari": true,
		"untuk": true, "pada": true, "bagaimana": true, "cara": true, "apakah": true, "ada": true,
		"saja": true, "pelatihan": true, "program": true, "materi": true, "teman": true, "belajar": true,
		"syarat": true, "berapa": true, "kapan": true, "siapa": true, "bisa": true, "saya": true, "ingin": true,
	}
	var out []string
	for _, raw := range strings.Fields(strings.ToLower(q)) {
		w := strings.Trim(raw, ".,?!:;\"'()[]{}/\\-")
		if len(w) >= 3 && !stop[w] {
			out = append(out, w)
			if len(out) >= 5 {
				break
			}
		}
	}
	return out
}

func (p *PortalFactsProvider) FetchRelevantFacts(ctx context.Context, query string) (StructuredContext, error) {
	if p == nil || p.db == nil {
		return StructuredContext{}, nil
	}
	var res StructuredContext
	kws := extractKeywords(query)
	pattern := "%"
	if len(kws) > 0 {
		pattern = "%" + strings.Join(kws, "%") + "%"
	}

	// 1. Live Training Programs (match keywords first, fallback to top published programs)
	rows, err := p.db.QueryContext(ctx, `
		SELECT tp.id::text, tp.slug, tp.title, tp.summary,
		       COALESCE(tp.academy_name, ''), COALESCE(tp.organizer_name, ''), COALESCE(tp.program_year, 2026),
		       COALESCE(tp.location_name, ''), COALESCE(tp.delivery_mode, 'online'), COALESCE(tp.jp_credits, 8),
		       COALESCE(tp.eligibility_text, ''), COALESCE(tp.prerequisite_program_slugs, '{}')
		FROM training_programs tp
		WHERE tp.status = 'published'
		  AND ($1 = '%' OR tp.title ILIKE $1 OR tp.summary ILIKE $1 OR tp.academy_name ILIKE $1 OR tp.organizer_name ILIKE $1 OR EXISTS (
		        SELECT 1 FROM unnest(string_to_array($2, ' ')) kw WHERE kw <> '' AND (
		            tp.title ILIKE '%'||kw||'%' OR tp.academy_name ILIKE '%'||kw||'%' OR tp.organizer_name ILIKE '%'||kw||'%' OR tp.summary ILIKE '%'||kw||'%'
		        )
		      ))
		ORDER BY tp.updated_at DESC
		LIMIT 4
	`, pattern, strings.Join(kws, " "))
	if err == nil {
		type progRow struct {
			id   string
			fact LiveTrainingFact
		}
		var progs []progRow
		for rows.Next() {
			var pr progRow
			if sErr := rows.Scan(&pr.id, &pr.fact.Slug, &pr.fact.Title, &pr.fact.Summary,
				&pr.fact.AcademyName, &pr.fact.OrganizerName, &pr.fact.ProgramYear,
				&pr.fact.LocationName, &pr.fact.DeliveryMode, &pr.fact.JPCredits,
				&pr.fact.EligibilityText, pq.Array(&pr.fact.Prerequisites)); sErr == nil {
				progs = append(progs, pr)
			}
		}
		_ = rows.Close()

		// If keyword match yielded 0 programs and user asks about trainings/quota/open batches, load top 3 published trainings
		if len(progs) == 0 {
			fbRows, fbErr := p.db.QueryContext(ctx, `
				SELECT tp.id::text, tp.slug, tp.title, tp.summary,
				       COALESCE(tp.academy_name, ''), COALESCE(tp.organizer_name, ''), COALESCE(tp.program_year, 2026),
				       COALESCE(tp.location_name, ''), COALESCE(tp.delivery_mode, 'online'), COALESCE(tp.jp_credits, 8),
				       COALESCE(tp.eligibility_text, ''), COALESCE(tp.prerequisite_program_slugs, '{}')
				FROM training_programs tp
				WHERE tp.status = 'published'
				ORDER BY tp.updated_at DESC
				LIMIT 3
			`)
			if fbErr == nil {
				for fbRows.Next() {
					var pr progRow
					if sErr := fbRows.Scan(&pr.id, &pr.fact.Slug, &pr.fact.Title, &pr.fact.Summary,
						&pr.fact.AcademyName, &pr.fact.OrganizerName, &pr.fact.ProgramYear,
						&pr.fact.LocationName, &pr.fact.DeliveryMode, &pr.fact.JPCredits,
						&pr.fact.EligibilityText, pq.Array(&pr.fact.Prerequisites)); sErr == nil {
						progs = append(progs, pr)
					}
				}
				_ = fbRows.Close()
			}
		}

		now := time.Now().UTC()
		for _, pr := range progs {
			cRows, cErr := p.db.QueryContext(ctx, `
				SELECT label, status, capacity, starts_at, enrollment_opens_at, enrollment_closes_at,
				       COALESCE(requires_documents, false), COALESCE(requires_substance_test, false), COALESCE(waitlist_capacity, 0)
				FROM training_program_cohorts
				WHERE program_id = $1::uuid
				ORDER BY starts_at ASC NULLS LAST
				LIMIT 3
			`, pr.id)
			if cErr == nil {
				for cRows.Next() {
					var label, st string
					var capVal, wlCap int
					var starts, opens, closes sql.NullTime
					var reqDoc, reqSub bool
					if cRows.Scan(&label, &st, &capVal, &starts, &opens, &closes, &reqDoc, &reqSub, &wlCap) == nil {
						isOpen := (st == "open" || st == "scheduled") &&
							(!opens.Valid || !now.Before(opens.Time)) &&
							(!closes.Valid || !now.After(closes.Time))
						if isOpen {
							pr.fact.RegistrationOpen = true
						}
						openTag := "Tutup"
						if isOpen {
							openTag = "Buka"
						}
						desc := fmt.Sprintf("%s (%s, kuota %d kursi", label, openTag, capVal)
						if wlCap > 0 {
							desc += fmt.Sprintf(", waiting list %d", wlCap)
						}
						if reqDoc {
							desc += ", wajib berkas"
						}
						if reqSub {
							desc += ", tes substansi"
						}
						if starts.Valid {
							desc += ", mulai " + starts.Time.Format("02 Jan 2006")
						}
						desc += ")"
						pr.fact.CohortSummaries = append(pr.fact.CohortSummaries, desc)
					}
				}
				_ = cRows.Close()
			}

			mRows, mErr := p.db.QueryContext(ctx, `
				SELECT m.full_name, COALESCE(tpm.role_label, 'Mentor')
				FROM training_program_mentors tpm
				JOIN mentors m ON m.id = tpm.mentor_id
				WHERE tpm.program_id = $1::uuid AND m.status = 'active'
				ORDER BY tpm.sort_order ASC
				LIMIT 3
			`, pr.id)
			if mErr == nil {
				for mRows.Next() {
					var name, role string
					if mRows.Scan(&name, &role) == nil {
						pr.fact.MentorNames = append(pr.fact.MentorNames, fmt.Sprintf("%s (%s)", name, role))
					}
				}
				_ = mRows.Close()
			}
			res.Trainings = append(res.Trainings, pr.fact)
		}
	}

	// 2. Learning Journeys
	jRows, jErr := p.db.QueryContext(ctx, `
		SELECT lj.slug, lj.title, lj.summary, COALESCE(lj.academy_name, ''),
		       COALESCE(array_agg(lpv.title ORDER BY ljp.position) FILTER (WHERE lpv.title IS NOT NULL), '{}')
		FROM learning_journeys lj
		LEFT JOIN learning_journey_paths ljp ON ljp.journey_id = lj.id
		LEFT JOIN learning_paths lp ON lp.id = ljp.learning_path_id
		LEFT JOIN learning_path_versions lpv ON lpv.id = lp.published_version_id
		WHERE lj.status = 'published'
		GROUP BY lj.id
		ORDER BY lj.updated_at DESC
		LIMIT 2
	`)
	if jErr == nil {
		for jRows.Next() {
			var jf LiveJourneyFact
			if jRows.Scan(&jf.Slug, &jf.Title, &jf.Summary, &jf.AcademyName, pq.Array(&jf.PathTitles)) == nil {
				res.Journeys = append(res.Journeys, jf)
			}
		}
		_ = jRows.Close()
	}

	// 3. Matching FAQs
	if len(kws) > 0 {
		fRows, fErr := p.db.QueryContext(ctx, `
			SELECT question, answer
			FROM faq_items
			WHERE status = 'published'
			  AND EXISTS (
			    SELECT 1 FROM unnest(string_to_array($1, ' ')) kw
			    WHERE kw <> '' AND (question ILIKE '%'||kw||'%' OR answer ILIKE '%'||kw||'%')
			  )
			ORDER BY sort_order ASC
			LIMIT 3
		`, strings.Join(kws, " "))
		if fErr == nil {
			for fRows.Next() {
				var ff LiveFAQFact
				if fRows.Scan(&ff.Question, &ff.Answer) == nil {
					res.FAQs = append(res.FAQs, ff)
				}
			}
			_ = fRows.Close()
		}
	}

	return res, nil
}
