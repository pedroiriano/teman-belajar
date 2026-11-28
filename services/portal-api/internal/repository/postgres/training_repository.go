package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"
	"teman-belajar-api/internal/domain/training"
)

type TrainingRepository struct{ db *sql.DB }

func NewTrainingRepository(db *sql.DB) *TrainingRepository { return &TrainingRepository{db: db} }

var _ training.Repository = (*TrainingRepository)(nil)

func mapTrainingWriteError(err error) error {
	var postgresError *pq.Error
	if errors.As(err, &postgresError) && (postgresError.Code == "23505" || postgresError.Code == "23503" || postgresError.Code == "23514") {
		return training.ErrConflict
	}
	return err
}

func (r *TrainingRepository) Create(ctx context.Context, item *training.Program, actor string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	tags := item.Tags
	if tags == nil {
		tags = []string{}
	}
	category := item.Category
	if category == "" {
		category = "Umum"
	}
	level := item.Level
	if level == "" {
		level = "Menengah"
	}
	jpChannel := item.JPChannel
	if jpChannel == "" {
		jpChannel = "klasikal"
	}
	programYear := item.ProgramYear
	if programYear < 2000 {
		programYear = time.Now().UTC().Year()
	}
	locationName := item.LocationName
	if locationName == "" {
		locationName = "Daring"
	}
	deliveryMode := item.DeliveryMode
	if deliveryMode == "" {
		deliveryMode = "online"
	}
	prereqs := item.PrerequisiteProgramSlugs
	if prereqs == nil {
		prereqs = []string{}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO training_programs (id,slug,title,summary,description,audience,eligibility_text,category,level,academy_name,organizer_name,program_year,location_name,delivery_mode,prerequisite_program_slugs,tags,jp_credits,jp_channel,status,version,published_at,created_at,created_by,updated_at,updated_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$23)`, item.ID, item.Slug, item.Title, item.Summary, item.Description, item.Audience, item.EligibilityText, category, level, item.AcademyName, item.OrganizerName, programYear, locationName, deliveryMode, pq.Array(prereqs), pq.Array(tags), item.JPCredits, jpChannel, item.Status, item.Version, item.PublishedAt, item.CreatedAt, nullableActor(actor), item.UpdatedAt)
	if err != nil {
		return mapTrainingWriteError(err)
	}
	if err := replaceProgramChildren(ctx, tx, item); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *TrainingRepository) Update(ctx context.Context, item *training.Program, expectedVersion int64, actor string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	tags := item.Tags
	if tags == nil {
		tags = []string{}
	}
	category := item.Category
	if category == "" {
		category = "Umum"
	}
	level := item.Level
	if level == "" {
		level = "Menengah"
	}
	jpChannel := item.JPChannel
	if jpChannel == "" {
		jpChannel = "klasikal"
	}
	programYear := item.ProgramYear
	if programYear < 2000 {
		programYear = time.Now().UTC().Year()
	}
	locationName := item.LocationName
	if locationName == "" {
		locationName = "Daring"
	}
	deliveryMode := item.DeliveryMode
	if deliveryMode == "" {
		deliveryMode = "online"
	}
	prereqs := item.PrerequisiteProgramSlugs
	if prereqs == nil {
		prereqs = []string{}
	}
	result, err := tx.ExecContext(ctx, `UPDATE training_programs SET slug=$1,title=$2,summary=$3,description=$4,audience=$5,eligibility_text=$6,category=$7,level=$8,academy_name=$9,organizer_name=$10,program_year=$11,location_name=$12,delivery_mode=$13,prerequisite_program_slugs=$14,tags=$15,jp_credits=$16,jp_channel=$17,status=$18,version=$19,published_at=$20,updated_at=$21,updated_by=$22 WHERE id=$23 AND version=$24`, item.Slug, item.Title, item.Summary, item.Description, item.Audience, item.EligibilityText, category, level, item.AcademyName, item.OrganizerName, programYear, locationName, deliveryMode, pq.Array(prereqs), pq.Array(tags), item.JPCredits, jpChannel, item.Status, item.Version, item.PublishedAt, item.UpdatedAt, nullableActor(actor), item.ID, expectedVersion)
	if err != nil {
		return mapTrainingWriteError(err)
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		return training.ErrConflict
	}
	if err := replaceProgramChildren(ctx, tx, item); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceProgramChildren(ctx context.Context, tx *sql.Tx, item *training.Program) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM training_program_courses WHERE program_id=$1`, item.ID); err != nil {
		return err
	}
	for _, course := range item.Courses {
		if _, err := tx.ExecContext(ctx, `INSERT INTO training_program_courses (program_id,moodle_course_id,sort_order,required) VALUES ($1,$2,$3,$4)`, item.ID, course.MoodleCourseID, course.SortOrder, course.Required); err != nil {
			return mapTrainingWriteError(err)
		}
	}
	if len(item.Cohorts) == 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM training_program_cohorts WHERE program_id=$1`, item.ID); err != nil {
			return err
		}
	} else {
		keptIDs := make([]string, len(item.Cohorts))
		for i, c := range item.Cohorts {
			keptIDs[i] = c.ID
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM training_program_cohorts WHERE program_id=$1 AND id != ALL($2)`, item.ID, pq.Array(keptIDs)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE training_program_cohorts SET sort_order = sort_order + 5000 WHERE program_id=$1 AND sort_order < 5000`, item.ID); err != nil {
			return err
		}
		for _, cohort := range item.Cohorts {
			capVal := cohort.Capacity
			if capVal <= 0 {
				capVal = 50
			}
			var existingID string
			lockErr := tx.QueryRowContext(ctx, `SELECT id::text FROM training_program_cohorts WHERE id=$1 AND program_id=$2 FOR UPDATE`, cohort.ID, item.ID).Scan(&existingID)
			if lockErr != nil && !errors.Is(lockErr, sql.ErrNoRows) {
				return lockErr
			}
			if lockErr == nil {
				var occupied int
				if err := tx.QueryRowContext(ctx, occupiedSeatsSQL, cohort.ID).Scan(&occupied); err != nil {
					return err
				}
				if capVal < occupied {
					return training.ErrConflict
				}
			}
			if _, err := tx.ExecContext(ctx, `
                INSERT INTO training_program_cohorts (id,program_id,label,starts_at,ends_at,enrollment_opens_at,enrollment_closes_at,status,sort_order,capacity)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
				ON CONFLICT (id) DO UPDATE SET
					label=EXCLUDED.label,
					starts_at=EXCLUDED.starts_at,
					ends_at=EXCLUDED.ends_at,
					enrollment_opens_at=EXCLUDED.enrollment_opens_at,
					enrollment_closes_at=EXCLUDED.enrollment_closes_at,
					status=EXCLUDED.status,
					sort_order=EXCLUDED.sort_order,
					capacity=EXCLUDED.capacity
			`, cohort.ID, item.ID, cohort.Label, cohort.StartsAt, cohort.EndsAt, cohort.EnrollmentOpensAt, cohort.EnrollmentClosesAt, cohort.Status, cohort.SortOrder, capVal); err != nil {
				return mapTrainingWriteError(err)
			}
		}
	}
	return nil
}

type trainingScanner interface{ Scan(...any) error }

const trainingProgramColumns = `id,slug,title,summary,description,COALESCE(audience,''),COALESCE(eligibility_text,''),category,level,COALESCE(academy_name,''),COALESCE(organizer_name,''),COALESCE(program_year,2026),COALESCE(location_name,'Daring'),COALESCE(delivery_mode,'online'),COALESCE(prerequisite_program_slugs,ARRAY[]::text[]),tags,COALESCE(jp_credits,8.00),COALESCE(jp_channel,'klasikal'),status,version,published_at,created_at,updated_at`

func scanTrainingProgram(scanner trainingScanner) (*training.Program, error) {
	var item training.Program
	err := scanner.Scan(&item.ID, &item.Slug, &item.Title, &item.Summary, &item.Description, &item.Audience, &item.EligibilityText, &item.Category, &item.Level, &item.AcademyName, &item.OrganizerName, &item.ProgramYear, &item.LocationName, &item.DeliveryMode, pq.Array(&item.PrerequisiteProgramSlugs), pq.Array(&item.Tags), &item.JPCredits, &item.JPChannel, &item.Status, &item.Version, &item.PublishedAt, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, training.ErrNotFound
	}
	if item.PrerequisiteProgramSlugs == nil {
		item.PrerequisiteProgramSlugs = []string{}
	}
	return &item, err
}

func computeRegistrationOpen(cohorts []training.Cohort, now time.Time) bool {
	for _, c := range cohorts {
		if c.Status == "cancelled" || c.Status == "completed" {
			continue
		}
		if c.EnrollmentOpensAt != nil && now.Before(*c.EnrollmentOpensAt) {
			continue
		}
		if c.EnrollmentClosesAt != nil && now.After(*c.EnrollmentClosesAt) {
			continue
		}
		if c.Capacity > 0 && c.ConfirmedCount >= c.Capacity {
			continue
		}
		return true
	}
	return false
}

func (r *TrainingRepository) loadChildren(ctx context.Context, item *training.Program) error {
	courseRows, err := r.db.QueryContext(ctx, `SELECT moodle_course_id,sort_order,required FROM training_program_courses WHERE program_id=$1 ORDER BY sort_order`, item.ID)
	if err != nil {
		return err
	}
	defer courseRows.Close()
	item.Courses = make([]training.CourseRef, 0)
	for courseRows.Next() {
		var course training.CourseRef
		if err := courseRows.Scan(&course.MoodleCourseID, &course.SortOrder, &course.Required); err != nil {
			return err
		}
		item.Courses = append(item.Courses, course)
	}
	if err := courseRows.Err(); err != nil {
		return err
	}
	if err := courseRows.Close(); err != nil {
		return err
	}

			cohortRows, err := r.db.QueryContext(ctx, `
		SELECT 
			c.id, c.label, c.starts_at, c.ends_at, c.enrollment_opens_at, c.enrollment_closes_at, 
			c.status, c.sort_order, COALESCE(c.capacity, 50),
			COALESCE(e.confirmed_count, 0) AS confirmed_count,
			COALESCE(c.requires_documents, false), COALESCE(c.required_document_note, ''),
			COALESCE(c.requires_substance_test, false), COALESCE(c.substance_test_url, ''),
			COALESCE(c.substance_passing_score, 70.0), COALESCE(c.waitlist_capacity, 20)
		FROM training_program_cohorts c
		LEFT JOIN (
			SELECT cohort_id, COUNT(*) AS confirmed_count 
			FROM training_program_enrollments 
			WHERE status = 'confirmed' 
			GROUP BY cohort_id
		) e ON e.cohort_id = c.id
		WHERE c.program_id = $1 
		ORDER BY c.sort_order
	`, item.ID)
	if err != nil {
		return err
	}
	defer cohortRows.Close()
	item.Cohorts = make([]training.Cohort, 0)
	for cohortRows.Next() {
		var cohort training.Cohort
		if err := cohortRows.Scan(&cohort.ID, &cohort.Label, &cohort.StartsAt, &cohort.EndsAt, &cohort.EnrollmentOpensAt, &cohort.EnrollmentClosesAt, &cohort.Status, &cohort.SortOrder, &cohort.Capacity, &cohort.ConfirmedCount, &cohort.RequiresDocuments, &cohort.RequiredDocumentNote, &cohort.RequiresSubstanceTest, &cohort.SubstanceTestURL, &cohort.SubstancePassingScore, &cohort.WaitlistCapacity); err != nil {
			return err
		}
		item.Cohorts = append(item.Cohorts, cohort)
	}
	if err := cohortRows.Err(); err != nil {
		return err
	}
	item.RegistrationOpen = computeRegistrationOpen(item.Cohorts, time.Now().UTC())
	return nil
}

func (r *TrainingRepository) GetByID(ctx context.Context, id string) (*training.Program, error) {
	item, err := scanTrainingProgram(r.db.QueryRowContext(ctx, `SELECT `+trainingProgramColumns+` FROM training_programs WHERE id=$1`, id))
	if err != nil {
		return nil, err
	}
	return item, r.loadChildren(ctx, item)
}

func (r *TrainingRepository) GetPublishedByID(ctx context.Context, id string) (*training.Program, error) {
	item, err := scanTrainingProgram(r.db.QueryRowContext(ctx, `SELECT `+trainingProgramColumns+` FROM training_programs WHERE id=$1 AND status='published' AND published_at IS NOT NULL AND published_at<=NOW()`, id))
	if err != nil {
		return nil, err
	}
	return item, r.loadChildren(ctx, item)
}

func (r *TrainingRepository) GetPublishedBySlug(ctx context.Context, slug string) (*training.Program, error) {
	item, err := scanTrainingProgram(r.db.QueryRowContext(ctx, `SELECT `+trainingProgramColumns+` FROM training_programs WHERE slug=$1 AND status='published' AND published_at IS NOT NULL AND published_at<=NOW()`, slug))
	if err != nil {
		return nil, err
	}
	return item, r.loadChildren(ctx, item)
}

const openCohortExistsSQL = `EXISTS (
	SELECT 1
	FROM training_program_cohorts c
	LEFT JOIN (
		SELECT cohort_id, COUNT(*) AS confirmed_count
		FROM training_program_enrollments
		WHERE status = 'confirmed'
		GROUP BY cohort_id
	) ce ON ce.cohort_id = c.id
	WHERE c.program_id = tp.id
	  AND c.status NOT IN ('cancelled', 'completed')
	  AND (c.enrollment_opens_at IS NULL OR c.enrollment_opens_at <= NOW())
	  AND (c.enrollment_closes_at IS NULL OR c.enrollment_closes_at >= NOW())
	  AND (COALESCE(c.capacity, 0) <= 0 OR COALESCE(ce.confirmed_count, 0) < c.capacity)
)`

func (r *TrainingRepository) ListPublicFacets(ctx context.Context) (*training.Facets, error) {
	facets := &training.Facets{
		Academies:  []string{},
		Organizers: []string{},
		Years:      []int{},
		Locations:  []string{},
	}
	loadStrings := func(col string, dest *[]string) error {
		// #nosec G202 -- col is a hardcoded internal column identifier (academy_name, organizer_name, location_name)
		rows, err := r.db.QueryContext(ctx, `SELECT DISTINCT `+col+` FROM training_programs WHERE status='published' AND published_at IS NOT NULL AND published_at<=NOW() AND COALESCE(`+col+`,'')<>'' ORDER BY 1 ASC`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				return err
			}
			*dest = append(*dest, v)
		}
		return rows.Err()
	}
	if err := loadStrings("academy_name", &facets.Academies); err != nil {
		return nil, err
	}
	if err := loadStrings("organizer_name", &facets.Organizers); err != nil {
		return nil, err
	}
	if err := loadStrings("location_name", &facets.Locations); err != nil {
		return nil, err
	}
	yearRows, err := r.db.QueryContext(ctx, `SELECT DISTINCT program_year FROM training_programs WHERE status='published' AND published_at IS NOT NULL AND published_at<=NOW() AND program_year>=2000 ORDER BY 1 DESC`)
	if err != nil {
		return nil, err
	}
	defer yearRows.Close()
	for yearRows.Next() {
		var y int
		if err := yearRows.Scan(&y); err != nil {
			return nil, err
		}
		facets.Years = append(facets.Years, y)
	}
	return facets, yearRows.Err()
}

func (r *TrainingRepository) list(ctx context.Context, filter training.ListFilter, public bool) ([]training.Program, int, error) {
	status := filter.Status
	if status == "all" {
		status = ""
	}
	queryValue := "%" + filter.Query + "%"
	academyLike := "%" + filter.Academy + "%"
	organizerLike := "%" + filter.Organizer + "%"
	locationLike := "%" + filter.Location + "%"
	const commonWhere = `
		($1='' OR tp.title ILIKE $2 OR tp.summary ILIKE $2 OR tp.audience ILIKE $2 OR tp.academy_name ILIKE $2 OR tp.organizer_name ILIKE $2 OR tp.location_name ILIKE $2)
		AND ($3='' OR tp.category=$3)
		AND ($4='' OR tp.level=$4)
		AND ($5='' OR tp.academy_name ILIKE $6)
		AND ($7='' OR tp.organizer_name ILIKE $8)
		AND ($9=0 OR tp.program_year=$9)
		AND ($10='' OR tp.location_name ILIKE $11)
		AND ($12='' OR tp.delivery_mode=$12)
		AND ($13='' OR ($13='open' AND ` + openCohortExistsSQL + `) OR ($13='closed' AND NOT ` + openCohortExistsSQL + `))
	`
	var total int
	if public {
		if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM training_programs tp WHERE `+commonWhere+` AND tp.status='published' AND tp.published_at IS NOT NULL AND tp.published_at<=NOW()`, filter.Query, queryValue, filter.Category, filter.Level, filter.Academy, academyLike, filter.Organizer, organizerLike, filter.Year, filter.Location, locationLike, filter.DeliveryMode, filter.RegistrationStatus).Scan(&total); err != nil {
			return nil, 0, err
		}
	} else {
		if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM training_programs tp WHERE `+commonWhere+` AND ($14='' OR tp.status=$14)`, filter.Query, queryValue, filter.Category, filter.Level, filter.Academy, academyLike, filter.Organizer, organizerLike, filter.Year, filter.Location, locationLike, filter.DeliveryMode, filter.RegistrationStatus, status).Scan(&total); err != nil {
			return nil, 0, err
		}
	}
	var rows *sql.Rows
	var err error
	if public {
		orderBy := `tp.published_at DESC, tp.title ASC`
		if filter.Sort == "popular" {
			orderBy = `(COALESCE(enr.enrollment_count, 0) * 3 + COALESCE(wl.wishlist_count, 0) * 2 + COALESCE(rev.review_count, 0) * 2 + COALESCE(rev.avg_rating, 0)) DESC, tp.published_at DESC, tp.title ASC`
		}
		rows, err = r.db.QueryContext(ctx, `
			SELECT tp.id, tp.slug, tp.title, tp.summary, tp.description,
			       COALESCE(tp.audience,''), COALESCE(tp.eligibility_text,''),
			       tp.category, tp.level,
			       COALESCE(tp.academy_name,''), COALESCE(tp.organizer_name,''), COALESCE(tp.program_year,2026), COALESCE(tp.location_name,'Daring'), COALESCE(tp.delivery_mode,'online'), COALESCE(tp.prerequisite_program_slugs,ARRAY[]::text[]),
			       tp.tags,
			       COALESCE(tp.jp_credits,8.00), COALESCE(tp.jp_channel,'klasikal'),
			       tp.status, tp.version, tp.published_at, tp.created_at, tp.updated_at,
			       COALESCE(enr.enrollment_count, 0),
			       COALESCE(wl.wishlist_count, 0),
			       COALESCE(rev.review_count, 0),
			       COALESCE(rev.avg_rating, 0)
			FROM training_programs tp
			LEFT JOIN (
				SELECT program_slug, COUNT(*) AS enrollment_count
				FROM training_program_enrollments
				WHERE status IN ('pending', 'confirmed')
				GROUP BY program_slug
			) enr ON enr.program_slug = tp.slug
			LEFT JOIN (
				SELECT target_id::text AS program_id_text, COUNT(*) AS wishlist_count
				FROM engagement_bookmarks
				WHERE target_type = 'training_program'
				GROUP BY target_id::text
			) wl ON wl.program_id_text = tp.id::text
			LEFT JOIN (
				SELECT program_id, COUNT(*) AS review_count, ROUND(AVG(rating)::numeric, 1)::float8 AS avg_rating
				FROM training_program_reviews
				WHERE status = 'published'
				GROUP BY program_id
			) rev ON rev.program_id = tp.id
			WHERE `+commonWhere+`
			  AND tp.status='published'
			  AND tp.published_at IS NOT NULL
			  AND tp.published_at<=NOW()
			ORDER BY `+orderBy+`
			LIMIT $14 OFFSET $15
		`, filter.Query, queryValue, filter.Category, filter.Level, filter.Academy, academyLike, filter.Organizer, organizerLike, filter.Year, filter.Location, locationLike, filter.DeliveryMode, filter.RegistrationStatus, filter.PageSize, (filter.Page-1)*filter.PageSize)
	} else {
		rows, err = r.db.QueryContext(ctx, `SELECT `+trainingProgramColumns+` FROM training_programs tp WHERE `+commonWhere+` AND ($14='' OR tp.status=$14) ORDER BY CASE WHEN tp.status='published' THEN 0 ELSE 1 END,tp.published_at DESC NULLS LAST,tp.updated_at DESC LIMIT $15 OFFSET $16`, filter.Query, queryValue, filter.Category, filter.Level, filter.Academy, academyLike, filter.Organizer, organizerLike, filter.Year, filter.Location, locationLike, filter.DeliveryMode, filter.RegistrationStatus, status, filter.PageSize, (filter.Page-1)*filter.PageSize)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]training.Program, 0)
	for rows.Next() {
		var item training.Program
		if public {
			err = rows.Scan(&item.ID, &item.Slug, &item.Title, &item.Summary, &item.Description, &item.Audience, &item.EligibilityText, &item.Category, &item.Level, &item.AcademyName, &item.OrganizerName, &item.ProgramYear, &item.LocationName, &item.DeliveryMode, pq.Array(&item.PrerequisiteProgramSlugs), pq.Array(&item.Tags), &item.JPCredits, &item.JPChannel, &item.Status, &item.Version, &item.PublishedAt, &item.CreatedAt, &item.UpdatedAt, &item.EnrollmentCount, &item.WishlistCount, &item.ReviewCount, &item.AverageRating)
			if err != nil {
				return nil, 0, err
			}
			if item.PrerequisiteProgramSlugs == nil {
				item.PrerequisiteProgramSlugs = []string{}
			}
		} else {
			scanned, scanErr := scanTrainingProgram(rows)
			if scanErr != nil {
				return nil, 0, scanErr
			}
			item = *scanned
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}
	for i := range items {
		if err := r.loadChildren(ctx, &items[i]); err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

func (r *TrainingRepository) ListPublic(ctx context.Context, filter training.ListFilter) ([]training.Program, int, error) {
	return r.list(ctx, filter, true)
}

func (r *TrainingRepository) ListAdmin(ctx context.Context, filter training.ListFilter) ([]training.Program, int, error) {
	return r.list(ctx, filter, false)
}
