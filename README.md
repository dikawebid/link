# Ulik (repo-review)

**Ulik** adalah nama situsnya: tempat simpan link (repo, aplikasi, situs web) sekalian review-nya. Tagline: "Simpan link-nya, sekalian diulik." `repo-review` tetap nama alat di repo ini.

Tempel link repo (GitHub, GitLab, Codeberg) atau halaman web mana saja, AI menulis review lengkap dengan susunan seperti katalog Repo Rahasia
(contoh: dika.web.id/link/review/pectin): cocok dan lewati kalau, fitur, cara install, plus minus, kesimpulan,
spek dan fakta, catatan keamanan, alternatif, FAQ, riwayat perubahan dan sumber.

Hasilnya file markdown di `site/content/repo/`, lalu Hugo membangunnya jadi web statis di GitHub Pages.

Panduan pasang langkah demi langkah untuk dikawebid/link dan dika.web.id/link: [docs/PANDUAN.md](docs/PANDUAN.md).

## Tech stack

| Bagian | Teknologi | Fungsinya |
|---|---|---|
| Generator review | Go 1.22, hanya pustaka standar (tanpa dependensi luar) | Perintah `gen` (tulis review), `refresh` (cek harian), `admin` (arsip) dan `serve` (versi web lama) |
| AI | API chat yang kompatibel dengan OpenAI (`/chat/completions`) | Menulis isi review dari README dan data repo; bisa OpenAI, OpenRouter, vLLM, 9router atau server lain yang sejenis |
| Sumber data | API GitHub, API GitLab, API Gitea/Forgejo (Codeberg), halaman web biasa | Metadata repo (stars, forks, lisensi, rilis), README, gambar dan video untuk galeri |
| Situs | Hugo 0.172 (situs statis), HTML, CSS dan sedikit JavaScript tanpa framework | Beranda, halaman review, topik (kategori dan tag), perubahan, pencarian dan urutan |
| Otomatisasi | GitHub Actions: `generate.yml`, `deploy.yml`, `refresh.yml`, `admin.yml` | Buat review, deploy situs, cek harian jam 01.17 WIB, arsip dan pulihkan |
| Hosting situs | GitHub Pages dengan domain sendiri (`dika.web.id/link/`) | Menyajikan situs statis hasil build Hugo |
| Bot, form, penghitung baca | Cloudflare Workers (JavaScript biasa, tanpa dependensi npm), dipasang dengan `wrangler` | Bot Telegram, form web berpassword, penghitung baca (`/hit`, `/views`) |
| Penyimpanan Worker | Workers KV, Cache API, Rate Limiting Cloudflare | Angka baca per review, cache daftar hitungan dan penanda kunjungan harian, batas kiriman form |
| Chat | Telegram Bot API (webhook) | Kirim link ke bot dan terima link hasil review |
| Komentar | giscus di atas GitHub Discussions | Kolom komentar dengan login GitHub |
| Tes | `go test` dan `node --test` | Tes generator (GitHub dan AI palsu), build situs di sub path (kalau Hugo terpasang), dan tes Worker (API GitHub di-mock) |
| Opsional | Docker (image distroless) | Menjalankan versi web lama `serve` di server sendiri |

## Alur

1. **Buat review** (workflow `generate.yml`, dijalankan manual dengan link repo):
   Go mengambil metadata repo dari GitHub API (stars, forks, lisensi, bahasa, topik, tanggal, rilis) dan README,
   mengirimnya ke endpoint OpenAI-compatible `/chat/completions`, lalu menulis
   `site/content/repo/<nama>.md` (frontmatter untuk fakta dan putusan, isi artikel dalam markdown biasa) dan meng-commit-nya.
2. **Deploy situs** (workflow `deploy.yml`): Hugo membangun `site/` dan menerbitkannya ke GitHub Pages.
   Jalan otomatis setelah review baru, dan setiap ada push yang mengubah `site/`.

Kalau beberapa kiriman datang bersamaan, workflow `generate.yml`, `admin.yml` dan `refresh.yml` mengantre (sampai 100, `queue: max`) dan jalan satu per satu.

Angka stars, rilis dan tanggal diambil dari GitHub, bukan dari AI.

### Sumber yang didukung

| Link | Yang dibaca | Fakta |
|---|---|---|
| GitHub | API + README | stars, forks, lisensi, bahasa, rilis, tanggal |
| GitLab (gitlab.com, atau host di `GITLAB_HOSTS`) | API + README | sama seperti GitHub |
| Codeberg, gitea.com (atau host di `GITEA_HOSTS`) | API Gitea/Forgejo + README | sama seperti GitHub |
| Halaman web lain (npm, PyPI, situs produk, ...) | judul, deskripsi, og:image dan teks halaman | sumber dan tanggal isi halaman berubah |

Link ke localhost, jaringan lokal atau alamat IP privat ditolak.

### Dua bahasa

Daftar review tampil 5 per halaman (`per_halaman` di `site/hugo.toml`).

Situsnya berbahasa Indonesia, dengan versi Inggris di `/en/` (saklar ID/EN di menu atas pindah ke halaman yang sama).

- Setiap review baru ditulis dalam bahasa Indonesia, lalu diterjemahkan AI dan disimpan di `site/content-en/repo/` dengan nama file yang sama.
  Ini memakai **satu panggilan AI tambahan** per review; isi variable `REVIEW_ENGLISH=false` untuk mematikannya.
- Fakta, perintah dan link selalu disalin dari versi Indonesia, bukan dari hasil terjemahan.
- Kalau terjemahan gagal, review Indonesianya tetap terbit, dan di `/en/` review itu tampil dengan tanda "in Indonesian". Kirim lagi dengan `/force` untuk mencoba ulang.
- Mengedit file Indonesia dengan tangan tidak mengubah versi Inggrisnya, jadi edit dua-duanya.
- Teks tampilan (menu, tombol, judul bagian) ada di `site/i18n/id.toml` dan `site/i18n/en.toml`. Komentar dan angka baca dipakai bersama oleh kedua bahasa.

### Screenshot dan video

Generator mengambil gambar dan video dari README (atau og:image dan gambar di halaman web): badge, logo, ikon kecil,
SVG dan versi gambar mode gelap dilewati, video GitHub (user-attachments) dan YouTube ikut. Di halaman review, gambar pertama
tampil di atas dan sisanya dibuka lewat "Lihat N gambar". Gambar tetap diambil dari server aslinya.

### Cek harian dan riwayat

Workflow `refresh.yml` jalan setiap hari jam 01.17 WIB (dan bisa dijalankan manual). Isinya `repo-review refresh`:
- memperbarui fakta semua review dari API, **tanpa memanggil AI** (gratis dan cepat);
- menyimpan hasilnya di `site/data/repos/<slug>.json`, jadi markdown review tidak pernah diubah;
- mencatat riwayat untuk rilis baru, perubahan lisensi, deskripsi, topik, bahasa, status diarsipkan pemiliknya,
  repo hilang, dan stars/forks kalau berubah minimal 5% atau 100; untuk halaman web, mencatat saat isi halamannya berubah;
- mencatat geseran kecil (stars, forks, issue terbuka, tanggal push) sebagai "angka harian", ditampilkan tenang
  dan dibuang setelah 30 hari;
- commit dan deploy ulang hanya kalau ada yang berubah.

Halaman review menampilkan tanggal "Terakhir dicek" di "Spek dan fakta" dan bagian "Riwayat perubahan" (keduanya di "Detail",
paling bawah "Review ditulis"). Halaman `/perubahan/` mengumpulkan riwayat semua review per tanggal.
Isi review (teks AI) tidak ditulis ulang otomatis; pakai `gen -force` atau `/force` di bot kalau perlu.
Setiap penulisan ulang ikut tercatat di riwayat beserta bagian review yang berubah (misalnya Fitur, Cara install,
Kesimpulan) dan pergantian model AI.

GitHub mematikan workflow terjadwal di repo publik yang 60 hari tidak ada aktivitas. Commit dari cek harian biasanya
cukup menjaganya tetap aktif; kalau berhenti, aktifkan lagi di tab Actions.

### Pencarian, urutan katalog dan penghitung baca

Halaman depan punya kotak cari (judul, ringkasan, repo, bahasa, kategori, tag, topik; disaring langsung di browser), pilihan urutan (Terbaru, Stars, Diupdate, Paling banyak dibaca) dan filter kategori.
"Paling banyak dibaca" memakai penghitung di Cloudflare Worker (`telegram-worker/src/views.js`, KV `VIEWS`) dan baru tampil
kalau `[params.views] endpoint` di `site/hugo.toml` diisi alamat Worker. Cara pasang ada di `docs/PANDUAN.md` bagian 8b.

### Arsip review (admin)

Lewat bot Telegram:
- `/arsip pectin` atau `/arsip https://github.com/Cosmo/pectin`: review disembunyikan dari situs (halaman, katalog, kategori, sitemap), filenya tetap ada.
- `/pulihkan pectin`: tampil lagi.
- `/daftar_arsip`: lihat yang sedang diarsipkan.

Perintah ini menjalankan workflow `admin.yml`, lalu bot membalas hasilnya. Review yang diarsipkan dilewati cek harian
sampai dipulihkan. Di komputer sendiri: `go run . admin arsip pectin`.

Ini berbeda dari keterangan "sudah diarsipkan pemiliknya" di halaman review, yang artinya repo-nya sendiri diarsipkan (hanya baca) oleh pemiliknya.

### Komentar (login GitHub)

Kolom komentar memakai [giscus](https://giscus.app), yang menyimpan komentar di GitHub Discussions repo ini. Gratis dan tanpa server.

1. Repo situs harus publik. Di **Settings > General > Features**, centang **Discussions**.
2. Pasang aplikasi giscus: https://github.com/apps/giscus, pilih repo ini saja.
3. Buka https://giscus.app, isi nama repo, pilih mapping **pathname** dan kategori (mis. Announcements),
   lalu salin `data-repo-id` dan `data-category-id`.
4. Isi `[params.giscus]` di `site/hugo.toml`: `repo`, `repoId`, `category`, `categoryId`. Push, dan kolom komentar muncul di setiap review.

Selama `repoId` atau `categoryId` kosong, kolom komentar tidak tampil. Link dari AI hanya dipakai kalau http/https,
dan HTML mentah di markdown tidak dirender Hugo.

## Pasang di GitHub

1. Buat repo GitHub dan push folder ini ke branch `main`.
2. **Settings > Pages > Build and deployment > Source**: pilih **GitHub Actions**.
3. **Settings > Secrets and variables > Actions**:
   - Tab *Secrets*: `OPENAI_API_KEY` (API key AI kamu).
   - Tab *Variables*: `OPENAI_BASE_URL` (mis. `https://api.openai.com/v1`, `https://openrouter.ai/api/v1`)
     dan `OPENAI_MODEL` (mis. `gpt-4o-mini`). Opsional: `OPENAI_JSON_MODE=true` kalau server AI-mu mendukung
     `response_format: json_object`. Kalau base URL-mu tidak mau terlihat, simpan sebagai secret `OPENAI_BASE_URL`.
4. **Settings > Actions > General > Workflow permissions**: biarkan default; workflow sudah meminta izin
   `contents: write` sendiri. Kalau branch `main` diproteksi, izinkan GitHub Actions push ke sana.
5. Tab **Actions > Buat review > Run workflow**, tempel link (boleh beberapa, pisahkan spasi).
   Centang *force* untuk menulis ulang review yang sudah ada.

Situs muncul di `https://<user>.github.io/<nama-repo>/`. Untuk domain sendiri, atur di Settings > Pages.

### Daftar secret dan variable GitHub

| Nama | Jenis | Wajib | Isi |
|---|---|---|---|
| `OPENAI_API_KEY` | Secret | ya | API key AI |
| `OPENAI_BASE_URL` | Variable (atau Secret) | ya | base URL OpenAI-compatible, mis. `https://api.openai.com/v1` |
| `OPENAI_MODEL` | Variable | ya | nama model |
| `OPENAI_JSON_MODE` | Variable | tidak | `true` kalau server mendukung `json_object` |
| `REVIEW_ENGLISH` | Variable | tidak | `false` untuk tidak menulis versi Inggris (hemat satu panggilan AI per review) |
| `TELEGRAM_BOT_TOKEN` | Secret | untuk bot | token bot, untuk mengirim link hasil |
| `SITE_URL` | Variable | tidak | alamat situs kalau pakai domain sendiri |

Token GitHub untuk membaca data repo tidak perlu dibuat: workflow memakai token bawaan Actions.

## Bot Telegram dan form web

Selain tab Actions, link bisa dikirim lewat bot Telegram (link review dikirim balik ke chat) atau
lewat form web berpassword. Keduanya berjalan di satu Cloudflare Worker gratis di `telegram-worker/`;
cara pasang dan daftar secret Worker ada di `telegram-worker/README.md`.

Secret Worker: `GITHUB_TOKEN` (fine-grained, repo ini saja, Actions: Read and write), `FORM_PASSWORD` (form),
`TELEGRAM_WEBHOOK_SECRET` dan `ALLOWED_CHAT_IDS` (bot).

Catatan: endpoint AI harus bisa diakses dari internet (runner GitHub). Server di jaringan rumah seperti
Ollama atau 9router lokal perlu dibuka lewat tunnel, atau jalankan `gen` di komputermu sendiri lalu push.

## Menjalankan di komputer sendiri

Butuh Go 1.22+ dan Hugo 0.172+ (versi standar cukup, tidak perlu extended).

```bash
cp .env.example .env          # isi OPENAI_BASE_URL, OPENAI_API_KEY, OPENAI_MODEL
set -a; . ./.env; set +a
go run . gen https://github.com/pemilik/repo     # tulis site/content/repo/repo.md
hugo server --source site                        # pratinjau di http://localhost:1313
```

Opsi `gen`: `-force` tulis ulang, `-out` folder lain, `-from-json file.json` ubah review JSON jadi markdown tanpa memanggil AI.

Perintah lain: `go run . refresh` (cek fakta semua review), `go run . admin arsip|pulihkan|daftar [slug]`.

Markdown hasilnya boleh diedit tangan. Halaman review menyusun ulang bagiannya dari judul `##`
(`site/layouts/repo/single.html`): judul bawaan punya tempat tetap, judul `##` lain yang kamu tambah tampil di "Detail".

Versi web lama (form + katalog dinamis) masih ada: `go run . serve`.

## Tes tanpa API key

```bash
go test ./...                                  # unit + alur penuh dengan GitHub dan AI palsu
go run ./cmd/mockllm &                         # AI palsu di :9999
OPENAI_BASE_URL=http://localhost:9999/v1 OPENAI_MODEL=x go run . gen Cosmo/pectin
```

## Struktur

| Path | Isi |
|---|---|
| `gen.go`, `markdown.go` | perintah `gen` dan pembuat markdown |
| `sources.go`, `media.go` | baca GitLab, Gitea/Codeberg dan halaman web; ambil screenshot dan video |
| `refresh.go`, `archive.go` | cek harian + riwayat, arsip admin |
| `github.go`, `llm.go`, `review.go` | ambil data GitHub, klien AI, prompt dan skema review |
| `main.go`, `templates/`, `static/` | versi web `serve` |
| `site/` | situs Hugo: `hugo.toml`, `layouts/`, `static/style.css`, `content/repo/` |
| `.github/workflows/` | `generate.yml` (buat review), `refresh.yml` (cek harian), `admin.yml` (arsip), `deploy.yml` (GitHub Pages) |
| `telegram-worker/` | Cloudflare Worker: bot Telegram dan form web |
| `demo/` | contoh review pectin (JSON dan HTML) |
