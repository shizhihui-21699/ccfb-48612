// Package tariff 提供离线税则库:品目列名、章注与常见做法表。
// 行里机子连不上外头,数据以 JSON 内嵌进二进制,不依赖任何外部服务。
package tariff

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed tariff.json
var defaultJSON []byte

// Note 是一条章注;Excludes 中的关键词命中商品属性即视为本章明确排除。
type Note struct {
	ID       string   `json:"id"`
	Chapter  string   `json:"chapter"`
	Text     string   `json:"text"`
	Excludes []string `json:"excludes"`
}

// ExcludesAny 判断该注释是否明确排除具有这些属性的商品。
// 排除是单向的:商品属性里出现排除关键词才算命中
// (如属性"针织"命中排除词"针织";属性"瓷"不应命中排除词"金属陶瓷")。
func (n Note) ExcludesAny(attrs []string) bool {
	for _, kw := range n.Excludes {
		for _, a := range attrs {
			if kw != "" && strings.Contains(a, kw) {
				return true
			}
		}
	}
	return false
}

// Heading 是一个品目或子目。
type Heading struct {
	Code        string   `json:"code"`
	Description string   `json:"description"`
	Keywords    []string `json:"keywords"`
}

// Chapter 取税号前两位作为章号。
func (h Heading) Chapter() string {
	if len(h.Code) >= 2 {
		return h.Code[:2]
	}
	return h.Code
}

// Score 统计列名关键词命中商品属性的数量,用于具体列名优先的判断。
func (h Heading) Score(attrs []string) int {
	score := 0
	for _, kw := range h.Keywords {
		if matchAny([]string{kw}, attrs) {
			score++
		}
	}
	return score
}

func matchAny(kws, attrs []string) bool {
	for _, kw := range kws {
		for _, a := range attrs {
			if kw != "" && a != "" && (strings.Contains(a, kw) || strings.Contains(kw, a)) {
				return true
			}
		}
	}
	return false
}

// Schedule 是税则库。
type Schedule struct {
	Notes    []Note            `json:"notes"`
	Headings []Heading         `json:"headings"`
	Practice map[string]string `json:"practice"` // 用途 -> 常见做法税号

	noteByID   map[string]Note
	headByCode map[string]Heading
}

// Load 从 JSON 载入税则库。
func Load(data []byte) (*Schedule, error) {
	var s Schedule
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("解析税则库: %w", err)
	}
	s.noteByID = make(map[string]Note, len(s.Notes))
	for _, n := range s.Notes {
		s.noteByID[n.ID] = n
	}
	s.headByCode = make(map[string]Heading, len(s.Headings))
	for _, h := range s.Headings {
		s.headByCode[h.Code] = h
	}
	return &s, nil
}

// Default 返回内嵌的默认税则库。
func Default() *Schedule {
	s, err := Load(defaultJSON)
	if err != nil {
		panic(err)
	}
	return s
}

// Note 按编号查章注。
func (s *Schedule) Note(id string) (Note, bool) {
	n, ok := s.noteByID[id]
	return n, ok
}

// Heading 按税号查品目。
func (s *Schedule) Heading(code string) (Heading, bool) {
	h, ok := s.headByCode[code]
	return h, ok
}

// ExcludingNote 返回该章中明确排除此商品的章注,没有则 ok=false。
func (s *Schedule) ExcludingNote(chapter string, attrs []string) (Note, bool) {
	for _, n := range s.Notes {
		if n.Chapter == chapter && n.ExcludesAny(attrs) {
			return n, true
		}
	}
	return Note{}, false
}
