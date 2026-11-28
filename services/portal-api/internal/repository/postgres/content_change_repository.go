package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/lib/pq"
	cc "teman-belajar-api/internal/domain/contentchange"
)

type ContentChangeRepository struct{ db *sql.DB }

func NewContentChangeRepository(db *sql.DB) *ContentChangeRepository {
	return &ContentChangeRepository{db: db}
}

var _ cc.Repository = (*ContentChangeRepository)(nil)
var contentChangeTables = map[string]string{"training_program": "training_programs", "learning_path": "learning_paths", "microlearning": "microlearning_items", "webinar": "webinars", "knowledge": "knowledge_articles", "news": "news", "announcement": "announcements", "faq": "faq_items", "media_collection": "media_collections", "banner": "hero_banners", "taxonomy_category": "categories", "taxonomy_tag": "tags", "knowledge_node": "knowledge_nodes", "media_asset": "media_assets", "platform_config": "platform_config_versions"}

const targetTitle = "COALESCE(NULLIF(to_jsonb(t)->>'title',''),NULLIF(to_jsonb(t)->>'name',''),NULLIF(to_jsonb(t)->>'question',''),NULLIF(to_jsonb(t)->>'display_filename',''),CASE WHEN to_jsonb(t)->>'config' IS NOT NULL THEN 'Konfigurasi v' || (to_jsonb(t)->>'version') ELSE t.id::text END)"

func (r *ContentChangeRepository) Target(ctx context.Context, t, id string) (cc.Target, error) {
	table, ok := contentChangeTables[t]
	if !ok {
		return cc.Target{}, cc.ErrInvalid
	}
	var item cc.Target
	err := r.db.QueryRowContext(ctx, "SELECT t.id::text,"+targetTitle+" FROM "+table+" t WHERE t.id=$1", id).Scan(&item.ID, &item.Title)
	if errors.Is(err, sql.ErrNoRows) {
		return item, cc.ErrNotFound
	}
	return item, err
}
func (r *ContentChangeRepository) Targets(ctx context.Context, t, q string, page, size int) ([]cc.Target, error) {
	table, ok := contentChangeTables[t]
	if !ok {
		return nil, cc.ErrInvalid
	}
	rows, err := r.db.QueryContext(ctx, "SELECT t.id::text,"+targetTitle+" FROM "+table+" t WHERE ($1='' OR strpos(lower("+targetTitle+"),lower($1))>0 OR t.id::text=$1) ORDER BY t.id LIMIT $2 OFFSET $3", q, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []cc.Target{}
	for rows.Next() {
		var item cc.Target
		if err := rows.Scan(&item.ID, &item.Title); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

const changeColumns = "id::text,entity_type,entity_id::text,content_title,requested_fields,proposed_change,reason,requester_subject,requester_name,status,version,created_at,updated_at"

type changeScanner interface{ Scan(...any) error }

func scanChange(row changeScanner) (cc.Request, error) {
	var item cc.Request
	err := row.Scan(&item.ID, &item.EntityType, &item.EntityID, &item.ContentTitle, &item.RequestedFields, &item.ProposedChange, &item.Reason, &item.RequesterSubject, &item.RequesterName, &item.Status, &item.Version, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return item, cc.ErrNotFound
	}
	var pg *pq.Error
	if errors.As(err, &pg) && pg.Code == "23505" {
		return item, cc.ErrConflict
	}
	return item, err
}
func (r *ContentChangeRepository) Get(ctx context.Context, id string) (cc.Request, error) {
	return scanChange(r.db.QueryRowContext(ctx, "SELECT "+changeColumns+" FROM content_change_requests WHERE id=$1", id))
}
func changeEvent(ctx context.Context, tx *sql.Tx, item cc.Request, a cc.Actor, note string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO content_change_request_events(request_id,action,actor_subject,actor_name,note,request_version) VALUES($1,$2,$3,$4,$5,$6)`, item.ID, item.Status, a.Subject, a.Name, note, item.Version)
	return err
}
func (r *ContentChangeRepository) Create(ctx context.Context, item cc.Request, a cc.Actor) (cc.Request, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return item, err
	}
	defer tx.Rollback()
	saved, err := scanChange(tx.QueryRowContext(ctx, `INSERT INTO content_change_requests(entity_type,entity_id,content_title,requested_fields,proposed_change,reason,requester_subject,requester_name) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING `+changeColumns, item.EntityType, item.EntityID, item.ContentTitle, item.RequestedFields, item.ProposedChange, item.Reason, a.Subject, a.Name))
	if err != nil {
		return item, err
	}
	if err = changeEvent(ctx, tx, saved, a, item.Reason); err != nil {
		return item, err
	}
	if err = tx.Commit(); err != nil {
		return item, err
	}
	return saved, nil
}
func (r *ContentChangeRepository) List(ctx context.Context, f cc.Filter) (cc.Page, error) {
	result := cc.Page{Data: []cc.Request{}, Page: f.Page, PageSize: f.PageSize}
	where := ` FROM content_change_requests WHERE ($1='' OR entity_type=$1) AND ($2='' OR entity_id::text=$2) AND ($3='' OR status=$3) AND ($4='' OR requester_subject=$4)`
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if err = tx.QueryRowContext(ctx, "SELECT count(*)"+where, f.EntityType, f.EntityID, f.Status, f.Owner).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+changeColumns+where+" ORDER BY created_at DESC,id DESC LIMIT $5 OFFSET $6", f.EntityType, f.EntityID, f.Status, f.Owner, f.PageSize, (f.Page-1)*f.PageSize)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		item, err := scanChange(rows)
		if err != nil {
			_ = rows.Close()
			return result, err
		}
		result.Data = append(result.Data, item)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return result, err
	}
	result.TotalPages = (result.Total + f.PageSize - 1) / f.PageSize
	return result, tx.Commit()
}
func (r *ContentChangeRepository) Events(ctx context.Context, id string) ([]cc.Event, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT action,actor_name,note,created_at FROM content_change_request_events WHERE request_id=$1 ORDER BY request_version", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []cc.Event{}
	for rows.Next() {
		var item cc.Event
		if err := rows.Scan(&item.Action, &item.ActorName, &item.Note, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (r *ContentChangeRepository) Decide(ctx context.Context, current cc.Request, d cc.Decision, a cc.Actor) (cc.Request, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return current, err
	}
	defer tx.Rollback()
	updated, err := scanChange(tx.QueryRowContext(ctx, `UPDATE content_change_requests SET status=$1,version=version+1,updated_at=now() WHERE id=$2 AND version=$3 AND status=$4 RETURNING `+changeColumns, d.Action, current.ID, d.ExpectedVersion, current.Status))
	if errors.Is(err, cc.ErrNotFound) {
		return current, cc.ErrConflict
	}
	if err != nil {
		return current, err
	}
	if err = changeEvent(ctx, tx, updated, a, d.Note); err != nil {
		return current, fmt.Errorf("record content change decision: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return current, err
	}
	return updated, nil
}
