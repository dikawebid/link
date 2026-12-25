package main

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestParseRepoURL(t *testing.T) {
	ok := map[string]string{
		"https://github.com/Cosmo/pectin":                "Cosmo/pectin",
		"https://github.com/Cosmo/pectin.git":            "Cosmo/pectin",
		"github.com/Cosmo/pectin/tree/main/docs":         "Cosmo/pectin",
		"https://www.github.com/Cosmo/pectin?tab=readme": "Cosmo/pectin",
		"git@github.com:Cosmo/pectin.git":                "Cosmo/pectin",
		"Cosmo/pectin":                                   "Cosmo/pectin",
		"  https://github.com/golang/go  ":               "golang/go",
	}
	for in, want := range ok {
		o, r, err := ParseRepoURL(in)
		if err != nil || o+"/"+r != want {
			t.Errorf("%q: got %s/%s err=%v, want %s", in, o, r, err, want)
		}
	}
	for _, bad := range []string{"", "https://gitlab.com/a/b", "https://github.com/onlyowner", "https://github.com/../x"} {
		if _, _, err := ParseRepoURL(bad); err == nil {
			t.Errorf("%q: expected error", bad)
		}
	}
}

func TestParseReviewJSON(t *testing.T) {
	for _, c := range []string{
		`{"title":"X","summary":"s"}`,
		"Ini dia:\n```json\n{\"title\":\"X\"}\n```\nsemoga membantu",
		"```\n{\"title\":\"X\"}\n```",
	} {
		r, err := parseReviewJSON(c)
		if err != nil || r.Title != "X" {
			t.Errorf("%q: %v", c, err)
		}
	}
	if _, err := parseReviewJSON("maaf saya tidak bisa"); err == nil {
		t.Error("expected error for non-JSON")
	}
}

func TestSafeURL(t *testing.T) {
	f := funcs["safeURL"].(func(string) string)
	if f("javascript:alert(1)") != "" || f("https://a.b/c") != "https://a.b/c" {
		t.Error("safeURL wrong")
	}
}

// Full flow against fake GitHub API and fake OpenAI server.
func TestGenerateEndToEnd(t *testing.T) {
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/Cosmo/pectin":
			if r.Header.Get("Authorization") != "Bearer ghtok" {
				t.Errorf("github token not sent")
			}
			w.Write([]byte(`{"name":"pectin","full_name":"Cosmo/pectin","html_url":"https://github.com/Cosmo/pectin","description":"macOS on a Raspberry Pi","language":"C","stargazers_count":1064,"forks_count":59,"created_at":"2026-12-16T00:00:00Z","pushed_at":"2026-12-20T00:00:00Z","owner":{"login":"Cosmo"},"license":{"spdx_id":"MIT","name":"MIT License"},"topics":["raspberry-pi"]}`))
		case "/repos/Cosmo/pectin/readme":
			w.Write([]byte("# pectin\nmacOS on a Raspberry Pi 5."))
		default:
			http.NotFound(w, r)
		}
	}))
	defer gh.Close()

	var gotPrompt string
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer sk-test" {
			t.Errorf("bad llm call %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		var req chatRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "my-model" {
			t.Errorf("model = %s", req.Model)
		}
		gotPrompt = req.Messages[1].Content
		content := "```json\n{\"title\":\"Pectin\",\"tagline\":\"macOS di Pi\",\"category\":\"Sistem & HP\",\"features\":[{\"name\":\"A\",\"desc\":\"b\"}],\"conclusion\":\"ok\",\"alternatives\":[{\"name\":\"Bad\",\"desc\":\"x\",\"url\":\"javascript:alert(1)\"}]}\n```"
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": content}}}})
	}))
	defer llm.Close()

	store, _ := NewStore(t.TempDir())
	app := &App{
		cfg:   Config{LLMTimeout: 10 * time.Second, LLMModel: "my-model", SiteName: "Test"},
		store: store,
		gh:    &GitHub{APIBase: gh.URL, RawBase: gh.URL, Token: "ghtok", Client: http.DefaultClient},
		llm:   &LLM{BaseURL: llm.URL + "/v1/", APIKey: "sk-test", Model: "my-model", Client: http.DefaultClient},
		busy:  map[string]bool{},
	}
	app.tpl = template.Must(template.New("").Funcs(funcs).ParseFS(templateFS, "templates/*.html"))

	src, _ := ParseSource("Cosmo/pectin")
	rv, err := app.generate(context.Background(), src, "")
	if err != nil {
		t.Fatal(err)
	}
	if rv.Slug != "pectin" || rv.Repo.Stars != 1064 || rv.Repo.License != "MIT" || !rv.Repo.MetaAvailable {
		t.Fatalf("bad review: %+v", rv.Repo)
	}
	for _, want := range []string{"Stars: 1064", "--- README ---", "macOS on a Raspberry Pi 5", "Rilis resmi: belum ada"} {
		if !strings.Contains(gotPrompt, want) {
			t.Errorf("prompt missing %q", want)
		}
	}

	// Render the page through the real HTTP handlers.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repo/{slug}", app.show)
	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("POST /review", app.create)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	res, _ := http.Get(srv.URL + "/repo/pectin")
	var body strings.Builder
	buf := make([]byte, 1<<16)
	for {
		n, err := res.Body.Read(buf)
		body.Write(buf[:n])
		if err != nil {
			break
		}
	}
	page := body.String()
	for _, want := range []string{"<h1>Pectin</h1>", "★ 1.064", "MIT", "Fitur yang paling kepakai", ">01<", "Belum ada rilis resmi"} {
		if !strings.Contains(page, want) {
			t.Errorf("page missing %q", want)
		}
	}
	if strings.Contains(page, "javascript:") {
		t.Error("javascript: URL leaked into page")
	}

	// A second POST for the same repo should redirect to the saved review, not call the AI again.
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, _ = c.PostForm(srv.URL+"/review", url.Values{"url": {"https://github.com/Cosmo/pectin"}})
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/repo/pectin" {
		t.Errorf("expected redirect to saved review, got %d %s", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestAdminToken(t *testing.T) {
	store, _ := NewStore(t.TempDir())
	app := &App{cfg: Config{AdminToken: "rahasia", SiteName: "T"}, store: store, busy: map[string]bool{}}
	app.tpl = template.Must(template.New("").Funcs(funcs).ParseFS(templateFS, "templates/*.html"))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/review", strings.NewReader("url=Cosmo/pectin&token=salah"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	app.create(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got %d, want 401", rec.Code)
	}
}
