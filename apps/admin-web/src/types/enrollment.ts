export type EnrollmentStatus = "pending" | "confirmed" | "rejected" | "cancelled";

export interface EnrollmentApplication {
  id: string;
  user_subject: string;
  user_name: string;
  user_email: string;
  program_slug: string;
  program_title: string;
  cohort_id?: string;
  cohort_label?: string;
  moodle_course_id?: number;
  moodle_course_name?: string;
  status: EnrollmentStatus;
  sync_state?: "not_started" | "in_progress" | "retry_required" | "synced";
  override_reason?: string;
  notes?: string;
  rejection_reason?: string;
  applied_at: string;
  confirmed_at?: string;
  confirmed_by?: string;
}

export interface EnrollmentMetrics {
  total: number;
  pending: number;
  confirmed: number;
  rejected: number;
}

export interface EnrollmentProgress {
  program_slug: string;
  progress_percent?: number;
  completed_courses: number;
  enrolled_courses: number;
  total_courses: number;
  courses: Array<{ moodle_course_id: number; full_name?: string; progress?: number; learner_state?: "enrolled" | "completed" | "not_enrolled" }>;
  provenance: { source: "moodle"; checked_at: string; state: "fresh" | "degraded"; detail?: string };
}

export interface EnrollmentFilter {
  status?: string;
  program_slug?: string;
  q?: string;
  page?: number;
  page_size?: number;
}

export interface EnrollmentListResponse {
  error?: string;
  enrollments: EnrollmentApplication[];
  pagination: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
  metrics: EnrollmentMetrics;
}

export interface ManualEnrollInput {
  override_reason?: string;
  user_name: string;
  user_email: string;
  program_slug: string;
  cohort_id?: string;
  notes?: string;
}
