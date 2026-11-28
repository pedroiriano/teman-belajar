package knowledge_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"teman-belajar-api/internal/domain/knowledge"
)

func TestScanForKIPAndPDPDetectsAndMasksSensitiveData(t *testing.T) {
	rawNIK := "3276051408920004"
	rawNIP := "198507122010011009"
	rawRek := "0123456789012"
	rawPhone := "081234567890"
	rawEmail := "budi.santoso@gmail.com"

	body := "Hubungi staf NIP " + rawNIP + " atau NIK " + rawNIK +
		", transfer ke Bank BRI rekening " + rawRek +
		", WA " + rawPhone + ", email " + rawEmail +
		". Catatan ini berstatus SANGAT RAHASIA untuk layanan resmi dinas@depok.go.id."

	res := knowledge.ScanForKIPAndPDP("Panduan Uji", "", "", body, knowledge.KIPPublic)

	if !res.Blocked || res.Passed {
		t.Fatalf("expected public article with PII and classified keywords to be blocked, got %+v", res)
	}
	if res.Decision != knowledge.DecisionBlocked {
		t.Fatalf("expected decision=%q, got %q", knowledge.DecisionBlocked, res.Decision)
	}

	codes := map[string]bool{}
	for _, f := range res.Findings {
		codes[f.Code] = true
		// Critical Privacy-by-Design check: raw PII MUST NEVER appear in MaskedSample or Message!
		for _, raw := range []string{rawNIK, rawNIP, rawRek, rawPhone, rawEmail} {
			if strings.Contains(f.MaskedSample, raw) || strings.Contains(f.Message, raw) {
				t.Fatalf("raw PII %q leaked into finding %+v", raw, f)
			}
		}
	}

	for _, want := range []string{
		"PDP_NIP_DETECTED",
		"PDP_NIK_DETECTED",
		"PDP_BANK_ACCOUNT_DETECTED",
		"KIP_RESTRICTED_MARKER",
		"PDP_PERSONAL_PHONE_DETECTED",
		"PDP_PERSONAL_EMAIL_DETECTED",
	} {
		if !codes[want] {
			t.Errorf("expected finding code %q, got %v", want, codes)
		}
	}
}

func TestScanForKIPAndPDPAllowsCleanOfficialGovContent(t *testing.T) {
	body := "Untuk informasi layanan hubungi layanan@depok.go.id atau kunjungi loket pelayanan publik sesuai Perwal Nomor 12 Tahun 2026."
	res := knowledge.ScanForKIPAndPDP("Panduan Layanan Publik", "Ringkasan layanan resmi", "Poin inti", body, knowledge.KIPPublic)

	if res.Blocked || !res.Passed {
		t.Fatalf("clean official .go.id content should pass, got %+v", res)
	}
	if res.FindingsCount != 0 {
		t.Fatalf("expected 0 findings for clean official content, got %+v", res.Findings)
	}
	if res.Decision != knowledge.DecisionPassed {
		t.Fatalf("expected decision=%q, got %q", knowledge.DecisionPassed, res.Decision)
	}
}

func TestScanForKIPAndPDPNonPublicExemptWhenInternal(t *testing.T) {
	body := "Dokumen terbatas ini untuk koordinasi internal dan memuat kontak WA 081298765432."
	res := knowledge.ScanForKIPAndPDP("SOP Internal", "", "", body, knowledge.KIPInternal)

	if res.Blocked || !res.Passed {
		t.Fatalf("internal classification should not be blocked by public shield, got %+v", res)
	}
	if res.Decision != knowledge.DecisionNonPublicExempt {
		t.Fatalf("expected decision=%q, got %q", knowledge.DecisionNonPublicExempt, res.Decision)
	}
}

func TestNormalizePassportInputAndReviewDueCalculation(t *testing.T) {
	now := time.Date(2026, 11, 24, 7, 0, 0, 0, time.UTC)
	actor := "editor-1"
	p, err := knowledge.NormalizePassportInput("art-1", knowledge.PassportInput{
		KnowledgeKind:     "tacit",
		SPBEDomain:        "Layanan Pemerintahan Digital",
		OwnerOPDCode:      "diskominfo",
		OwnerOPDName:      "Dinas Komunikasi dan Informatika",
		KIPClassification: "public",
		ValidityStatus:    "active",
		ReviewCycleMonths: 6,
		TLDRSummary:       "Ringkasan 30 detik",
		TLDRPoints:        []string{"Poin 1", "  ", "Poin 2"},
	}, &actor, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.OwnerOPDCode != "DISKOMINFO" {
		t.Fatalf("expected uppercased OPD code, got %q", p.OwnerOPDCode)
	}
	if len(p.TLDRPoints) != 2 {
		t.Fatalf("expected 2 non-empty TLDR points, got %v", p.TLDRPoints)
	}
	wantDue := now.AddDate(0, 6, 0)
	if p.ReviewDueAt == nil || !p.ReviewDueAt.Equal(wantDue) {
		t.Fatalf("expected review_due_at=%v, got %v", wantDue, p.ReviewDueAt)
	}

	if _, err := knowledge.NormalizePassportInput("art-1", knowledge.PassportInput{ReviewCycleMonths: 9}, &actor, now); !errors.Is(err, knowledge.ErrInvalidPassport) {
		t.Fatalf("expected ErrInvalidPassport for invalid review cycle, got %v", err)
	}
}
