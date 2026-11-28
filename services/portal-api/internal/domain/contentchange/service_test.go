package contentchange

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestEntityIDsRespectExistingWebinarAndUUIDContracts(t *testing.T) {
	for _, tc := range []struct {
		kind, id string
		valid    bool
	}{
		{"webinar", "1", true}, {"webinar", "2147483647", true}, {"webinar", "2147483648", false}, {"webinar", "0", false}, {"webinar", "01", false},
		{"news", "1", false}, {"news", "a5c0713b-0628-4e23-a1cd-9b98204f6680", true}, {"webinar", "a5c0713b-0628-4e23-a1cd-9b98204f6680", false},
	} {
		if validEntityID(tc.kind, tc.id) != tc.valid {
			t.Fatalf("%s/%s validation mismatch", tc.kind, tc.id)
		}
	}
	repo := &stubRepo{}
	svc := NewService(repo)
	input := Input{EntityType: "news", EntityID: "A5C0713B-0628-4E23-A1CD-9B98204F6680", RequestedFields: "judul", ProposedChange: "Judul baru", Reason: "Koreksi"}
	item, err := svc.Create(context.Background(), input, Actor{Subject: "editor", Roles: []string{"Content Editor"}})
	if err != nil || item.EntityID != "a5c0713b-0628-4e23-a1cd-9b98204f6680" {
		t.Fatal("UUID not normalized for active-request uniqueness")
	}
}

type stubRepo struct {
	Repository
	filter  Filter
	created Request
}

func (r *stubRepo) Target(context.Context, string, string) (Target, error) {
	return Target{ID: "a5c0713b-0628-4e23-a1cd-9b98204f6680", Title: "Konten resmi"}, nil
}
func (r *stubRepo) Create(_ context.Context, item Request, _ Actor) (Request, error) {
	r.created = item
	return item, nil
}
func (r *stubRepo) List(_ context.Context, f Filter) (Page, error) {
	r.filter = f
	return Page{Data: []Request{}}, nil
}
func TestDecisionAuthorityAndState(t *testing.T) {
	item := Request{RequesterSubject: "owner", Status: "pending", Version: 3}
	for _, tc := range []struct {
		name    string
		actor   Actor
		action  string
		version int
		status  string
		want    error
	}{
		{"editor cannot approve", Actor{Subject: "other", Roles: []string{"Content Editor"}}, "approved", 3, "pending", ErrForbidden},
		{"admin can self approve", Actor{Subject: "owner", Roles: []string{"Portal Administrator"}}, "approved", 3, "pending", nil},
		{"admin can self reject", Actor{Subject: "owner", Roles: []string{"Portal Administrator"}}, "rejected", 3, "pending", nil},
		{"editor cannot self approve", Actor{Subject: "owner", Roles: []string{"Content Editor"}}, "approved", 3, "pending", ErrForbidden},
		{"other admin approves", Actor{Subject: "other", Roles: []string{"Portal Administrator"}}, "approved", 3, "pending", nil},
		{"stale version denied", Actor{Subject: "other", Roles: []string{"Portal Administrator"}}, "approved", 2, "pending", ErrConflict},
		{"completed requires approval", Actor{Subject: "other", Roles: []string{"Portal Administrator"}}, "completed", 3, "pending", ErrConflict},
		{"approved can complete", Actor{Subject: "other", Roles: []string{"Portal Administrator"}}, "completed", 3, "approved", nil},
		{"requester cancels", Actor{Subject: "owner", Roles: []string{"Content Editor"}}, "cancelled", 3, "pending", nil},
		{"other cannot cancel", Actor{Subject: "other", Roles: []string{"Portal Administrator"}}, "cancelled", 3, "pending", ErrForbidden},
		{"cannot approve twice", Actor{Subject: "other", Roles: []string{"Portal Administrator"}}, "approved", 3, "approved", ErrConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item.Status = tc.status
			err := CanDecide(item, Decision{Action: tc.action, ExpectedVersion: tc.version}, tc.actor)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v want %v", err, tc.want)
			}
		})
	}
}
func TestCreationAndPrivateQueue(t *testing.T) {
	repo := &stubRepo{}
	svc := NewService(repo)
	actor := Actor{Subject: "editor", Name: "Editor", Roles: []string{"Content Editor"}}
	in := Input{EntityType: "news", EntityID: "a5c0713b-0628-4e23-a1cd-9b98204f6680", RequestedFields: "judul", ProposedChange: "Judul baru", Reason: "Koreksi"}
	item, err := svc.Create(context.Background(), in, actor)
	if err != nil || item.RequesterSubject != "editor" || item.ContentTitle != "Konten resmi" {
		t.Fatalf("trusted actor/target not retained: %v", err)
	}
	for _, change := range []func(*Input){func(i *Input) { i.EntityType = "users" }, func(i *Input) { i.EntityID = "bad" }, func(i *Input) { i.Reason = " " }, func(i *Input) { i.ProposedChange = strings.Repeat("a", 4001) }} {
		bad := in
		change(&bad)
		if _, err := svc.Create(context.Background(), bad, actor); !errors.Is(err, ErrInvalid) {
			t.Fatalf("invalid request accepted: %v", err)
		}
	}
	page, err := svc.List(context.Background(), Filter{Owner: "other", Page: 1, PageSize: 20}, actor)
	if err != nil || repo.filter.Owner != "editor" || page.CanDecide {
		t.Fatal("private queue scope not enforced")
	}
	if _, err := svc.Create(context.Background(), in, Actor{Subject: "learner", Roles: []string{"Learner"}}); !errors.Is(err, ErrForbidden) {
		t.Fatal("learner can submit admin content change")
	}
}
