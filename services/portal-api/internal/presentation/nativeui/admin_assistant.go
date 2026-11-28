package nativeui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type adminAssistantSettingsView struct {
	Enabled            bool    `json:"enabled"`
	AssistantName      string  `json:"assistant_name"`
	GreetingMessage    string  `json:"greeting_message"`
	SystemInstructions string  `json:"system_instructions"`
	ChatModel          string  `json:"chat_model"`
	EmbedModel         string  `json:"embed_model"`
	Temperature        float64 `json:"temperature"`
	MaxTokens          int     `json:"max_tokens"`
	RateLimitPerMin    int     `json:"rate_limit_per_min"`
	UpdatedBy          string  `json:"updated_by"`
	UpdatedAt          string  `json:"updated_at"`
}

type adminAssistantKnowledgeView struct {
	ID              string `json:"id"`
	Topic           string `json:"topic"`
	TriggerKeywords string `json:"trigger_keywords"`
	Content         string `json:"content"`
	ReferenceURL    string `json:"reference_url"`
	Priority        int    `json:"priority"`
	IsActive        bool   `json:"is_active"`
	CreatedBy       string `json:"created_by"`
	UpdatedAt       string `json:"updated_at"`
}

type adminAssistantSourceRow struct {
	SourceType    string `json:"source_type"`
	ChunkCount    int    `json:"chunk_count"`
	EmbeddedCount int    `json:"embedded_count"`
	DocCount      int    `json:"doc_count"`
}

type adminAssistantPullView struct {
	Model     string `json:"model"`
	State     string `json:"state"`
	Message   string `json:"message"`
	UpdatedAt string `json:"updated_at"`
}

type adminAssistantPlaygroundView struct {
	Question       string
	AnswerBlocks   []block
	Mode           string
	Model          string
	Citations      []assistantCitationView
	ContextPreview string
	MatchedCustom  int
	MatchedTrain   int
	MatchedChunks  int
	Error          string
}

type adminAssistantPageData struct {
	Status          assistantStatusView           `json:"status"`
	Settings        adminAssistantSettingsView    `json:"settings"`
	EnvChatModel    string                        `json:"env_chat_model"`
	EnvEmbedModel   string                        `json:"env_embed_model"`
	SourceBreakdown []adminAssistantSourceRow     `json:"source_breakdown"`
	CustomKnowledge []adminAssistantKnowledgeView `json:"custom_knowledge"`
	PullStatus      adminAssistantPullView        `json:"pull_status"`
	Playground      *adminAssistantPlaygroundView `json:"-"`
	Error           string                        `json:"-"`
}

func (s *site) adminAssistantPage(w http.ResponseWriter, r *http.Request) {
	sess, handled := s.requireAdmin(w, r)
	if handled {
		return
	}

	data := &adminAssistantPageData{
		Status: assistantStatusView{
			Enabled:          true,
			ActiveMode:       "structured_fallback",
			ChatModel:        "qwen2.5:3b-instruct",
			EmbedModel:       "bge-m3",
			IndexedDocuments: 45,
			IndexedChunks:    95,
		},
		Settings: adminAssistantSettingsView{
			Enabled:         true,
			AssistantName:   "Asisten Belajar AI",
			GreetingMessage: "Halo! Saya Asisten Belajar AI Teman Belajar. Tanyakan syarat pendaftaran, prasyarat berjenjang, kuota gelombang, bobot JP ASN, hingga ringkasan materi pembelajaran.",
			Temperature:     0.2,
			MaxTokens:       420,
			RateLimitPerMin: 20,
		},
		EnvChatModel:  "qwen2.5:3b-instruct",
		EnvEmbedModel: "bge-m3",
		PullStatus:    adminAssistantPullView{State: "idle"},
	}

	if s.api != "" && sess != nil {
		var ov adminAssistantPageData
		if code, msg, err := s.fetchAuth(r.Context(), sess, http.MethodGet, "/api/v1/admin/assistant/overview", nil, &ov); err != nil || code != http.StatusOK {
			data.Error = fallbackMsg(msg, "Ringkasan Studio AI belum dapat dimuat.")
		} else {
			data = &ov
		}
	} else {
		data.SourceBreakdown = []adminAssistantSourceRow{
			{SourceType: "training_program", DocCount: 6, ChunkCount: 27, EmbeddedCount: 27},
			{SourceType: "knowledge", DocCount: 10, ChunkCount: 18, EmbeddedCount: 18},
			{SourceType: "faq", DocCount: 14, ChunkCount: 22, EmbeddedCount: 22},
			{SourceType: "custom_ai_knowledge", DocCount: 2, ChunkCount: 2, EmbeddedCount: 2},
		}
		data.CustomKnowledge = []adminAssistantKnowledgeView{
			{
				ID:              "7d100000-0000-4000-8000-000000000001",
				Topic:           "Aturan Target 20 Jam Pelajaran (JP) Tahunan ASN",
				TriggerKeywords: "jp, jam pelajaran, 20 jp, target asn",
				Content:         "Setiap ASN (PNS 20 JP/tahun, PPPK 24 JP/tahun) dapat memantau akumulasi JP melalui menu Profil -> Rekap JP Saya.",
				ReferenceURL:    "/profile/jp",
				Priority:        20,
				IsActive:        true,
				CreatedBy:       "system",
			},
		}
	}

	if testQ := strings.TrimSpace(r.URL.Query().Get("test_q")); testQ != "" {
		pg := &adminAssistantPlaygroundView{Question: testQ}
		if s.api == "" || sess == nil {
			ans, cits := exampleAssistantReply(testQ)
			pg.AnswerBlocks = articleBlocks(ans)
			pg.Mode = "structured_fallback"
			pg.Model = "preview-hybrid"
			pg.Citations = cits
			pg.MatchedCustom = 1
			pg.MatchedTrain = 1
			pg.MatchedChunks = 2
			pg.ContextPreview = "[PENGETAHUAN & KEBIJAKAN PRIORITAS INSTANSI]\n- Aturan Target 20 JP Tahunan ASN (/profile/jp)\n[DATA PELATIHAN REAL-TIME]\n- Manajemen Pengetahuan Instansi Pemerintah (Buka · 12 JP)"
		} else {
			var res struct {
				Response struct {
					Answer    string                  `json:"answer"`
					Mode      string                  `json:"mode"`
					Model     string                  `json:"model"`
					Citations []assistantCitationView `json:"citations"`
				} `json:"response"`
				ContextPreview string `json:"context_preview"`
				MatchedCustom  int    `json:"matched_custom"`
				MatchedTrain   int    `json:"matched_trainings"`
				MatchedChunks  int    `json:"matched_chunks"`
			}
			payloadBytes, _ := json.Marshal(map[string]string{"question": testQ})
			pgReq, reqErr := http.NewRequestWithContext(r.Context(), http.MethodPost, s.api+"/api/v1/admin/assistant/playground", bytes.NewReader(payloadBytes))
			if reqErr != nil {
				pg.Error = "Permintaan uji coba Playground tidak dapat dibuat."
			} else {
				pgReq.Header.Set("Authorization", "Bearer "+sess.AccessToken)
				pgReq.Header.Set("Accept", "application/json")
				pgReq.Header.Set("Content-Type", "application/json")
				pgClient := &http.Client{Timeout: 90 * time.Second}
				pgResp, doErr := pgClient.Do(pgReq)
				if doErr != nil {
					pg.Error = "Asisten AI sedang memproses atau belum dapat dijangkau. Silakan coba lagi."
				} else {
					defer pgResp.Body.Close()
					if pgResp.StatusCode != http.StatusOK {
						pg.Error = fmt.Sprintf("Uji coba pertanyaan gagal dijalankan (HTTP %d).", pgResp.StatusCode)
					} else if decErr := json.NewDecoder(io.LimitReader(pgResp.Body, 1024*1024)).Decode(&res); decErr != nil {
						pg.Error = "Format respons uji coba tidak valid."
					} else {
						pg.AnswerBlocks = articleBlocks(res.Response.Answer)
						pg.Mode = res.Response.Mode
						pg.Model = res.Response.Model
						pg.Citations = res.Response.Citations
						pg.ContextPreview = res.ContextPreview
						pg.MatchedCustom = res.MatchedCustom
						pg.MatchedTrain = res.MatchedTrain
						pg.MatchedChunks = res.MatchedChunks
					}
				}
			}
		}
		data.Playground = pg
	}

	s.render(w, http.StatusOK, "admin_assistant", page{
		Title:          "Studio & Pembekalan AI",
		Description:    "Kelola konfigurasi perilaku Asisten Belajar AI, pengetahuan prioritas instansi, model CPU-Only Ollama, indeks pgvector, serta uji coba RAG.",
		Active:         "ai-assistant",
		IsAdmin:        true,
		Example:        s.api == "",
		AdminAssistant: data,
	})
}

func (s *site) adminAssistantSaveSettings(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	temp, _ := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(r.PostFormValue("temperature")), ",", "."), 64)
	maxTok, _ := strconv.Atoi(strings.TrimSpace(r.PostFormValue("max_tokens")))
	rl, _ := strconv.Atoi(strings.TrimSpace(r.PostFormValue("rate_limit_per_min")))
	payload := map[string]any{
		"enabled":             r.PostFormValue("enabled") == "true",
		"assistant_name":      strings.TrimSpace(r.PostFormValue("assistant_name")),
		"greeting_message":    strings.TrimSpace(r.PostFormValue("greeting_message")),
		"system_instructions": strings.TrimSpace(r.PostFormValue("system_instructions")),
		"chat_model":          strings.TrimSpace(r.PostFormValue("chat_model")),
		"embed_model":         strings.TrimSpace(r.PostFormValue("embed_model")),
		"temperature":         temp,
		"max_tokens":          maxTok,
		"rate_limit_per_min":  rl,
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPut, "/api/v1/admin/assistant/settings", payload, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan konfigurasi Asisten AI."))
	} else {
		s.setFlash(w, "success", "Konfigurasi Asisten Belajar AI berhasil diperbarui tanpa restart dan cache disegarkan.")
	}
	http.Redirect(w, r, "/admin/ai-assistant", http.StatusSeeOther)
}

func (s *site) adminAssistantKnowledgeSave(isUpdate bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.requireAdminMutation(w, r)
		if !ok {
			return
		}
		prio, _ := strconv.Atoi(strings.TrimSpace(r.PostFormValue("priority")))
		if prio < 1 || prio > 100 {
			prio = 10
		}
		payload := map[string]any{
			"topic":            strings.TrimSpace(r.PostFormValue("topic")),
			"trigger_keywords": strings.TrimSpace(r.PostFormValue("trigger_keywords")),
			"content":          strings.TrimSpace(r.PostFormValue("content")),
			"reference_url":    strings.TrimSpace(r.PostFormValue("reference_url")),
			"priority":         prio,
			"is_active":        r.PostFormValue("is_active") == "true",
		}
		method := http.MethodPost
		apiPath := "/api/v1/admin/assistant/knowledge"
		if isUpdate {
			method = http.MethodPatch
			apiPath = "/api/v1/admin/assistant/knowledge/" + url.PathEscape(r.PathValue("id"))
		}
		if _, msg, err := s.fetchAuth(r.Context(), sess, method, apiPath, payload, nil); err != nil {
			s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyimpan entri pengetahuan AI."))
		} else {
			s.setFlash(w, "success", "Pengetahuan khusus AI berhasil disimpan dan langsung disinkronkan ke ai-db (pgvector).")
		}
		http.Redirect(w, r, "/admin/ai-assistant", http.StatusSeeOther)
	}
}

func (s *site) adminAssistantKnowledgeDelete(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodDelete, "/api/v1/admin/assistant/knowledge/"+url.PathEscape(id), nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menghapus entri pengetahuan AI."))
	} else {
		s.setFlash(w, "success", "Entri pengetahuan khusus AI dihapus dari database dan indeks vektor.")
	}
	http.Redirect(w, r, "/admin/ai-assistant", http.StatusSeeOther)
}

func (s *site) adminAssistantPullModel(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	model := strings.TrimSpace(r.PostFormValue("custom_model"))
	if model == "" {
		model = strings.TrimSpace(r.PostFormValue("model"))
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/assistant/pull-model", map[string]string{"model": model}, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal memulai unduh model Ollama."))
	} else {
		s.setFlash(w, "success", fmt.Sprintf("Proses unduh model '%s' dimulai di latar belakang pada kontainer Ollama. Muat ulang halaman ini secara berkala untuk memantau kesiapan.", model))
	}
	http.Redirect(w, r, "/admin/ai-assistant", http.StatusSeeOther)
}

func (s *site) adminAssistantClearCache(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.requireAdminMutation(w, r)
	if !ok {
		return
	}
	if _, msg, err := s.fetchAuth(r.Context(), sess, http.MethodPost, "/api/v1/admin/assistant/clear-cache", nil, nil); err != nil {
		s.setFlash(w, "error", fallbackMsg(msg, "Gagal menyegarkan cache jawaban AI."))
	} else {
		s.setFlash(w, "success", "Cache jawaban Asisten Belajar AI berhasil disegarkan.")
	}
	http.Redirect(w, r, "/admin/ai-assistant", http.StatusSeeOther)
}
