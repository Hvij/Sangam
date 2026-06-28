package s3

import "testing"

func TestPathMatcherHivePartitions(t *testing.T) {
	m, err := NewPathMatcher("events/year={year}/month={month}/day={day}/*.parquet")
	if err != nil {
		t.Fatal(err)
	}
	ok, parts := m.Match("events/year=2024/month=01/day=15/part-000.parquet")
	if !ok {
		t.Fatal("expected match")
	}
	if parts["year"] != "2024" || parts["month"] != "01" || parts["day"] != "15" {
		t.Fatalf("partitions = %#v", parts)
	}
}

func TestPathMatcherBarePlaceholder(t *testing.T) {
	m, err := NewPathMatcher("{year}/{month}/*.csv")
	if err != nil {
		t.Fatal(err)
	}
	ok, parts := m.Match("2024/06/data.csv")
	if !ok {
		t.Fatal("expected match")
	}
	if parts["year"] != "2024" || parts["month"] != "06" {
		t.Fatalf("partitions = %#v", parts)
	}
}

func TestPathMatcherNoMatch(t *testing.T) {
	m, err := NewPathMatcher("events/year={year}/*.parquet")
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := m.Match("events/month=01/x.parquet"); ok {
		t.Fatal("expected no match")
	}
}

func TestStaticPrefix(t *testing.T) {
	got := StaticPrefix("events/year={year}/month={month}/*.parquet")
	if got != "events" {
		t.Fatalf("prefix = %q", got)
	}
}
