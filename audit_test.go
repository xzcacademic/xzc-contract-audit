package audit

import "testing"

func TestEvaluate(t *testing.T) {
	checks := DefaultChecklist()
	for i := range checks {
		checks[i].Passed = true
	}
	r := Evaluate(checks)
	if r.Score != 100 || r.MaxScore != 100 || r.RiskLevel != "TRANSPARENT" || len(r.FailedCodes) != 0 {
		t.Fatalf("unexpected full-pass report: %+v", r)
	}

	checks[0].Passed = false
	checks[2].Passed = false
	r2 := Evaluate(checks)
	if r2.Score != 70 || r2.RiskLevel != "MODERATE_RISK" || len(r2.FailedCodes) != 2 {
		t.Fatalf("unexpected partial report: %+v", r2)
	}
}
