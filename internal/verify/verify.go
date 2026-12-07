// Package verify 逐步核对模型理由链中每一步引用的注释与规则:
// 章注写明排除的直接出局;具体列名压过一般列名;成套货看基本特征;
// 两个税号都说得通时取靠后的。
package verify

import (
	"fmt"
	"strconv"
	"strings"

	"classifier/internal/chain"
	"classifier/internal/tariff"
)

// Verdict 是一步的核验结论。
type Verdict struct {
	Step   int    `json:"step"`
	Rule   string `json:"rule"`
	OK     bool   `json:"ok"`
	Reason string `json:"reason"`
}

// Result 是整条理由链的核验结论;FailedAt 为首个被驳回的步骤,-1 表示全部通过。
type Result struct {
	OK       bool      `json:"ok"`
	Verdicts []Verdict `json:"verdicts"`
	FailedAt int       `json:"failed_at"`
}

// Verifier 依托税则库做核验。
type Verifier struct {
	sch *tariff.Schedule
}

// New 构造核验器。
func New(sch *tariff.Schedule) *Verifier { return &Verifier{sch: sch} }

// Verify 按步核验;遇到首个站不住的步即停,返回该步位置供引擎退回换路。
func (v *Verifier) Verify(c chain.Commodity, ch chain.Chain) Result {
	res := Result{OK: true, FailedAt: -1}
	attrs := c.Attrs()
	for i, st := range ch.Steps {
		vd := Verdict{Step: i, Rule: st.Rule, OK: true, Reason: "成立"}
		var reason string
		switch st.Rule {
		case chain.RuleChapterNote:
			reason = v.checkChapterNote(st, attrs)
		case chain.RuleSpecific:
			reason = v.checkSpecific(st, attrs)
		case chain.RuleEssential:
			reason = v.checkEssential(c, st)
		case chain.RuleLaterCode:
			reason = v.checkLaterCode(st)
		case chain.RuleHeadingMatch:
			reason = v.checkHeadingMatch(st, attrs)
		default:
			reason = fmt.Sprintf("未知规则类型 %q", st.Rule)
		}
		if reason != "" {
			vd.OK = false
			vd.Reason = reason
			res.Verdicts = append(res.Verdicts, vd)
			res.OK = false
			res.FailedAt = i
			return res
		}
		res.Verdicts = append(res.Verdicts, vd)
	}
	if reason := v.checkFinal(ch, attrs); reason != "" {
		at := len(ch.Steps) - 1
		res.Verdicts = append(res.Verdicts, Verdict{Step: at, Rule: "final", OK: false, Reason: reason})
		res.OK = false
		res.FailedAt = at
	}
	return res
}

// 章注步:引的注释得真实存在;候选落入被章注明确排除的章,直接出局。
func (v *Verifier) checkChapterNote(st chain.Step, attrs []string) string {
	if strings.HasPrefix(st.Citation, "章注") {
		if _, ok := v.sch.Note(st.Citation); !ok {
			return fmt.Sprintf("引用的%s在税则库中不存在,站不住", st.Citation)
		}
	}
	for _, code := range append(append([]string{}, st.Candidates...), st.Chosen) {
		h, ok := v.sch.Heading(code)
		if !ok {
			continue // 非税号(如部件名),跳过
		}
		if n, hit := v.sch.ExcludingNote(h.Chapter(), attrs); hit {
			return fmt.Sprintf("%s明确排除该商品(%s),%s直接出局", n.ID, n.Text, h.Code)
		}
	}
	return ""
}

// 具体列名压过一般列名:所选候选的列名命中数不得输给任何其他候选。
func (v *Verifier) checkSpecific(st chain.Step, attrs []string) string {
	chosen, max := -1, -1
	for _, code := range st.Candidates {
		h, ok := v.sch.Heading(code)
		if !ok {
			return fmt.Sprintf("候选税号%s不在税则库中", code)
		}
		score := h.Score(attrs)
		if code == st.Chosen {
			chosen = score
		}
		if score > max {
			max = score
		}
	}
	if chosen < 0 {
		return fmt.Sprintf("所选%s不在候选之中", st.Chosen)
	}
	if chosen < max {
		return fmt.Sprintf("存在更具体的列名(命中%d处,所选仅%d处),具体列名应压过一般列名", max, chosen)
	}
	return ""
}

// 成套货看基本特征:非成套货不适用;选定的部件须是基本特征。
func (v *Verifier) checkEssential(c chain.Commodity, st chain.Step) string {
	if !c.IsSet {
		return "该商品并非成套货,不适用基本特征规则"
	}
	if st.Chosen != c.Essential {
		return fmt.Sprintf("成套货应看基本特征:应为%q而非%q", c.Essential, st.Chosen)
	}
	return ""
}

// 两个税号都说得通时取靠后的。
func (v *Verifier) checkLaterCode(st chain.Step) string {
	if len(st.Candidates) == 0 {
		return "没有可比较的候选税号"
	}
	last := st.Candidates[0]
	for _, code := range st.Candidates[1:] {
		if compareCode(code, last) > 0 {
			last = code
		}
	}
	if st.Chosen != last {
		return fmt.Sprintf("几个税号都说得通时应取靠后的%s,而非%s", last, st.Chosen)
	}
	return ""
}

// 品目列名核对:税号得在税则库中、所属章未排除该商品、列名与属性对得上。
func (v *Verifier) checkHeadingMatch(st chain.Step, attrs []string) string {
	h, ok := v.sch.Heading(st.Chosen)
	if !ok {
		return fmt.Sprintf("所选税号%s不在税则库中", st.Chosen)
	}
	if n, hit := v.sch.ExcludingNote(h.Chapter(), attrs); hit {
		return fmt.Sprintf("%s明确排除该商品(%s),%s直接出局", n.ID, n.Text, h.Code)
	}
	if h.Score(attrs) == 0 {
		return fmt.Sprintf("品目%s(%s)的列名与商品属性对不上", h.Code, h.Description)
	}
	return ""
}

// 全链通过后再核对最终税号本身:真实存在、未被章注排除、与末步选定一致。
func (v *Verifier) checkFinal(ch chain.Chain, attrs []string) string {
	h, ok := v.sch.Heading(ch.FinalCode)
	if !ok {
		return fmt.Sprintf("最终税号%s不在税则库中", ch.FinalCode)
	}
	if n, hit := v.sch.ExcludingNote(h.Chapter(), attrs); hit {
		return fmt.Sprintf("%s明确排除该商品,最终税号%s出局", n.ID, h.Code)
	}
	last := ch.Steps[len(ch.Steps)-1]
	if _, isCode := v.sch.Heading(last.Chosen); isCode && last.Chosen != ch.FinalCode {
		return fmt.Sprintf("末步选定%s与最终税号%s不一致", last.Chosen, ch.FinalCode)
	}
	return ""
}

// compareCode 按税号数值比较先后,如 6110.30 靠后于 6110.20。
func compareCode(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		na, _ := strconv.Atoi(pa[i])
		nb, _ := strconv.Atoi(pb[i])
		if na != nb {
			return na - nb
		}
	}
	return len(pa) - len(pb)
}
