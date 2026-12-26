package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

func sampleReview() *Review {
	return &Review{
		Slug: "demo", Title: "Demo", Tagline: "Alat demo", Summary: "Pembuka review.", Category: "Dev",
		Tags: []string{"Gratis"}, Difficulty: "Mudah", Model: "model-a",
		GeneratedAt: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
		Repo:        RepoInfo{FullName: "o/demo", HTMLURL: "https://github.com/o/demo", Source: "github"},
		Verdict:     Verdict{SuitableIf: []string{"a"}, SkipIf: []string{"b"}},
		Audience:    []string{"Developer"},
		Features:    []NameDesc{{Name: "Cepat", Desc: "jalan cepat"}},
		Install:     []Step{{Title: "Pasang", Command: "go install"}},
		Conclusion:  "Layak dicoba.",
	}
}

func TestReviewEvents(t *testing.T) {
	r := sampleReview()
	first := ToMarkdown(r)
	if ev := reviewEvents(nil, first, "model-a"); len(ev) != 1 || ev[0].Field != "created" || ev[0].To != "model-a" {
		t.Fatalf("created: %+v", ev)
	}
	// Same content but a new date: nothing in the review itself changed.
	r.GeneratedAt = r.GeneratedAt.Add(48 * time.Hour)
	same := ToMarkdown(r)
	if ev := reviewEvents(first, same, "model-a"); len(ev) != 1 || ev[0].Field != "rewrite" || ev[0].To != "" {
		t.Fatalf("same: %+v", ev)
	}
	// Change some parts, drop one section, add one, switch model.
	r.Tags = []string{"Gratis", "Baru"}
	r.Features[0].Desc = "jalan lebih cepat"
	r.Conclusion = ""
	r.Security = []string{"Cek skripnya dulu"}
	r.Model = "model-b"
	second := ToMarkdown(r)
	ev := reviewEvents(first, second, "model-b")
	if len(ev) != 2 || ev[0].Field != "rewrite" || ev[1].Field != "model" || ev[1].From != "model-a" || ev[1].To != "model-b" {
		t.Fatalf("rewrite: %+v", ev)
	}
	want := "Tag, Fitur yang paling kepakai, Catatan keamanan (baru), Kesimpulan (dihapus)"
	if ev[0].To != want {
		t.Errorf("parts:\n got %q\nwant %q", ev[0].To, want)
	}
}

func TestAddHistoryPrunes(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	h := []HistItem{
		{Date: "2026-12-20", Changes: []Change{{Field: "stars", Minor: true}}},
		{Date: "2026-10-01", Changes: []Change{{Field: "stars", Minor: true}}}, // old, numbers only: dropped
		{Date: "2026-09-01", Changes: []Change{{Field: "license"}}},            // old but notable: kept
	}
	h = addHistory(h, now, []Change{{Field: "open_issues", Minor: true}})
	h = addHistory(h, now, []Change{{Field: "rewrite"}})
	if len(h) != 3 || h[0].Date != "2026-12-26" || len(h[0].Changes) != 2 || h[2].Date != "2026-09-01" {
		t.Fatalf("%+v", h)
	}
}

func TestWriteInitialDataKeepsHistory(t *testing.T) {
	dir := t.TempDir()
	d1 := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	info := RepoInfo{FullName: "o/demo", HTMLURL: "https://github.com/o/demo", Source: "github", MetaAvailable: true, Stars: 100, OpenIssues: 4, License: "MIT"}
	if err := writeInitialData(dir, "demo", info, d1, []Change{{Field: "created", Label: "Review ditulis", To: "m"}}); err != nil {
		t.Fatal(err)
	}
	info.Stars, info.OpenIssues, info.License = 102, 5, "Apache-2.0"
	if err := writeInitialData(dir, "demo", info, d1.Add(48*time.Hour), []Change{{Field: "rewrite", Label: "Review ditulis ulang", To: "Fitur"}}); err != nil {
		t.Fatal(err)
	}
	d, err := loadData(dataPath(dir, "demo"))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.History) != 2 || d.History[1].Changes[0].Field != "created" {
		t.Fatalf("history: %+v", d.History)
	}
	var fields []string
	for _, c := range d.History[0].Changes {
		fields = append(fields, c.Field)
	}
	if got := strings.Join(fields, ","); got != "rewrite,license,stars,open_issues" {
		t.Errorf("rewrite day: %s", got)
	}
	if d.NotedStars != 100 { // a 2-star move is not a noted move
		t.Errorf("noted stars %d", d.NotedStars)
	}
}

func TestHistoryOnlyFileThenRefresh(t *testing.T) {
	dir := t.TempDir()
	d1 := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	// Review written while GitHub facts could not be read: only the event is kept.
	if err := writeInitialData(dir, "pectin", RepoInfo{Source: "github"}, d1, []Change{{Field: "created", Label: "Review ditulis"}}); err != nil {
		t.Fatal(err)
	}
	d, _ := loadData(dataPath(dir, "pectin"))
	if d.FullName != "" || len(d.History) != 1 {
		t.Fatalf("history-only file: %+v", d)
	}
	// The first refresh fills the facts, keeps the event and notes nothing else.
	gh := fakeGitHub(t, &fakeRepo{stars: 1064, license: "MIT", name: "pectin"})
	if ch, err := refreshOne(context.Background(), gh, dir, "pectin", pectinSrc, d1.Add(time.Hour)); err != nil || !ch {
		t.Fatalf("refresh: %v %v", ch, err)
	}
	d, _ = loadData(dataPath(dir, "pectin"))
	if d.FullName == "" || d.Stars != 1064 || len(d.History) != 1 || d.History[0].Changes[0].Field != "created" {
		t.Fatalf("after refresh: %+v", d)
	}
}
