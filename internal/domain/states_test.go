package domain

import (
	"testing"
	"time"
)

func TestRiskForUsesOpenObservationAndAdvisoryLevel(t *testing.T) {
	now := time.Now()
	obs := []Observation{{Severity: SeverityHigh, Status: ObservationNew, CreatedAt: now}}
	if got := RiskFor(obs, nil); got != "high" {
		t.Fatalf("risk=%s", got)
	}
	obs[0].Status = ObservationClosed
	if got := RiskFor(obs, nil); got != "normal" {
		t.Fatalf("closed risk=%s", got)
	}
	if got := RiskFor(nil, []Advisory{{Level: AdvisoryDanger}}); got != "high" {
		t.Fatalf("advisory risk=%s", got)
	}
}
