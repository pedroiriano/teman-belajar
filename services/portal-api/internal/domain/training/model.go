package training

import (
	"errors"
	"time"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusInReview  Status = "in_review"
	StatusApproved  Status = "approved"
	StatusPublished Status = "published"
	StatusArchived  Status = "archived"
)

var (
	ErrValidation          = errors.New("training program validation failed")
	ErrNotFound            = errors.New("training program not found")
	ErrForbidden           = errors.New("training program operation forbidden")
	ErrConflict            = errors.New("training program version conflict")
	ErrInvalidTransition   = errors.New("invalid training program transition")
	ErrLearningUnavailable = errors.New("learning catalogue unavailable")
)

type CourseRef struct {
	MoodleCourseID int  `json:"moodle_course_id"`
	SortOrder      int  `json:"sort_order"`
	Required       bool `json:"required"`
}

type Cohort struct {
	ID                    string     `json:"id"`
	Label                 string     `json:"label"`
	StartsAt              *time.Time `json:"starts_at,omitempty"`
	EndsAt                *time.Time `json:"ends_at,omitempty"`
	EnrollmentOpensAt     *time.Time `json:"enrollment_opens_at,omitempty"`
	EnrollmentClosesAt    *time.Time `json:"enrollment_closes_at,omitempty"`
	Status                string     `json:"status"`
	SortOrder             int        `json:"sort_order"`
	Capacity              int        `json:"capacity"`
	ConfirmedCount        int        `json:"confirmed_count"`
	RequiresDocuments     bool       `json:"requires_documents"`
	RequiredDocumentNote  string     `json:"required_document_note,omitempty"`
	RequiresSubstanceTest bool       `json:"requires_substance_test"`
	SubstanceTestURL      string     `json:"substance_test_url,omitempty"`
	SubstancePassingScore float64    `json:"substance_passing_score,omitempty"`
	WaitlistCapacity      int        `json:"waitlist_capacity"`
}

type Program struct {
	ID                       string      `json:"id"`
	Slug                     string      `json:"slug"`
	Title                    string      `json:"title"`
	Summary                  string      `json:"summary"`
	Description              string      `json:"description"`
	Audience                 string      `json:"audience"`
	EligibilityText          string      `json:"eligibility_text"`
	Category                 string      `json:"category"`
	Level                    string      `json:"level"`
	AcademyName              string      `json:"academy_name"`
	OrganizerName            string      `json:"organizer_name"`
	ProgramYear              int         `json:"program_year"`
	LocationName             string      `json:"location_name"`
	DeliveryMode             string      `json:"delivery_mode"`
	PrerequisiteProgramSlugs []string    `json:"prerequisite_program_slugs"`
	RegistrationOpen         bool        `json:"registration_open"`
	Tags                     []string    `json:"tags"`
	JPCredits                float64     `json:"jp_credits"`
	JPChannel                string      `json:"jp_channel"`
	Status                   Status      `json:"status"`
	Version                  int64       `json:"version"`
	PublishedAt              *time.Time  `json:"published_at,omitempty"`
	CreatedAt                time.Time   `json:"created_at"`
	UpdatedAt                time.Time   `json:"updated_at"`
	CoverImageURL            string      `json:"cover_image_url,omitempty"`
	EnrollmentCount          int         `json:"enrollment_count,omitempty"`
	WishlistCount            int         `json:"wishlist_count,omitempty"`
	ReviewCount              int         `json:"review_count,omitempty"`
	AverageRating            float64     `json:"average_rating,omitempty"`
	Courses                  []CourseRef `json:"courses"`
	Cohorts                  []Cohort    `json:"cohorts"`
}

type CourseInput struct {
	MoodleCourseID int  `json:"moodle_course_id"`
	Required       bool `json:"required"`
}

type CohortInput struct {
	ID                    string     `json:"id,omitempty"`
	Label                 string     `json:"label"`
	StartsAt              *time.Time `json:"starts_at"`
	EndsAt                *time.Time `json:"ends_at"`
	EnrollmentOpensAt     *time.Time `json:"enrollment_opens_at"`
	EnrollmentClosesAt    *time.Time `json:"enrollment_closes_at"`
	Status                string     `json:"status"`
	Capacity              int        `json:"capacity"`
	RequiresDocuments     bool       `json:"requires_documents,omitempty"`
	RequiredDocumentNote  string     `json:"required_document_note,omitempty"`
	RequiresSubstanceTest bool       `json:"requires_substance_test,omitempty"`
	SubstanceTestURL      string     `json:"substance_test_url,omitempty"`
	SubstancePassingScore float64    `json:"substance_passing_score,omitempty"`
	WaitlistCapacity      int        `json:"waitlist_capacity,omitempty"`
}

type ProgramInput struct {
	Slug                     string        `json:"slug"`
	Title                    string        `json:"title"`
	Summary                  string        `json:"summary"`
	Description              string        `json:"description"`
	Audience                 string        `json:"audience"`
	EligibilityText          string        `json:"eligibility_text"`
	Category                 string        `json:"category,omitempty"`
	Level                    string        `json:"level,omitempty"`
	AcademyName              string        `json:"academy_name,omitempty"`
	OrganizerName            string        `json:"organizer_name,omitempty"`
	ProgramYear              *int          `json:"program_year,omitempty"`
	LocationName             string        `json:"location_name,omitempty"`
	DeliveryMode             string        `json:"delivery_mode,omitempty"`
	PrerequisiteProgramSlugs []string      `json:"prerequisite_program_slugs,omitempty"`
	Tags                     []string      `json:"tags,omitempty"`
	JPCredits                *float64      `json:"jp_credits,omitempty"`
	JPChannel                string        `json:"jp_channel,omitempty"`
	Courses                  []CourseInput `json:"courses"`
	Cohorts                  []CohortInput `json:"cohorts"`
	ExpectedVersion          int64         `json:"expected_version"`
}

type ListFilter struct {
	Query              string
	Status             string
	Category           string
	Level              string
	Academy            string
	Organizer          string
	Year               int
	Location           string
	DeliveryMode       string
	RegistrationStatus string
	Sort               string
	Page               int
	PageSize           int
}

type Facets struct {
	Academies  []string `json:"academies"`
	Organizers []string `json:"organizers"`
	Years      []int    `json:"years"`
	Locations  []string `json:"locations"`
}

type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type ProgramList struct {
	Data       []Program  `json:"data"`
	Pagination Pagination `json:"pagination"`
}

type Provenance struct {
	Source    string    `json:"source"`
	CheckedAt time.Time `json:"checked_at"`
	State     string    `json:"state"`
	Detail    string    `json:"detail,omitempty"`
}

type ComposedCourse struct {
	MoodleCourseID int      `json:"moodle_course_id"`
	ShortName      string   `json:"short_name,omitempty"`
	FullName       string   `json:"full_name,omitempty"`
	Summary        string   `json:"summary,omitempty"`
	Category       string   `json:"category,omitempty"`
	Required       bool     `json:"required"`
	Availability   string   `json:"availability"`
	LearnerState   string   `json:"learner_state,omitempty"`
	Progress       *float64 `json:"progress,omitempty"`
	StartURL       string   `json:"start_url,omitempty"`
	ImageURL       string   `json:"image_url,omitempty"`
}

type ProgramDetail struct {
	Program    Program          `json:"program"`
	Courses    []ComposedCourse `json:"courses"`
	Provenance Provenance       `json:"provenance"`
}

type Eligibility struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type CTA struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	URL   string `json:"url,omitempty"`
}

type ProgramProgress struct {
	ProgramSlug      string           `json:"program_slug"`
	Courses          []ComposedCourse `json:"courses"`
	CompletedCourses int              `json:"completed_courses"`
	EnrolledCourses  int              `json:"enrolled_courses"`
	TotalCourses     int              `json:"total_courses"`
	ProgressPercent  *float64         `json:"progress_percent,omitempty"`
	Eligibility      Eligibility      `json:"eligibility"`
	CTA              CTA              `json:"cta"`
	Provenance       Provenance       `json:"provenance"`
}
