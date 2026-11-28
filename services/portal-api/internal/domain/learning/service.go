package learning

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Service struct {
	provider LearningProvider
}

func NewService(provider LearningProvider) *Service {
	return &Service{
		provider: provider,
	}
}

func (s *Service) ListCourses(ctx context.Context, filter CourseFilter) ([]LearningCourse, error) {
	return s.provider.ListCourses(ctx, filter)
}

func (s *Service) GetMe(ctx context.Context, identity FederatedIdentity) (*LearningUser, error) {
	return s.provider.ResolveCurrentUser(ctx, identity)
}

func (s *Service) ListMyCourses(ctx context.Context, identity FederatedIdentity) ([]EnrolledCourse, error) {
	user, err := s.provider.ResolveCurrentUser(ctx, identity)
	if err != nil {
		return nil, err
	}
	return s.provider.ListUserCourses(ctx, user)
}

func (s *Service) GetMyCourseCompletion(ctx context.Context, identity FederatedIdentity, courseID int) (*CourseCompletion, error) {
	user, err := s.provider.ResolveCurrentUser(ctx, identity)
	if err != nil {
		return nil, err
	}
	courses, err := s.provider.ListUserCourses(ctx, user)
	if err != nil {
		return nil, err
	}
	enrolled := false
	for _, c := range courses {
		if c.ID == courseID {
			if c.CompletionStatus != "" {
				return &CourseCompletion{CourseID: courseID, Completed: c.Completed, Status: c.CompletionStatus}, nil
			}
			enrolled = true
			break
		}
	}
	if !enrolled {
		return nil, ErrCourseNotFound
	}
	return s.provider.GetCourseCompletion(ctx, user, courseID)
}

func (s *Service) GetMyCourseGrades(ctx context.Context, identity FederatedIdentity, courseID int) ([]GradeItem, error) {
	user, err := s.provider.ResolveCurrentUser(ctx, identity)
	if err != nil {
		return nil, err
	}
	courses, err := s.provider.ListUserCourses(ctx, user)
	if err != nil {
		return nil, err
	}
	enrolled := false
	for _, c := range courses {
		if c.ID == courseID {
			enrolled = true
			break
		}
	}
	if !enrolled {
		return nil, ErrCourseNotFound
	}
	return s.provider.GetCourseGrades(ctx, user, courseID)
}

func (s *Service) ListMyCertificates(ctx context.Context, identity FederatedIdentity) ([]UserCertificate, error) {
	user, err := s.provider.ResolveCurrentUser(ctx, identity)
	if err != nil {
		return nil, err
	}
	return s.provider.GetUserCertificates(ctx, user)
}

func (s *Service) VerifyCertificate(ctx context.Context, code string) (*CertificateVerificationResult, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return &CertificateVerificationResult{
			Valid:   false,
			Message: "Kode sertifikat tidak boleh kosong.",
		}, nil
	}

	// The issuing LMS is the only authority. Never validate sample codes locally
	// or turn an upstream outage into a claim that a real credential is invalid.
	if s.provider == nil {
		return nil, ErrMoodleUnavailable
	}
	result, err := s.provider.VerifyCertificate(ctx, code)
	if err != nil {
		return nil, err
	}
	if result == nil || (result.Valid && result.Certificate == nil) {
		return nil, ErrMoodleUnavailable
	}
	return result, nil
}

func (s *Service) GetMyTranscript(ctx context.Context, identity FederatedIdentity) (*LearnerTranscript, error) {
	user, err := s.provider.ResolveCurrentUser(ctx, identity)
	if err != nil {
		return nil, err
	}

	enrolledCourses, err := s.provider.ListUserCourses(ctx, user)
	if err != nil {
		return nil, err
	}

	warnings := []string{}
	certificates, certErr := s.provider.GetUserCertificates(ctx, user)
	if certErr != nil {
		warnings = append(warnings, "Sertifikat belum dapat dimuat; coba perbarui kembali.")
	}
	certMap := make(map[int]UserCertificate)
	for _, c := range certificates {
		certMap[c.CourseID] = c
	}

	allCourses, catalogErr := s.provider.ListCourses(ctx, CourseFilter{})
	if catalogErr != nil {
		warnings = append(warnings, "Kategori kursus belum dapat dimuat.")
	}
	courseCatMap := make(map[int]string)
	for _, ac := range allCourses {
		courseCatMap[ac.ID] = ac.Category
	}

	now := time.Now().Unix()
	var (
		totalCourses       = len(enrolledCourses)
		completedCourses   = 0
		inProgressCourses  = 0
		totalScore         = 0.0
		gradedCoursesCount = 0
		transcriptItems    = make([]TranscriptCourseItem, 0, totalCourses)
	)

	for _, c := range enrolledCourses {
		progressVal := 0.0
		if c.Progress != nil {
			progressVal = *c.Progress
		}
		isCompleted := c.Completed
		if isCompleted {
			completedCourses++
		} else {
			inProgressCourses++
		}

		category := courseCatMap[c.ID]
		if category == "" {
			category = "Belum tersedia"
		}

		// Only a visible Moodle course total is an academic grade. Never infer it
		// from activity progress, an individual assessment or course completion.
		finalGradeStr, gradeState := "Belum tersedia", "unavailable"
		if c.GradesVisible {
			grades, gradeErr := s.provider.GetCourseGrades(ctx, user, c.ID)
			if gradeErr != nil {
				gradeState = "error"
				warnings = append(warnings, fmt.Sprintf("Nilai kursus %s belum dapat dimuat.", c.FullName))
			} else {
				for _, g := range grades {
					if g.ItemType != "course" || g.Hidden || g.Grade == nil || g.GradeMax <= g.GradeMin {
						continue
					}
					score := (*g.Grade - g.GradeMin) / (g.GradeMax - g.GradeMin) * 100
					if score < 0 || score > 100 {
						continue
					}
					finalGradeStr, gradeState = fmt.Sprintf("%.1f", score), "available"
					totalScore += score
					gradedCoursesCount++
					break
				}
			}
		}

		certItem, hasCert := certMap[c.ID]
		certCode := ""
		verifyURL := ""
		if hasCert {
			certCode = certItem.Code
			if certItem.PublicVerification {
				verifyURL = certItem.VerifyURL
			}
		}

		var completedAt, certificateIssuedAt *int64
		if isCompleted && c.CompletedAt != nil && *c.CompletedAt > 0 {
			completedAt = c.CompletedAt
		}
		if hasCert && certItem.TimeCreated > 0 {
			certificateIssuedAt = &certItem.TimeCreated
		}

		transcriptItems = append(transcriptItems, TranscriptCourseItem{
			CourseID:            c.ID,
			CourseName:          c.FullName,
			ShortName:           c.ShortName,
			Category:            category,
			Completed:           isCompleted,
			Progress:            progressVal,
			FinalGrade:          finalGradeStr,
			CertificateCode:     certCode,
			VerificationURL:     verifyURL,
			CompletedAt:         completedAt,
			CertificateIssuedAt: certificateIssuedAt,
			ProgressAvailable:   c.Progress != nil,
			GradeState:          gradeState,
			CompletionStatus:    c.CompletionStatus,
		})
	}

	averageScore := 0.0
	if gradedCoursesCount > 0 {
		averageScore = totalScore / float64(gradedCoursesCount)
	}

	// No authoritative actual learning duration is supplied by this provider.
	totalLearningHours := 0.0

	docNumber := fmt.Sprintf("TB-TRX-%d-%d", user.ID, now)

	displayName := identity.Name
	if displayName == "" {
		displayName = identity.Username
	}
	if displayName == "" {
		displayName = user.Username
	}

	return &LearnerTranscript{
		DocumentNumber: docNumber,
		IssuedAt:       now,
		Institution:    "Teman Belajar LXP",
		Learner: TranscriptLearnerInfo{
			Name:     displayName,
			Username: identity.Username,
			Email:    identity.Email,
		},
		Summary: TranscriptSummary{
			TotalCourses:           totalCourses,
			CompletedCourses:       completedCourses,
			InProgressCourses:      inProgressCourses,
			TotalLearningHours:     totalLearningHours,
			AverageScore:           averageScore,
			TotalCertificates:      len(certificates),
			LearningHoursAvailable: false,
			AverageScoreAvailable:  gradedCoursesCount > 0,
			CertificatesAvailable:  certErr == nil,
		},
		Courses:  transcriptItems,
		Warnings: warnings,
	}, nil
}
