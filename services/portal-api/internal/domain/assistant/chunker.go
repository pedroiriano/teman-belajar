package assistant

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	DefaultChunkMaxRunes     = 720
	DefaultChunkOverlapRunes = 100
	MaxChunksPerDocument     = 8
	VectorDimension          = 1024
)

type Chunk struct {
	ChunkID     string `json:"chunk_id"`
	DocumentID  string `json:"document_id"`
	SourceType  string `json:"source_type"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	ChunkIndex  int    `json:"chunk_index"`
	ChunkText   string `json:"chunk_text"`
	ContentHash string `json:"content_hash"`
}

type RetrievedChunk struct {
	ChunkID    string  `json:"chunk_id"`
	DocumentID string  `json:"document_id"`
	SourceType string  `json:"source_type"`
	Title      string  `json:"title"`
	URL        string  `json:"url"`
	ChunkText  string  `json:"chunk_text"`
	Score      float64 `json:"score"`
}

// BuildChunks splits published public content into overlapping semantic chunks with SHA-256 hashes.
func BuildChunks(docID, sourceType, title, summary, body, url string, tags []string) []Chunk {
	title = normalizeSpaces(title)
	summary = normalizeSpaces(summary)
	body = normalizeSpaces(body)
	if title == "" || docID == "" || url == "" {
		return nil
	}

	var b strings.Builder
	b.WriteString(title)
	if len(tags) > 0 {
		b.WriteString(" — Topik: ")
		b.WriteString(strings.Join(tags, ", "))
	}
	if summary != "" {
		b.WriteString(". Ringkasan: ")
		b.WriteString(summary)
	}
	if body != "" && body != summary {
		b.WriteString(". Materi: ")
		b.WriteString(body)
	}

	full := strings.TrimSpace(b.String())
	runes := []rune(full)
	if len(runes) == 0 {
		return nil
	}

	var slices []string
	if len(runes) <= DefaultChunkMaxRunes {
		slices = []string{full}
	} else {
		start := 0
		for start < len(runes) && len(slices) < MaxChunksPerDocument {
			end := start + DefaultChunkMaxRunes
			if end >= len(runes) {
				slices = append(slices, strings.TrimSpace(string(runes[start:])))
				break
			}
			// Prefer breaking on whitespace or punctuation near the end of window
			cut := end
			for i := end; i > start+(DefaultChunkMaxRunes/2); i-- {
				r := runes[i-1]
				if r == '.' || r == '!' || r == '?' || r == ';' || r == ' ' {
					cut = i
					break
				}
			}
			piece := strings.TrimSpace(string(runes[start:cut]))
			if utf8.RuneCountInString(piece) > 20 {
				slices = append(slices, piece)
			}
			nextStart := cut - DefaultChunkOverlapRunes
			if nextStart <= start {
				nextStart = cut
			}
			start = nextStart
		}
	}

	out := make([]Chunk, 0, len(slices))
	for idx, text := range slices {
		if idx > 0 && !strings.HasPrefix(text, title) {
			text = title + " — " + text
		}
		sum := sha256.Sum256([]byte(sourceType + "|" + title + "|" + url + "|" + text))
		out = append(out, Chunk{
			ChunkID:     fmt.Sprintf("%s#%d", docID, idx),
			DocumentID:  docID,
			SourceType:  sourceType,
			Title:       title,
			URL:         url,
			ChunkIndex:  idx,
			ChunkText:   text,
			ContentHash: hex.EncodeToString(sum[:]),
		})
	}
	return out
}

func normalizeSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
