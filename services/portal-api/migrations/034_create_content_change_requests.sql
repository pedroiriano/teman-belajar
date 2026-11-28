CREATE TABLE content_change_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type TEXT NOT NULL,
    entity_id TEXT NOT NULL CHECK (length(entity_id) BETWEEN 1 AND 36 AND entity_id = lower(entity_id)),
    content_title TEXT NOT NULL,
    requested_fields TEXT NOT NULL,
    proposed_change TEXT NOT NULL,
    reason TEXT NOT NULL,
    requester_subject TEXT NOT NULL,
    requester_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','completed','cancelled')),
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX content_change_requests_active_requester ON content_change_requests(entity_type,entity_id,requester_subject) WHERE status IN ('pending','approved');
CREATE INDEX content_change_requests_queue ON content_change_requests(status,created_at DESC);
CREATE INDEX content_change_requests_owner ON content_change_requests(requester_subject,created_at DESC);
CREATE TABLE content_change_request_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID NOT NULL REFERENCES content_change_requests(id),
    action TEXT NOT NULL,
    actor_subject TEXT NOT NULL,
    actor_name TEXT NOT NULL,
    note TEXT NOT NULL,
    request_version INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX content_change_request_events_request ON content_change_request_events(request_id,created_at);
