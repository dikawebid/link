package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseSource(t *testing.T) {
	cases := []struct{ in, kind, full, name, owner, url string }{
		{"https://github.com/Cosmo/pectin", "github", "Cosmo/pectin", "pectin", "Cosmo", "https://github.com/Cosmo/pectin"},
		{"https://gitlab.com/gitlab-org/cli/-/tree/main", "gitlab", "gitlab.com/gitlab-org/cli", "cli", "gitlab-org", "https://gitlab.com/gitlab-org/cli"},
		{"gitlab.com/group/sub/proj.git", "gitlab", "gitlab.com/group/sub/proj", "proj", "group", "https://gitlab.com/group/sub/proj"},
		{"https://codeberg.org/forgejo/forgejo/src/branch/main/README.md", "gitea", "codeberg.org/forgejo/forgejo", "forgejo", "forgejo", "https://codeberg.org/forgejo/forgejo"},
		{"https://www.npmjs.com/package/zod?activeTab=readme#x", "web", "npmjs.com/package/zod", "zod", "npmjs", "https://npmjs.com/package/zod"},
		{"https://ollama.com/", "web", "ollama.com", "ollama", "ollama.com", "https://ollama.com"},
	}
	for _, c := range cases {
		s, err := ParseSource(c.in)
		if err != nil || s.Kind != c.kind || s.FullName != c.full || s.Name != c.name || s.Owner != c.owner || s.URL != c.url {
			t.Errorf("%s: got %+v err=%v", c.in, s, err)
		}
	}
	for _, bad := range []string{"", "ftp://x.com/a", "http://localhost:8080/", "http://192.168.1.10/admin", "https://169.254.169.254/latest", "http://router.local/", "https://user:pw@example.com/", "https://example.com:8443/x", "https://github.com/onlyowner"} {
		if _, err := ParseSource(bad); err == nil {
			t.Errorf("%q: expected error", bad)
		}
	}
}

func TestPageText(t *testing.T) {
	page := `<html><head><title>Ollama &amp; kawan</title><meta property="og:image" content="/og.png"><meta name="description" content="Jalankan LLM lokal"><style>.x{}</style></head>
<body><nav>Menu</nav><h1>Ollama</h1><p>Jalankan <b>model</b> di laptop.</p><script>evil()</script><footer>©</footer></body></html>`
	got := pageText(page)
	if got != "Ollama\n\nJalankan model di laptop." {
		t.Errorf("pageText: %q", got)
	}
}

func fakeHosts(t *testing.T) (*GitHub, *string) {
	page := new(string)
	*page = `<html><head><title>Produk Keren</title><meta property="og:description" content="Alat untuk X"><meta property="og:image" content="/img/hero.png"></head><body><h1>Produk Keren</h1><p>Isi pertama.</p><img src="shot.jpg" alt="Layar"><iframe src="https://www.youtube.com/embed/dQw4w9WgXcQ"></iframe></body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/projects/group%2Fsub%2Fproj" || r.URL.RawPath == "/api/v4/projects/group%2Fsub%2Fproj":
			fmt.Fprint(w, `{"path_with_namespace":"group/sub/proj","web_url":"https://gitlab.com/group/sub/proj","description":"CLI keren","star_count":321,"forks_count":12,"topics":["cli"],"default_branch":"main","created_at":"2025-01-01T00:00:00Z","last_activity_at":"2026-12-20T00:00:00Z","license":{"key":"mit","nickname":""}}`)
		case strings.HasSuffix(r.URL.Path, "/languages"):
			fmt.Fprint(w, `{"Go":80.5,"Shell":19.5}`)
		case strings.HasSuffix(r.URL.Path, "/releases") && strings.Contains(r.URL.Path, "/api/v4/"):
			fmt.Fprint(w, `[{"tag_name":"v2.0.0","released_at":"2026-12-01T00:00:00Z"}]`)
		case r.URL.Path == "/api/v1/repos/forgejo/forgejo":
			fmt.Fprint(w, `{"full_name":"forgejo/forgejo","html_url":"https://codeberg.org/forgejo/forgejo","description":"Forge","website":"https://forgejo.org","language":"Go","stars_count":3000,"forks_count":500,"default_branch":"forgejo","licenses":["GPL-3.0-or-later"]}`)
		case r.URL.Path == "/api/v1/repos/forgejo/forgejo/topics":
			fmt.Fprint(w, `{"topics":["git","forge"]}`)
		case r.URL.Path == "/api/v1/repos/forgejo/forgejo/releases/latest":
			http.NotFound(w, r)
		case r.URL.Path == "/produk":
			fmt.Fprint(w, *page)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	g := &GitHub{Client: srv.Client(), Web: srv.Client(), HostBase: map[string]string{"gitlab.com": srv.URL, "codeberg.org": srv.URL, "contoh.id": srv.URL}}
	return g, page
}

func TestForgeMeta(t *testing.T) {
	g, _ := fakeHosts(t)
	ctx := context.Background()
	info, err := g.FetchSourceMeta(ctx, mustSrc("gitlab.com/group/sub/proj"))
	if err != nil || info.Stars != 321 || info.Language != "Go" || info.License != "MIT" || info.LatestRelease != "v2.0.0" || info.FullName != "gitlab.com/group/sub/proj" {
		t.Errorf("gitlab: %+v %v", info, err)
	}
	info, err = g.FetchSourceMeta(ctx, mustSrc("https://codeberg.org/forgejo/forgejo"))
	if err != nil || info.Stars != 3000 || info.License != "GPL-3.0-or-later" || info.LatestRelease != "" || len(info.Topics) != 2 || info.Homepage != "https://forgejo.org" {
		t.Errorf("gitea: %+v %v", info, err)
	}
}

func TestWebSourceAndRefresh(t *testing.T) {
	g, page := fakeHosts(t)
	src := Source{Kind: "web", Host: "contoh.id", Owner: "contoh", Name: "produk", FullName: "contoh.id/produk", URL: g.HostBase["contoh.id"] + "/produk"}
	info, text, err := g.FetchSource(context.Background(), src)
	if err != nil || info.Title != "Produk Keren" || info.Description != "Alat untuk X" || !strings.Contains(text, "Isi pertama.") {
		t.Fatalf("web: %+v %q %v", info, text, err)
	}
	m := mediaFor(info, text)
	if len(m) != 3 || !strings.HasSuffix(m[0].URL, "/img/hero.png") || m[1].Kind != "youtube" || !strings.HasSuffix(m[2].URL, "/shot.jpg") {
		t.Errorf("web media: %+v", m)
	}

	dir := t.TempDir()
	d1 := time.Date(2026, 12, 25, 18, 0, 0, 0, time.UTC)
	if ch, err := refreshOne(context.Background(), g, dir, "produk", src, d1); !ch || err != nil {
		t.Fatalf("first: %v %v", ch, err)
	}
	if ch, _ := refreshOne(context.Background(), g, dir, "produk", src, d1.Add(24*time.Hour)); ch {
		t.Error("same page should not count as a change")
	}
	*page = strings.Replace(*page, "Isi pertama.", "Isi baru dengan harga.", 1)
	if ch, _ := refreshOne(context.Background(), g, dir, "produk", src, d1.Add(48*time.Hour)); !ch {
		t.Fatal("changed page should be noted")
	}
	d, _ := loadData(dataPath(dir, "produk"))
	if d.ContentChanged != "2026-12-27" || len(d.History) != 1 || d.History[0].Changes[0].Field != "content" {
		t.Errorf("web history: %+v", d)
	}
}
