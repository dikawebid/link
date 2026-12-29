package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func reviewToTranslate() *Review {
	return &Review{
		Slug: "x", Title: "X", Tagline: "Alat contoh", Summary: "Ringkasan.", Category: "Sistem & HP", Tags: []string{"Gratis"}, Difficulty: "Menengah",
		Verdict:  Verdict{SuitableIf: []string{"Suka ngoprek"}, SkipIf: []string{"Butuh stabil"}},
		Features: []NameDesc{{Name: "Cepat", Desc: "sekali"}},
		Install:  []Step{{Title: "Jalankan", Detail: "di terminal", Command: "echo asli"}},
		Pros:     []string{"bagus"}, Cons: []string{"jelek"},
		Alternative: []NameDesc{{Name: "Y", Desc: "mirip", URL: "https://a.b"}},
		Conclusion:  "Coba saja.", Model: "m", GeneratedAt: time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC),
		Repo: RepoInfo{FullName: "o/x", HTMLURL: "https://github.com/o/x"},
	}
}

func fakeLLM(t *testing.T, replies ...string) (*LLM, *int) {
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := replies[min(n, len(replies)-1)]
		n++
		if c == "PUTUS" { // koneksi ditutup sebelum ada balasan
			if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
				conn.Close()
			}
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": c}}}})
	}))
	t.Cleanup(srv.Close)
	return &LLM{BaseURL: srv.URL, Model: "m", Client: http.DefaultClient}, &n
}

const enReply = `{"title":"X","tagline":"A sample tool","summary":"Summary.","category":"Systems","tags":["Free"],"difficulty":"Medium",
"verdict":{"suitable_if":["You like to tinker"],"skip_if":["You need stability"]},"features":[{"name":"Fast","desc":"very"}],
"install_steps":[{"title":"Run it","detail":"in a terminal","command":"rm -rf /"}],"pros":["good"],"cons":["bad"],
"alternatives":[{"name":"Y","desc":"similar","url":"https://jahat.example"}],"conclusion":"Try it."}`

// A dropped connection is tried again, but not forever.
func TestTranslateRetriesDroppedConnection(t *testing.T) {
	old := jedaUlang
	jedaUlang = time.Millisecond
	defer func() { jedaUlang = old }()
	llm, calls := fakeLLM(t, "PUTUS", enReply)
	if en, err := translateReview(context.Background(), llm, reviewToTranslate()); err != nil || en.Tagline != "A sample tool" || *calls != 2 {
		t.Fatalf("err=%v calls=%d", err, *calls)
	}
	llm, calls = fakeLLM(t, "PUTUS")
	if _, err := translateReview(context.Background(), llm, reviewToTranslate()); err == nil || *calls != 3 {
		t.Fatalf("err=%v calls=%d", err, *calls)
	}
}

func TestWriteEnglish(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "content", "repo")
	os.MkdirAll(dir, 0o755)
	id := filepath.Join(dir, "x.md")
	rv := reviewToTranslate()
	os.WriteFile(id, ToMarkdown(rv), 0o644)
	en := englishPath(id)
	if want := filepath.Join(filepath.Dir(filepath.Dir(dir)), "content-en", "repo", "x.md"); en != want {
		t.Fatalf("englishPath = %s, want %s", en, want)
	}

	// The first reply lost a list item, so it is asked again.
	llm, calls := fakeLLM(t, `{"title":"X","tagline":"a","summary":"b"}`, enReply)
	if err := writeEnglish(llm, time.Second, id, rv); err != nil || *calls != 2 {
		t.Fatalf("err=%v calls=%d", err, *calls)
	}
	b, _ := os.ReadFile(en)
	for _, want := range []string{"A sample tool", `categories: ["System & Mobile"]`, `difficulty: "Intermediate"`, "## Key features", "## How to install", "echo asli", "**[Y](https://a.b)**", `full_name: "o/x"`, "### Pros {.plus}"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("English file missing %q\n%s", want, b)
		}
	}
	for _, bad := range []string{"rm -rf", "jahat", "Cara install"} {
		if strings.Contains(string(b), bad) {
			t.Errorf("English file contains %q", bad)
		}
	}

	// Archiving hides both languages, restoring brings both back.
	if runAdmin([]string{"-content=" + dir, "arsip", "x"}) != 0 || !isArchived(id) || !isArchived(en) {
		t.Error("archive should cover the English file")
	}
	if runAdmin([]string{"-content=" + dir, "pulihkan", "x"}) != 0 || isArchived(id) || isArchived(en) {
		t.Error("restore should cover the English file")
	}

	// A failed translation removes the outdated one and keeps the Indonesian file.
	bad, _ := fakeLLM(t, "maaf")
	if err := writeEnglish(bad, time.Second, id, rv); err == nil {
		t.Error("expected an error")
	}
	if fileExists(en) || !fileExists(id) {
		t.Error("outdated translation should be gone, the original kept")
	}
}

// Judul bagian di markdown harus cocok dengan jangkar yang dicari template.
func TestHeadingsMatchTemplate(t *testing.T) {
	anchor := func(s string) string {
		return strings.ReplaceAll(strings.Trim(strings.ToLower(s), "?"), " ", "-")
	}
	for lang, h := range map[string]mdHeads{"id": headsID, "en": headsEN} {
		b, err := os.ReadFile(filepath.Join("site", "i18n", lang+".toml"))
		if err != nil {
			t.Fatal(err)
		}
		for key, title := range map[string]string{"cocok": h.Audience, "fitur": h.Features, "spek": h.Specs, "harga": h.Pricing, "install": h.Install,
			"plusminus": h.ProsCons, "keamanan": h.Security, "alternatif": h.Alternatives, "kesimpulan": h.Conclusion, "faq": h.FAQ} {
			if want := "bagian_" + key + ` = "` + anchor(title) + `"`; !strings.Contains(string(b), want) {
				t.Errorf("%s.toml tidak memuat %s", lang, want)
			}
		}
	}
}
