package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// q quotes a string for YAML. A JSON string is a valid YAML double-quoted
// scalar, so this is safe for any text the AI writes.
func q(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

func qList(xs []string) string {
	if len(xs) == 0 {
		return "[]"
	}
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = q(x)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func yamlDate(t time.Time) string {
	if t.IsZero() {
		return `""`
	}
	return q(t.UTC().Format(time.RFC3339))
}

// oneLine keeps AI text from breaking list items and table cells.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func cell(s string) string { return strings.ReplaceAll(oneLine(s), "|", `\|`) }

func safeLink(s string) string { return funcs["safeURL"].(func(string) string)(s) }

// mdHeads are the section titles in one language. The Hugo template finds the
// sections by the anchors made from these titles (site/i18n/*.toml, "bagian_*"),
// so change both together.
type mdHeads struct {
	Audience, Features, Specs, SpecsHead, Pricing, Install, ProsCons, Pros, Cons, Security, Alternatives, Conclusion, FAQ string
}

var headsID = mdHeads{
	Audience: "Cocok buat siapa?", Features: "Fitur yang paling kepakai", Specs: "Spek dan kompatibilitas",
	SpecsHead: "| Bagian | Keterangan |", Pricing: "Gratis atau bayar?", Install: "Cara install",
	ProsCons: "Plus dan minusnya", Pros: "Plusnya", Cons: "Minusnya", Security: "Catatan keamanan",
	Alternatives: "Alternatif lain", Conclusion: "Kesimpulan", FAQ: "Yang sering ditanyakan",
}

var headsEN = mdHeads{
	Audience: "Who is it for?", Features: "Key features", Specs: "Specs and compatibility",
	SpecsHead: "| Item | Details |", Pricing: "Free or paid?", Install: "How to install",
	ProsCons: "Pros and cons", Pros: "Pros", Cons: "Cons", Security: "Security notes",
	Alternatives: "Alternatives", Conclusion: "Bottom line", FAQ: "FAQ",
}

// ToMarkdown writes one review as a Hugo content file: facts and the
// verdict in front matter (for the hero and sidebar), the article itself
// as plain markdown that you can edit by hand.
func ToMarkdown(r *Review) []byte { return toMarkdown(r, headsID) }

func toMarkdown(r *Review, h mdHeads) []byte {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	ri := r.Repo

	w("---\n")
	w("title: %s\n", q(r.Title))
	w("description: %s\n", q(oneLine(r.Tagline)))
	w("date: %s\n", yamlDate(r.GeneratedAt))
	w("slug: %s\n", q(r.Slug))
	if r.Category != "" {
		w("categories: %s\n", qList([]string{r.Category}))
	}
	w("tags: %s\n", qList(r.Tags))
	w("difficulty: %s\n", q(r.Difficulty))
	w("lede: %s\n", q(oneLine(r.Summary)))
	w("verdict:\n  suitable_if: %s\n  skip_if: %s\n", qList(r.Verdict.SuitableIf), qList(r.Verdict.SkipIf))
	w("pricing:\n  free: %t\n  needs_api_key: %t\n", r.Pricing.Free, r.Pricing.NeedsAPIKey)
	w("repo:\n")
	w("  full_name: %s\n", q(ri.FullName))
	w("  url: %s\n", q(safeLink(ri.HTMLURL)))
	w("  homepage: %s\n", q(safeLink(ri.Homepage)))
	w("  readme_url: %s\n", q(safeLink(ri.ReadmeURL)))
	w("  source: %s\n  host: %s\n", q(ri.Source), q(ri.Host))
	w("  meta_available: %t\n", ri.MetaAvailable)
	if ri.MetaAvailable {
		w("  stars: %d\n  forks: %d\n", ri.Stars, ri.Forks)
		w("  created: %s\n  pushed: %s\n", yamlDate(ri.CreatedAt), yamlDate(ri.PushedAt))
		w("  latest_release: %s\n", q(ri.LatestRelease))
	}
	w("  language: %s\n  license: %s\n", q(ri.Language), q(ri.License))
	w("  topics: %s\n", qList(ri.Topics))
	w("  checked_at: %s\n", yamlDate(ri.CheckedAt))
	if len(r.ExtraFacts) > 0 {
		w("facts:\n")
		for _, f := range r.ExtraFacts {
			w("  - {label: %s, value: %s}\n", q(oneLine(f.Label)), q(oneLine(f.Value)))
		}
	}
	if len(r.Media) > 0 {
		w("media:\n")
		for _, m := range r.Media {
			if u := safeLink(m.URL); u != "" {
				w("  - {kind: %s, url: %s, alt: %s}\n", q(m.Kind), q(u), q(oneLine(m.Alt)))
			}
		}
	}
	w("model: %s\n", q(r.Model))
	w("---\n\n")

	if r.Summary != "" {
		w("%s\n\n", strings.TrimSpace(r.Summary))
	}
	if len(r.Audience) > 0 {
		w("## %s\n\n", h.Audience)
		for _, a := range r.Audience {
			w("- %s\n", oneLine(a))
		}
		w("\n")
	}
	if len(r.Features) > 0 {
		w("## %s\n\n", h.Features)
		for _, f := range r.Features {
			w("- **%s** %s\n", strings.TrimSpace(oneLine(f.Name)), oneLine(f.Desc))
		}
		w("\n")
	}
	if len(r.Specs) > 0 {
		w("## %s\n\n%s\n| --- | --- |\n", h.Specs, h.SpecsHead)
		for _, s := range r.Specs {
			w("| %s | %s |\n", cell(s.Label), cell(s.Value))
		}
		w("\n")
		if r.SpecsNote != "" {
			w("> %s\n\n", oneLine(r.SpecsNote))
		}
	}
	if r.Pricing.Text != "" {
		w("## %s\n\n%s\n\n", h.Pricing, strings.TrimSpace(r.Pricing.Text))
	}
	if len(r.Install) > 0 {
		w("## %s\n\n", h.Install)
		for i, s := range r.Install {
			w("%d. **%s**", i+1, oneLine(s.Title))
			if s.Detail != "" {
				w(" %s", oneLine(s.Detail))
			}
			w("\n")
			if cmd := strings.TrimSpace(s.Command); cmd != "" {
				fence := "```"
				for strings.Contains(cmd, fence) {
					fence += "`"
				}
				w("\n   %ssh\n", fence)
				for _, line := range strings.Split(cmd, "\n") {
					w("   %s\n", line)
				}
				w("   %s\n", fence)
			}
			w("\n")
		}
	}
	if len(r.Pros)+len(r.Cons) > 0 {
		w("## %s\n\n", h.ProsCons)
		if len(r.Pros) > 0 {
			w("### %s {.plus}\n\n", h.Pros)
			for _, p := range r.Pros {
				w("- %s\n", oneLine(p))
			}
			w("\n")
		}
		if len(r.Cons) > 0 {
			w("### %s {.minus}\n\n", h.Cons)
			for _, c := range r.Cons {
				w("- %s\n", oneLine(c))
			}
			w("\n")
		}
	}
	if len(r.Security) > 0 {
		w("## %s\n\n", h.Security)
		for _, s := range r.Security {
			w("- %s\n", oneLine(s))
		}
		w("\n")
	}
	if len(r.Alternative) > 0 {
		w("## %s\n\n", h.Alternatives)
		for _, a := range r.Alternative {
			name := oneLine(a.Name)
			if u := safeLink(a.URL); u != "" {
				name = fmt.Sprintf("[%s](%s)", name, u)
			}
			w("- **%s** %s\n", name, oneLine(a.Desc))
		}
		w("\n")
	}
	if r.Conclusion != "" {
		w("## %s\n\n%s\n\n", h.Conclusion, strings.TrimSpace(r.Conclusion))
	}
	if len(r.FAQ) > 0 {
		w("## %s\n\n", h.FAQ)
		for _, f := range r.FAQ {
			w("### %s\n\n%s\n\n", oneLine(f.Q), strings.TrimSpace(f.A))
		}
	}
	return []byte(strings.TrimRight(b.String(), "\n") + "\n")
}

// repoOfFile reads the repo full_name from an existing content file, so a
// second repo with the same name gets owner-name instead of overwriting.
func repoOfFile(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "full_name:") {
			var s string
			if json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "full_name:"))), &s) == nil {
				return s
			}
		}
	}
	return ""
}

// contentPath picks <name>.md, or <owner>-<name>.md when another source
// already has that file. exists reports whether this source already has one.
func contentPath(dir string, src Source) (path, slug string, exists bool) {
	candidates := []string{cleanSlug(src.Name), cleanSlug(src.Owner + "-" + src.Name), cleanSlug(strings.ReplaceAll(src.FullName, "/", "-"))}
	for _, s := range candidates {
		if s == "" {
			continue
		}
		p := filepath.Join(dir, s+".md")
		got := repoOfFile(p)
		if got == "" {
			if _, err := os.Stat(p); os.IsNotExist(err) {
				return p, s, false
			}
			continue
		}
		if strings.EqualFold(got, src.FullName) {
			return p, s, true
		}
	}
	s := candidates[len(candidates)-1]
	return filepath.Join(dir, s+".md"), s, true
}

// sourceOfFile reads the source link (repo.url) from a content file.
func sourceOfFile(path string) (Source, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Source{}, err
	}
	fm, _, ok := splitFrontMatter(string(b))
	if !ok {
		return Source{}, errors.New("front matter tidak ditemukan")
	}
	for _, line := range strings.Split(fm, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "url:") && strings.HasPrefix(line, "  ") {
			var u string
			if json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(t, "url:"))), &u) == nil && u != "" {
				return ParseSource(u)
			}
		}
	}
	return Source{}, errors.New("link sumber tidak ditemukan")
}
