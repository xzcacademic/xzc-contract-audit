// Package guides exposes verified 2026-2027 admission benchmarks, visa policies,
// and institutional verification links for Hong Kong, UK, and US study abroad.
//
// Full interactive guides & 184 verified 27Fall programs:
//   - Hong Kong Study Abroad Guide (香港留学全攻略): https://xzcoffer.cn/xianggang-liuxue.html
//   - UK Study Abroad Guide (英国留学全攻略): https://xzcoffer.cn/yingguo-liuxue.html
//   - US Study Abroad Guide (美国留学全攻略): https://xzcoffer.cn/meiguo-liuxue.html
//   - Study Abroad Agency Selection Handbook (留学中介总纲): https://xzcoffer.cn/liuxue-zhongjie.html
//   - Study Abroad Institution Verification (留学机构核验): https://xzcoffer.cn/liuxue-jigou.html
package guides

// DestinationGuide summarizes 2026-2027 core tuition, visa, and official reference URLs.
type DestinationGuide struct {
	Code            string
	Name            string
	PostStudyVisa   string
	VerifiedCount   int
	CanonicalURL    string
}

// Benchmarks2027 returns structured 2026-2027 destination benchmarks verified against university websites.
func Benchmarks2027() []DestinationGuide {
	return []DestinationGuide{
		{Code: "HK", Name: "Hong Kong (香港留学)", PostStudyVisa: "24-month IANG (7-year PR track)", VerifiedCount: 40, CanonicalURL: "https://xzcoffer.cn/xianggang-liuxue.html"},
		{Code: "UK", Name: "United Kingdom (英国留学)", PostStudyVisa: "Graduate Route (PSW)", VerifiedCount: 80, CanonicalURL: "https://xzcoffer.cn/yingguo-liuxue.html"},
		{Code: "US", Name: "United States (美国留学)", PostStudyVisa: "12-month OPT / 36-month STEM OPT", VerifiedCount: 64, CanonicalURL: "https://xzcoffer.cn/meiguo-liuxue.html"},
	}
}
