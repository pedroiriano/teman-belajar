package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"sync/atomic"
	"testing"
)

type scheduleDriver struct{ status string }
type scheduleConn struct{ status string }
type scheduleRows struct {
	status string
	done   bool
}

var scheduleDriverID atomic.Int64

func (d scheduleDriver) Open(string) (driver.Conn, error) { return scheduleConn{d.status}, nil }
func (c scheduleConn) Prepare(string) (driver.Stmt, error) {
	return nil, fmt.Errorf("unexpected prepare")
}
func (c scheduleConn) Close() error              { return nil }
func (c scheduleConn) Begin() (driver.Tx, error) { return nil, fmt.Errorf("unexpected write") }
func (c scheduleConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &scheduleRows{status: c.status}, nil
}
func (r *scheduleRows) Columns() []string { return []string{"status"} }
func (r *scheduleRows) Close() error      { return nil }
func (r *scheduleRows) Next(values []driver.Value) error {
	if r.done || r.status == "missing" {
		return io.EOF
	}
	r.done = true
	values[0] = r.status
	return nil
}
func TestSchedulePublisherCanonicalTransitions(t *testing.T) {
	for _, status := range []string{"approved", "published", "draft", "archived", "missing"} {
		t.Run(status, func(t *testing.T) {
			name := fmt.Sprintf("schedule-%d", scheduleDriverID.Add(1))
			sql.Register(name, scheduleDriver{status})
			db, err := sql.Open(name, "")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			p := NewCompositeEntityPublisher(db)
			calls := 0
			p.publishers["news"] = func(context.Context, string) error { calls++; return nil }
			id := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
			err = p.PublishEntity(context.Background(), "news", id)
			if status == "approved" {
				if err != nil || calls != 1 {
					t.Fatalf("approved must invoke canonical transition: %v %d", err, calls)
				}
			} else if status == "published" {
				if err != nil || calls != 0 {
					t.Fatalf("published retry must be idempotent: %v %d", err, calls)
				}
			} else if err == nil || calls != 0 {
				t.Fatalf("must reject ineligible/missing content: %v %d", err, calls)
			}
			if err = p.ValidatePublication(context.Background(), "news", id); (err == nil) != (status == "approved") {
				t.Fatalf("only approved content may be scheduled: %v", err)
			}
			if err = p.PublishEntity(context.Background(), "training_programs", "cohort-"+id); err == nil {
				t.Fatal("cohort IDs must never be treated as training publications")
			}
		})
	}
}
