package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// RepoData is the live part of a review: facts that the daily refresh
// keeps current, plus a history of what changed. It lives in
// site/data/repos/<slug>.json so the review's markdown is never rewritten.
type RepoData struct {
	Source          string   `json:"source"` // github | gitlab | gitea | web
	Title           string   `json:"title,omitempty"`
	ContentHash     string   `json:"content_hash,omitempty"`
	ContentChanged  string   `json:"content_changed_at,omitempty"`
	FullName        string   `json:"full_name"`
	URL             string   `json:"url"`
	Available       bool     `json:"available"`
	Description     string   `json:"description"`
	Homepage        string   `json:"homepage"`
	Language        string   `json:"language"`
	License         string   `json:"license"`
	Topics          []string `json:"topics"`
	Archived        bool     `json:"archived"`
	Stars           int      `json:"stars"`
	Forks           int      `json:"forks"`
	OpenIssues      int      `json:"open_issues"`
	LatestRelease   string   `json:"latest_release"`
	LatestReleaseAt string   `json:"latest_release_at"`
	CreatedAt       string   `json:"created_at"`
	PushedAt        string   `json:"pushed_at"`
	UpdatedAt       string   `json:"updated_at"` // last time any fact here changed
	// Star and fork counts when history last noted them (or first check),
	// so slow daily growth still adds up to a noted change eventually.
	NotedStars int        `json:"noted_stars"`
	NotedForks int        `json:"noted_forks"`
	History    []HistItem `json:"history"`
}

type HistItem struct {
	Date    string   `json:"date"`
	Changes []Change `json:"changes"`
}

type Change struct {
	Field string `json:"field"`
	Label string `json:"label"`
	From  string `json:"from"`
	To    string `json:"to"`
	Minor bool   `json:"minor,omitempty"` // daily numbers, shown quietly
}

func day(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02")
}

func dataFromInfo(info RepoInfo) RepoData {
	topics := append([]string{}, info.Topics...)
	sort.Strings(topics)
	return RepoData{
		Source: info.Source, Title: info.Title, ContentHash: info.ContentHash,
		FullName: info.FullName, URL: info.HTMLURL, Available: true,
		Description: info.Description, Homepage: safeLink(info.Homepage), Language: info.Language,
		License: info.License, Topics: topics, Archived: info.Archived,
		Stars: info.Stars, Forks: info.Forks, OpenIssues: info.OpenIssues,
		LatestRelease: info.LatestRelease, LatestReleaseAt: day(info.LatestReleaseAt),
		CreatedAt: day(info.CreatedAt), PushedAt: day(info.PushedAt),
	}
}

func orNone(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func yesNo(b bool) string {
	if b {
		return "ya"
	}
	return "tidak"
}

// countMoved: stars and forks change a little every day; the history only
// notes a move of at least 5% or 100 since the last noted value.
func countMoved(from, to int) bool {
	d := to - from
	if d < 0 {
		d = -d
	}
	return d >= 100 || (from > 0 && d*100 >= from*5) || (from == 0 && d >= 5)
}

// diffData compares old and new facts. It returns what the history should
// record, and whether anything at all changed (counts and dates included).
func diffData(old, cur RepoData, baseline map[string]int) (noted []Change, changed bool) {
	add := func(field, label, from, to string) {
		noted = append(noted, Change{Field: field, Label: label, From: from, To: to})
	}
	if old.FullName != cur.FullName {
		add("full_name", "Nama repo", old.FullName, cur.FullName)
	}
	if old.Available != cur.Available {
		if cur.Available {
			add("available", "Status", "tidak ditemukan", "tersedia lagi")
		} else {
			add("available", "Status", "tersedia", "tidak ditemukan atau privat")
		}
	}
	if old.Title != cur.Title && cur.Title != "" && old.Title != "" {
		add("title", "Judul halaman", old.Title, cur.Title)
	}
	if old.ContentHash != "" && cur.ContentHash != "" && old.ContentHash != cur.ContentHash {
		add("content", "Isi halaman", "", "berubah")
	}
	if old.LatestRelease != cur.LatestRelease && cur.LatestRelease != "" {
		add("latest_release", "Rilis", orNone(old.LatestRelease), cur.LatestRelease)
	}
	if old.License != cur.License {
		add("license", "Lisensi", orNone(old.License), orNone(cur.License))
	}
	if old.Archived != cur.Archived {
		add("archived", "Diarsipkan", yesNo(old.Archived), yesNo(cur.Archived))
	}
	if old.Description != cur.Description {
		add("description", "Deskripsi", orNone(old.Description), orNone(cur.Description))
	}
	if old.Homepage != cur.Homepage {
		add("homepage", "Website", orNone(old.Homepage), orNone(cur.Homepage))
	}
	if old.Language != cur.Language {
		add("language", "Bahasa", orNone(old.Language), orNone(cur.Language))
	}
	if strings.Join(old.Topics, ",") != strings.Join(cur.Topics, ",") {
		add("topics", "Topik", orNone(strings.Join(old.Topics, ", ")), orNone(strings.Join(cur.Topics, ", ")))
	}
	if cur.Available && cur.Source != "web" {
		for _, f := range []struct {
			field, label string
			old, cur     int
		}{{"stars", "Stars", old.Stars, cur.Stars}, {"forks", "Forks", old.Forks, cur.Forks}} {
			base := baseline[f.field]
			if countMoved(base, f.cur) {
				add(f.field, f.label, fmtNum(base), fmtNum(f.cur))
			}
		}
	}
	changed = len(noted) > 0 || old.ContentHash != cur.ContentHash || old.Stars != cur.Stars || old.Forks != cur.Forks ||
		old.OpenIssues != cur.OpenIssues || old.PushedAt != cur.PushedAt || old.LatestReleaseAt != cur.LatestReleaseAt
	return noted, changed
}

func fmtNum(n int) string { return funcs["num"].(func(int) string)(n) }

func dataPath(dir, slug string) string { return filepath.Join(dir, slug+".json") }

func loadData(p string) (*RepoData, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var d RepoData
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

func saveData(p string, d *RepoData) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if d.History == nil {
		d.History = []HistItem{}
	}
	if d.Topics == nil {
		d.Topics = []string{}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(d); err != nil {
		return err
	}
	return os.WriteFile(p, buf.Bytes(), 0o644)
}

// writeInitialData stores the facts gathered when a review is written, so
// the first refresh has something to compare with. events (review written or
// rewritten) go into the history together with any facts that moved since
// the last check.
func writeInitialData(dir, slug string, info RepoInfo, now time.Time, events []Change) error {
	old, err := loadData(dataPath(dir, slug))
	if err != nil {
		old = nil
	}
	if !info.MetaAvailable {
		// No reliable facts yet: keep only the history; the first refresh fills the facts.
		if old == nil {
			old = &RepoData{Source: info.Source}
		}
		old.History = addHistory(old.History, now, events)
		return saveData(dataPath(dir, slug), old)
	}
	d := dataFromInfo(info)
	d.UpdatedAt = day(now)
	d.NotedStars, d.NotedForks = d.Stars, d.Forks
	changes := events
	if old != nil && old.FullName == "" { // file held only history so far
		d.History = old.History
		old = nil
	}
	if old != nil {
		if old.NotedStars == 0 && old.NotedForks == 0 {
			old.NotedStars, old.NotedForks = old.Stars, old.Forks
		}
		noted, _ := diffData(*old, d, map[string]int{"stars": old.NotedStars, "forks": old.NotedForks})
		d.NotedStars, d.NotedForks = old.NotedStars, old.NotedForks
		for _, c := range noted {
			switch c.Field {
			case "stars":
				d.NotedStars = d.Stars
			case "forks":
				d.NotedForks = d.Forks
			case "content":
				d.ContentChanged = day(now)
			}
		}
		if d.ContentChanged == "" {
			d.ContentChanged = old.ContentChanged
		}
		changes = append(append(append([]Change{}, events...), noted...), minorChanges(*old, d, noted)...)
		d.History = old.History
	}
	d.History = addHistory(d.History, now, changes)
	return saveData(dataPath(dir, slug), &d)
}

// refreshOne updates one repo's data file. It returns whether the file changed.
func refreshOne(ctx context.Context, gh *GitHub, dataDir, slug string, src Source, now time.Time) (bool, error) {
	p := dataPath(dataDir, slug)
	old, err := loadData(p)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if old != nil && src.Kind == "github" && old.FullName != "" && !strings.EqualFold(old.FullName, src.FullName) {
		// Follow a GitHub rename recorded earlier.
		if moved, err := ParseSource("https://github.com/" + old.FullName); err == nil {
			src = moved
		}
	}

	info, ferr := gh.FetchSourceMeta(ctx, src)
	var cur RepoData
	switch {
	case errors.Is(ferr, ErrRepoNotFound):
		if old == nil {
			return false, ferr
		}
		cur = *old
		cur.Available = false
	case ferr != nil && !info.MetaAvailable:
		return false, ferr // API down or rate-limited: change nothing
	default:
		cur = dataFromInfo(info)
		if ferr != nil && old != nil { // only the release lookup failed
			cur.LatestRelease, cur.LatestReleaseAt = old.LatestRelease, old.LatestReleaseAt
		}
	}

	if old == nil || old.FullName == "" { // first check (a file may hold only history so far)
		cur.UpdatedAt = day(now)
		cur.NotedStars, cur.NotedForks = cur.Stars, cur.Forks
		if old != nil {
			cur.History = old.History
		}
		return true, saveData(p, &cur)
	}
	if old.NotedStars == 0 && old.NotedForks == 0 {
		old.NotedStars, old.NotedForks = old.Stars, old.Forks
	}
	baseline := map[string]int{"stars": old.NotedStars, "forks": old.NotedForks}
	noted, changed := diffData(*old, cur, baseline)
	if !changed {
		return false, nil
	}
	cur.History = old.History
	cur.UpdatedAt = day(now)
	cur.ContentChanged = old.ContentChanged
	for _, c := range noted {
		if c.Field == "content" {
			cur.ContentChanged = day(now)
		}
	}
	cur.NotedStars, cur.NotedForks = old.NotedStars, old.NotedForks
	for _, c := range noted {
		switch c.Field {
		case "stars":
			cur.NotedStars = cur.Stars
		case "forks":
			cur.NotedForks = cur.Forks
		}
	}
	cur.History = addHistory(cur.History, now, append(noted, minorChanges(*old, cur, noted)...))
	return true, saveData(p, &cur)
}

// runRefresh: repo-review refresh [-content dir] [-data dir]
func runRefresh(args []string) int {
	fs := flag.NewFlagSet("refresh", flag.ContinueOnError)
	content := fs.String("content", "site/content/repo", "folder konten review")
	dataDir := fs.String("data", "site/data/repos", "folder data fakta dan riwayat")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	files, _ := filepath.Glob(filepath.Join(*content, "*.md"))
	sort.Strings(files)
	cfg := loadConfig()
	gh, _ := newClients(cfg)
	now := time.Now().UTC()
	var updated, failed, checked int
	for _, f := range files {
		src, err := sourceOfFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f, err)
			continue
		}
		full := src.FullName
		slug := strings.TrimSuffix(filepath.Base(f), ".md")
		if isArchived(f) {
			// Hidden from the site: not checked until it is restored.
			continue
		}
		checked++
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		changed, err := refreshOne(ctx, gh, *dataDir, slug, src, now)
		cancel()
		switch {
		case err != nil:
			failed++
			fmt.Fprintf(os.Stderr, "%s: %v\n", full, err)
		case changed:
			updated++
			fmt.Printf("diperbarui: %s\n", full)
		}
	}
	fmt.Printf("dicek %d repo, %d berubah, %d gagal\n", checked, updated, failed)
	if checked > 0 && failed == checked {
		return 1
	}
	return 0
}
