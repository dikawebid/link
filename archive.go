package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Admin archive ("arsip"): hides a review from the site without deleting
// it. This is separate from GitHub's own "archived" flag on a repository.
// The review file gets these lines in its front matter, which tell Hugo
// to neither render the page nor list it anywhere:
//
//	review_archived_at: "2026-12-25"
//	build:
//	  list: never
//	  render: never
const (
	archiveMarker = "review_archived_at:"
	archiveBlock  = "review_archived_at: %q\nbuild:\n  list: never\n  render: never\n"
)

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,120}$`)

func splitFrontMatter(s string) (fm, body string, ok bool) {
	if !strings.HasPrefix(s, "---\n") {
		return "", "", false
	}
	end := strings.Index(s[4:], "\n---\n")
	if end < 0 {
		return "", "", false
	}
	return s[4 : 4+end+1], s[4+end+1:], true
}

func isArchived(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	fm, _, ok := splitFrontMatter(string(b))
	return ok && strings.Contains("\n"+fm, "\n"+archiveMarker)
}

func setArchived(path string, on bool, now time.Time) (changed bool, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	fm, body, ok := splitFrontMatter(string(b))
	if !ok {
		return false, errors.New("front matter tidak ditemukan")
	}
	has := strings.Contains("\n"+fm, "\n"+archiveMarker)
	if has == on {
		return false, nil
	}
	if on {
		fm += fmt.Sprintf(archiveBlock, day(now))
	} else {
		lines := strings.Split(fm, "\n")
		var keep []string
		for i := 0; i < len(lines); i++ {
			l := lines[i]
			if strings.HasPrefix(l, archiveMarker) {
				continue
			}
			if l == "build:" { // drop our build block and its indented lines
				for i+1 < len(lines) && strings.HasPrefix(lines[i+1], "  ") {
					i++
				}
				continue
			}
			keep = append(keep, l)
		}
		fm = strings.Join(keep, "\n")
	}
	return true, os.WriteFile(path, []byte("---\n"+fm+body), 0o644)
}

// findReview resolves a slug ("pectin") or a GitHub link/owner/repo to a file.
func findReview(dir, target string) (path, fullName string, err error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", "", errors.New("sebutkan slug atau link repo")
	}
	if slugRe.MatchString(target) {
		p := filepath.Join(dir, target+".md")
		if full := repoOfFile(p); full != "" {
			return p, full, nil
		}
	}
	src, perr := ParseSource(target)
	if perr == nil {
		files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
		for _, f := range files {
			if full := repoOfFile(f); strings.EqualFold(full, src.FullName) {
				return f, full, nil
			}
		}
	}
	return "", "", fmt.Errorf("review %q tidak ditemukan", target)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func slugOf(path string) string { return strings.TrimSuffix(filepath.Base(path), ".md") }

// runAdmin: repo-review admin <arsip|pulihkan|daftar> [slug-atau-link]
// Prints one short message for the Telegram reply.
func runAdmin(args []string) int {
	dir := "site/content/repo"
	if len(args) > 0 && strings.HasPrefix(args[0], "-content=") {
		dir, args = strings.TrimPrefix(args[0], "-content="), args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "pakai: repo-review admin <arsip|pulihkan|daftar> [slug-atau-link]")
		return 2
	}
	action, target := strings.ToLower(args[0]), strings.Join(args[1:], " ")
	switch action {
	case "daftar":
		files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
		sort.Strings(files)
		var names []string
		for _, f := range files {
			if isArchived(f) {
				names = append(names, fmt.Sprintf("- %s (%s)", slugOf(f), repoOfFile(f)))
			}
		}
		if len(names) == 0 {
			fmt.Println("Belum ada review yang diarsipkan.")
		} else {
			fmt.Printf("Review yang diarsipkan (%d):\n%s\n", len(names), strings.Join(names, "\n"))
		}
		return 0
	case "arsip", "pulihkan":
		p, full, err := findReview(dir, target)
		if err != nil {
			fmt.Println(strings.ToUpper(err.Error()[:1]) + err.Error()[1:] + ".")
			return 1
		}
		changed, err := setArchived(p, action == "arsip", time.Now().UTC())
		if err != nil {
			fmt.Printf("Gagal mengubah %s: %v\n", slugOf(p), err)
			return 1
		}
		// Versi Inggrisnya, kalau ada, ikut disembunyikan atau dipulihkan.
		if en := englishPath(p); fileExists(en) {
			enChanged, err := setArchived(en, action == "arsip", time.Now().UTC())
			if err != nil {
				fmt.Printf("Gagal mengubah versi Inggris %s: %v\n", slugOf(p), err)
				return 1
			}
			changed = changed || enChanged
		}
		switch {
		case !changed && action == "arsip":
			fmt.Printf("Review %s (%s) memang sudah diarsipkan.\n", slugOf(p), full)
		case !changed:
			fmt.Printf("Review %s (%s) tidak sedang diarsipkan.\n", slugOf(p), full)
		case action == "arsip":
			fmt.Printf("Review %s (%s) diarsipkan dan akan hilang dari situs setelah deploy selesai. Pulihkan dengan /pulihkan %s\n", slugOf(p), full, slugOf(p))
		default:
			fmt.Printf("Review %s (%s) dipulihkan dan akan tampil lagi setelah deploy selesai.\n", slugOf(p), full)
		}
		return 0
	}
	fmt.Fprintln(os.Stderr, "aksi tidak dikenal:", action)
	return 2
}
