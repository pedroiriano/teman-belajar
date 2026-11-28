package assistant

import (
	"regexp"
	"strings"
)

var (
	reNIP   = regexp.MustCompile(`\b\d{18}\b`)
	reNIK   = regexp.MustCompile(`\b\d{16}\b`)
	rePhone = regexp.MustCompile(`(?:\+62|62|0)8[1-9][0-9]{6,10}\b`)
	reEmail = regexp.MustCompile(`(?i)\b[a-z0-9._%+\-]+@([a-z0-9.\-]+\.[a-z]{2,})\b`)
)

// ScrubPII masks Indonesian PII patterns (NIP, NIK, mobile numbers, non-go.id personal emails)
// before user text is sent to local LLM inference, vector embedding, or cache keys (UU PDP).
func ScrubPII(input string) (string, int) {
	redactions := 0
	out := reNIP.ReplaceAllStringFunc(input, func(_ string) string {
		redactions++
		return "[NIP-DISAMARKAN]"
	})
	out = reNIK.ReplaceAllStringFunc(out, func(_ string) string {
		redactions++
		return "[NIK-DISAMARKAN]"
	})
	out = rePhone.ReplaceAllStringFunc(out, func(_ string) string {
		redactions++
		return "[TELEPON-DISAMARKAN]"
	})
	out = reEmail.ReplaceAllStringFunc(out, func(match string) string {
		lower := strings.ToLower(match)
		if strings.HasSuffix(lower, ".go.id") {
			return match
		}
		redactions++
		return "[EMAIL-DISAMARKAN]"
	})
	return strings.TrimSpace(out), redactions
}
