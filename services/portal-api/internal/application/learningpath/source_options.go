package learningpath

import (
	"context"
	"strconv"
	"strings"
	"teman-belajar-api/internal/domain/knowledge"
	"teman-belajar-api/internal/domain/learning"
	domain "teman-belajar-api/internal/domain/learningpath"
	"teman-belajar-api/internal/domain/microlearning"
)

func (a *SourceAdapter) OptionsPage(ctx context.Context, subject string, f domain.OptionFilter) (domain.Options, error) {
	out := domain.Options{Data: []domain.Option{}, Provenance: map[string]string{string(f.Kind): "fresh"}}
	total := 0
	switch f.Kind {
	case domain.KindKnowledge:
		reader, ok := a.knowledge.(interface {
			SearchPublishedArticles(context.Context, string, int, int) ([]knowledge.Article, int, error)
		})
		if !ok {
			return out, domain.ErrValidation
		}
		items, n, err := reader.SearchPublishedArticles(ctx, f.Query, f.Page, f.PageSize)
		if err != nil {
			return out, err
		}
		total = n
		for _, x := range items {
			summary := ""
			if x.Summary != nil {
				summary = *x.Summary
			}
			out.Data = append(out.Data, domain.Option{Kind: f.Kind, SourceRef: x.ID, Label: x.Title, Summary: summary, State: domain.SourceAvailable})
		}
	case domain.KindMicrolearning:
		items, n, err := a.micro.ListPublic(ctx, microlearning.ListFilter{Query: f.Query, Page: f.Page, PageSize: f.PageSize})
		if err != nil {
			return out, err
		}
		total = n
		for _, x := range items {
			out.Data = append(out.Data, domain.Option{Kind: f.Kind, SourceRef: x.ID, Label: x.Title, Summary: x.Summary, State: domain.SourceAvailable})
		}
	case domain.KindCourse:
		items, err := a.courses.ListCourses(ctx, learning.CourseFilter{})
		if err != nil {
			return out, err
		}
		all := []domain.Option{}
		for _, x := range items {
			if x.Visible && strings.Contains(strings.ToLower(x.FullName+" "+x.Summary), strings.ToLower(f.Query)) {
				all = append(all, domain.Option{Kind: f.Kind, SourceRef: strconv.Itoa(x.ID), Label: x.FullName, Summary: x.Summary, State: domain.SourceAvailable})
			}
		}
		domain.SortOptions(all)
		total = len(all)
		start := min((f.Page-1)*f.PageSize, total)
		out.Data = all[start:min(start+f.PageSize, total)]
	default:
		return out, domain.ErrValidation
	}
	pages := max(1, (total+f.PageSize-1)/f.PageSize)
	out.Pagination = &domain.Pagination{Page: f.Page, PageSize: f.PageSize, Total: total, TotalPages: pages}
	return out, nil
}
