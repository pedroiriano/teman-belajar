-- Central identity remains in Keycloak; Portal owns revocation and access leases.
CREATE TABLE account_session_revocations (
    subject UUID PRIMARY KEY,
    revoked_before TIMESTAMPTZ NOT NULL,
    blocked BOOLEAN NOT NULL DEFAULT FALSE,
    pending BOOLEAN NOT NULL DEFAULT TRUE,
    reason VARCHAR(32) NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE account_access_leases (
    id UUID PRIMARY KEY,
    subject UUID NOT NULL,
    role VARCHAR(64) NOT NULL CHECK (role IN ('Learner','Instructor','Content Editor','Reviewer','Course Manager','Auditor')),
    expires_at TIMESTAMPTZ NOT NULL,
    state VARCHAR(16) NOT NULL CHECK (state IN ('pending','active','revoking','revoked')),
    actor UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX account_access_one_live_lease ON account_access_leases(subject,role) WHERE state <> 'revoked';
CREATE INDEX account_access_due ON account_access_leases(expires_at) WHERE state IN ('pending','active','revoking');
