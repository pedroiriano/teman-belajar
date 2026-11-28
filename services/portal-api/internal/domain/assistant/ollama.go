package assistant

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

type OllamaClient struct {
	baseURL    string
	httpClient *http.Client
}

type ModelHealth struct {
	Reachable       bool     `json:"reachable"`
	InstalledModels []string `json:"installed_models"`
	ChatModelReady  bool     `json:"chat_model_ready"`
	EmbedModelReady bool     `json:"embed_model_ready"`
}

func NewOllamaClient(baseURL string, timeout time.Duration) *OllamaClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	return &OllamaClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: timeout},
	}
}

func (c *OllamaClient) Configured() bool {
	return c != nil && c.baseURL != ""
}

func modelMatches(installed, target string) bool {
	installed = strings.ToLower(strings.TrimSpace(installed))
	target = strings.ToLower(strings.TrimSpace(target))
	if installed == "" || target == "" {
		return false
	}
	if installed == target {
		return true
	}
	if !strings.Contains(target, ":") && installed == target+":latest" {
		return true
	}
	if !strings.Contains(installed, ":") && installed+":latest" == target {
		return true
	}
	return false
}

func (c *OllamaClient) InspectModels(ctx context.Context, chatModel, embedModel string) ModelHealth {
	if !c.Configured() {
		return ModelHealth{}
	}
	probeCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, c.baseURL+"/api/tags", nil)
	if err != nil {
		return ModelHealth{}
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ModelHealth{}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ModelHealth{}
	}
	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&payload); err != nil {
		return ModelHealth{Reachable: true}
	}
	out := ModelHealth{Reachable: true, InstalledModels: make([]string, 0, len(payload.Models))}
	for _, m := range payload.Models {
		out.InstalledModels = append(out.InstalledModels, m.Name)
		if modelMatches(m.Name, chatModel) {
			out.ChatModelReady = true
		}
		if modelMatches(m.Name, embedModel) {
			out.EmbedModelReady = true
		}
	}
	return out
}

func (c *OllamaClient) Embed(ctx context.Context, model string, texts []string) ([][]float32, error) {
	if !c.Configured() || strings.TrimSpace(model) == "" || len(texts) == 0 {
		return nil, errors.New("ollama embedding client not configured")
	}
	bodyBytes, err := json.Marshal(map[string]any{
		"model":      model,
		"input":      texts,
		"keep_alive": "15m",
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/embed", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("ollama embed HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var res struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8*1024*1024)).Decode(&res); err != nil {
		return nil, err
	}
	if len(res.Embeddings) != len(texts) {
		return nil, fmt.Errorf("ollama embed returned %d vectors for %d inputs", len(res.Embeddings), len(texts))
	}
	out := make([][]float32, len(res.Embeddings))
	for i, v := range res.Embeddings {
		out[i] = normalizeVectorDim(v, VectorDimension)
	}
	return out, nil
}

func normalizeVectorDim(vec []float32, targetDim int) []float32 {
	out := make([]float32, targetDim)
	n := len(vec)
	if n > targetDim {
		n = targetDim
	}
	var norm float64
	for i := 0; i < n; i++ {
		val := float64(vec[i])
		if math.IsNaN(val) || math.IsInf(val, 0) {
			val = 0
		}
		out[i] = float32(val)
		norm += val * val
	}
	if norm > 0 {
		inv := float32(1.0 / math.Sqrt(norm))
		for i := 0; i < targetDim; i++ {
			out[i] *= inv
		}
	}
	return out
}

type ChatOptions struct {
	Temperature float64
	MaxTokens   int
}

func (c *OllamaClient) ChatStream(ctx context.Context, model, systemPrompt, userPrompt string, onDelta func(string) error) (string, error) {
	return c.ChatStreamWithOptions(ctx, model, systemPrompt, userPrompt, ChatOptions{Temperature: 0.2, MaxTokens: 420}, onDelta)
}

func (c *OllamaClient) ChatStreamWithOptions(ctx context.Context, model, systemPrompt, userPrompt string, opts ChatOptions, onDelta func(string) error) (string, error) {
	if !c.Configured() || strings.TrimSpace(model) == "" {
		return "", errors.New("ollama chat client not configured")
	}
	temp := opts.Temperature
	if temp < 0 || temp > 1 {
		temp = 0.2
	}
	maxTok := opts.MaxTokens
	if maxTok < 100 || maxTok > 1200 {
		maxTok = 420
	}
	bodyBytes, err := json.Marshal(map[string]any{
		"model":      model,
		"stream":     true,
		"keep_alive": "15m",
		"options": map[string]any{
			"num_ctx":     2048,
			"num_predict": maxTok,
			"temperature": temp,
		},
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return "", fmt.Errorf("ollama chat HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}

	scanner := bufio.NewScanner(io.LimitReader(resp.Body, 2*1024*1024))
	scanner.Buffer(make([]byte, 0, 64*1024), 256*1024)
	var full strings.Builder
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var evt struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Done  bool   `json:"done"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(line, &evt); err != nil {
			continue
		}
		if evt.Error != "" {
			return full.String(), errors.New(evt.Error)
		}
		if evt.Message.Content != "" {
			full.WriteString(evt.Message.Content)
			if onDelta != nil {
				if err := onDelta(evt.Message.Content); err != nil {
					return full.String(), err
				}
			}
		}
		if evt.Done {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return full.String(), err
	}
	return strings.TrimSpace(full.String()), nil
}

func (c *OllamaClient) PullModel(ctx context.Context, model string) error {
	if !c.Configured() || strings.TrimSpace(model) == "" {
		return errors.New("ollama client not configured")
	}
	bodyBytes, err := json.Marshal(map[string]any{
		"name":   strings.TrimSpace(model),
		"stream": false,
	})
	if err != nil {
		return err
	}
	pullClient := &http.Client{Timeout: 25 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/pull", bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := pullClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("ollama pull HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024*1024))
	return nil
}
