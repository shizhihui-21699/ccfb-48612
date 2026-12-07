// Package api 提供归类核验服务的 HTTP 接口。
package api

import (
	"encoding/json"
	"net/http"

	"classifier/internal/chain"
	"classifier/internal/engine"
)

// Server 是 HTTP 服务。
type Server struct {
	eng *engine.Engine
	mux *http.ServeMux
}

// New 构造服务并注册路由。
func New(eng *engine.Engine) *Server {
	s := &Server{eng: eng, mux: http.NewServeMux()}
	s.mux.HandleFunc("POST /api/classify", s.classify)
	s.mux.HandleFunc("GET /api/cases", s.list)
	s.mux.HandleFunc("GET /api/cases/{id}", s.get)
	s.mux.HandleFunc("POST /api/cases/{id}/approve", s.approve)
	s.mux.HandleFunc("POST /api/cases/{id}/reject", s.reject)
	return s
}

// Handler 返回根 handler。
func (s *Server) Handler() http.Handler { return s.mux }

// classify 录入商品(材质、用途、加工程度等),跑归类核验。
func (s *Server) classify(w http.ResponseWriter, r *http.Request) {
	var c chain.Commodity
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeErr(w, http.StatusBadRequest, "请求体不是合法的商品信息: "+err.Error())
		return
	}
	if c.Name == "" {
		writeErr(w, http.StatusBadRequest, "商品名称不能为空")
		return
	}
	writeJSON(w, http.StatusOK, s.eng.Classify(c))
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.eng.List())
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	cs, ok := s.eng.Get(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "案件不存在")
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

// approve 归类员点头,定案。
func (s *Server) approve(w http.ResponseWriter, r *http.Request) {
	cs, err := s.eng.Approve(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

// reject 归类员不点头,退回换路重推。
func (s *Server) reject(w http.ResponseWriter, r *http.Request) {
	cs, err := s.eng.Reject(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
