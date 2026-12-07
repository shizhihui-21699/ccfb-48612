// Package model 以一份写好的回话清单扮演离线模型:
// 行里机子连不上外头,真实模型就位前,由它按商品给出候选理由链。
package model

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"classifier/internal/chain"
)

//go:embed script.json
var defaultScript []byte

// Stub 是回话清单扮演的模型。
type Stub struct {
	chains map[string][]chain.Chain // 商品名 -> 候选理由链(按书写顺序)
}

// New 从 JSON 回话清单构造模型桩。
func New(script []byte) (*Stub, error) {
	var raw map[string][]chain.Chain
	if err := json.Unmarshal(script, &raw); err != nil {
		return nil, fmt.Errorf("解析回话清单: %w", err)
	}
	return &Stub{chains: raw}, nil
}

// Default 返回内嵌回话清单的模型桩。
func Default() *Stub {
	m, err := New(defaultScript)
	if err != nil {
		panic(err)
	}
	return m
}

// Propose 给出一条本案尚未试过、且不走已驳回路径的理由链。
// tried 为本案已试过的链 ID,rejected 为被核验驳回的路径前缀;
// 没有更多路径可走时返回 ok=false,由引擎按常见做法处理。
func (m *Stub) Propose(c chain.Commodity, tried, rejected []string) (chain.Chain, bool) {
	triedSet := make(map[string]bool, len(tried))
	for _, t := range tried {
		triedSet[t] = true
	}
	for _, ch := range m.chains[c.Name] {
		if triedSet[ch.ID] {
			continue
		}
		blocked := false
		for _, r := range rejected {
			if walksInto(ch, r) {
				blocked = true
				break
			}
		}
		if !blocked {
			return ch, true
		}
	}
	return chain.Chain{}, false
}

// Chains 列出某商品的全部候选理由链(供测试与演示)。
func (m *Stub) Chains(name string) []chain.Chain {
	return m.chains[name]
}

// walksInto 判断一条链是否走进了被驳回的路径前缀。
func walksInto(ch chain.Chain, prefix string) bool {
	for n := 0; n < len(ch.Steps); n++ {
		if ch.Prefix(n) == prefix {
			return true
		}
	}
	return false
}
