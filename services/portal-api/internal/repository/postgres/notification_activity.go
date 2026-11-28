package postgres

import (
	"context"
	"strings"
	domain "teman-belajar-api/internal/domain/notification"
	"time"
)

// Recipients are derived only from verified subject and current review authority.
// Durable change history also backfills requests created before inbox integration.
const pendingAccountActivityQuery = `
WITH activity AS (
 SELECT 'content-change:'||e.id::text AS event_id, 'content.workflow' AS event_type,
 e.action, r.content_title AS label,
 '/dashboard/content-change-requests?request_id='||r.id::text AS deep_link,
 e.created_at AS occurred_at
 FROM content_change_request_events e JOIN content_change_requests r ON r.id=e.request_id
 WHERE e.created_at >= $3 AND (r.requester_subject=$1 OR e.actor_subject=$1 OR $2)
 UNION ALL
 SELECT 'schedule:'||s.id::text||':'||s.status||':'||extract(epoch FROM s.updated_at)::text,'content.workflow',
 CASE WHEN s.status='failed' THEN 'schedule_failed' ELSE 'schedule_published' END,
 s.title || CASE WHEN s.status='failed' THEN ': '||COALESCE(s.failure_reason,'Periksa sumber konten dan coba lagi.') ELSE '' END,
 '/dashboard/schedule?month='||TO_CHAR(s.target_date,'YYYY-MM')||'&date='||TO_CHAR(s.target_date,'YYYY-MM-DD')||'&schedule_id='||s.id::text,
 s.updated_at FROM publication_schedules s
 WHERE $2 AND s.updated_at >= $3 AND s.status IN ('failed','published') AND s.entity_id NOT LIKE 'auto-%'
 UNION ALL
 SELECT 'account-audit:'||a.id::text,'system.notice',a.action,
 COALESCE(NULLIF(a.module,''),NULLIF(a.target_type,''),'Administrasi'),
 '/dashboard/notifications',a.occurred_at
 FROM audit_events a WHERE a.actor_user_id=$1::uuid AND a.occurred_at >= $3
 AND a.action NOT LIKE 'NOTIFICATION_%'
 AND a.action !~* '(^|_)(READ|LIST|VIEW|EXPORT_PREVIEW)(_|$)'
)
SELECT event_id,event_type,action,label,deep_link,occurred_at FROM activity x
WHERE NOT EXISTS(SELECT 1 FROM notification.inbox i WHERE i.user_subject::text=$1 AND i.audience='admin' AND i.event_id=x.event_id)
AND COALESCE((SELECT enabled FROM notification.preferences p WHERE p.user_subject::text=$1 AND p.audience='admin' AND p.event_type=x.event_type),TRUE)
ORDER BY occurred_at,event_id LIMIT $4`

func (r *NotificationRepository) PendingActivity(ctx context.Context, subject string, reviewer bool, since time.Time, limit int) ([]domain.Delivery, error) {
	rows, err := r.db.QueryContext(ctx, pendingAccountActivityQuery, subject, reviewer, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.Delivery{}
	labels := map[string]string{"pending": "Permintaan perubahan diajukan", "approved": "Permintaan perubahan disetujui", "rejected": "Permintaan perubahan ditolak", "completed": "Perubahan dicatat telah diterapkan", "cancelled": "Permintaan perubahan dibatalkan", "schedule_failed": "Gagal Publikasi Terjadwal", "schedule_published": "Publikasi Terjadwal Berhasil"}
	for rows.Next() {
		var event domain.Delivery
		var action, label string
		if err := rows.Scan(&event.EventID, &event.EventType, &action, &label, &event.DeepLink, &event.AvailableAt); err != nil {
			return nil, err
		}
		event.Priority = domain.PriorityNormal
		if event.EventType == domain.EventContentWorkflow {
			event.Title = labels[action]
			if event.Title == "" {
				event.Title = "Pembaruan permintaan perubahan"
			}
			event.Body = truncateActivity(label, 500)
		} else {
			event.Title = "Aktivitas akun Anda"
			event.Body = truncateActivity(label+": "+strings.ToLower(strings.ReplaceAll(action, "_", " ")), 500)
		}
		result = append(result, event)
	}
	return result, rows.Err()
}
func truncateActivity(value string, limit int) string {
	chars := []rune(value)
	if len(chars) > limit {
		return string(chars[:limit-1]) + "…"
	}
	return value
}
