package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kkye69/metricbase/internal/store"
)

func newTestServer() *Server {
	db := store.New(0)
	srv := New(db)
	// 预置一些数据
	base := int64(1000)
	db.Write("cpu", store.Point{TS: time.Unix(base, 0), Val: 1})
	db.Write("cpu", store.Point{TS: time.Unix(base+60, 0), Val: 2})
	db.Write("cpu", store.Point{TS: time.Unix(base+120, 0), Val: 3})
	return srv
}

func TestWriteAndQuery(t *testing.T) {
	srv := newTestServer()
	s := httptest.NewServer(srv.Handler())
	defer s.Close()

	// 先写一个新点
	resp, err := http.Post(s.URL+"/write", "application/json",
		strings.NewReader(`{"name":"mem","value":42,"ts":2000}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("write 返回 %d", resp.StatusCode)
	}

	// 查聚合
	r, err := http.Get(s.URL + "/query?name=cpu&agg=sum&start=900&end=2000")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(r.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out["value"] != float64(6) {
		t.Fatalf("cpu sum 应为 6，实际 %v", out["value"])
	}

	// 查不存在的指标
	r2, err := http.Get(s.URL + "/query?name=nope&agg=sum&start=0&end=9999999999")
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Body.Close()
	var out2 map[string]any
	if err := json.NewDecoder(r2.Body).Decode(&out2); err != nil {
		t.Fatal(err)
	}
	if out2["found"] != false {
		t.Fatal("不存在的指标 found 应为 false")
	}
}

func TestQueryBadAgg(t *testing.T) {
	srv := newTestServer()
	s := httptest.NewServer(srv.Handler())
	defer s.Close()
	r, _ := http.Get(s.URL + "/query?name=cpu&agg=bogus&start=0&end=9999999999")
	if r.StatusCode != 400 {
		t.Fatalf("错误 agg 应 400，实际 %d", r.StatusCode)
	}
}

func TestPointsEndpoint(t *testing.T) {
	srv := newTestServer()
	s := httptest.NewServer(srv.Handler())
	defer s.Close()
	r, err := http.Get(s.URL + "/points?name=cpu&start=1000&end=1100")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(r.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	pts, ok := out["points"].([]any)
	if !ok || len(pts) != 2 {
		t.Fatalf("points 应返回 2 个，实际 %v", out["points"])
	}
}
