package store

import (
	"sort"
	"sync"
	"time"
)

// Point 是一个带时间戳的数值样本。
type Point struct {
	TS  time.Time
	Val float64
}

// Series 是单个指标的时序，按时间有序存。
type Series struct {
	mu  sync.RWMutex
	pts []Point
	cap int // 超过就丢最老的，0 表示不限
}

// NewSeries 新建一条序列，cap<=0 不限制容量。
func NewSeries(cap int) *Series {
	return &Series{cap: cap}
}

// Add 追加一个点。并发安全。
func (s *Series) Add(p Point) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pts = append(s.pts, p)
	if s.cap > 0 && len(s.pts) > s.cap {
		s.pts = s.pts[len(s.pts)-s.cap:]
	}
}

// Range 返回 [start, end] 闭区间内的点，slice 是副本。
func (s *Series) Range(start, end time.Time) []Point {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Point
	for _, p := range s.pts {
		if !p.TS.Before(start) && !p.TS.After(end) {
			out = append(out, p)
		}
	}
	return out
}

// Aggregate 对区间内点做聚合。
type AggKind int

const (
	Sum AggKind = iota
	Avg
	Max
	Min
	Count
)

func (k AggKind) String() string {
	switch k {
	case Sum:
		return "sum"
	case Avg:
		return "avg"
	case Max:
		return "max"
	case Min:
		return "min"
	case Count:
		return "count"
	}
	return "?"
}

// ParseAgg 把字符串解析成聚合类型。
func ParseAgg(s string) (AggKind, bool) {
	switch s {
	case "sum":
		return Sum, true
	case "avg":
		return Avg, true
	case "max":
		return Max, true
	case "min":
		return Min, true
	case "count":
		return Count, true
	}
	return 0, false
}

// Aggregate 在区间上算聚合，区间无点返回 (0, false)。
func (s *Series) Aggregate(start, end time.Time, k AggKind) (float64, bool) {
	pts := s.Range(start, end)
	if len(pts) == 0 {
		return 0, false
	}
	switch k {
	case Sum:
		var v float64
		for _, p := range pts {
			v += p.Val
		}
		return v, true
	case Avg:
		var v float64
		for _, p := range pts {
			v += p.Val
		}
		return v / float64(len(pts)), true
	case Max:
		v := pts[0].Val
		for _, p := range pts[1:] {
			if p.Val > v {
				v = p.Val
			}
		}
		return v, true
	case Min:
		v := pts[0].Val
		for _, p := range pts[1:] {
			if p.Val < v {
				v = p.Val
			}
		}
		return v, true
	case Count:
		return float64(len(pts)), true
	}
	return 0, false
}

// DB 是多个指标的存储。
type DB struct {
	mu     sync.RWMutex
	series map[string]*Series
	defCap int
}

// New 新建存储，默认每条序列容量 cap（<=0 不限）。
func New(cap int) *DB {
	return &DB{series: make(map[string]*Series), defCap: cap}
}

// Write 给某指标追加一个点。
func (db *DB) Write(name string, p Point) {
	db.mu.Lock()
	s, ok := db.series[name]
	if !ok {
		s = NewSeries(db.defCap)
		db.series[name] = s
	}
	db.mu.Unlock()
	s.Add(p)
}

// Query 查某指标区间并聚合。
func (db *DB) Query(name string, start, end time.Time, k AggKind) (float64, bool) {
	db.mu.RLock()
	s, ok := db.series[name]
	db.mu.RUnlock()
	if !ok {
		return 0, false
	}
	return s.Aggregate(start, end, k)
}

// Names 返回所有指标名（排序，便于稳定输出）。
func (db *DB) Names() []string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	out := make([]string, 0, len(db.series))
	for n := range db.series {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Points 返回某指标区间原始点（副本）。
func (db *DB) Points(name string, start, end time.Time) []Point {
	db.mu.RLock()
	s, ok := db.series[name]
	db.mu.RUnlock()
	if !ok {
		return nil
	}
	return s.Range(start, end)
}
