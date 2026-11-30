package nativeui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type assistantCitationView struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	Snippet     string `json:"snippet"`
}

type assistantStatusView struct {
	Enabled          bool     `json:"enabled"`
	ActiveMode       string   `json:"active_mode"`
	AssistantName    string   `json:"assistant_name"`
	GreetingMessage  string   `json:"greeting_message"`
	ChatModel        string   `json:"chat_model"`
	EmbedModel       string   `json:"embed_model"`
	OllamaReachable  bool     `json:"ollama_reachable"`
	ChatModelReady   bool     `json:"chat_model_ready"`
	EmbedModelReady  bool     `json:"embed_model_ready"`
	InstalledModels  []string `json:"installed_models"`
	IndexedChunks    int      `json:"indexed_chunks"`
	EmbeddedChunks   int      `json:"embedded_chunks"`
	IndexedDocuments int      `json:"indexed_documents"`
}

type assistantPageData struct {
	Question     string
	AnswerBlocks []block
	ModeLabel    string
	ModelName    string
	Citations    []assistantCitationView
	Status       assistantStatusView
	Error        string
}

func exampleAssistantReply(question string) (string, []assistantCitationView) {
	answer := fmt.Sprintf("Berikut rangkuman resmi Teman Belajar untuk pertanyaan **%s**:\n\n"+
		"- **Manajemen Pengetahuan Instansi Pemerintah** (Pendaftaran Buka · 12 JP · Online & Offline): Terbuka bagi ASN aktif & pengelola SPBE. Mencakup kurikulum terstruktur dan didampingi mentor berpengalaman.\n"+
		"- **Perjalanan Kompetensi ASN Pemerintah Digital (Learning Journey)**: Menggabungkan beberapa Learning Path secara berjenjang; peserta wajib menyelesaikan tahapan sebelumnya agar tidak muncul peringatan *Belum Memenuhi Syarat*.\n\n"+
		"Klik sumber referensi resmi di bawah untuk melihat jadwal gelombang, syarat berkas, dan silabus lengkap.", strings.TrimSpace(question))
	citations := []assistantCitationView{
		{
			Title:       "Manajemen Pengetahuan Instansi Pemerintah",
			URL:         "/training-programs/manajemen-pengetahuan-instansi",
			ContentType: "training_program",
			Snippet:     "Pendaftaran Buka · 12 JP · Akademi Pemerintahan Digital (SPBE)",
		},
		{
			Title:       "Perjalanan Kompetensi ASN Pemerintah Digital",
			URL:         "/learning-journeys/perjalanan-kompetensi-pemerintah-digital",
			ContentType: "learning_journey",
			Snippet:     "Rangkaian Learning Path berjenjang tata kelola & keamanan informasi.",
		},
		{
			Title:       "Katalog Pembelajaran Lengkap",
			URL:         "/catalog",
			ContentType: "catalog",
			Snippet:     "Telusuri pelatihan penuh, microlearning, webinar, dan jalur belajar.",
		},
	}
	return answer, citations
}

func (s *site) publicAssistantPage(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	data := &assistantPageData{
		Question:  q,
		ModeLabel: "Asisten Pencarian & RAG Lokal",
		ModelName: "qwen2.5:3b-instruct + bge-m3",
	}

	if s.api != "" {
		_, _, _ = s.fetch(r.Context(), "/api/v1/assistant/status", &data.Status)
		if data.Status.ChatModel != "" {
			data.ModelName = data.Status.ChatModel + " + " + data.Status.EmbedModel
		}
		if data.Status.ActiveMode == "llm_rag" {
			data.ModeLabel = "RAG Lokal Aktif (" + data.Status.ChatModel + ")"
		} else {
			data.ModeLabel = "Mode Pencarian Terstruktur & Fakta Real-Time"
		}
	}

	if q != "" {
		if len([]rune(q)) < 2 || len([]rune(q)) > 600 {
			data.Error = "Pertanyaan harus berisi antara 2 hingga 600 karakter."
		} else if s.api == "" {
			ans, cits := exampleAssistantReply(q)
			data.AnswerBlocks = articleBlocks(ans)
			data.Citations = cits
		} else {
			payload, _ := json.Marshal(map[string]any{"question": q, "stream": false})
			reqCtx := r.Context()
			req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, s.api+"/api/v1/assistant/chat", bytes.NewReader(payload))
			if err == nil {
				req.Header.Set("Content-Type", "application/json")
				aiClient := &http.Client{Timeout: 80 * time.Second}
				resp, doErr := aiClient.Do(req)
				if doErr == nil {
					defer resp.Body.Close()
					if resp.StatusCode == http.StatusOK {
						var chatRes struct {
							Answer    string                  `json:"answer"`
							Mode      string                  `json:"mode"`
							Model     string                  `json:"model"`
							Citations []assistantCitationView `json:"citations"`
						}
						if json.NewDecoder(io.LimitReader(resp.Body, 512*1024)).Decode(&chatRes) == nil {
							data.AnswerBlocks = articleBlocks(chatRes.Answer)
							data.Citations = chatRes.Citations
							if chatRes.Mode == "llm_rag" {
								data.ModeLabel = "RAG Lokal (" + chatRes.Model + ")"
							} else {
								data.ModeLabel = "Pencarian Terstruktur Real-Time"
							}
						}
					} else {
						data.Error = "Asisten Belajar sedang memproses antrean. Silakan coba beberapa saat lagi."
					}
				} else {
					data.Error = "Layanan Asisten Belajar belum dapat dihubungi."
				}
			}
		}
	}

	s.render(w, http.StatusOK, "assistant", page{
		Title:       "Asisten Belajar AI",
		Description: "Tanyakan syarat pendaftaran, prasyarat berjenjang, kuota gelombang, bobot JP ASN, hingga ringkasan materi pembelajaran.",
		Active:      "catalog",
		Example:     s.api == "",
		Assistant:   data,
	})
}

func splitParagraphs(raw string) []string {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func (rw *renderResponseWriter) Flush() {
	if fl, ok := rw.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

func (rw *renderResponseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

func (s *site) publicAssistantStatusAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if s.api == "" {
		_ = json.NewEncoder(w).Encode(assistantStatusView{
			Enabled:          true,
			ActiveMode:       "structured_fallback",
			ChatModel:        "qwen2.5:3b-instruct",
			EmbedModel:       "bge-m3",
			IndexedDocuments: 12,
			IndexedChunks:    28,
		})
		return
	}
	var st assistantStatusView
	if code, _, err := s.fetch(r.Context(), "/api/v1/assistant/status", &st); err != nil || code != http.StatusOK {
		_ = json.NewEncoder(w).Encode(assistantStatusView{
			Enabled:    true,
			ActiveMode: "structured_fallback",
			ChatModel:  "qwen2.5:3b-instruct",
			EmbedModel: "bge-m3",
		})
		return
	}
	_ = json.NewEncoder(w).Encode(st)
}

func (s *site) publicAssistantChatAPI(w http.ResponseWriter, r *http.Request) {
	var reqBody struct {
		Question string `json:"question"`
		Stream   bool   `json:"stream"`
		History  []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"history,omitempty"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&reqBody); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"detail":"Format pertanyaan tidak valid."}`))
		return
	}
	q := strings.TrimSpace(reqBody.Question)
	if len([]rune(q)) < 2 || len([]rune(q)) > 600 {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"detail":"Pertanyaan harus berisi 2 hingga 600 karakter."}`))
		return
	}

	if s.api == "" {
		ans, cits := exampleAssistantReply(q)
		resObj := map[string]any{
			"answer":         ans,
			"mode":           "structured_fallback",
			"model":          "preview-hybrid",
			"cached":         false,
			"pii_redactions": 0,
			"citations":      cits,
		}
		if reqBody.Stream {
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache, no-store")
			deltaBytes, _ := json.Marshal(map[string]string{"text": ans})
			doneBytes, _ := json.Marshal(resObj)
			_, _ = fmt.Fprintf(w, "event: delta\ndata: %s\n\nevent: done\ndata: %s\n\n", deltaBytes, doneBytes)
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(resObj)
		return
	}

	upstreamPayload, _ := json.Marshal(reqBody)
	upReq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.api+"/api/v1/assistant/chat", bytes.NewReader(upstreamPayload))
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	upReq.Header.Set("Content-Type", "application/json")
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		upReq.Header.Set("X-Forwarded-For", xff)
	}

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Now().Add(115 * time.Second))

	streamClient := &http.Client{Timeout: 105 * time.Second}
	upResp, err := streamClient.Do(upReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"detail":"Layanan Asisten Belajar sedang sibuk."}`))
		return
	}
	defer upResp.Body.Close()

	ct := upResp.Header.Get("Content-Type")
	if ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.WriteHeader(upResp.StatusCode)

	flusher, canFlush := w.(http.Flusher)
	buf := make([]byte, 2048)
	for {
		n, readErr := upResp.Body.Read(buf)
		if n > 0 {
			if _, wErr := w.Write(buf[:n]); wErr != nil {
				return
			}
			if canFlush {
				flusher.Flush()
			}
		}
		if readErr != nil {
			return
		}
	}
}
