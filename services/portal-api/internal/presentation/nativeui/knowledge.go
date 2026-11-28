package nativeui

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var topicIDPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type topicNode struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	ArticleCount int         `json:"article_count"`
	Children     []topicNode `json:"children"`
}

func findTopicTrail(nodes []topicNode, id string) []topicNode {
	for _, node := range nodes {
		if node.ID == id {
			return []topicNode{node}
		}
		if path := findTopicTrail(node.Children, id); len(path) > 0 {
			return append([]topicNode{node}, path...)
		}
	}
	return nil
}

func (s *site) knowledge(w http.ResponseWriter, r *http.Request) {
	topic := strings.ToLower(r.PathValue("id"))
	if topic == "" && r.URL.Query().Get("node") != "" {
		topic = strings.ToLower(r.URL.Query().Get("node"))
		if topicIDPattern.MatchString(topic) {
			query := r.URL.Query()
			query.Del("node")
			destination := "/knowledge/topics/" + topic
			if len(query) > 0 {
				destination += "?" + query.Encode()
			}
			http.Redirect(w, r, destination, http.StatusTemporaryRedirect) // #nosec G710 -- hardcoded /knowledge/topics/ prefix with topicIDPattern allowlist
			return
		}
	}
	if topic != "" && !topicIDPattern.MatchString(topic) {
		s.render(w, http.StatusNotFound, "error", page{Title: "Topik tidak ditemukan"})
		return
	}
	p := page{Title: knowledgeSection.Label, Description: knowledgeSection.Description, Active: "knowledge",
		SectionPath: "/knowledge", Topic: topic, Example: s.api == ""}
	var articles result
	number := boundedPage(r)
	if s.api == "" {
		p.Topics = []topicNode{{ID: "47000000-0000-4000-8000-000000000001", Title: "Pengelolaan informasi", ArticleCount: 1}}
		if number == 1 {
			articles.Data = knowledgeSection.Fixture
		}
	} else {
		var tree struct {
			Data []topicNode `json:"data"`
		}
		_, _, treeErr := s.fetch(r.Context(), "/api/v1/knowledge/tree", &tree)
		p.Topics = tree.Data
		if treeErr != nil && topic != "" {
			p.Error = "Susunan topik belum dapat dimuat."
			s.render(w, http.StatusServiceUnavailable, "news", p)
			return
		}
	}
	if topic != "" {
		p.Trail = findTopicTrail(p.Topics, topic)
		if len(p.Trail) == 0 {
			s.render(w, http.StatusNotFound, "error", page{Title: "Topik tidak ditemukan"})
			return
		}
		current := p.Trail[len(p.Trail)-1]
		p.Title, p.Description = current.Title, current.Description
		p.SectionPath = "/knowledge/topics/" + current.ID
	}
	if s.api != "" {
		params := url.Values{"page_size": {"9"}, "page": {strconv.Itoa(number)}}
		if topic != "" {
			params.Set("node", topic)
		}
		if _, _, err := s.fetch(r.Context(), "/api/v1/knowledge?"+params.Encode(), &articles); err != nil {
			p.Error = "Daftar artikel belum dapat dimuat."
			s.render(w, http.StatusServiceUnavailable, "news", p)
			return
		}
	}
	for _, item := range articles.Data {
		if item.Title != "" && slugPattern.MatchString(item.Slug) {
			item.URL, item.Excerpt = "/knowledge/"+item.Slug, editorialSummary(item)
			item.Artwork = "artikel"
			item.Image = contentPreviewImage(item, s.api, s.portal)
			p.Items = append(p.Items, item)
		}
	}
	s.hydrateKnowledgeImages(r.Context(), p.Items)
	paginate(&p, p.SectionPath, nil, number, articles.Pagination.TotalPages)
	s.render(w, http.StatusOK, "news", p)
}

// hydrateKnowledgeImages populates real database-backed cover illustrations for
// knowledge cards when the list endpoint omits body/SEO image fields.
func (s *site) hydrateKnowledgeImages(ctx context.Context, items []content) {
	if s.api == "" || len(items) == 0 {
		return
	}
	var wg sync.WaitGroup
	for i := range items {
		if items[i].Image != "" || !slugPattern.MatchString(items[i].Slug) {
			continue
		}
		wg.Add(1)
		go func(idx int, slug string) {
			defer wg.Done()
			var detail content
			if _, _, err := s.fetch(ctx, "/api/v1/knowledge/"+slug, &detail); err == nil {
				if img := contentPreviewImage(detail, s.api, s.portal); img != "" {
					items[idx].Image = img
				}
			}
		}(i, items[i].Slug)
	}
	wg.Wait()
}
