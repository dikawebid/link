package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestArchiveToggle(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "pectin.md")
	orig := string(ToMarkdown(&Review{Slug: "pectin", Title: "Pectin", Summary: "isi", Repo: RepoInfo{FullName: "Cosmo/pectin", HTMLURL: "https://github.com/Cosmo/pectin"}}))
	os.WriteFile(p, []byte(orig), 0o644)
	now := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)

	if f, full, err := findReview(dir, "https://github.com/cosmo/Pectin"); err != nil || f != p || full != "Cosmo/pectin" {
		t.Fatalf("find by link: %s %s %v", f, full, err)
	}
	if _, _, err := findReview(dir, "tidak-ada"); err == nil {
		t.Error("expected not found")
	}
	if ch, err := setArchived(p, true, now); !ch || err != nil || !isArchived(p) {
		t.Fatalf("archive: %v %v", ch, err)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "build:\n  list: never\n  render: never\n---\n") || !strings.HasSuffix(string(b), "isi\n") {
		t.Errorf("archived file:\n%s", b)
	}
	if ch, _ := setArchived(p, true, now); ch {
		t.Error("second archive should be a no-op")
	}
	if ch, _ := setArchived(p, false, now); !ch || isArchived(p) {
		t.Error("restore failed")
	}
	b, _ = os.ReadFile(p)
	if string(b) != orig {
		t.Errorf("restore should give the original file back:\n%s", b)
	}
}
