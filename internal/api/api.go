package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/kkye69/metricbase/internal/store"
)

// Server 包着存储和路由。
type Server struct {
	db  *store.DB
	mux *http.ServeMux
}

// New 建服务并注册路由。
func New(db *store.DB) *Server {
	s := &Server{db: db, mux: http.NewServeMux()}
	s.mux.HandleFunc("/write", s.handleWrite)
	s.mux.HandleFunc("/query", s.handleQuery)
	s.mux.HandleFunc("/series", s.handleSeries)
	s.mux.HandleFunc("/points", s.handlePoints)
	return s
}

// Handler 返回 http.Handler，方便单独测试或挂到别的 mux。
func (s *Server) Handler() http.Handler { return s.mux }

// Listen 起服务，addr 形如 ":8080"。
func (s *Server) Listen(addr string) error {
	srv := &http.Server{Addr: addr, Handler: s.mux, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}

// writeBody 是 /write 的请求体。
type writeBody struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	TS    int64   `json:"ts"` // unix 秒，0 表示现在
}

func (s *Server) handleWrite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "只接受 POST", http.StatusMethodNotAllowed)
		return
	}
	var b writeBody
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, "body 解析失败: "+err.Error(), http.StatusBadRequest)
		return
	}
	if b.Name == "" {
		http.Error(w, "name 不能为空", http.StatusBadRequest)
		return
	}
	ts := time.Now()
	if b.TS > 0 {
		ts = time.Unix(b.TS, 0)
	}
	s.db.Write(b.Name, store.Point{TS: ts, Val: b.Value})
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"ok":true}`))
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	name := q.Get("name")
	if name == "" {
		http.Error(w, "缺 name", http.StatusBadRequest)
		return
	}
	agg, ok := store.ParseAgg(q.Get("agg"))
	if !ok {
		http.Error(w, "agg 必须是 sum/avg/max/min/count", http.StatusBadRequest)
		return
	}
	start, end, err := parseWindow(q.Get("start"), q.Get("end"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	v, found := s.db.Query(name, start, end, agg)
	resp := map[string]any{"name": name, "agg": agg.String()}
	if found {
		resp["value"] = v
	} else {
		resp["value"] = nil
		resp["found"] = false
	}
	writeJSON(w, resp)
}

func (s *Server) handleSeries(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"series": s.db.Names()})
}

func (s *Server) handlePoints(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	name := q.Get("name")
	if name == "" {
		http.Error(w, "缺 name", http.StatusBadRequest)
		return
	}
	start, end, err := parseWindow(q.Get("start"), q.Get("end"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	pts := s.db.Points(name, start, end)
	out := make([]map[string]any, 0, len(pts))
	for _, p := range pts {
		out = append(out, map[string]any{"ts": p.TS.Unix(), "value": p.Val})
	}
	writeJSON(w, map[string]any{"name": name, "points": out})
}

// parseWindow 把 start/end 解析成时间区间。
// start/end 支持 unix 秒整数，或相对值如 "-1h"、"-30m"、"now"。
// 都不填默认查全部（1970~百年后）。
func parseWindow(startS, endS string) (time.Time, time.Time, error) {
	now := time.Now()
	end := now.Add(100 * 365 * 24 * time.Hour)
	if endS != "" {
		t, err := parseTimeOrRel(endS, now)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("end 解析失败: %w", err)
		}
		end = t
	}
	start := time.Unix(0, 0)
	if startS != "" {
		t, err := parseTimeOrRel(startS, now)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("start 解析失败: %w", err)
		}
		start = t
	}
	if start.After(end) {
		return time.Time{}, time.Time{}, fmt.Errorf("start 晚于 end")
	}
	return start, end, nil
}

func parseTimeOrRel(s string, now time.Time) (time.Time, error) {
	if s == "now" {
		return now, nil
	}
	if d, err := time.ParseDuration(s); err == nil {
		return now.Add(d), nil
	}
	if sec, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.Unix(sec, 0), nil
	}
	return time.Time{}, fmt.Errorf("不认识的格式 %q", s)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
