package postgres

import (
	"context"
	"database/sql"
	as "teman-belajar-api/internal/domain/accountsecurity"
)

type AccountSecurityRepository struct{ db *sql.DB }

func NewAccountSecurityRepository(db *sql.DB) *AccountSecurityRepository {
	return &AccountSecurityRepository{db}
}
func (r *AccountSecurityRepository) Lock(ctx context.Context, subject string, work func() error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SET LOCAL lock_timeout = '5s'`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,036))`, subject); err != nil {
		return err
	}
	if err = work(); err != nil {
		return err
	}
	return tx.Commit()
}
func (r *AccountSecurityRepository) Leases(ctx context.Context, subject string) ([]as.Lease, error) {
	return r.leases(ctx, `SELECT id,subject,role,expires_at,state,actor FROM account_access_leases WHERE subject=$1 AND state<>'revoked' ORDER BY expires_at LIMIT 100`, subject)
}
func (r *AccountSecurityRepository) leases(ctx context.Context, query string, args ...any) ([]as.Lease, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []as.Lease{}
	for rows.Next() {
		var v as.Lease
		if err = rows.Scan(&v.ID, &v.Subject, &v.Role, &v.ExpiresAt, &v.State, &v.Actor); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
func (r *AccountSecurityRepository) AddLease(ctx context.Context, v as.Lease) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO account_access_leases(id,subject,role,expires_at,state,actor) VALUES($1,$2,$3,$4,'pending',$5)`, v.ID, v.Subject, v.Role, v.ExpiresAt, v.Actor)
	return err
}
func (r *AccountSecurityRepository) SetLeaseState(ctx context.Context, id, state string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE account_access_leases SET state=$2,updated_at=NOW() WHERE id=$1`, id, state)
	return err
}
func (r *AccountSecurityRepository) DueLeases(ctx context.Context) ([]as.Lease, error) {
	return r.leases(ctx, `SELECT id,subject,role,expires_at,state,actor FROM account_access_leases WHERE state IN ('pending','revoking') OR (state='active' AND expires_at<=NOW()) ORDER BY expires_at LIMIT 100`)
}
func (r *AccountSecurityRepository) Revoke(ctx context.Context, subject string, blocked bool, reason string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO account_session_revocations(subject,revoked_before,blocked,pending,reason) VALUES($1,NOW(),$2,TRUE,$3) ON CONFLICT(subject) DO UPDATE SET revoked_before=NOW(),blocked=account_session_revocations.blocked OR EXCLUDED.blocked,pending=TRUE,reason=EXCLUDED.reason,updated_at=NOW()`, subject, blocked, reason)
	return err
}
func (r *AccountSecurityRepository) SetBlocked(ctx context.Context, subject string, blocked bool) error {
	_, err := r.db.ExecContext(ctx, `UPDATE account_session_revocations SET blocked=$2,updated_at=NOW() WHERE subject=$1`, subject, blocked)
	return err
}
func (r *AccountSecurityRepository) CompleteRevocation(ctx context.Context, subject string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE account_session_revocations SET pending=FALSE,updated_at=NOW() WHERE subject=$1`, subject)
	return err
}
func (r *AccountSecurityRepository) PendingRevocations(ctx context.Context) ([]as.Revocation, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT subject,blocked FROM account_session_revocations WHERE pending=TRUE ORDER BY updated_at LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []as.Revocation{}
	for rows.Next() {
		var item as.Revocation
		if err = rows.Scan(&item.Subject, &item.Blocked); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (r *AccountSecurityRepository) RevocationPending(ctx context.Context, subject string) (bool, error) {
	var v bool
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE((SELECT pending FROM account_session_revocations WHERE subject=$1),FALSE)`, subject).Scan(&v)
	return v, err
}
func (r *AccountSecurityRepository) CheckSession(ctx context.Context, subject string, issued int64, roles []string) ([]string, error) {
	var denied bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM account_session_revocations WHERE subject=$1 AND (blocked=TRUE OR to_timestamp($2)<=date_trunc('second',revoked_before)))`, subject, issued).Scan(&denied)
	if err != nil {
		return nil, err
	}
	if denied {
		return nil, as.ErrRevoked
	}
	rows, err := r.db.QueryContext(ctx, `SELECT role FROM account_access_leases WHERE subject=$1 AND state<>'revoked' AND (expires_at<=NOW() OR state='revoking')`, subject)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	expired := map[string]bool{}
	for rows.Next() {
		var role string
		if err = rows.Scan(&role); err != nil {
			return nil, err
		}
		expired[role] = true
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	result := []string{}
	for _, role := range roles {
		if !expired[role] {
			result = append(result, role)
		}
	}
	return result, nil
}

func (r *AccountSecurityRepository) CurrentRevocation(ctx context.Context, subject string) (as.Revocation, bool, error) {
	v := as.Revocation{Subject: subject}
	var pending bool
	err := r.db.QueryRowContext(ctx, `SELECT blocked,pending FROM account_session_revocations WHERE subject=$1`, subject).Scan(&v.Blocked, &pending)
	if err == sql.ErrNoRows {
		return v, false, nil
	}
	return v, pending, err
}
