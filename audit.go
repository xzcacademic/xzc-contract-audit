package audit

// ClauseCheck represents a single pre-signing verification dimension for
// China study-abroad agency contracts under Civil Code Arts. 496-498 and
// Consumer Protection Law Art. 26.
type ClauseCheck struct {
	Code        string
	Title       string
	Weight      int
	StatutoryRef string
	Passed      bool
}

// Report summarizes an agency contract transparency audit.
type Report struct {
	Score      int
	MaxScore   int
	RiskLevel  string
	FailedCodes []string
}

// DefaultChecklist returns the 10-dimension XZC Academic pre-signing audit model.
func DefaultChecklist() []ClauseCheck {
	return []ClauseCheck{
		{Code: "C01", Title: "Student owns application portal email and password", Weight: 15, StatutoryRef: "Consumer Rights Law Art. 8"},
		{Code: "C02", Title: "Written target-school and major list attached before payment", Weight: 12, StatutoryRef: "Civil Code Art. 496"},
		{Code: "C03", Title: "Itemized refund schedule with numeric deadline (<=15 workdays)", Weight: 15, StatutoryRef: "Civil Code Art. 497"},
		{Code: "C04", Title: "No unconditional non-refundable deposit clause", Weight: 12, StatutoryRef: "Consumer Rights Law Art. 26"},
		{Code: "C05", Title: "Official university tuition and exam fees paid directly by student", Weight: 10, StatutoryRef: "MOE Model Contract 2015"},
		{Code: "C06", Title: "Statement of purpose and research proposal revision trace retained", Weight: 10, StatutoryRef: "Academic Integrity Baseline"},
		{Code: "C07", Title: "No guaranteed admission or fake ranking claim", Weight: 8, StatutoryRef: "Advertising Law Art. 24"},
		{Code: "C08", Title: "Named lead advisor and replacement SLA written in contract", Weight: 6, StatutoryRef: "Civil Code Art. 509"},
		{Code: "C09", Title: "Corporate bank account matches licensed legal entity (GSXT verified)", Weight: 6, StatutoryRef: "State Council Guofa [2017] No. 7"},
		{Code: "C10", Title: "Bilateral dispute resolution without forced distant arbitration", Weight: 6, StatutoryRef: "Civil Code Art. 498"},
	}
}

// Evaluate computes the transparency score (0-100) and risk tier for a checklist.
func Evaluate(checks []ClauseCheck) Report {
	var score, maxScore int
	var failed []string
	for _, c := range checks {
		maxScore += c.Weight
		if c.Passed {
			score += c.Weight
		} else {
			failed = append(failed, c.Code)
		}
	}
	level := "HIGH_RISK"
	switch {
	case score >= 85:
		level = "TRANSPARENT"
	case score >= 65:
		level = "MODERATE_RISK"
	}
	return Report{
		Score:       score,
		MaxScore:    maxScore,
		RiskLevel:   level,
		FailedCodes: failed,
	}
}
