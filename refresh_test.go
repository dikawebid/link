package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

type fakeRepo struct {
	status  int
	stars   int
	license string
	release string
	name    string
}

func fakeGitHub(t *testing.T, r *fakeRepo) *GitHub {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/repos/Cosmo/pectin":
			if r.status != 0 {
				w.WriteHeader(r.status)
				return
			}
			fmt.Fprintf(w, `{"name":%q,"full_name":"Cosmo/%s","html_url":"https://github.com/Cosmo/%s","description":"macOS on a Pi","language":"C","stargazers_count":%d,"forks_count":59,"created_at":"2026-12-16T00:00:00Z","pushed_at":"2026-12-20T00:00:00Z","owner":{"login":"Cosmo"},"license":{"spdx_id":%q},"topics":["raspberry-pi","macos"]}`, r.name, r.name, r.name, r.stars, r.license)
		case "/repos/Cosmo/" + r.name + "/releases/latest":
			if r.release == "" {
				http.NotFound(w, req)
				return
			}
			fmt.Fprintf(w, `{"tag_name":%q,"published_at":"2026-12-24T10:00:00Z"}`, r.release)
		default:
			http.NotFound(w, req)
		}
	}))
	t.Cleanup(srv.Close)
	return &GitHub{APIBase: srv.URL, Client: srv.Client()}
}

var pectinSrc, _ = ParseSource("https://github.com/Cosmo/pectin")

func TestRefresh(t *testing.T) {
	dir := t.TempDir()
	r := &fakeRepo{stars: 1064, license: "MIT", name: "pectin"}
	gh := fakeGitHub(t, r)
	ctx := context.Background()
	d1 := time.Date(2026, 12, 25, 18, 0, 0, 0, time.UTC)

	// first check creates the file, no history yet
	if ch, err := refreshOne(ctx, gh, dir, "pectin", pectinSrc, d1); err != nil || !ch {
		t.Fatalf("first: %v %v", ch, err)
	}
	d, _ := loadData(dataPath(dir, "pectin"))
	if d.Stars != 1064 || d.LatestRelease != "" || d.UpdatedAt != "2026-12-25" || len(d.History) != 0 || d.Topics[0] != "macos" {
		t.Fatalf("first data: %+v", d)
	}

	// nothing changed: file untouched
	if ch, _ := refreshOne(ctx, gh, dir, "pectin", pectinSrc, d1.Add(24*time.Hour)); ch {
		t.Error("no change expected")
	}

	// small star move: numbers update, noted only as a quiet daily number
	r.stars = 1080
	refreshOne(ctx, gh, dir, "pectin", pectinSrc, d1.Add(48*time.Hour))
	d, _ = loadData(dataPath(dir, "pectin"))
	if d.Stars != 1080 || len(d.History) != 1 || d.UpdatedAt != "2026-12-27" {
		t.Fatalf("small move: %+v", d)
	}
	if c := d.History[0].Changes; len(c) != 1 || !c[0].Minor || c[0].Field != "stars" || c[0].From != "1.064" || c[0].To != "1.080" {
		t.Fatalf("small move history: %+v", c)
	}

	// release, license and a big star move (vs 1064 baseline) are noted
	r.stars, r.license, r.release = 1200, "Apache-2.0", "v0.1.0"
	refreshOne(ctx, gh, dir, "pectin", pectinSrc, d1.Add(72*time.Hour))
	d, _ = loadData(dataPath(dir, "pectin"))
	if len(d.History) != 2 || d.History[0].Date != "2026-12-28" {
		t.Fatalf("history: %+v", d.History)
	}
	got := map[string]Change{}
	for _, c := range d.History[0].Changes {
		got[c.Field] = c
	}
	if got["latest_release"].To != "v0.1.0" || got["license"].From != "MIT" || got["stars"].From != "1.064" || got["stars"].To != "1.200" || got["stars"].Minor {
		t.Errorf("changes: %+v", d.History[0].Changes)
	}

	// API error: nothing written
	r.status = 500
	before, _ := os.ReadFile(dataPath(dir, "pectin"))
	if _, err := refreshOne(ctx, gh, dir, "pectin", pectinSrc, d1.Add(96*time.Hour)); err == nil {
		t.Error("expected error on HTTP 500")
	}
	after, _ := os.ReadFile(dataPath(dir, "pectin"))
	if string(before) != string(after) {
		t.Error("file changed on API error")
	}

	// 404: marked unavailable, old facts kept
	r.status = 404
	refreshOne(ctx, gh, dir, "pectin", pectinSrc, d1.Add(120*time.Hour))
	d, _ = loadData(dataPath(dir, "pectin"))
	if d.Available || d.Stars != 1200 || d.History[0].Changes[0].Field != "available" {
		t.Errorf("404: %+v", d)
	}
}

func TestCountMoved(t *testing.T) {
	for _, c := range []struct {
		from, to int
		want     bool
	}{{1064, 1080, false}, {1064, 1120, true}, {50000, 50099, false}, {50000, 50100, true}, {0, 3, false}, {0, 5, true}} {
		if countMoved(c.from, c.to) != c.want {
			t.Errorf("%d->%d", c.from, c.to)
		}
	}
}
