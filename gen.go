package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// runGen: repo-review gen [-out dir] [-force] <repo>...
// Writes one markdown file per repo into the Hugo content folder.
func runGen(args []string) int {
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	out := fs.String("out", "site/content/repo", "folder konten Hugo")
	force := fs.Bool("force", false, "tulis ulang review yang sudah ada")
	dataDir := fs.String("data", "site/data/repos", "folder data fakta dan riwayat (untuk refresh harian)")
	fromJSON := fs.String("from-json", "", "ubah file JSON review (dari versi web atau tulisan sendiri) jadi markdown, tanpa memanggil AI")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "pakai: repo-review gen [opsi] <link-repo>...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if *fromJSON != "" {
		b, err := os.ReadFile(*fromJSON)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var rv Review
		if err := json.Unmarshal(b, &rv); err != nil {
			fmt.Fprintln(os.Stderr, "JSON tidak valid:", err)
			return 1
		}
		if rv.Repo.FullName == "" && fs.NArg() == 1 {
			src, err := ParseSource(fs.Arg(0))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			rv.Repo = RepoInfo{Owner: src.Owner, Name: src.Name, FullName: src.FullName, HTMLURL: src.URL, Source: src.Kind, Host: src.Host, CheckedAt: time.Now().UTC()}
		}
		if rv.Repo.FullName == "" {
			fmt.Fprintln(os.Stderr, "JSON tidak punya data repo; tambahkan link repo sebagai argumen")
			return 1
		}
		if rv.GeneratedAt.IsZero() {
			rv.GeneratedAt = time.Now().UTC()
		}
		src, err := ParseSource(rv.Repo.HTMLURL)
		if err != nil {
			fmt.Fprintln(os.Stderr, "link sumber di JSON tidak valid:", err)
			return 1
		}
		if rv.Repo.Source == "" {
			rv.Repo.Source, rv.Repo.Host = src.Kind, src.Host
		}
		if len(rv.Media) == 0 {
			// Screenshots come from the README or page, not the AI, so fetch it if the JSON has none.
			gh, _ := newClients(loadConfig())
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			if info, readme, err := gh.FetchSource(ctx, src); err == nil {
				rv.Media = mediaFor(info, readme)
			} else {
				fmt.Fprintln(os.Stderr, "peringatan: sumber tidak terbaca, review ditulis tanpa screenshot:", err)
			}
			cancel()
		}
		p, slug, exists := contentPath(*out, src)
		rv.Slug = slug
		var oldMD []byte
		if exists {
			oldMD, _ = os.ReadFile(p)
		}
		md := ToMarkdown(&rv)
		if err := os.WriteFile(p, md, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := recordEvents(*dataDir, slug, reviewEvents(oldMD, md, rv.Model), time.Now().UTC()); err != nil {
			fmt.Fprintln(os.Stderr, "peringatan: riwayat tidak tersimpan:", err)
		}
		fmt.Println("ditulis:", p)
		return 0
	}

	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}
	cfg := loadConfig()
	if cfg.LLMKey == "" {
		fmt.Fprintln(os.Stderr, "peringatan: OPENAI_API_KEY kosong (tidak apa-apa untuk Ollama/LM Studio lokal)")
	}
	gh, llm := newClients(cfg)
	failed := 0
	for _, link := range fs.Args() {
		src, err := ParseSource(link)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", link, err)
			failed++
			continue
		}
		p, slug, exists := contentPath(*out, src)
		if exists && !*force {
			fmt.Printf("lewati %s: sudah ada di %s (pakai -force untuk tulis ulang)\n", src.FullName, p)
			continue
		}
		fmt.Printf("menulis review %s ...\n", src.FullName)
		ctx, cancel := context.WithTimeout(context.Background(), cfg.LLMTimeout+60*time.Second)
		rv, err := generateReview(ctx, gh, llm, cfg.Lang, src)
		cancel()
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", src.FullName, err)
			failed++
			continue
		}
		rv.Slug = slug
		wasArchived := isArchived(p)
		var oldMD []byte
		if exists {
			oldMD, _ = os.ReadFile(p)
		}
		md := ToMarkdown(rv)
		if err := os.WriteFile(p, md, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			failed++
			continue
		}
		if wasArchived { // rewriting a review must not un-archive it
			_, _ = setArchived(p, true, time.Now().UTC())
		}
		if err := writeInitialData(*dataDir, slug, rv.Repo, time.Now().UTC(), reviewEvents(oldMD, md, rv.Model)); err != nil {
			fmt.Fprintln(os.Stderr, "peringatan: data fakta tidak tersimpan:", err)
		}
		fmt.Println("ditulis:", filepath.ToSlash(p))
		if cfg.English && !strings.EqualFold(cfg.Lang, "en") {
			// Gagal menerjemahkan tidak membatalkan review Indonesianya.
			if err := writeEnglish(llm, cfg.LLMTimeout, p, rv); err != nil {
				fmt.Fprintf(os.Stderr, "peringatan: versi Inggris %s belum ada: %v\n", src.FullName, err)
			} else {
				fmt.Println("versi Inggris:", filepath.ToSlash(englishPath(p)))
			}
		}
	}
	if failed > 0 {
		return 1
	}
	return 0
}
