package assistant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

var (
	ErrValidation  = errors.New("pertanyaan harus berisi 2 hingga 600 karakter")
	ErrRateLimited = errors.New("terlalu banyak permintaan ke asisten AI; silakan tunggu sebentar")
	reMDImage      = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	reMDLink       = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	reModelName    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]{1,79}$`)
)

type Config struct {
	Enabled    bool
	ChatModel  string
	EmbedModel string
}

type Citation struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	Snippet     string `json:"snippet,omitempty"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Question  string        `json:"question"`
	History   []ChatMessage `json:"history,omitempty"`
	ClientKey string        `json:"-"`
}

type ChatResponse struct {
	Answer        string     `json:"answer"`
	Mode          string     `json:"mode"`
	Model         string     `json:"model"`
	Cached        bool       `json:"cached"`
	PIIRedactions int        `json:"pii_redactions"`
	Citations     []Citation `json:"citations"`
}

type AssistantStatus struct {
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

type LexicalHit struct {
	Title       string
	Snippet     string
	URL         string
	ContentType string
}

type LexicalSearcher interface {
	SearchPublic(ctx context.Context, query string, limit int) ([]LexicalHit, error)
}

type ResponseCache interface {
	GetString(ctx context.Context, key string) (string, bool)
	SetString(ctx context.Context, key, val string, ttl time.Duration)
}

type Service struct {
	cfg        Config
	ollama     *OllamaClient
	vectors    VectorStore
	facts      FactsProvider
	lexical    LexicalSearcher
	cache      ResponseCache
	adminRepo  AdminRepository
	cacheEpoch int64
	rlMu       sync.Mutex
	rlWindow   map[string][]time.Time
	pullMu     sync.Mutex
	pullStatus PullJobStatus
}

func NewService(cfg Config, ollama *OllamaClient, vectors VectorStore, facts FactsProvider, lexical LexicalSearcher, cache ResponseCache) *Service {
	if strings.TrimSpace(cfg.ChatModel) == "" {
		cfg.ChatModel = "qwen2.5:3b-instruct"
	}
	if strings.TrimSpace(cfg.EmbedModel) == "" {
		cfg.EmbedModel = "bge-m3"
	}
	return &Service{
		cfg:        cfg,
		ollama:     ollama,
		vectors:    vectors,
		facts:      facts,
		lexical:    lexical,
		cache:      cache,
		cacheEpoch: 1,
		rlWindow:   make(map[string][]time.Time),
		pullStatus: PullJobStatus{State: "idle"},
	}
}

func (s *Service) SetAdminRepository(repo AdminRepository) {
	s.adminRepo = repo
}

func (s *Service) effectiveSettings(ctx context.Context) Settings {
	base := Settings{
		Enabled:         s.cfg.Enabled,
		AssistantName:   "Asisten Belajar AI",
		GreetingMessage: "Halo! Saya Asisten Belajar AI Teman Belajar. Tanyakan syarat pendaftaran, prasyarat berjenjang, kuota gelombang, bobot JP ASN, hingga ringkasan materi pembelajaran.",
		ChatModel:       s.cfg.ChatModel,
		EmbedModel:      s.cfg.EmbedModel,
		Temperature:     0.2,
		MaxTokens:       420,
		RateLimitPerMin: 20,
	}
	if s.adminRepo == nil {
		return base
	}
	stored, err := s.adminRepo.GetSettings(ctx)
	if err != nil || stored == nil {
		return base
	}
	base.Enabled = stored.Enabled
	if strings.TrimSpace(stored.AssistantName) != "" {
		base.AssistantName = strings.TrimSpace(stored.AssistantName)
	}
	if strings.TrimSpace(stored.GreetingMessage) != "" {
		base.GreetingMessage = strings.TrimSpace(stored.GreetingMessage)
	}
	base.SystemInstructions = strings.TrimSpace(stored.SystemInstructions)
	if strings.TrimSpace(stored.ChatModel) != "" {
		base.ChatModel = strings.TrimSpace(stored.ChatModel)
	}
	if strings.TrimSpace(stored.EmbedModel) != "" {
		base.EmbedModel = strings.TrimSpace(stored.EmbedModel)
	}
	if stored.Temperature >= 0 && stored.Temperature <= 1 {
		base.Temperature = stored.Temperature
	}
	if stored.MaxTokens >= 100 && stored.MaxTokens <= 1200 {
		base.MaxTokens = stored.MaxTokens
	}
	if stored.RateLimitPerMin >= 5 && stored.RateLimitPerMin <= 120 {
		base.RateLimitPerMin = stored.RateLimitPerMin
	}
	base.UpdatedBy = stored.UpdatedBy
	base.UpdatedAt = stored.UpdatedAt
	return base
}

func (s *Service) checkRateLimit(clientKey string, limit int) bool {
	if clientKey == "" {
		clientKey = "anon"
	}
	if limit < 5 {
		limit = 20
	}
	now := time.Now()
	cutoff := now.Add(-1 * time.Minute)
	s.rlMu.Lock()
	defer s.rlMu.Unlock()

	prev := s.rlWindow[clientKey]
	kept := prev[:0]
	for _, t := range prev {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		s.rlWindow[clientKey] = kept
		return false
	}
	s.rlWindow[clientKey] = append(kept, now)
	return true
}

func (s *Service) Status(ctx context.Context) AssistantStatus {
	eff := s.effectiveSettings(ctx)
	st := AssistantStatus{
		Enabled:         eff.Enabled,
		ActiveMode:      "structured_fallback",
		AssistantName:   eff.AssistantName,
		GreetingMessage: eff.GreetingMessage,
		ChatModel:       eff.ChatModel,
		EmbedModel:      eff.EmbedModel,
	}
	if s.ollama != nil {
		mh := s.ollama.InspectModels(ctx, eff.ChatModel, eff.EmbedModel)
		st.OllamaReachable = mh.Reachable
		st.ChatModelReady = mh.ChatModelReady
		st.EmbedModelReady = mh.EmbedModelReady
		st.InstalledModels = mh.InstalledModels
	}
	if s.vectors != nil {
		if vs, err := s.vectors.Stats(ctx); err == nil {
			st.IndexedChunks = vs.TotalChunks
			st.EmbeddedChunks = vs.EmbeddedChunks
			st.IndexedDocuments = vs.TotalDocuments
		}
	}
	if eff.Enabled && st.OllamaReachable && st.ChatModelReady {
		st.ActiveMode = "llm_rag"
	}
	return st
}

func (s *Service) AdminOverview(ctx context.Context) (AdminOverview, error) {
	eff := s.effectiveSettings(ctx)
	st := s.Status(ctx)
	var breakdown []SourceBreakdown
	if s.vectors != nil {
		breakdown, _ = s.vectors.SourceStats(ctx)
	}
	var custom []CustomKnowledgeItem
	if s.adminRepo != nil {
		custom, _ = s.adminRepo.ListCustomKnowledge(ctx, false)
	}
	s.pullMu.Lock()
	pullSt := s.pullStatus
	s.pullMu.Unlock()

	return AdminOverview{
		Status:          st,
		Settings:        eff,
		EnvChatModel:    s.cfg.ChatModel,
		EnvEmbedModel:   s.cfg.EmbedModel,
		SourceBreakdown: breakdown,
		CustomKnowledge: custom,
		PullStatus:      pullSt,
	}, nil
}

func (s *Service) SaveSettings(ctx context.Context, in Settings, actor string) (Settings, error) {
	if s.adminRepo == nil {
		return Settings{}, errors.New("admin repository unavailable")
	}
	in.AssistantName = strings.TrimSpace(in.AssistantName)
	in.GreetingMessage = strings.TrimSpace(in.GreetingMessage)
	in.SystemInstructions = strings.TrimSpace(in.SystemInstructions)
	in.ChatModel = strings.TrimSpace(in.ChatModel)
	in.EmbedModel = strings.TrimSpace(in.EmbedModel)

	if in.AssistantName == "" || utf8.RuneCountInString(in.AssistantName) > 80 {
		return Settings{}, errors.New("nama asisten wajib diisi (maks 80 karakter)")
	}
	if in.GreetingMessage == "" || utf8.RuneCountInString(in.GreetingMessage) > 400 {
		return Settings{}, errors.New("pesan sapaan wajib diisi (maks 400 karakter)")
	}
	if utf8.RuneCountInString(in.SystemInstructions) > 2000 {
		return Settings{}, errors.New("instruksi sistem maksimal 2000 karakter")
	}
	if in.ChatModel != "" && !reModelName.MatchString(in.ChatModel) {
		return Settings{}, errors.New("format nama model chat tidak valid")
	}
	if in.EmbedModel != "" && !reModelName.MatchString(in.EmbedModel) {
		return Settings{}, errors.New("format nama model embedding tidak valid")
	}
	if in.Temperature < 0 || in.Temperature > 1 {
		return Settings{}, errors.New("temperatur harus antara 0,0 hingga 1,0")
	}
	if in.MaxTokens < 100 || in.MaxTokens > 1200 {
		return Settings{}, errors.New("batas panjang jawaban (max_tokens) harus antara 100 hingga 1200")
	}
	if in.RateLimitPerMin < 5 || in.RateLimitPerMin > 120 {
		return Settings{}, errors.New("batas rate-limit per menit harus antara 5 hingga 120")
	}

	saved, err := s.adminRepo.SaveSettings(ctx, in, actor)
	if err != nil {
		return Settings{}, err
	}
	s.ClearCache(ctx)
	return saved, nil
}

func (s *Service) validateCustomKnowledge(in *CustomKnowledgeItem) error {
	in.Topic = strings.TrimSpace(in.Topic)
	in.TriggerKeywords = strings.TrimSpace(in.TriggerKeywords)
	in.Content = strings.TrimSpace(in.Content)
	in.ReferenceURL = strings.TrimSpace(in.ReferenceURL)
	if utf8.RuneCountInString(in.Topic) < 3 || utf8.RuneCountInString(in.Topic) > 160 {
		return errors.New("judul topik pengetahuan AI harus 3–160 karakter")
	}
	if utf8.RuneCountInString(in.Content) < 10 || utf8.RuneCountInString(in.Content) > 4000 {
		return errors.New("isi jawaban/pengetahuan AI harus 10–4000 karakter")
	}
	if utf8.RuneCountInString(in.TriggerKeywords) > 400 {
		return errors.New("kata kunci pemicu maksimal 400 karakter")
	}
	if !validateReferenceURL(in.ReferenceURL) {
		return errors.New("tautan rujukan harus diawali '/' atau 'http(s)://'")
	}
	if in.Priority < 1 || in.Priority > 100 {
		in.Priority = 10
	}
	return nil
}

func (s *Service) CreateCustomKnowledge(ctx context.Context, in CustomKnowledgeItem, actor string) (CustomKnowledgeItem, error) {
	if s.adminRepo == nil {
		return CustomKnowledgeItem{}, errors.New("admin repository unavailable")
	}
	if err := s.validateCustomKnowledge(&in); err != nil {
		return CustomKnowledgeItem{}, err
	}
	created, err := s.adminRepo.CreateCustomKnowledge(ctx, in, actor)
	if err != nil {
		return CustomKnowledgeItem{}, err
	}
	s.ClearCache(ctx)
	go s.SyncCustomKnowledgeToVectorStore(context.WithoutCancel(ctx))
	return created, nil
}

func (s *Service) UpdateCustomKnowledge(ctx context.Context, id string, in CustomKnowledgeItem, actor string) (CustomKnowledgeItem, error) {
	if s.adminRepo == nil {
		return CustomKnowledgeItem{}, errors.New("admin repository unavailable")
	}
	if err := s.validateCustomKnowledge(&in); err != nil {
		return CustomKnowledgeItem{}, err
	}
	updated, err := s.adminRepo.UpdateCustomKnowledge(ctx, id, in, actor)
	if err != nil {
		return CustomKnowledgeItem{}, err
	}
	s.ClearCache(ctx)
	go s.SyncCustomKnowledgeToVectorStore(context.WithoutCancel(ctx))
	return updated, nil
}

func (s *Service) DeleteCustomKnowledge(ctx context.Context, id string) error {
	if s.adminRepo == nil {
		return errors.New("admin repository unavailable")
	}
	if err := s.adminRepo.DeleteCustomKnowledge(ctx, id); err != nil {
		return err
	}
	s.ClearCache(ctx)
	go s.SyncCustomKnowledgeToVectorStore(context.WithoutCancel(ctx))
	return nil
}

func (s *Service) SyncCustomKnowledgeToVectorStore(ctx context.Context) {
	if s.adminRepo == nil || s.vectors == nil {
		return
	}
	syncCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	items, err := s.adminRepo.ListCustomKnowledge(syncCtx, true)
	if err != nil {
		return
	}
	var chunks []Chunk
	for _, it := range items {
		ref := it.ReferenceURL
		if ref == "" {
			ref = "/assistant"
		}
		var tags []string
		for _, kw := range strings.Split(it.TriggerKeywords, ",") {
			if t := strings.TrimSpace(kw); t != "" {
				tags = append(tags, t)
			}
		}
		chunks = append(chunks, BuildChunks("custom_ai_"+it.ID, "custom_ai_knowledge", it.Topic, it.TriggerKeywords, it.Content, ref, tags)...)
	}

	eff := s.effectiveSettings(syncCtx)
	var embedFn func(context.Context, []string) ([][]float32, error)
	if s.ollama != nil && eff.EmbedModel != "" {
		mh := s.ollama.InspectModels(syncCtx, "", eff.EmbedModel)
		if mh.EmbedModelReady {
			embedFn = func(eCtx context.Context, texts []string) ([][]float32, error) {
				return s.ollama.Embed(eCtx, eff.EmbedModel, texts)
			}
		}
	}
	_, _ = s.vectors.UpsertSourceChunks(syncCtx, "custom_ai_knowledge", chunks, eff.EmbedModel, embedFn)
}

func (s *Service) StartPullModel(model string) (PullJobStatus, error) {
	model = strings.TrimSpace(model)
	if !reModelName.MatchString(model) {
		return PullJobStatus{}, errors.New("nama tag model Ollama tidak valid (contoh: qwen2.5:3b-instruct atau bge-m3)")
	}
	if s.ollama == nil || !s.ollama.Configured() {
		return PullJobStatus{}, errors.New("layanan Ollama tidak terkonfigurasi")
	}

	s.pullMu.Lock()
	if s.pullStatus.State == "pulling" {
		st := s.pullStatus
		s.pullMu.Unlock()
		return st, errors.New("sedang mengunduh model " + st.Model + "; tunggu hingga selesai")
	}
	s.pullStatus = PullJobStatus{
		Model:     model,
		State:     "pulling",
		Message:   "Mengunduh model " + model + " ke kontainer Ollama di latar belakang…",
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	st := s.pullStatus
	s.pullMu.Unlock()

	go func(target string) {
		err := s.ollama.PullModel(context.Background(), target)
		s.pullMu.Lock()
		defer s.pullMu.Unlock()
		if err != nil {
			s.pullStatus = PullJobStatus{
				Model:     target,
				State:     "failed",
				Message:   "Gagal mengunduh model " + target + ": " + err.Error(),
				UpdatedAt: time.Now().UTC().Format(time.RFC3339),
			}
			return
		}
		s.pullStatus = PullJobStatus{
			Model:     target,
			State:     "succeeded",
			Message:   "Model " + target + " berhasil diunduh dan siap digunakan.",
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		s.ClearCache(context.Background())
		go s.SyncCustomKnowledgeToVectorStore(context.Background())
	}(model)

	return st, nil
}

func (s *Service) ClearCache(_ context.Context) int64 {
	return atomic.AddInt64(&s.cacheEpoch, 1)
}

func (s *Service) matchCustomKnowledge(ctx context.Context, query string) []CustomKnowledgeItem {
	if s.adminRepo == nil {
		return nil
	}
	items, err := s.adminRepo.ListCustomKnowledge(ctx, true)
	if err != nil || len(items) == 0 {
		return nil
	}
	qLower := strings.ToLower(query)
	kws := extractKeywords(query)

	type scored struct {
		item  CustomKnowledgeItem
		score int
	}
	var hits []scored
	for _, it := range items {
		sc := 0
		topicLow := strings.ToLower(it.Topic)
		contentLow := strings.ToLower(it.Content)
		for _, trig := range strings.Split(it.TriggerKeywords, ",") {
			t := strings.TrimSpace(strings.ToLower(trig))
			if len(t) >= 2 && strings.Contains(qLower, t) {
				sc += 4
			}
		}
		for _, kw := range kws {
			if strings.Contains(topicLow, kw) {
				sc += 3
			}
			if strings.Contains(contentLow, kw) {
				sc += 1
			}
		}
		if sc > 0 {
			hits = append(hits, scored{item: it, score: sc*10 + it.Priority})
		}
	}
	// Simple top-3 selection sort
	for i := 0; i < len(hits); i++ {
		best := i
		for j := i + 1; j < len(hits); j++ {
			if hits[j].score > hits[best].score {
				best = j
			}
		}
		hits[i], hits[best] = hits[best], hits[i]
	}
	limit := 3
	if len(hits) < limit {
		limit = len(hits)
	}
	out := make([]CustomKnowledgeItem, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, hits[i].item)
	}
	return out
}

func (s *Service) AdminPlayground(ctx context.Context, question string) (PlaygroundResult, error) {
	rawQ := strings.TrimSpace(question)
	if utf8.RuneCountInString(rawQ) < 2 || utf8.RuneCountInString(rawQ) > 600 {
		return PlaygroundResult{}, ErrValidation
	}
	cleanQ, _ := ScrubPII(rawQ)
	eff := s.effectiveSettings(ctx)

	retCtx, retCancel := context.WithTimeout(ctx, 6*time.Second)
	customHits, factsData, lexHits, vecHits, _ := s.retrieveAll(retCtx, eff, cleanQ)
	retCancel()

	contextPreview := buildGroundedContext(customHits, factsData, vecHits, lexHits)
	resp, err := s.Ask(ctx, ChatRequest{Question: rawQ, ClientKey: "admin-playground"}, nil)
	if err != nil {
		return PlaygroundResult{}, err
	}
	return PlaygroundResult{
		Question:       rawQ,
		Response:       *resp,
		ContextPreview: contextPreview,
		MatchedCustom:  len(customHits),
		MatchedTrain:   len(factsData.Trainings),
		MatchedChunks:  len(vecHits),
	}, nil
}

func (s *Service) retrieveAll(ctx context.Context, eff Settings, cleanQ string) ([]CustomKnowledgeItem, StructuredContext, []LexicalHit, []RetrievedChunk, ModelHealth) {
	var (
		customHits []CustomKnowledgeItem
		factsData  StructuredContext
		lexHits    []LexicalHit
		vecHits    []RetrievedChunk
		mh         ModelHealth
		wg         sync.WaitGroup
	)
	if s.ollama != nil && eff.Enabled {
		mh = s.ollama.InspectModels(ctx, eff.ChatModel, eff.EmbedModel)
	}
	wg.Add(4)
	go func() {
		defer wg.Done()
		customHits = s.matchCustomKnowledge(ctx, cleanQ)
	}()
	go func() {
		defer wg.Done()
		if s.facts != nil {
			factsData, _ = s.facts.FetchRelevantFacts(ctx, cleanQ)
		}
	}()
	go func() {
		defer wg.Done()
		if s.lexical != nil {
			lexHits, _ = s.lexical.SearchPublic(ctx, cleanQ, 5)
		}
	}()
	go func() {
		defer wg.Done()
		if s.vectors != nil {
			var qVec []float32
			if mh.EmbedModelReady && s.ollama != nil {
				if embs, err := s.ollama.Embed(ctx, eff.EmbedModel, []string{cleanQ}); err == nil && len(embs) == 1 {
					qVec = embs[0]
				}
			}
			vecHits, _ = s.vectors.SearchChunks(ctx, qVec, cleanQ, 5)
		}
	}()
	wg.Wait()
	return customHits, factsData, lexHits, vecHits, mh
}

func (s *Service) Ask(ctx context.Context, req ChatRequest, onDelta func(string) error) (*ChatResponse, error) {
	rawQ := strings.TrimSpace(req.Question)
	runeLen := utf8.RuneCountInString(rawQ)
	if runeLen < 2 || runeLen > 600 {
		return nil, ErrValidation
	}
	eff := s.effectiveSettings(ctx)
	if !s.checkRateLimit(req.ClientKey, eff.RateLimitPerMin) {
		return nil, ErrRateLimited
	}

	cleanQ, redactions := ScrubPII(rawQ)
	if cleanQ == "" {
		return nil, ErrValidation
	}

	hasHistory := len(req.History) > 0
	epoch := atomic.LoadInt64(&s.cacheEpoch)
	normHash := sha256.Sum256([]byte(strings.ToLower(strings.Join(strings.Fields(cleanQ), " "))))
	cacheKey := fmt.Sprintf("tb:ai:ans:e%d:%s:%s", epoch, eff.ChatModel, hex.EncodeToString(normHash[:16]))
	if s.cache != nil && req.ClientKey != "admin-playground" && !hasHistory {
		if rawCached, ok := s.cache.GetString(ctx, cacheKey); ok {
			var cached ChatResponse
			if json.Unmarshal([]byte(rawCached), &cached) == nil && cached.Answer != "" {
				cached.Cached = true
				cached.PIIRedactions = redactions
				if onDelta != nil {
					_ = onDelta(cached.Answer)
				}
				return &cached, nil
			}
		}
	}

	retrievalQuery := cleanQ
	if hasHistory && len([]rune(cleanQ)) < 45 {
		for i := len(req.History) - 1; i >= 0; i-- {
			if strings.EqualFold(req.History[i].Role, "user") {
				prevQ, _ := ScrubPII(strings.TrimSpace(req.History[i].Content))
				if prevQ != "" {
					retrievalQuery = truncateRunes(prevQ+" "+cleanQ, 220)
					break
				}
			}
		}
	}

	retCtx, retCancel := context.WithTimeout(ctx, 5*time.Second)
	customHits, factsData, lexHits, vecHits, mh := s.retrieveAll(retCtx, eff, retrievalQuery)
	retCancel()

	citations := buildCitations(customHits, factsData, vecHits, lexHits)
	contextPrompt := buildGroundedContext(customHits, factsData, vecHits, lexHits)

	var historyPrompt strings.Builder
	if hasHistory {
		start := 0
		if len(req.History) > 6 {
			start = len(req.History) - 6
		}
		for _, m := range req.History[start:] {
			role := strings.ToLower(strings.TrimSpace(m.Role))
			if role != "user" && role != "assistant" {
				continue
			}
			cleanMsg, _ := ScrubPII(strings.TrimSpace(m.Content))
			if cleanMsg == "" {
				continue
			}
			label := "Pengguna"
			if role == "assistant" {
				label = "Asisten"
			}
			historyPrompt.WriteString(fmt.Sprintf("- %s: %s\n", label, truncateRunes(cleanMsg, 220)))
		}
	}

	llmAttempted := false
	if eff.Enabled && mh.Reachable && mh.ChatModelReady && s.ollama != nil {
		llmAttempted = true
		sysPrompt := fmt.Sprintf("Anda adalah %s resmi platform Teman Belajar (KMS, LMS & LXP Pemerintah Digital). "+
			"Jawablah dalam Bahasa Indonesia yang jelas, ringkas, sopan, dan terstruktur menggunakan poin-poin bila perlu. "+
			"ATURAN KETAT ANTI-HALUSINASI: Hanya gunakan fakta dari KONTEKS RESMI yang diberikan (kebijakan khusus instansi, syarat, prasyarat, kuota, jadwal gelombang, JP, mentor, dan materi seluruh portal). "+
			"Jika informasi spesifik tidak ada di konteks, nyatakan dengan jujur bahwa detail tersebut belum tercantum dan arahkan pengguna ke tautan Katalog atau Bantuan.", eff.AssistantName)
		if eff.SystemInstructions != "" {
			sysPrompt += "\n\nINSTRUKSI TAMBAHAN PENGELOLA INSTANSI:\n" + eff.SystemInstructions
		}
		userPrompt := fmt.Sprintf("KONTEKS RESMI TEMAN BELAJAR:\n%s\n\n", contextPrompt)
		if historyPrompt.Len() > 0 {
			userPrompt += "RIWAYAT PERCAKAPAN SEBELUMNYA:\n" + historyPrompt.String() + "\n"
		}
		userPrompt += "PERTANYAAN PENGGUNA SAAT INI:\n" + cleanQ

		llmCtx, llmCancel := context.WithTimeout(ctx, 75*time.Second)
		answer, err := s.ollama.ChatStreamWithOptions(llmCtx, eff.ChatModel, sysPrompt, userPrompt, ChatOptions{
			Temperature: eff.Temperature,
			MaxTokens:   eff.MaxTokens,
		}, onDelta)
		llmCancel()
		if err == nil && strings.TrimSpace(answer) != "" {
			res := &ChatResponse{
				Answer:        answer,
				Mode:          "llm_rag",
				Model:         eff.ChatModel,
				PIIRedactions: redactions,
				Citations:     citations,
			}
			if !hasHistory {
				s.saveCache(ctx, cacheKey, res, 5*time.Minute)
			}
			return res, nil
		}
	}

	fbAnswer := synthesizeStructuredAnswer(cleanQ, customHits, factsData, vecHits, lexHits)
	if onDelta != nil {
		_ = onDelta(fbAnswer)
	}
	res := &ChatResponse{
		Answer:        fbAnswer,
		Mode:          "structured_fallback",
		Model:         "hybrid-search-deterministic",
		PIIRedactions: redactions,
		Citations:     citations,
	}
	if !llmAttempted && !hasHistory {
		s.saveCache(ctx, cacheKey, res, 2*time.Minute)
	}
	return res, nil
}

func (s *Service) saveCache(ctx context.Context, key string, res *ChatResponse, ttl time.Duration) {
	if s.cache == nil || res == nil {
		return
	}
	if b, err := json.Marshal(res); err == nil {
		s.cache.SetString(ctx, key, string(b), ttl)
	}
}

func buildCitations(custom []CustomKnowledgeItem, facts StructuredContext, vec []RetrievedChunk, lex []LexicalHit) []Citation {
	seen := make(map[string]struct{})
	var out []Citation
	add := func(c Citation) {
		if c.URL == "" || c.Title == "" || len(out) >= 6 {
			return
		}
		if _, ok := seen[c.URL]; ok {
			return
		}
		seen[c.URL] = struct{}{}
		out = append(out, c)
	}
	for _, ck := range custom {
		if ck.ReferenceURL != "" {
			add(Citation{
				Title:       ck.Topic,
				URL:         ck.ReferenceURL,
				ContentType: "knowledge",
				Snippet:     truncateRunes(cleanSnippetText(ck.Content), 120),
			})
		}
	}
	for _, tp := range facts.Trainings {
		statusLbl := "Pendaftaran Tutup"
		if tp.RegistrationOpen {
			statusLbl = "Pendaftaran Buka"
		}
		add(Citation{
			Title:       tp.Title,
			URL:         "/training-programs/" + tp.Slug,
			ContentType: "training_program",
			Snippet:     fmt.Sprintf("%s · %.0f JP · %s", statusLbl, tp.JPCredits, firstOr(tp.AcademyName, "Pelatihan Penuh")),
		})
	}
	for _, vh := range vec {
		add(Citation{
			Title:       vh.Title,
			URL:         vh.URL,
			ContentType: vh.SourceType,
			Snippet:     truncateRunes(cleanSnippetText(vh.ChunkText), 120),
		})
	}
	for _, lh := range lex {
		add(Citation{
			Title:       lh.Title,
			URL:         lh.URL,
			ContentType: lh.ContentType,
			Snippet:     truncateRunes(cleanSnippetText(lh.Snippet), 120),
		})
	}
	for _, lj := range facts.Journeys {
		add(Citation{
			Title:       lj.Title,
			URL:         "/learning-journeys/" + lj.Slug,
			ContentType: "learning_journey",
			Snippet:     truncateRunes(cleanSnippetText(lj.Summary), 110),
		})
	}
	if len(out) == 0 {
		add(Citation{Title: "Katalog Pembelajaran Teman Belajar", URL: "/catalog", ContentType: "catalog", Snippet: "Jelajahi seluruh pelatihan, learning path, microlearning, dan webinar."})
	}
	return out
}

func buildGroundedContext(custom []CustomKnowledgeItem, facts StructuredContext, vec []RetrievedChunk, lex []LexicalHit) string {
	var b strings.Builder
	if len(custom) > 0 {
		b.WriteString("[KEBIJAKAN PRIORITAS INSTANSI]\n")
		for i, ck := range custom {
			if i >= 2 {
				break
			}
			b.WriteString(fmt.Sprintf("- %s (%s): %s\n", ck.Topic, firstOr(ck.ReferenceURL, "-"), truncateRunes(cleanSnippetText(ck.Content), 280)))
		}
		b.WriteString("\n")
	}
	if len(facts.Trainings) > 0 {
		b.WriteString("[PELATIHAN REAL-TIME]\n")
		for i, tp := range facts.Trainings {
			if i >= 3 {
				break
			}
			reg := "Tutup"
			if tp.RegistrationOpen {
				reg = "Buka"
			}
			b.WriteString(fmt.Sprintf("- %s (/training-programs/%s) | %s | %.0f JP | %s (%s)\n",
				tp.Title, tp.Slug, reg, tp.JPCredits, tp.DeliveryMode, firstOr(tp.LocationName, "Daring")))
			if tp.EligibilityText != "" {
				b.WriteString("  Syarat: " + truncateRunes(cleanSnippetText(tp.EligibilityText), 140) + "\n")
			}
			if len(tp.Prerequisites) > 0 {
				b.WriteString("  Prasyarat: " + strings.Join(tp.Prerequisites, ", ") + "\n")
			}
			if len(tp.CohortSummaries) > 0 {
				cohorts := tp.CohortSummaries
				if len(cohorts) > 2 {
					cohorts = cohorts[:2]
				}
				b.WriteString("  Gelombang: " + strings.Join(cohorts, "; ") + "\n")
			}
			if len(tp.MentorNames) > 0 {
				b.WriteString("  Mentor: " + strings.Join(tp.MentorNames, ", ") + "\n")
			}
			if tp.Summary != "" {
				b.WriteString("  Ringkasan: " + truncateRunes(cleanSnippetText(tp.Summary), 120) + "\n")
			}
		}
	}
	if len(facts.Journeys) > 0 {
		b.WriteString("\n[LEARNING JOURNEY]\n")
		for i, lj := range facts.Journeys {
			if i >= 2 {
				break
			}
			b.WriteString(fmt.Sprintf("- %s (/learning-journeys/%s): %s | Tahapan: %s\n", lj.Title, lj.Slug, truncateRunes(cleanSnippetText(lj.Summary), 120), strings.Join(lj.PathTitles, " -> ")))
		}
	}
	if len(facts.FAQs) > 0 {
		b.WriteString("\n[FAQ RESMI]\n")
		for i, f := range facts.FAQs {
			if i >= 2 {
				break
			}
			b.WriteString(fmt.Sprintf("- Q: %s | A: %s\n", cleanSnippetText(f.Question), truncateRunes(cleanSnippetText(f.Answer), 180)))
		}
	}
	seenURL := make(map[string]struct{})
	if len(vec) > 0 {
		b.WriteString("\n[MATERI PGVECTOR OTOMATIS]\n")
		for i, v := range vec {
			if i >= 4 {
				break
			}
			seenURL[v.URL] = struct{}{}
			b.WriteString(fmt.Sprintf("- [%s] %s (%s): %s\n", v.SourceType, v.Title, v.URL, truncateRunes(cleanSnippetText(v.ChunkText), 220)))
		}
	}
	if len(lex) > 0 {
		addedLex := 0
		for _, l := range lex {
			if _, dup := seenURL[l.URL]; dup {
				continue
			}
			if addedLex == 0 {
				b.WriteString("\n[MATERI PENCARIAN PORTAL]\n")
			}
			b.WriteString(fmt.Sprintf("- [%s] %s (%s): %s\n", l.ContentType, l.Title, l.URL, truncateRunes(cleanSnippetText(l.Snippet), 180)))
			seenURL[l.URL] = struct{}{}
			addedLex++
			if addedLex >= 2 {
				break
			}
		}
	}
	return truncateRunes(b.String(), 2600)
}

func synthesizeStructuredAnswer(question string, custom []CustomKnowledgeItem, facts StructuredContext, vec []RetrievedChunk, lex []LexicalHit) string {
	var b strings.Builder
	b.WriteString("Berikut rangkuman resmi **Teman Belajar** yang relevan dengan pertanyaan Anda:\n\n")

	if len(custom) > 0 {
		b.WriteString("### Ketentuan & Panduan Prioritas Instansi\n\n")
		for _, ck := range custom {
			b.WriteString(fmt.Sprintf("- **%s** — %s\n", ck.Topic, cleanSnippetText(ck.Content)))
		}
		b.WriteString("\n")
	}

	if len(facts.Trainings) > 0 {
		b.WriteString("### Detail Pelatihan, Syarat & Kuota Gelombang\n\n")
		for _, tp := range facts.Trainings {
			reg := "Pendaftaran Tutup"
			if tp.RegistrationOpen {
				reg = "Pendaftaran Buka"
			}
			b.WriteString(fmt.Sprintf("- **%s** (%s · %.0f JP · %s, %s)", tp.Title, reg, tp.JPCredits, tp.DeliveryMode, firstOr(tp.LocationName, "Daring")))
			if tp.AcademyName != "" || tp.OrganizerName != "" {
				b.WriteString(fmt.Sprintf(" — Akademi: *%s* | Penyelenggara: *%s*.", firstOr(tp.AcademyName, "-"), firstOr(tp.OrganizerName, "-")))
			}
			if tp.EligibilityText != "" {
				b.WriteString(" Syarat Peserta: " + cleanSnippetText(tp.EligibilityText) + ".")
			}
			if len(tp.Prerequisites) > 0 {
				b.WriteString(fmt.Sprintf(" Prasyarat Berjenjang: wajib lulus `%s` terlebih dahulu.", strings.Join(tp.Prerequisites, "`, `")))
			}
			if len(tp.CohortSummaries) > 0 {
				b.WriteString(" Jadwal & Kuota: " + strings.Join(tp.CohortSummaries, " | ") + ".")
			}
			if len(tp.MentorNames) > 0 {
				b.WriteString(" Mentor: " + strings.Join(tp.MentorNames, ", ") + ".")
			}
			if tp.Summary != "" {
				b.WriteString(" Ringkasan Materi: " + truncateRunes(cleanSnippetText(tp.Summary), 190))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if len(facts.FAQs) > 0 {
		b.WriteString("### Panduan & FAQ Terkait\n\n")
		for _, f := range facts.FAQs {
			b.WriteString(fmt.Sprintf("- **%s** — %s\n", cleanSnippetText(f.Question), truncateRunes(cleanSnippetText(f.Answer), 240)))
		}
		b.WriteString("\n")
	}

	if len(vec) > 0 {
		var items []string
		for _, v := range vec {
			if v.SourceType == "training_program" && len(facts.Trainings) > 0 {
				continue
			}
			if v.SourceType == "faq" && len(facts.FAQs) > 0 {
				continue
			}
			if v.SourceType == "custom_ai_knowledge" && len(custom) > 0 {
				continue
			}
			items = append(items, fmt.Sprintf("- **%s** — %s", v.Title, truncateRunes(cleanSnippetText(v.ChunkText), 200)))
			if len(items) >= 3 {
				break
			}
		}
		if len(items) > 0 {
			b.WriteString("### Cuplikan Materi & Pusat Pengetahuan\n\n")
			b.WriteString(strings.Join(items, "\n") + "\n\n")
		}
	} else if len(lex) > 0 {
		b.WriteString("### Referensi Terkait\n\n")
		for i, l := range lex {
			if i >= 3 {
				break
			}
			b.WriteString(fmt.Sprintf("- **%s** — %s\n", l.Title, truncateRunes(cleanSnippetText(l.Snippet), 180)))
		}
		b.WriteString("\n")
	}

	if len(custom) == 0 && len(facts.Trainings) == 0 && len(facts.FAQs) == 0 && len(vec) == 0 && len(lex) == 0 {
		b.WriteString("Belum ditemukan dokumen terbit yang cocok persis dengan kata kunci `" + truncateRunes(question, 80) + "`. Silakan gunakan tautan **Katalog Pembelajaran** di bawah untuk menyaring berdasarkan Akademi, Penyelenggara, Metode, atau Status Pendaftaran.")
	} else {
		b.WriteString("Pilih kartu **Sumber Referensi Resmi** di bawah untuk membuka halaman pendaftaran atau membaca materi lengkapnya.")
	}
	return strings.TrimSpace(b.String())
}

func cleanSnippetText(s string) string {
	s = reMDImage.ReplaceAllString(s, " ")
	s = reMDLink.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "###", " ")
	s = strings.ReplaceAll(s, "##", " ")
	return strings.Join(strings.Fields(s), " ")
}

func firstOr(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

func truncateRunes(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "…"
}
