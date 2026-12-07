// Package engine 驱动主流程:模型提议 -> 逐步核验 -> 驳回回溯 -> 归类员点头。
package engine

import (
	"errors"
	"fmt"
	"sync"

	"classifier/internal/chain"
	"classifier/internal/model"
	"classifier/internal/tariff"
	"classifier/internal/verify"
)

// Status 是案件状态。
type Status string

const (
	StatusPending  Status = "待确认"      // 理由链核验通过,待归类员点头
	StatusPractice Status = "待确认-按常见做法" // 模型拿不准,按常见做法暂定,待归类员点头
	StatusManual   Status = "待人工归类"    // 模型无路可走且无常见做法可循
	StatusApproved Status = "已确认"      // 归类员点头,定案
	StatusRejected Status = "已驳回"      // 归类员不点头(随即换路重推)
)

// maxAttempts 限制单案换路重推的次数,防止死循环。
const maxAttempts = 6

// Attempt 是一次"提议+核验"。
type Attempt struct {
	Chain  chain.Chain  `json:"chain"`
	Result verify.Result `json:"result"`
}

// Case 是一件归类案件,保留全部尝试与驳回路径。
type Case struct {
	ID        string          `json:"id"`
	Commodity chain.Commodity `json:"commodity"`
	Attempts  []Attempt       `json:"attempts"`
	Rejected  []string        `json:"rejected_paths"`
	FinalCode string          `json:"final_code"`
	Status    Status          `json:"status"`
	Note      string          `json:"note"`
}

// Engine 是归类核验引擎。
type Engine struct {
	model *model.Stub
	vf    *verify.Verifier
	sch   *tariff.Schedule

	mu    sync.Mutex
	seq   int
	cases map[string]*Case
}

// New 构造引擎。
func New(m *model.Stub, vf *verify.Verifier, sch *tariff.Schedule) *Engine {
	return &Engine{model: m, vf: vf, sch: sch, cases: map[string]*Case{}}
}

// Classify 录入商品并跑归类核验,返回待归类员点头的案件。
func (e *Engine) Classify(c chain.Commodity) *Case {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.seq++
	cs := &Case{ID: fmt.Sprintf("C%04d", e.seq), Commodity: c, Status: StatusPending}
	e.cases[cs.ID] = cs
	e.runLocked(cs)
	return cs
}

// runLocked 逐条向模型要理由链并核验;某步驳回则记下该路径,退回换条路再推。
func (e *Engine) runLocked(cs *Case) {
	for len(cs.Attempts) < maxAttempts {
		tried := make([]string, 0, len(cs.Attempts))
		for _, a := range cs.Attempts {
			tried = append(tried, a.Chain.ID)
		}
		ch, ok := e.model.Propose(cs.Commodity, tried, cs.Rejected)
		if !ok {
			e.practiceLocked(cs)
			return
		}
		res := e.vf.Verify(cs.Commodity, ch)
		cs.Attempts = append(cs.Attempts, Attempt{Chain: ch, Result: res})
		if res.OK {
			cs.FinalCode = ch.FinalCode
			cs.Status = StatusPending
			cs.Note = "理由链逐步核验通过,待归类员确认"
			return
		}
		// 某步被驳回:记录截至该步的路径,下一步换条路走。
		cs.Rejected = append(cs.Rejected, ch.Prefix(res.FailedAt))
	}
	e.practiceLocked(cs)
}

// practiceLocked 模型无路可走或屡推不过:拿不准,按常见做法来。
func (e *Engine) practiceLocked(cs *Case) {
	if code, ok := e.sch.Practice[cs.Commodity.Use]; ok {
		cs.FinalCode = code
		cs.Status = StatusPractice
		cs.Note = fmt.Sprintf("模型未给出能通过核验的理由链,按常见做法暂归%s,待归类员确认", code)
		return
	}
	cs.FinalCode = ""
	cs.Status = StatusManual
	cs.Note = "模型无路可走且无常见做法可循,需人工归类"
}

// Approve 归类员点头,定案。
func (e *Engine) Approve(id string) (*Case, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	cs, ok := e.cases[id]
	if !ok {
		return nil, errors.New("案件不存在")
	}
	if cs.Status != StatusPending && cs.Status != StatusPractice {
		return nil, fmt.Errorf("当前状态[%s]不能确认", cs.Status)
	}
	cs.Status = StatusApproved
	cs.Note = "归类员已确认,定案"
	return cs, nil
}

// Reject 归类员不点头:驳回当前结论,退回模型换路重推。
func (e *Engine) Reject(id string) (*Case, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	cs, ok := e.cases[id]
	if !ok {
		return nil, errors.New("案件不存在")
	}
	if cs.Status != StatusPending && cs.Status != StatusPractice {
		return nil, fmt.Errorf("当前状态[%s]不能驳回", cs.Status)
	}
	if n := len(cs.Attempts); n > 0 {
		last := cs.Attempts[n-1].Chain
		cs.Rejected = append(cs.Rejected, last.Prefix(len(last.Steps)-1))
	}
	cs.Status = StatusRejected
	cs.Note = "归类员驳回,换路重推"
	e.runLocked(cs)
	return cs, nil
}

// Get 查一件案件。
func (e *Engine) Get(id string) (*Case, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	cs, ok := e.cases[id]
	return cs, ok
}

// List 列出全部案件。
func (e *Engine) List() []*Case {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]*Case, 0, len(e.cases))
	for _, cs := range e.cases {
		out = append(out, cs)
	}
	return out
}
