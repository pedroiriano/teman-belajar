\set ON_ERROR_STOP on
BEGIN;
INSERT INTO content_change_requests(id,entity_type,entity_id,content_title,requested_fields,proposed_change,reason,requester_subject,requester_name)
VALUES('d7777777-7777-4777-8777-777777777777','webinar','2147483647','QA inbox','title','change','reason','f5555555-5555-4555-8555-555555555555','QA');
INSERT INTO content_change_request_events(request_id,action,actor_subject,actor_name,note,request_version) VALUES('d7777777-7777-4777-8777-777777777777','pending','f5555555-5555-4555-8555-555555555555','QA','reason',1);
DO $$ DECLARE amount int; BEGIN SELECT count(*) INTO amount FROM (
WITH activity AS (
 SELECT 'content-change:'||e.id::text AS event_id, 'content.workflow' AS event_type,
 e.action, r.content_title AS label,
 '/dashboard/content-change-requests?request_id='||r.id::text AS deep_link,
 e.created_at AS occurred_at
 FROM content_change_request_events e JOIN content_change_requests r ON r.id=e.request_id
 WHERE e.created_at >= NOW()-interval '90 days' AND (r.requester_subject='f5555555-5555-4555-8555-555555555555' OR e.actor_subject='f5555555-5555-4555-8555-555555555555' OR FALSE)
 UNION ALL
 SELECT 'account-audit:'||a.id::text,'system.notice',a.action,
 COALESCE(NULLIF(a.module,''),NULLIF(a.target_type,''),'Administrasi'),
 '/dashboard/notifications',a.occurred_at
 FROM audit_events a WHERE a.actor_user_id='f5555555-5555-4555-8555-555555555555'::uuid AND a.occurred_at >= NOW()-interval '90 days'
 AND a.action NOT LIKE 'NOTIFICATION_%'
 AND a.action !~* '(^|_)(READ|LIST|VIEW|EXPORT_PREVIEW)(_|$)'
)
SELECT event_id,event_type,action,label,deep_link,occurred_at FROM activity x
WHERE NOT EXISTS(SELECT 1 FROM notification.inbox i WHERE i.user_subject::text='f5555555-5555-4555-8555-555555555555' AND i.audience='admin' AND i.event_id=x.event_id)
AND COALESCE((SELECT enabled FROM notification.preferences p WHERE p.user_subject::text='f5555555-5555-4555-8555-555555555555' AND p.audience='admin' AND p.event_type=x.event_type),TRUE)
ORDER BY occurred_at,event_id LIMIT 100) t WHERE event_id LIKE 'content-change:%%'; IF amount <> 1 THEN RAISE EXCEPTION 'owner routing failed'; END IF; END $$;
DO $$ DECLARE amount int; BEGIN SELECT count(*) INTO amount FROM (
WITH activity AS (
 SELECT 'content-change:'||e.id::text AS event_id, 'content.workflow' AS event_type,
 e.action, r.content_title AS label,
 '/dashboard/content-change-requests?request_id='||r.id::text AS deep_link,
 e.created_at AS occurred_at
 FROM content_change_request_events e JOIN content_change_requests r ON r.id=e.request_id
 WHERE e.created_at >= NOW()-interval '90 days' AND (r.requester_subject='e6666666-6666-4666-8666-666666666666' OR e.actor_subject='e6666666-6666-4666-8666-666666666666' OR FALSE)
 UNION ALL
 SELECT 'account-audit:'||a.id::text,'system.notice',a.action,
 COALESCE(NULLIF(a.module,''),NULLIF(a.target_type,''),'Administrasi'),
 '/dashboard/notifications',a.occurred_at
 FROM audit_events a WHERE a.actor_user_id='e6666666-6666-4666-8666-666666666666'::uuid AND a.occurred_at >= NOW()-interval '90 days'
 AND a.action NOT LIKE 'NOTIFICATION_%'
 AND a.action !~* '(^|_)(READ|LIST|VIEW|EXPORT_PREVIEW)(_|$)'
)
SELECT event_id,event_type,action,label,deep_link,occurred_at FROM activity x
WHERE NOT EXISTS(SELECT 1 FROM notification.inbox i WHERE i.user_subject::text='e6666666-6666-4666-8666-666666666666' AND i.audience='admin' AND i.event_id=x.event_id)
AND COALESCE((SELECT enabled FROM notification.preferences p WHERE p.user_subject::text='e6666666-6666-4666-8666-666666666666' AND p.audience='admin' AND p.event_type=x.event_type),TRUE)
ORDER BY occurred_at,event_id LIMIT 100) t WHERE event_id LIKE 'content-change:%%'; IF amount <> 0 THEN RAISE EXCEPTION 'unrelated routing failed'; END IF; END $$;
DO $$ DECLARE amount int; BEGIN SELECT count(*) INTO amount FROM (
WITH activity AS (
 SELECT 'content-change:'||e.id::text AS event_id, 'content.workflow' AS event_type,
 e.action, r.content_title AS label,
 '/dashboard/content-change-requests?request_id='||r.id::text AS deep_link,
 e.created_at AS occurred_at
 FROM content_change_request_events e JOIN content_change_requests r ON r.id=e.request_id
 WHERE e.created_at >= NOW()-interval '90 days' AND (r.requester_subject='e6666666-6666-4666-8666-666666666666' OR e.actor_subject='e6666666-6666-4666-8666-666666666666' OR TRUE)
 UNION ALL
 SELECT 'account-audit:'||a.id::text,'system.notice',a.action,
 COALESCE(NULLIF(a.module,''),NULLIF(a.target_type,''),'Administrasi'),
 '/dashboard/notifications',a.occurred_at
 FROM audit_events a WHERE a.actor_user_id='e6666666-6666-4666-8666-666666666666'::uuid AND a.occurred_at >= NOW()-interval '90 days'
 AND a.action NOT LIKE 'NOTIFICATION_%'
 AND a.action !~* '(^|_)(READ|LIST|VIEW|EXPORT_PREVIEW)(_|$)'
)
SELECT event_id,event_type,action,label,deep_link,occurred_at FROM activity x
WHERE NOT EXISTS(SELECT 1 FROM notification.inbox i WHERE i.user_subject::text='e6666666-6666-4666-8666-666666666666' AND i.audience='admin' AND i.event_id=x.event_id)
AND COALESCE((SELECT enabled FROM notification.preferences p WHERE p.user_subject::text='e6666666-6666-4666-8666-666666666666' AND p.audience='admin' AND p.event_type=x.event_type),TRUE)
ORDER BY occurred_at,event_id LIMIT 100) t WHERE event_id LIKE 'content-change:%%'; IF amount < 1 THEN RAISE EXCEPTION 'administrator routing failed'; END IF; END $$;
INSERT INTO notification.preferences(user_subject,audience,event_type,enabled) VALUES('f5555555-5555-4555-8555-555555555555','admin','content.workflow',FALSE);
DO $$ DECLARE amount int; BEGIN SELECT count(*) INTO amount FROM (
WITH activity AS (
 SELECT 'content-change:'||e.id::text AS event_id, 'content.workflow' AS event_type,
 e.action, r.content_title AS label,
 '/dashboard/content-change-requests?request_id='||r.id::text AS deep_link,
 e.created_at AS occurred_at
 FROM content_change_request_events e JOIN content_change_requests r ON r.id=e.request_id
 WHERE e.created_at >= NOW()-interval '90 days' AND (r.requester_subject='f5555555-5555-4555-8555-555555555555' OR e.actor_subject='f5555555-5555-4555-8555-555555555555' OR FALSE)
 UNION ALL
 SELECT 'account-audit:'||a.id::text,'system.notice',a.action,
 COALESCE(NULLIF(a.module,''),NULLIF(a.target_type,''),'Administrasi'),
 '/dashboard/notifications',a.occurred_at
 FROM audit_events a WHERE a.actor_user_id='f5555555-5555-4555-8555-555555555555'::uuid AND a.occurred_at >= NOW()-interval '90 days'
 AND a.action NOT LIKE 'NOTIFICATION_%'
 AND a.action !~* '(^|_)(READ|LIST|VIEW|EXPORT_PREVIEW)(_|$)'
)
SELECT event_id,event_type,action,label,deep_link,occurred_at FROM activity x
WHERE NOT EXISTS(SELECT 1 FROM notification.inbox i WHERE i.user_subject::text='f5555555-5555-4555-8555-555555555555' AND i.audience='admin' AND i.event_id=x.event_id)
AND COALESCE((SELECT enabled FROM notification.preferences p WHERE p.user_subject::text='f5555555-5555-4555-8555-555555555555' AND p.audience='admin' AND p.event_type=x.event_type),TRUE)
ORDER BY occurred_at,event_id LIMIT 100) t; IF amount <> 0 THEN RAISE EXCEPTION 'preference bypass'; END IF; END $$;
ROLLBACK;
SELECT 'PASS account routing, administrator visibility, historical recovery, preferences; fixtures rolled back' AS result;
