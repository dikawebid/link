package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestSiteBuildUnderSubpath builds the Hugo site the way deploy.yml does, under a
// sub path (like dika.web.id/link/), and checks that internal links stay inside it
// and that the home page carries what the sort/filter script needs.
// Skipped when hugo is not installed.
func TestSiteBuildUnderSubpath(t *testing.T) {
	hugo, err := exec.LookPath("hugo")
	if err != nil {
		t.Skip("hugo tidak terpasang")
	}
	out := t.TempDir()
	cmd := exec.Command(hugo, "--minify", "--source", "site", "--destination", out,
		"--cacheDir", t.TempDir(), "--baseURL", "https://example.org/sub/")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hugo gagal: %v\n%s", err, b)
	}
	defer os.RemoveAll(filepath.Join("site", "resources"))

	hrefRe := regexp.MustCompile(`(?:href|src)="?(/[^"\s>]*)`)
	err = filepath.Walk(out, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range hrefRe.FindAllStringSubmatch(string(b), -1) {
			if !strings.HasPrefix(m[1], "/sub/") {
				rel, _ := filepath.Rel(out, p)
				t.Errorf("%s: link %q keluar dari /sub/", rel, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	home, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(home)
	for _, want := range []string{"id=sortbar", "id=katalog", "id=sort", "id=q", "id=kosong", "data-search=", "data-slug=", "data-stars=", "data-pushed=", "data-cat="} {
		if !strings.Contains(h, want) {
			t.Errorf("halaman depan tidak memuat %q", want)
		}
	}
	// Without [params.views] endpoint the "most read" option must not render.
	if strings.Contains(h, "Paling banyak dibaca") {
		t.Error(`pilihan "Paling banyak dibaca" tampil padahal endpoint kosong`)
	}

	// Riwayat: halaman perubahan ada, dan setiap review punya bagian riwayat
	// dengan baris "Review ditulis" (dari data, atau dari tanggal review).
	feed, err := os.ReadFile(filepath.Join(out, "perubahan", "index.html"))
	if err != nil {
		t.Fatal("halaman perubahan tidak dibuat:", err)
	}
	if !strings.Contains(string(feed), "id=feed") || !strings.Contains(string(feed), "Review ditulis") {
		t.Error("halaman perubahan tidak memuat daftar riwayat")
	}
	reviews, _ := filepath.Glob(filepath.Join(out, "review", "*", "index.html"))
	if len(reviews) == 0 {
		t.Fatal("tidak ada halaman review")
	}
	for _, p := range reviews {
		b, _ := os.ReadFile(p)
		if !strings.Contains(string(b), "id=riwayat") || !strings.Contains(string(b), "Review ditulis") {
			t.Errorf("%s: bagian riwayat tidak lengkap", p)
		}
		// Isi artikel dipecah per judul "## " lalu disusun ulang; jangan ada yang hilang.
		if !strings.Contains(string(b), "id=bagikan") {
			t.Errorf("%s: tombol bagikan tidak ada", p)
		}
		md, err := os.ReadFile(filepath.Join("site", "content", "repo", filepath.Base(filepath.Dir(p))+".md"))
		if err != nil {
			t.Error(err)
			continue
		}
		for title, id := range map[string]string{
			"Fitur yang paling kepakai": "fitur-yang-paling-kepakai", "Cara install": "cara-install",
			"Gratis atau bayar?": "gratis-atau-bayar", "Plus dan minusnya": "plus-dan-minusnya",
			"Spek dan kompatibilitas": "spek-dan-kompatibilitas", "Catatan keamanan": "catatan-keamanan",
			"Alternatif lain": "alternatif-lain", "Kesimpulan": "kesimpulan", "Yang sering ditanyakan": "yang-sering-ditanyakan",
		} {
			if strings.Contains(string(md), "\n## "+title+"\n") && !strings.Contains(string(b), "id="+id) {
				t.Errorf("%s: bagian %q tidak tampil", p, title)
			}
		}
	}

	// Topik menggantikan daftar kategori dan tag, dan alamat lamanya tetap ada.
	for _, p := range []string{"topik", "categories", "tags"} {
		b, err := os.ReadFile(filepath.Join(out, p, "index.html"))
		if err != nil {
			t.Errorf("halaman %s tidak dibuat: %v", p, err)
		} else if !strings.Contains(string(b), "class=topik") {
			t.Errorf("halaman %s tidak memuat daftar topik", p)
		}
	}

	// Versi Inggris: halaman tetap ada, dan setiap terjemahan tampil lengkap
	// dengan tautan bolak-balik ke versi Indonesianya.
	for p, want := range map[string]string{"en/index.html": "Search reviews", "en/topics/index.html": "class=topik", "en/changes/index.html": "Review written"} {
		b, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(p)))
		if err != nil || !strings.Contains(string(b), want) {
			t.Errorf("%s: tidak memuat %q (%v)", p, want, err)
		}
	}
	files, _ := filepath.Glob(filepath.Join("site", "content-en", "repo", "*.md"))
	for _, f := range files {
		if isArchived(f) {
			continue
		}
		slug := slugOf(f)
		b, err := os.ReadFile(filepath.Join(out, "en", "review", slug, "index.html"))
		if err != nil {
			t.Errorf("review Inggris %s tidak dibuat: %v", slug, err)
			continue
		}
		for _, want := range []string{"id=key-features", "id=how-to-install", "id=bottom-line", "href=/sub/review/" + slug + "/"} {
			if !strings.Contains(string(b), want) {
				t.Errorf("review Inggris %s tidak memuat %q", slug, want)
			}
		}
		orig, _ := os.ReadFile(filepath.Join(out, "review", slug, "index.html"))
		if !strings.Contains(string(orig), "href=/sub/en/review/"+slug+"/") {
			t.Errorf("review %s tidak punya tautan ke versi Inggris", slug)
		}
	}
}
