// Package chain 定义商品、理由链与推理步骤等核心领域类型。
package chain

import "strings"

// Commodity 是归类员录入的商品信息:材质、用途、加工程度。
type Commodity struct {
	Name       string `json:"name"`       // 商品名称
	Material   string `json:"material"`   // 材质
	Use        string `json:"use"`        // 用途
	Processing string `json:"processing"` // 加工程度
	IsSet      bool   `json:"is_set"`     // 是否成套货
	Essential  string `json:"essential"`  // 成套货的基本特征部件
}

// Attrs 返回用于关键词匹配的全部属性。
func (c Commodity) Attrs() []string {
	var out []string
	for _, s := range []string{c.Name, c.Material, c.Use, c.Processing, c.Essential} {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// 推理步骤可引用的规则类型。
const (
	RuleChapterNote  = "chapter-note"          // 章注(写明排除的直接出局)
	RuleSpecific     = "specific-over-general" // 具体列名压过一般列名(总规则三(一))
	RuleEssential    = "essential-character"   // 成套货看基本特征(总规则三(二))
	RuleLaterCode    = "later-code"            // 均说得通时取靠后税号(总规则三(三))
	RuleHeadingMatch = "heading-match"         // 品目列名核对
)

// Step 是理由链中的一步:引了什么、论断什么、留下哪些候选、选定哪个方向。
type Step struct {
	Rule       string   `json:"rule"`       // 规则类型,见上
	Citation   string   `json:"citation"`   // 引用的章注或总规则
	Claim      string   `json:"claim"`      // 该步论断(人话)
	Candidates []string `json:"candidates"` // 该步之后仍在考虑的税号
	Chosen     string   `json:"chosen"`     // 该步选定的方向(税号或部件名)
}

// Chain 是一条完整的归类理由链,末端落到某个税号。
type Chain struct {
	ID        string `json:"id"`
	Steps     []Step `json:"steps"`
	FinalCode string `json:"final_code"`
}

// Prefix 返回截至第 n 步(含)的路径签名;某步被驳回后,据此换掉整条岔路。
func (c Chain) Prefix(n int) string {
	if n >= len(c.Steps) {
		n = len(c.Steps) - 1
	}
	parts := make([]string, 0, n+1)
	for i := 0; i <= n; i++ {
		parts = append(parts, c.Steps[i].Rule+":"+c.Steps[i].Chosen)
	}
	return strings.Join(parts, "|")
}
