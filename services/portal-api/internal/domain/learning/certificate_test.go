package learning

import (
	"context"
	"errors"
	"testing"
)

type certificateProvider struct {
	LearningProvider
	result *CertificateVerificationResult
	err    error
	calls  int
}

func (p *certificateProvider) VerifyCertificate(context.Context, string) (*CertificateVerificationResult, error) {
	p.calls++
	return p.result, p.err
}

func TestCertificateRequiresIssuerVerification(t *testing.T) {
	for _, code := range []string{"TB-TEST-1234", "TB-2026-X8K9L", "TB-DEMO-EXPERT"} {
		p := &certificateProvider{result: &CertificateVerificationResult{Valid: false}}
		got, err := NewService(p).VerifyCertificate(context.Background(), code)
		if err != nil || got.Valid || p.calls != 1 {
			t.Fatalf("sample accepted without issuer: %q %#v %v", code, got, err)
		}
	}
	p := &certificateProvider{err: ErrMoodleUnavailable}
	if _, err := NewService(p).VerifyCertificate(context.Background(), "REAL-CODE"); !errors.Is(err, ErrMoodleUnavailable) {
		t.Fatalf("outage must not be reported as invalid credential: %v", err)
	}
	p = &certificateProvider{result: &CertificateVerificationResult{Valid: true}}
	if _, err := NewService(p).VerifyCertificate(context.Background(), "REAL-CODE"); !errors.Is(err, ErrMoodleUnavailable) {
		t.Fatalf("malformed issuer result must fail closed: %v", err)
	}
	if _, err := NewService(nil).VerifyCertificate(context.Background(), "REAL-CODE"); !errors.Is(err, ErrMoodleUnavailable) {
		t.Fatalf("missing issuer: %v", err)
	}
}
