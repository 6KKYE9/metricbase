package store

import (
	"testing"
	"time"
)

func TestSeriesAddRange(t *testing.T) {
	s := NewSeries(0)
	base := time.Unix(1000, 0)
	s.Add(Point{base, 1})
	s.Add(Point{base.Add(time.Minute), 2})
	s.Add(Point{base.Add(2 * time.Minute), 3})
	got := s.Range(base, base.Add(time.Minute))
	if len(got) != 2 {
		t.Fatalf("区间应取 2 点，实际 %d", len(got))
	}
}

func TestSeriesCap(t *testing.T) {
	s := NewSeries(2)
	for i := 0; i < 5; i++ {
		s.Add(Point{time.Unix(int64(i), 0), float64(i)})
	}
	if len(s.Range(time.Unix(0, 0), time.Unix(100, 0))) != 2 {
		t.Fatal("超过 cap 应该只留最新 2 点")
	}
}

func TestAggregate(t *testing.T) {
	s := NewSeries(0)
	base := time.Unix(1000, 0)
	s.Add(Point{base, 1})
	s.Add(Point{base.Add(time.Minute), 2})
	s.Add(Point{base.Add(2 * time.Minute), 3})

	if v, ok := s.Aggregate(base, base.Add(2*time.Minute), Sum); !ok || v != 6 {
		t.Fatalf("sum 应为 6，实际 %v %v", v, ok)
	}
	if v, ok := s.Aggregate(base, base.Add(2*time.Minute), Avg); !ok || v != 2 {
		t.Fatalf("avg 应为 2，实际 %v", v)
	}
	if v, ok := s.Aggregate(base, base.Add(2*time.Minute), Max); !ok || v != 3 {
		t.Fatalf("max 应为 3，实际 %v", v)
	}
	if v, ok := s.Aggregate(base, base.Add(2*time.Minute), Min); !ok || v != 1 {
		t.Fatalf("min 应为 1，实际 %v", v)
	}
	if v, ok := s.Aggregate(base, base.Add(2*time.Minute), Count); !ok || v != 3 {
		t.Fatalf("count 应为 3，实际 %v", v)
	}
	if _, ok := s.Aggregate(base, base.Add(2*time.Minute), AggKind(99)); ok {
		t.Fatal("未知聚合类型不该返回 ok")
	}
}

func TestDBQueryEmpty(t *testing.T) {
	db := New(0)
	if _, ok := db.Query("不存在", time.Unix(0, 0), time.Unix(1, 0), Sum); ok {
		t.Fatal("查不存在的指标不该有值")
	}
}

func TestDBWriteQuery(t *testing.T) {
	db := New(0)
	base := time.Unix(1000, 0)
	db.Write("t", Point{base, 10})
	db.Write("t", Point{base.Add(time.Minute), 20})
	if v, ok := db.Query("t", base, base.Add(time.Minute), Avg); !ok || v != 15 {
		t.Fatalf("avg 应为 15，实际 %v %v", v, ok)
	}
	if len(db.Names()) != 1 || db.Names()[0] != "t" {
		t.Fatalf("Names 应为 [t]，实际 %v", db.Names())
	}
}
