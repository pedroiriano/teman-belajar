package moodle

import (
	"context"
	"html"
	"net/url"
	"strconv"
	"strings"

	"teman-belajar-api/internal/domain/analytics"
	"teman-belajar-api/internal/domain/learning"
)

// ListCourses calls the least-privilege visible-course contract exposed by local_temanbelajar.
func (c *Client) ListCourses(ctx context.Context, filter learning.CourseFilter) ([]learning.LearningCourse, error) {
	var response []struct {
		ID        int    `json:"id"`
		ShortName string `json:"shortname"`
		FullName  string `json:"fullname"`
		Summary   string `json:"summary"`
		Category  string `json:"categoryname"`
		StartDate int64  `json:"startdate"`
		EndDate   int64  `json:"enddate"`
		Visible   int    `json:"visible"`
		ImageURL  string `json:"imageurl"`
	}

	err := c.callWS(ctx, "local_temanbelajar_list_visible_courses", nil, &response)
	if err != nil {
		return nil, err
	}

	var courses []learning.LearningCourse
	for _, crs := range response {
		// Site course (ID=1) is usually omitted from standard listing
		if crs.ID == 1 || crs.Visible == 0 {
			continue
		}
		var startAt, endAt *int64
		if crs.StartDate > 0 {
			startAt = &crs.StartDate
		}
		if crs.EndDate > 0 {
			endAt = &crs.EndDate
		}
		courses = append(courses, learning.LearningCourse{
			ID:        crs.ID,
			ShortName: crs.ShortName,
			FullName:  crs.FullName,
			Summary:   crs.Summary,
			Category:  html.UnescapeString(crs.Category),
			StartAt:   startAt,
			EndAt:     endAt,
			Visible:   crs.Visible == 1,
			ImageURL:  crs.ImageURL,
		})
	}

	return courses, nil
}

// ResolveCurrentUser calls local_temanbelajar_resolve_federated_user to find user by Keycloak sub, username, or email.
func (c *Client) ResolveCurrentUser(ctx context.Context, identity learning.FederatedIdentity) (*learning.LearningUser, error) {
	if identity.Subject == "" && identity.Username == "" && identity.Email == "" {
		return nil, learning.ErrLearningUserNotMapped
	}

	candidates := make([]string, 0, 3)
	if identity.Subject != "" {
		candidates = append(candidates, identity.Subject)
	}
	if identity.Username != "" && identity.Username != identity.Subject {
		candidates = append(candidates, identity.Username)
	}
	if identity.Email != "" && identity.Email != identity.Username && identity.Email != identity.Subject {
		candidates = append(candidates, identity.Email)
	}

	for _, candidate := range candidates {
		params := url.Values{}
		params.Set("subject", candidate)

		var response struct {
			ID       int    `json:"id"`
			Username string `json:"username"`
			Email    string `json:"email"`
		}

		err := c.callWS(ctx, "local_temanbelajar_resolve_federated_user", params, &response)
		if err == nil && response.ID > 0 {
			return &learning.LearningUser{
				ID:       response.ID,
				Username: response.Username,
				Email:    response.Email,
			}, nil
		}
	}

	return nil, learning.ErrLearningUserNotMapped
}

// ListUserCourses uses the restricted plugin contract. The core enrolment list
// filters another learner's courses by the integration caller's course access.
func (c *Client) ListUserCourses(ctx context.Context, user *learning.LearningUser) ([]learning.EnrolledCourse, error) {
	params := url.Values{}
	params.Set("userid", strconv.Itoa(user.ID))

	var response []struct {
		ID               int      `json:"id"`
		ShortName        string   `json:"shortname"`
		FullName         string   `json:"fullname"`
		TimeAccess       int64    `json:"lastaccess"`
		TimeEnrolled     int64    `json:"timeenrolled,omitempty"`
		Progress         *float64 `json:"progress"`
		Completed        bool     `json:"completed"`
		CompletionStatus string   `json:"completion_status"`
		CompletedAt      *int64   `json:"completed_at"`
		GradesVisible    bool     `json:"grades_visible"`
	}

	err := c.callWS(ctx, "local_temanbelajar_get_user_courses", params, &response)
	if err != nil {
		return nil, err
	}

	var courses []learning.EnrolledCourse
	for _, crs := range response {
		var lastAccess *int64
		if crs.TimeAccess > 0 { // Moodle returns timeaccess which we'll use if available
			lastAccess = &crs.TimeAccess
		}
		var enrolledAt *int64
		if crs.TimeEnrolled > 0 {
			enrolledAt = &crs.TimeEnrolled
		}

		courses = append(courses, learning.EnrolledCourse{
			ID:               crs.ID,
			ShortName:        crs.ShortName,
			FullName:         crs.FullName,
			EnrolledAt:       enrolledAt,
			LastAccess:       lastAccess,
			Progress:         crs.Progress,
			Completed:        crs.Completed,
			CompletionStatus: crs.CompletionStatus,
			CompletedAt:      crs.CompletedAt,
			GradesVisible:    crs.GradesVisible,
		})
	}

	return courses, nil
}

// GetCourseCompletion calls core_completion_get_course_completion_status
func (c *Client) GetCourseCompletion(ctx context.Context, user *learning.LearningUser, courseID int) (*learning.CourseCompletion, error) {
	params := url.Values{}
	params.Set("courseid", strconv.Itoa(courseID))
	params.Set("userid", strconv.Itoa(user.ID))

	var response struct {
		CompletionStatus struct {
			Completed bool `json:"completed"`
		} `json:"completionstatus"`
		Warnings []struct {
			Warningcode string `json:"warningcode"`
			Message     string `json:"message"`
		} `json:"warnings,omitempty"`
	}

	err := c.callWS(ctx, "core_completion_get_course_completion_status", params, &response)
	if err != nil {
		// Moodle returns exception if completion is disabled or not tracked.
		// It might be mapped to ErrMoodleCompletionDisabled in client.go
		if err == learning.ErrCourseNotFound || strings.Contains(err.Error(), "errorcoursecompletedisabled") {
			return &learning.CourseCompletion{
				CourseID:  courseID,
				Completed: false,
				Status:    "unavailable",
			}, nil
		}
		return nil, err
	}

	for _, w := range response.Warnings {
		if w.Warningcode == "cannotviewreport" {
			return nil, learning.ErrMoodlePermission
		}
	}

	status := "incomplete"
	if response.CompletionStatus.Completed {
		status = "completed"
	}

	return &learning.CourseCompletion{
		CourseID:  courseID,
		Completed: response.CompletionStatus.Completed,
		Status:    status,
	}, nil
}

// GetCourseGrades calls gradereport_user_get_grade_items
func (c *Client) GetCourseGrades(ctx context.Context, user *learning.LearningUser, courseID int) ([]learning.GradeItem, error) {
	params := url.Values{}
	params.Set("courseid", strconv.Itoa(courseID))
	params.Set("userid", strconv.Itoa(user.ID))

	var response struct {
		UserGrades []struct {
			GradeItems []struct {
				ID             int      `json:"id"`
				ItemName       string   `json:"itemname"`
				ItemType       string   `json:"itemtype"`
				GradeIsHidden  bool     `json:"gradeishidden"`
				HiddenByDate   bool     `json:"gradehiddenbydate"`
				NeedsUpdate    bool     `json:"gradeneedsupdate"`
				GradeFormatted string   `json:"gradeformatted"`
				GradeRaw       *float64 `json:"graderaw"`
				GradeMin       float64  `json:"grademin"`
				GradeMax       float64  `json:"grademax"`
				Feedback       string   `json:"feedback"`
				Hidden         bool     `json:"hidden"`
			} `json:"gradeitems"`
		} `json:"usergrades"`
		Warnings []struct {
			Message string `json:"message"`
		} `json:"warnings,omitempty"`
	}

	err := c.callWS(ctx, "local_temanbelajar_get_user_course_grades", params, &response)
	if err != nil {
		return nil, err
	}

	if len(response.UserGrades) == 0 {
		return []learning.GradeItem{}, nil
	}

	var items []learning.GradeItem
	for _, gi := range response.UserGrades[0].GradeItems {
		// Do not expose hidden grades.
		if gi.Hidden || gi.GradeIsHidden || gi.HiddenByDate || gi.NeedsUpdate {
			continue
		}

		items = append(items, learning.GradeItem{
			ID:             gi.ID,
			ItemName:       gi.ItemName,
			ItemType:       gi.ItemType,
			Grade:          gi.GradeRaw,
			GradeMin:       gi.GradeMin,
			GradeMax:       gi.GradeMax,
			GradeFormatted: gi.GradeFormatted,
			Feedback:       gi.Feedback,
			Hidden:         gi.Hidden,
		})
	}

	return items, nil
}

func (c *Client) GetLearningAnalytics(ctx context.Context, startDate, endDate string) (*analytics.PeriodLearningStats, error) {
	args := url.Values{}
	args.Set("start_date", startDate)
	args.Set("end_date", endDate)

	var res analytics.PeriodLearningStats
	if err := c.callWS(ctx, "local_temanbelajar_get_learning_analytics", args, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetUserCertificates calls local_temanbelajar_get_user_certificates
func (c *Client) GetUserCertificates(ctx context.Context, user *learning.LearningUser) ([]learning.UserCertificate, error) {
	params := url.Values{}
	params.Set("userid", strconv.Itoa(user.ID))

	var response []struct {
		ID                 int64  `json:"id"`
		CustomCertID       int64  `json:"customcertid"`
		CourseID           int    `json:"courseid"`
		CourseName         string `json:"coursename"`
		CourseShortName    string `json:"courseshortname"`
		CertificateName    string `json:"certificatename"`
		Code               string `json:"code"`
		TimeCreated        int64  `json:"timecreated"`
		DownloadURL        string `json:"downloadurl"`
		VerifyURL          string `json:"verifyurl"`
		PublicVerification bool   `json:"publicverification"`
	}

	err := c.callWS(ctx, "local_temanbelajar_get_user_certificates", params, &response)
	if err != nil {
		return nil, err
	}

	certs := make([]learning.UserCertificate, 0, len(response))
	for _, r := range response {
		certs = append(certs, learning.UserCertificate{
			ID:                 r.ID,
			CustomCertID:       r.CustomCertID,
			CourseID:           r.CourseID,
			CourseName:         r.CourseName,
			CourseShortName:    r.CourseShortName,
			CertificateName:    r.CertificateName,
			Code:               r.Code,
			TimeCreated:        r.TimeCreated,
			DownloadURL:        r.DownloadURL,
			VerifyURL:          r.VerifyURL,
			PublicVerification: r.PublicVerification,
		})
	}

	return certs, nil
}

// VerifyCertificate calls local_temanbelajar_verify_certificate or returns nil if unavailable
func (c *Client) VerifyCertificate(ctx context.Context, code string) (*learning.CertificateVerificationResult, error) {
	params := url.Values{}
	params.Set("code", code)

	var response struct {
		Valid           bool   `json:"valid"`
		Code            string `json:"code"`
		RecipientName   string `json:"recipient_name"`
		CourseName      string `json:"course_name"`
		CertificateName string `json:"certificate_name"`
		IssuedAt        int64  `json:"issued_at"`
		Message         string `json:"message"`
		VerificationURL string `json:"verification_url"`
	}

	err := c.callWS(ctx, "local_temanbelajar_verify_certificate", params, &response)
	if err != nil {
		// Moodle WS not implemented or unreachable: degrade gracefully
		return nil, err
	}

	if !response.Valid {
		return &learning.CertificateVerificationResult{
			Valid:   false,
			Message: response.Message,
		}, nil
	}

	return &learning.CertificateVerificationResult{
		Valid: true,
		Certificate: &learning.VerifiedCertificate{
			Code:            response.Code,
			RecipientName:   response.RecipientName,
			CourseName:      response.CourseName,
			CertificateName: response.CertificateName,
			IssuedAt:        response.IssuedAt,
			Issuer:          "Teman Belajar",
			VerificationURL: response.VerificationURL,
		},
	}, nil
}

// EnrolUser enrols a learner into a Moodle course using enrol_manual_enrol_users web service.
func (c *Client) EnrolUser(ctx context.Context, userID int, courseID int, roleID int) error {
	if roleID <= 0 {
		roleID = 5 // Default Moodle student role
	}

	params := url.Values{}
	params.Set("enrolments[0][roleid]", strconv.Itoa(roleID))
	params.Set("enrolments[0][userid]", strconv.Itoa(userID))
	params.Set("enrolments[0][courseid]", strconv.Itoa(courseID))

	return c.callWSVoid(ctx, "enrol_manual_enrol_users", params)
}
