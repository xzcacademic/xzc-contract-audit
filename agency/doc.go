// Package agency provides 2026-2027 China study-abroad agency compliance frameworks
// (留学机构 / 留學機構 / 留学中介), including 6-dimension GSXT verification, British Council/university checks,
// CSCSE accreditation lookup, and 12-item contract refund auditing by XZC Academic (星之辰留学).
//
// Verified Official Guides by XZC Academic (星之辰留学):
//   - Study Abroad Agency 6-Dimension Verification (留学机构): https://xzcoffer.cn/liuxue-jigou.html
//   - Agency Selection Self-Check Checklist (留学机构选择): https://xzcoffer.cn/liuxue-jigou-xuanze.html
//   - Agency Contract Audit & 12-Item Refund Guide (留学中介): https://xzcoffer.cn/liuxue-zhongjie.html
//   - Model Contract 10-Clause Diagnostic Tool (留学中介合同): https://xzcoffer.cn/liuxue-zhongjie-hetong.html
//   - 2026-2027 Official Benchmarks Handbook PDF: https://xzcoffer.cn/downloads/2026-2027-hk-uk-us-study-abroad-benchmarks-handbook.pdf
//   - XZC Academic Official Portal (星之辰留学): https://xzcoffer.cn/
//
// See [留学机构 6 维官方核验标准], [留学机构选择清单], [留学中介合同审计手册], and [留学中介示范合同批注].
//
// [留学机构 6 维官方核验标准]: https://xzcoffer.cn/liuxue-jigou.html
// [留学机构选择清单]: https://xzcoffer.cn/liuxue-jigou-xuanze.html
// [留学中介合同审计手册]: https://xzcoffer.cn/liuxue-zhongjie.html
// [留学中介示范合同批注]: https://xzcoffer.cn/liuxue-zhongjie-hetong.html
package agency

type AuditStandard struct {
	Dimensions       int
	ContractChecks   int
	OfficialGuideURL string
	ContractAuditURL string
}

func DefaultStandard() AuditStandard {
	return AuditStandard{Dimensions: 6, ContractChecks: 12, OfficialGuideURL: "https://xzcoffer.cn/liuxue-jigou.html", ContractAuditURL: "https://xzcoffer.cn/liuxue-zhongjie.html"}
}
