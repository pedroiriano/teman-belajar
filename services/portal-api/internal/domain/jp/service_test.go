package jp

import (
	"testing"
	"time"
)

func TestRoundQuarterJP(t *testing.T) {
	cases := []struct {
		minutes int
		want    float64
	}{
		{5, 0.25},
		{15, 0.25},
		{23, 0.50},
		{45, 1.00},
		{90, 2.00},
	}
	for _, tc := range cases {
		if got := RoundQuarterJP(tc.minutes); got != tc.want {
			t.Fatalf("RoundQuarterJP(%d) = %v, want %v", tc.minutes, got, tc.want)
		}
	}
}

func TestEffectiveTargetAndComplianceStatus(t *testing.T) {
	pol := Policy{Year: 2026, PNSTargetJP: 20, PPPKTargetJP: 24, NonASNTargetJP: 0}
	if got := EffectiveTargetJP(Profile{ASNCategory: "pns", ExemptionStatus: "active"}, pol); got != 20 {
		t.Fatalf("expected PNS target 20, got %v", got)
	}
	if got := EffectiveTargetJP(Profile{ASNCategory: "pppk", ExemptionStatus: "active"}, pol); got != 24 {
		t.Fatalf("expected PPPK target 24, got %v", got)
	}
	prorated := 10.0
	if got := EffectiveTargetJP(Profile{ASNCategory: "pns", ExemptionStatus: "prorated", CustomTargetJP: &prorated}, pol); got != 10 {
		t.Fatalf("expected prorated target 10, got %v", got)
	}
	if got := EffectiveTargetJP(Profile{ASNCategory: "pns", ExemptionStatus: "exempt"}, pol); got != 0 {
		t.Fatalf("expected exempt target 0, got %v", got)
	}

	q4 := time.Date(2026, 11, 26, 10, 0, 0, 0, jakartaLoc())
	if st, _ := ComputeComplianceStatus(20, 20, "active", 2026, q4); st != "met" {
		t.Fatalf("expected met, got %s", st)
	}
	if st, _ := ComputeComplianceStatus(16, 20, "active", 2026, q4); st != "on_track" {
		t.Fatalf("expected on_track for 80%% in Q4, got %s", st)
	}
	if st, _ := ComputeComplianceStatus(10, 20, "active", 2026, q4); st != "at_risk" {
		t.Fatalf("expected at_risk for 50%% in Q4, got %s", st)
	}
	if st, _ := ComputeComplianceStatus(0, 20, "active", 2026, q4); st != "unmet" {
		t.Fatalf("expected unmet for 0 JP in Semester II, got %s", st)
	}
	if st, _ := ComputeComplianceStatus(0, 0, "exempt", 2026, q4); st != "exempt" {
		t.Fatalf("expected exempt, got %s", st)
	}
}
