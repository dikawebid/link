package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestToMarkdown(t *testing.T) {
	rv := &Review{
		Slug: "x", Title: `Judul "aneh": & <b>`, Tagline: "baris\nbaru", Category: "AI & LLM",
		Repo:     RepoInfo{Owner: "o", Name: "x", FullName: "o/x", HTMLURL: "https://github.com/o/x", MetaAvailable: true, Stars: 1064, License: "MIT", CreatedAt: time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)},
		Features: []NameDesc{{Name: "A", Desc: "b"}},
		Specs:    []LabelVal{{Label: "a|b", Value: "c"}},
		Install:  []Step{{Title: "Jalankan", Command: "echo ```hi```"}},
		Pros:     []string{"bagus"}, Cons: []string{"jelek"},
		Alternative: []NameDesc{{Name: "Jahat", Desc: "d", URL: "javascript:alert(1)"}, {Name: "Baik", URL: "https://a.b"}},
	}
	md := string(ToMarkdown(rv))
	for _, want := range []string{
		`title: "Judul \"aneh\": & <b>"`, `description: "baris baru"`, `categories: ["AI & LLM"]`,
		"  stars: 1064", "| a\\|b | c |", "````sh", "### Plusnya {.plus}", "**[Baik](https://a.b)**",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q\n%s", want, md)
		}
	}
	if strings.Contains(md, "javascript:") {
		t.Error("javascript: link leaked")
	}
}

func TestContentPath(t *testing.T) {
	dir := t.TempDir()
	p, slug, exists := contentPath(dir, mustSrc("Cosmo/pectin"))
	if slug != "pectin" || exists {
		t.Fatalf("first: %s %v", slug, exists)
	}
	os.WriteFile(p, ToMarkdown(&Review{Title: "P", Repo: RepoInfo{FullName: "Cosmo/pectin"}}), 0o644)
	if _, _, exists := contentPath(dir, mustSrc("cosmo/pectin")); !exists {
		t.Error("same repo should be found")
	}
	if p2, slug2, exists := contentPath(dir, mustSrc("other/pectin")); slug2 != "other-pectin" || exists || filepath.Base(p2) != "other-pectin.md" {
		t.Errorf("collision: %s %v", slug2, exists)
	}
}

func mustSrc(s string) Source {
	src, err := ParseSource(s)
	if err != nil {
		panic(err)
	}
	return src
}
