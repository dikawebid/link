package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

type Config struct {
	Addr        string
	DataDir     string
	SiteName    string
	Lang        string
	English     bool // tulis juga versi Inggris (satu panggilan AI tambahan per review)
	AdminToken  string
	LLMBaseURL  string
	LLMKey      string
	LLMModel    string
	LLMJSONMode bool
	LLMTimeout  time.Duration
	GitHubToken string
	GitHubAPI   string
	GitHubRaw   string
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func loadConfig() Config {
	timeout, _ := strconv.Atoi(env("OPENAI_TIMEOUT_SECONDS", "180"))
	return Config{
		Addr:        env("ADDR", ":8080"),
		DataDir:     env("DATA_DIR", "./data"),
		SiteName:    env("SITE_NAME", "Ulik"),
		Lang:        env("REVIEW_LANG", "id"),
		English:     env("REVIEW_ENGLISH", "true") != "false",
		AdminToken:  os.Getenv("ADMIN_TOKEN"),
		LLMBaseURL:  env("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		LLMKey:      os.Getenv("OPENAI_API_KEY"),
		LLMModel:    env("OPENAI_MODEL", "gpt-4o-mini"),
		LLMJSONMode: env("OPENAI_JSON_MODE", "false") == "true",
		LLMTimeout:  time.Duration(timeout) * time.Second,
		GitHubToken: os.Getenv("GITHUB_TOKEN"),
		GitHubAPI:   strings.TrimRight(env("GITHUB_API_BASE", "https://api.github.com"), "/"),
		GitHubRaw:   strings.TrimRight(env("GITHUB_RAW_BASE", "https://raw.githubusercontent.com"), "/"),
	}
}

type App struct {
	cfg   Config
	store *Store
	gh    *GitHub
	llm   *LLM
	tpl   *template.Template

	busyMu sync.Mutex
	busy   map[string]bool
}

func main() {
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "gen":
		os.Exit(runGen(os.Args[2:]))
	case "admin":
		os.Exit(runAdmin(os.Args[2:]))
	case "refresh":
		os.Exit(runRefresh(os.Args[2:]))
	case "serve":
		runServer()
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}

const usage = `repo-review: tulis review repo GitHub dengan AI

  repo-review gen [opsi] <link-repo>...   tulis review jadi markdown untuk situs Hugo
  repo-review refresh                     perbarui fakta semua review dari GitHub (tanpa AI)
  repo-review admin arsip|pulihkan|daftar [slug]   sembunyikan atau tampilkan lagi review di situs
  repo-review serve                       jalankan versi web (form + katalog)

Jalankan "repo-review gen -h" untuk opsi gen. Konfigurasi AI lewat env:
OPENAI_BASE_URL, OPENAI_API_KEY, OPENAI_MODEL (lihat .env.example).
`

func newClients(cfg Config) (*GitHub, *LLM) {
	gh := &GitHub{APIBase: cfg.GitHubAPI, RawBase: cfg.GitHubRaw, Token: cfg.GitHubToken, Client: &http.Client{Timeout: 30 * time.Second}, Web: newWebClient(30 * time.Second)}
	llm := &LLM{BaseURL: cfg.LLMBaseURL, APIKey: cfg.LLMKey, Model: cfg.LLMModel, JSONMode: cfg.LLMJSONMode, Client: &http.Client{Timeout: cfg.LLMTimeout}}
	return gh, llm
}

func runServer() {
	cfg := loadConfig()
	store, err := NewStore(cfg.DataDir)
	if err != nil {
		log.Fatal(err)
	}
	gh, llm := newClients(cfg)
	app := &App{cfg: cfg, store: store, gh: gh, llm: llm, busy: map[string]bool{}}
	app.tpl = template.Must(template.New("").Funcs(funcs).ParseFS(templateFS, "templates/*.html"))

	mux := http.NewServeMux()
	static, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("POST /review", app.create)
	mux.HandleFunc("GET /repo/{slug}", app.show)
	mux.HandleFunc("POST /repo/{slug}/regenerate", app.regenerate)
	mux.HandleFunc("GET /api/repo/{slug}", app.showJSON)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })

	log.Printf("repo-review di %s (AI: %s, model %s)", cfg.Addr, cfg.LLMBaseURL, cfg.LLMModel)
	if cfg.AdminToken == "" {
		log.Printf("PERINGATAN: ADMIN_TOKEN kosong, siapa pun yang bisa membuka web ini bisa memakai kuota AI kamu")
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: logRequests(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		h.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(t).Round(time.Millisecond))
	})
}

type homeData struct {
	Site       string
	Reviews    []*Review
	Error      string
	Input      string
	NeedsToken bool
}

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	a.render(w, http.StatusOK, "home.html", homeData{Site: a.cfg.SiteName, Reviews: a.store.List(), NeedsToken: a.cfg.AdminToken != ""})
}

func (a *App) homeErr(w http.ResponseWriter, status int, input, msg string) {
	a.render(w, status, "home.html", homeData{Site: a.cfg.SiteName, Reviews: a.store.List(), Error: msg, Input: input, NeedsToken: a.cfg.AdminToken != ""})
}

func (a *App) authorized(r *http.Request) bool {
	if a.cfg.AdminToken == "" {
		return true
	}
	got := r.FormValue("token")
	if got == "" {
		got = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(a.cfg.AdminToken)) == 1
}

func (a *App) create(w http.ResponseWriter, r *http.Request) {
	input := r.FormValue("url")
	if !a.authorized(r) {
		a.homeErr(w, http.StatusUnauthorized, input, "Token admin salah.")
		return
	}
	src, err := ParseSource(input)
	if err != nil {
		a.homeErr(w, http.StatusBadRequest, input, err.Error())
		return
	}
	if existing, err := a.store.FindByRepo(src.Owner, src.Name, src.FullName); err == nil && r.FormValue("force") == "" {
		http.Redirect(w, r, "/repo/"+existing.Slug, http.StatusSeeOther)
		return
	}
	rv, err := a.generate(r.Context(), src, "")
	if err != nil {
		log.Printf("generate %s: %v", src.FullName, err)
		a.homeErr(w, http.StatusBadGateway, input, err.Error())
		return
	}
	http.Redirect(w, r, "/repo/"+rv.Slug, http.StatusSeeOther)
}

func (a *App) regenerate(w http.ResponseWriter, r *http.Request) {
	old, err := a.store.Get(r.PathValue("slug"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !a.authorized(r) {
		http.Error(w, "token admin salah", http.StatusUnauthorized)
		return
	}
	src, err := ParseSource(old.Repo.HTMLURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := a.generate(r.Context(), src, old.Slug); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, "/repo/"+old.Slug, http.StatusSeeOther)
}

// generateReview: GitHub -> prompt -> AI -> JSON. Shared by the web
// server and the static-site generator (gen command).
func generateReview(ctx context.Context, gh *GitHub, llm *LLM, lang string, src Source) (*Review, error) {
	info, readme, err := gh.FetchSource(ctx, src)
	if err != nil {
		return nil, err
	}
	content, err := llm.Chat(ctx, buildMessages(info, readme, lang))
	if err != nil {
		return nil, err
	}
	rv, err := parseReviewJSON(content)
	if err != nil {
		return nil, err
	}
	rv.Repo, rv.GeneratedAt, rv.Model = info, time.Now().UTC(), llm.Model
	rv.Media = mediaFor(info, readme)
	if rv.Title == "" {
		rv.Title = info.Name
	}
	return rv, nil
}

// generate: generateReview + save, with a guard against double clicks.
func (a *App) generate(ctx context.Context, src Source, slug string) (*Review, error) {
	key := strings.ToLower(src.FullName)
	a.busyMu.Lock()
	if a.busy[key] {
		a.busyMu.Unlock()
		return nil, fmt.Errorf("review %s sedang dibuat, tunggu sebentar lalu muat ulang", key)
	}
	a.busy[key] = true
	a.busyMu.Unlock()
	defer func() { a.busyMu.Lock(); delete(a.busy, key); a.busyMu.Unlock() }()

	// Keep working even if the browser tab is closed mid-request.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.cfg.LLMTimeout+60*time.Second)
	defer cancel()

	rv, err := generateReview(ctx, a.gh, a.llm, a.cfg.Lang, src)
	if err != nil {
		return nil, err
	}
	if slug == "" {
		slug = a.store.SlugFor(rv.Repo.Owner, rv.Repo.Name)
	}
	rv.Slug = slug
	if err := a.store.Save(rv); err != nil {
		return nil, err
	}
	return rv, nil
}

type pageData struct {
	Site       string
	R          *Review
	Related    []*Review
	NeedsToken bool
}

func (a *App) show(w http.ResponseWriter, r *http.Request) {
	rv, err := a.store.Get(r.PathValue("slug"))
	if err != nil {
		a.render(w, http.StatusNotFound, "home.html", homeData{Site: a.cfg.SiteName, Reviews: a.store.List(), Error: "Review tidak ditemukan."})
		return
	}
	var related []*Review
	for _, o := range a.store.List() {
		if o.Slug != rv.Slug && len(related) < 3 && strings.EqualFold(o.Category, rv.Category) {
			related = append(related, o)
		}
	}
	a.render(w, http.StatusOK, "review.html", pageData{Site: a.cfg.SiteName, R: rv, Related: related, NeedsToken: a.cfg.AdminToken != ""})
}

func (a *App) showJSON(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSuffix(r.PathValue("slug"), ".json")
	rv, err := a.store.Get(slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	b, _ := jsonIndent(rv)
	w.Write(b)
}

func (a *App) render(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := a.tpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
	}
}
