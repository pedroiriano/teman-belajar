package assistant

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubFacts struct{}

func (stubFacts) FetchRelevantFacts(_ context.Context, _ string) (StructuredContext, error) {
	return StructuredContext{
		Trainings: []LiveTrainingFact{
			{
				Slug:             "tata-kelola-spbe",
				Title:            "Pelatihan Tata Kelola SPBE",
				Summary:          "Mempelajari arsitektur SPBE dan manajemen pengetahuan.",
				AcademyName:      "Akademi Pemerintahan Digital",
				OrganizerName:    "Diskominfo",
				ProgramYear:      2026,
				LocationName:     "Daring",
				DeliveryMode:     "online",
				JPCredits:        16,
				EligibilityText:  "ASN aktif seluruh OPD",
				Prerequisites:    []string{"dasar-spbe"},
				RegistrationOpen: true,
				CohortSummaries:  []string{"Gelombang 1 (Buka, kuota 40 kursi, wajib berkas)"},
				MentorNames:      []string{"Dr. Rahmat Hidayat (Mentor Utama)"},
			},
		},
	}, nil
}

func TestScrubPIIAndBuildChunks(t *testing.T) {
	raw := "Halo NIP saya 199001012020121001, NIK 3276010101900001, HP 081234567890, email budi@gmail.com dan kontak resmi layanan@depok.go.id"
	cleaned, count := ScrubPII(raw)
	if count != 4 {
		t.Fatalf("expected 4 PII redactions, got %d (%q)", count, cleaned)
	}
	if strings.Contains(cleaned, "199001012020121001") || strings.Contains(cleaned, "budi@gmail.com") || !strings.Contains(cleaned, "layanan@depok.go.id") {
		t.Fatalf("unexpected PII scrub output: %q", cleaned)
	}

	chunks := BuildChunks("tp_1", "training_program", "Pelatihan SPBE", "Ringkasan singkat", strings.Repeat("Materi mendalam arsitektur layanan digital pemerintah daerah. ", 30), "/training-programs/spbe", []string{"spbe"})
	if len(chunks) < 2 {
		t.Fatalf("expected multiple overlapping chunks, got %d", len(chunks))
	}
}

func TestAssistantLLMRAGAndGracefulFallback(t *testing.T) {
	ctx := context.Background()

	// 1. Graceful fallback when Ollama is unreachable
	offlineSvc := NewService(
		Config{Enabled: true, ChatModel: "qwen2.5:3b-instruct", EmbedModel: "bge-m3"},
		NewOllamaClient("http://127.0.0.1:1", 0),
		nil,
		stubFacts{},
		nil,
		nil,
	)
	fbRes, err := offlineSvc.Ask(ctx, ChatRequest{Question: "Apa syarat dan kuota Pelatihan SPBE?", ClientKey: "127.0.0.1"}, nil)
	if err != nil {
		t.Fatalf("fallback Ask failed: %v", err)
	}
	if fbRes.Mode != "structured_fallback" || !strings.Contains(fbRes.Answer, "Pelatihan Tata Kelola SPBE") || len(fbRes.Citations) == 0 {
		t.Fatalf("unexpected fallback response: %+v", fbRes)
	}

	// 2. Live LLM RAG streaming mode with mock Ollama server
	mockOllama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": []map[string]string{
					{"name": "qwen2.5:3b-instruct"},
					{"name": "bge-m3:latest"},
				},
			})
		case "/api/chat":
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = w.Write([]byte(`{"message":{"content":"Pelatihan Tata Kelola SPBE sedang buka "},"done":false}` + "\n"))
			_, _ = w.Write([]byte(`{"message":{"content":"dengan kuota 40 kursi (16 JP)."},"done":true}` + "\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockOllama.Close()

	liveSvc := NewService(
		Config{Enabled: true, ChatModel: "qwen2.5:3b-instruct", EmbedModel: "bge-m3"},
		NewOllamaClient(mockOllama.URL, 0),
		nil,
		stubFacts{},
		nil,
		nil,
	)
	var streamed strings.Builder
	ragRes, err := liveSvc.Ask(ctx, ChatRequest{Question: "Berapa kuota Pelatihan SPBE?", ClientKey: "127.0.0.2"}, func(delta string) error {
		streamed.WriteString(delta)
		return nil
	})
	if err != nil {
		t.Fatalf("llm_rag Ask failed: %v", err)
	}
	if ragRes.Mode != "llm_rag" || !strings.Contains(streamed.String(), "40 kursi") || len(ragRes.Citations) == 0 {
		t.Fatalf("unexpected llm_rag response: mode=%s streamed=%q", ragRes.Mode, streamed.String())
	}
}

type memAdminRepo struct {
	settings *Settings
	items    []CustomKnowledgeItem
}

func (m *memAdminRepo) GetSettings(_ context.Context) (*Settings, error) { return m.settings, nil }
func (m *memAdminRepo) SaveSettings(_ context.Context, s Settings, actor string) (Settings, error) {
	s.UpdatedBy = actor
	cp := s
	m.settings = &cp
	return s, nil
}
func (m *memAdminRepo) ListCustomKnowledge(_ context.Context, activeOnly bool) ([]CustomKnowledgeItem, error) {
	var out []CustomKnowledgeItem
	for _, it := range m.items {
		if activeOnly && !it.IsActive {
			continue
		}
		out = append(out, it)
	}
	return out, nil
}
func (m *memAdminRepo) CreateCustomKnowledge(_ context.Context, it CustomKnowledgeItem, actor string) (CustomKnowledgeItem, error) {
	it.ID = "7d100000-0000-4000-8000-000000000099"
	it.CreatedBy = actor
	m.items = append(m.items, it)
	return it, nil
}
func (m *memAdminRepo) UpdateCustomKnowledge(_ context.Context, id string, it CustomKnowledgeItem, actor string) (CustomKnowledgeItem, error) {
	for i := range m.items {
		if m.items[i].ID == id {
			it.ID = id
			it.CreatedBy = actor
			m.items[i] = it
			return it, nil
		}
	}
	return it, ErrNotFound
}
func (m *memAdminRepo) DeleteCustomKnowledge(_ context.Context, id string) error {
	for i := range m.items {
		if m.items[i].ID == id {
			m.items = append(m.items[:i], m.items[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func TestAdminStudioSettingsAndCustomKnowledge(t *testing.T) {
	ctx := context.Background()
	repo := &memAdminRepo{}
	svc := NewService(Config{Enabled: true, ChatModel: "qwen2.5:3b-instruct", EmbedModel: "bge-m3"}, nil, nil, stubFacts{}, nil, nil)
	svc.SetAdminRepository(repo)

	saved, err := svc.SaveSettings(ctx, Settings{
		Enabled:            true,
		AssistantName:      "Asisten Resmi Depok",
		GreetingMessage:    "Selamat datang di Asisten AI!",
		SystemInstructions: "Gunakan bahasa ASN yang formal.",
		ChatModel:          "qwen3:4b",
		Temperature:        0.3,
		MaxTokens:          500,
		RateLimitPerMin:    30,
	}, "admin-tester")
	if err != nil || saved.AssistantName != "Asisten Resmi Depok" {
		t.Fatalf("SaveSettings failed: err=%v saved=%+v", err, saved)
	}

	_, err = svc.CreateCustomKnowledge(ctx, CustomKnowledgeItem{
		Topic:           "Kontak Helpdesk Seleksi",
		TriggerKeywords: "helpdesk, kontak, nomor wa",
		Content:         "Hubungi Helpdesk Diskominfo pada hari kerja pukul 08.00-16.00 WIB melalui halaman Bantuan.",
		ReferenceURL:    "/help",
		Priority:        50,
		IsActive:        true,
	}, "admin-tester")
	if err != nil {
		t.Fatalf("CreateCustomKnowledge failed: %v", err)
	}

	pg, err := svc.AdminPlayground(ctx, "Di mana kontak helpdesk seleksi?")
	if err != nil {
		t.Fatalf("AdminPlayground failed: %v", err)
	}
	if pg.MatchedCustom != 1 || !strings.Contains(pg.Response.Answer, "Helpdesk Diskominfo") {
		t.Fatalf("expected custom knowledge match in playground, got %+v", pg)
	}
}

type stubLexical struct {
	lastQuery string
	hits      []LexicalHit
}

func (s *stubLexical) SearchPublic(_ context.Context, query string, _ int) ([]LexicalHit, error) {
	s.lastQuery = query
	return s.hits, nil
}

func TestMultiTurnHistoryAndHybridRAGContext(t *testing.T) {
	ctx := context.Background()
	var capturedUserPrompt string
	mockOllama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": []map[string]string{
					{"name": "qwen2.5:3b-instruct"},
					{"name": "bge-m3:latest"},
				},
			})
		case "/api/chat":
			var req struct {
				Messages []struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"messages"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			for _, m := range req.Messages {
				if m.Role == "user" {
					capturedUserPrompt = m.Content
				}
			}
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = w.Write([]byte(`{"message":{"content":"Jika kuota penuh, peserta otomatis masuk waiting list."},"done":true}` + "\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockOllama.Close()

	lex := &stubLexical{
		hits: []LexicalHit{
			{
				Title:       "Diskusi Komunitas: Tips Lolos Seleksi Gelombang",
				URL:         "/community/tips-lolos-seleksi",
				ContentType: "community",
				Snippet:     "Pastikan berkas surat tugas diunggah sebelum batas waktu.",
			},
		},
	}

	svc := NewService(
		Config{Enabled: true, ChatModel: "qwen2.5:3b-instruct", EmbedModel: "bge-m3"},
		NewOllamaClient(mockOllama.URL, 0),
		nil,
		stubFacts{},
		lex,
		nil,
	)

	res, err := svc.Ask(ctx, ChatRequest{
		Question: "Kalau kuota penuh?",
		History: []ChatMessage{
			{Role: "user", Content: "Alur pendaftaran pelatihan SPBE (NIP 199001012020121001)?"},
			{Role: "assistant", Content: "Pilih gelombang berstatus Buka dan unggah berkas."},
		},
		ClientKey: "127.0.0.9",
	}, nil)
	if err != nil {
		t.Fatalf("multi-turn Ask failed: %v", err)
	}
	if res.Mode != "llm_rag" || !strings.Contains(res.Answer, "waiting list") {
		t.Fatalf("unexpected multi-turn answer: %+v", res)
	}
	if !strings.Contains(lex.lastQuery, "Alur pendaftaran") {
		t.Fatalf("expected short follow-up retrieval query to include prior user question, got %q", lex.lastQuery)
	}
	if !strings.Contains(capturedUserPrompt, "RIWAYAT PERCAKAPAN SEBELUMNYA") || strings.Contains(capturedUserPrompt, "199001012020121001") {
		t.Fatalf("expected scrubbed history in user prompt, got: %q", capturedUserPrompt)
	}

	// Verify hybrid buildGroundedContext merges vector + unique lexical hits without dropping lexical results
	ctxText := buildGroundedContext(
		nil,
		StructuredContext{},
		[]RetrievedChunk{
			{SourceType: "knowledge", Title: "Panduan SPBE", URL: "/knowledge/panduan-spbe", ChunkText: "Isi panduan semantik."},
		},
		[]LexicalHit{
			{ContentType: "knowledge", Title: "Panduan SPBE", URL: "/knowledge/panduan-spbe", Snippet: "Duplikat URL harus dilewati."},
			{ContentType: "community", Title: "Forum SPBE ASN", URL: "/community/forum-spbe", Snippet: "Jawaban terverifikasi dari komunitas."},
		},
	)
	if !strings.Contains(ctxText, "Panduan SPBE") || !strings.Contains(ctxText, "Forum SPBE ASN") {
		t.Fatalf("expected hybrid context to merge both vector and non-duplicate lexical hits, got:\n%s", ctxText)
	}
	if strings.Contains(ctxText, "Duplikat URL harus dilewati") {
		t.Fatalf("expected duplicate URL lexical hit to be deduplicated, got:\n%s", ctxText)
	}
}
