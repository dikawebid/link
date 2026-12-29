# Panduan pasang repo-review di dikawebid/link

Panduan ini untuk susunan berikut:

- Repo situs: `dikawebid/link` (publik), branch `main`.
- Alamat situs: `https://dika.web.id/link/`, halaman review di `https://dika.web.id/link/review/<slug>/`.
- AI: endpoint yang kompatibel dengan OpenAI (`/chat/completions`), API key disimpan di GitHub Actions secrets.
- Bot Telegram dan form web berjalan di satu Cloudflare Worker (`telegram-worker/`).

Urutan yang disarankan: langkah 1 sampai 5 dulu sampai situs tampil dan review pertama jadi, baru bot, komentar, dan sisanya.

---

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

---

## 1. Secret dan variable GitHub Actions

Buka **github.com/dikawebid/link > Settings > Secrets and variables > Actions**.

Tab **Secrets** (isinya tidak bisa dibaca lagi setelah disimpan):

| Nama | Wajib | Isi |
|---|---|---|
| `OPENAI_API_KEY` | ya | API key AI kamu |
| `TELEGRAM_BOT_TOKEN` | untuk bot | token dari @BotFather, dipakai workflow untuk mengirim link hasil ke Telegram |
| `OPENAI_BASE_URL` | pilih salah satu | taruh di sini kalau base URL-nya tidak mau terlihat; kalau tidak, taruh di Variables |

Tab **Variables**:

| Nama | Wajib | Contoh |
|---|---|---|
| `OPENAI_BASE_URL` | ya (kalau tidak di Secrets) | `https://api.openai.com/v1`, `https://openrouter.ai/api/v1` |
| `OPENAI_MODEL` | ya | `gpt-4o-mini` |
| `OPENAI_JSON_MODE` | tidak | `true` kalau server AI-mu mendukung `response_format: json_object` (OpenAI, OpenRouter, vLLM). Kosongkan kalau ragu. |
| `REVIEW_ENGLISH` | tidak | Bawaannya `true`: setiap review juga ditulis dalam bahasa Inggris di `/en/`, dengan satu panggilan AI tambahan. Isi `false` untuk mematikan. |
| `SITE_URL` | tidak | `https://dika.web.id/link/` (cadangan untuk pesan Telegram kalau alamat dari deploy tidak terbaca) |

Token GitHub untuk membaca data repo tidak perlu dibuat: workflow memakai token bawaan Actions.

**Penting:** endpoint AI harus bisa diakses dari internet, karena review ditulis di server GitHub, bukan di komputermu.
Server di jaringan rumah (mis. 9router atau Ollama di Lenovo M910s) perlu dibuka dulu lewat tunnel
(Cloudflare Tunnel, Tailscale Funnel, dsb.) dan sebaiknya dilindungi API key.
Cara lain: jalankan `gen` di komputer sendiri lalu push hasilnya (lihat bagian 11).

## 2. Aktifkan GitHub Pages

**Settings > Pages > Build and deployment > Source**: pilih **GitHub Actions**.

Jangan isi kolom *Custom domain* di repo `link`. Domainnya dipasang di repo situs utama (langkah 3),
dan repo `link` otomatis ikut di bawahnya sebagai `/link/`.

Kalau `main` diproteksi, izinkan GitHub Actions push ke `main` (workflow meng-commit hasil review sendiri).
**Settings > Actions > General > Workflow permissions** boleh dibiarkan default; tiap workflow sudah meminta izin `contents: write` sendiri.

## 3. Domain dika.web.id

Supaya situs muncul di `https://dika.web.id/link/` (bukan `https://dikawebid.github.io/link/`),
`dika.web.id` harus menjadi domain situs utama akun `dikawebid`, yaitu repo bernama **`dikawebid.github.io`**.

1. Kalau repo `dikawebid.github.io` belum ada, buat (publik), isi minimal satu `index.html`, lalu
   aktifkan Pages-nya (**Settings > Pages**, source branch `main` atau GitHub Actions).
2. Di repo `dikawebid.github.io`: **Settings > Pages > Custom domain**, isi `dika.web.id`, simpan.
3. Di pengelola DNS `dika.web.id`, buat record untuk domain utama (`@`):
   - `A` ke `185.199.108.153`, `185.199.109.153`, `185.199.110.153`, `185.199.111.153`
   - opsional `AAAA` ke `2606:50c0:8000::153`, `2606:50c0:8001::153`, `2606:50c0:8002::153`, `2606:50c0:8003::153`
   - opsional `www` sebagai `CNAME` ke `dikawebid.github.io`
   Hapus record `A`/`CNAME` lama untuk `@` yang mengarah ke tempat lain.
   Kalau DNS-nya di Cloudflare, set record ini ke **DNS only** (awan abu-abu) dulu sampai sertifikat HTTPS GitHub terbit.
4. Tunggu centang hijau di halaman Pages, lalu centang **Enforce HTTPS**.
5. Disarankan: verifikasi domain di pengaturan akun/organisasi `dikawebid` (**Settings > Pages > Add a domain**),
   supaya orang lain tidak bisa memakai domainmu di GitHub Pages.

Setelah ini semua proyek Pages milik `dikawebid` tampil di `https://dika.web.id/<nama-repo>/`.

Catatan: kalau `dika.web.id` sekarang sudah dipakai untuk situs lain di server sendiri, jalur `/link/` tidak bisa
disajikan GitHub tanpa memindahkan domain itu ke GitHub Pages. Pilihannya: pindahkan situs utama ke
`dikawebid.github.io`, atau pakai subdomain seperti `link.dika.web.id` (isi di Custom domain repo `link`, CNAME ke `dikawebid.github.io`).

## 4. Deploy pertama

Commit awal dibuat dengan `[skip ci]`, jadi belum ada workflow yang jalan. Setelah langkah 1 sampai 3:

1. Tab **Actions**. Kalau GitHub meminta, tekan tombol untuk mengaktifkan workflow.
2. Pilih **Deploy situs > Run workflow > Run workflow**.
3. Setelah hijau, buka `https://dika.web.id/link/`. Sudah ada satu contoh review: `https://dika.web.id/link/review/pectin/`.

Alamat dasar situs dibaca dari pengaturan Pages saat build. Kalau domain baru dipasang setelah deploy, jalankan **Deploy situs** sekali lagi.

## 5. Review pertama dari tab Actions

1. **Actions > Buat review > Run workflow**.
2. Isi *repo_url* dengan link (GitHub, GitLab, Codeberg, atau halaman web), boleh beberapa dipisah spasi.
3. Centang *force* hanya kalau ingin menulis ulang review yang sudah ada.
4. Workflow menulis `site/content/repo/<slug>.md`, meng-commit, lalu menjalankan deploy sendiri.
   Hasilnya di `https://dika.web.id/link/review/<slug>/`.

Markdown hasilnya boleh diedit langsung di GitHub. Setiap push yang mengubah `site/` men-deploy ulang otomatis.

## 6. Cloudflare Worker (bot Telegram dan form web)

Butuh Node 18+ dan akun Cloudflare (paket gratis cukup). Di `telegram-worker/wrangler.toml` sudah terisi
`GITHUB_REPO = "dikawebid/link"` dan `SITE_URL = "https://dika.web.id/link/"`.

### 6a. Buat bot

Chat dengan @BotFather, kirim `/newbot`, simpan tokennya. Token ini masuk ke secret GitHub `TELEGRAM_BOT_TOKEN`
(langkah 1), **bukan** ke Worker: Worker membalas lewat respons webhook, dan link hasil dikirim oleh workflow.

### 6b. Token GitHub untuk Worker

GitHub > Settings > Developer settings > **Fine-grained tokens > Generate new token**:
- *Resource owner*: `dikawebid`.
- *Repository access*: **Only select repositories**, pilih `dikawebid/link` saja.
- *Permissions > Repository > Actions*: **Read and write**. Izin lain tidak perlu.
- Catat tanggal kedaluwarsanya; setelah lewat, bot dan form berhenti sampai token diganti.

### 6c. Pasang

```bash
cd telegram-worker
npx wrangler login
npx wrangler secret put GITHUB_TOKEN              # token dari 6b
npx wrangler secret put FORM_PASSWORD             # kata sandi form web, pakai yang panjang
npx wrangler secret put TELEGRAM_WEBHOOK_SECRET   # string acak, mis. hasil: openssl rand -hex 32
npx wrangler secret put ALLOWED_CHAT_IDS          # chat id kamu (lihat 6e); boleh beberapa, pisahkan koma
npx wrangler deploy
```

Catat alamat Worker yang muncul, mis. `https://repo-review-telegram.<akun>.workers.dev`.
Form mati kalau `FORM_PASSWORD` kosong, bot mati kalau `TELEGRAM_WEBHOOK_SECRET` kosong, jadi boleh pakai salah satu saja.

### 6d. Sambungkan bot ke Worker

```bash
curl -sS "https://api.telegram.org/bot<TOKEN_BOT>/setWebhook" \
  --data-urlencode "url=https://repo-review-telegram.<akun>.workers.dev/telegram" \
  --data-urlencode "secret_token=<TELEGRAM_WEBHOOK_SECRET yang sama>" \
  --data-urlencode 'allowed_updates=["message"]'
```

Cek: `curl "https://api.telegram.org/bot<TOKEN_BOT>/getWebhookInfo"`. Alamatnya harus berakhiran `/telegram`.

### 6e. Cari chat id

Kirim `/start` ke bot sebelum `ALLOWED_CHAT_IDS` benar. Bot membalas "Bot ini privat. Chat id kamu: 12345".
Simpan angka itu dengan `npx wrangler secret put ALLOWED_CHAT_IDS`; secret baru langsung berlaku tanpa deploy ulang.
Pesan dari chat lain diabaikan.

### 6f. Form web

Buka alamat Worker di browser, tempel link, isi kata sandi, kirim. Halaman hasil menautkan ke `https://dika.web.id/link/`.
Isi `FORM_NOTIFY_CHAT_ID` di `wrangler.toml` (lalu `npx wrangler deploy`) kalau kiriman dari form juga ingin dikabari lewat Telegram.
Form dibatasi 5 kiriman per menit per IP. Untuk lapisan tambahan, pasang Cloudflare Access di depan Worker.

## 7. Memakai bot

- Kirim link, mis. `https://github.com/Cosmo/pectin`, untuk menulis review. Maksimal 5 link sekaligus.
- Tambahkan `/force` di pesan yang sama untuk menulis ulang review yang sudah ada.
- `/arsip pectin` (atau link repo-nya): sembunyikan review dari situs. Filenya tetap ada.
- `/pulihkan pectin`: tampilkan lagi.
- `/daftar_arsip`: daftar review yang diarsipkan.
- `/help`: bantuan.

Bot membalas bahwa permintaan diterima, lalu workflow mengirim link halaman setelah selesai (biasanya beberapa menit).

Kiriman yang datang beruntun (dari bot, form, tab Actions, perintah arsip, atau cek harian) diantrekan sampai 100 dan dijalankan satu per satu sesuai urutan, jadi tidak ada yang batal. Tiap run mengambil `main` terbaru saat mulai, dan kalau `main` sempat maju, push dicoba ulang setelah menarik perubahan terbaru.

Supaya perintah muncul di menu bot, kirim `/setcommands` ke @BotFather, pilih bot, lalu:

```
arsip - Sembunyikan review dari situs
pulihkan - Tampilkan lagi review yang diarsipkan
daftar_arsip - Lihat review yang diarsipkan
help - Bantuan
```

## 8. Komentar dengan giscus

1. Repo `dikawebid/link`: **Settings > General > Features**, centang **Discussions**.
2. Pasang aplikasi giscus di https://github.com/apps/giscus, pilih repo `dikawebid/link` saja.
3. Buka https://giscus.app, isi repo `dikawebid/link`, mapping **pathname**, pilih kategori (mis. Announcements),
   lalu salin `data-repo-id` dan `data-category-id`.
4. Edit `site/hugo.toml`:

   ```toml
   [params.giscus]
     repo = "dikawebid/link"
     repoId = "R_..."         # data-repo-id
     category = "Announcements"
     categoryId = "DIC_..."   # data-category-id
   ```

5. Commit ke `main`. Deploy jalan sendiri, dan kolom komentar muncul di setiap review.

Selama `repoId` atau `categoryId` kosong, kolom komentar tidak tampil.

## 8b. Pencarian, urutan katalog dan penghitung baca

Di halaman depan ada kotak **Cari review**, tombol kategori, dan pilihan urutan:

- **Cari review** menyaring daftar saat kamu mengetik. Yang dicari: judul, ringkasan, nama repo, bahasa, kategori, tag dan topik repo. Beberapa kata = semua kata harus cocok, huruf besar kecil dan aksen diabaikan.
- **Terbaru** (bawaan), **Stars** dan **Diupdate** langsung jalan, tanpa pengaturan.
- **Paling banyak dibaca** baru muncul setelah penghitung baca dipasang (langkah di bawah).
- Pencarian dan pilihan tersimpan di alamat halaman, mis. `https://dika.web.id/link/?q=android&urut=stars&kategori=media`, jadi bisa dibagikan.
- Tanpa JavaScript, katalog tetap tampil dengan urutan bawaan.

### Pasang penghitung baca

Penghitung ini berjalan di Cloudflare Worker yang sama dengan bot (bagian 6), memakai Workers KV gratis.

1. Buat tempat penyimpanan hitungan:

   ```bash
   cd telegram-worker
   npx wrangler kv namespace create VIEWS
   ```

   Catat `id` yang muncul.
2. Di `telegram-worker/wrangler.toml`, di bagian paling bawah, hapus tanda `#` di tiga baris `[[kv_namespaces]]`, `binding = "VIEWS"` dan `id = ...`, lalu isi `id` dengan angka dari langkah 1.
3. Deploy ulang: `npx wrangler deploy`.
4. Cek: buka `https://repo-review-telegram.<akun>.workers.dev/views` di browser. Hasilnya harus seperti `{"views":{},"updated":"..."}`.
5. Di `site/hugo.toml`, isi alamat Worker:

   ```toml
   [params.views]
     endpoint = "https://repo-review-telegram.<akun>.workers.dev"
   ```

6. Commit ke `main`. Deploy situs jalan sendiri, lalu setiap halaman review mulai mengirim hitungan.

Yang perlu diketahui:

- Hitungan **mulai dari nol** saat dipasang; kunjungan sebelumnya tidak tercatat.
- Satu pengunjung dihitung sekali per review per hari. Bot, crawler dan pratinjau link tidak dihitung.
  Tidak ada cookie; Worker hanya menyimpan sidik acak (hash) kunjungan selama sehari di cache Cloudflare, bukan IP, dan di KV hanya angka per review.
- Angka di halaman depan bisa terlambat sampai sekitar 5 menit (disimpan sementara supaya hemat kuota).
- Hitungan hanya diterima dari situsmu sendiri (asal `SITE_URL` di `wrangler.toml`, http maupun https). Kalau situs dibuka dari domain lain, isi `VIEWS_ALLOWED_ORIGINS`, mis. `"https://dika.web.id,https://link.dika.web.id"`.
- Batas paket gratis Workers KV: 1.000 tulis, 1.000 list dan 100.000 baca per hari. Satu kunjungan yang dihitung memakai satu tulis. Kalau lewat batas, sisa hari itu tidak terhitung, dan situs tetap jalan.
- Untuk mematikan, kosongkan lagi `endpoint` di `hugo.toml`.

## 9. Cek harian

Workflow **Cek harian** jalan otomatis setiap hari jam 01.17 WIB, dan bisa dijalankan manual dari tab Actions.

- Memperbarui fakta semua review (stars, forks, rilis, lisensi, tanggal) dari API, **tanpa memanggil AI**.
- Menyimpan hasil di `site/data/repos/<slug>.json`; teks review tidak diubah.
- Mencatat riwayat perubahan (rilis baru, lisensi, deskripsi, stars/forks naik turun minimal 5% atau 100, dsb.).
- Geseran kecil (stars, forks, issue terbuka, tanggal push) dicatat sebagai "angka harian" dan dibuang setelah 30 hari.
- Review yang ditulis ulang (`/force` di bot atau `force` di workflow) juga tercatat, lengkap dengan bagian yang berubah.
- Semua riwayat bisa dilihat di halaman **Perubahan** (`https://dika.web.id/link/perubahan/`).
- Commit dan deploy ulang hanya kalau ada yang berubah. Review yang diarsipkan dilewati.

GitHub mematikan workflow terjadwal di repo publik yang 60 hari tanpa aktivitas. Kalau berhenti, aktifkan lagi di tab Actions.

## 10. Kalau ada masalah

| Gejala | Penyebab dan cara cek |
|---|---|
| "Buat review" gagal dengan pesan *Isi variable OPENAI_BASE_URL dan OPENAI_MODEL* | Variable belum diisi atau salah tab. Cek langkah 1. |
| "Buat review" gagal saat memanggil AI (timeout, connection refused, 401) | Endpoint tidak bisa dijangkau dari internet, base URL kurang `/v1`, API key salah, atau nama model salah. Coba base URL dan key yang sama dengan `curl` dari luar jaringan rumah. |
| Balasan AI bukan JSON yang valid | Coba isi `OPENAI_JSON_MODE=true` kalau server mendukung, atau pakai model yang lebih besar. |
| "Deploy situs" gagal di langkah *configure-pages* atau *deploy-pages* | Pages belum diaktifkan dengan source **GitHub Actions** (langkah 2). |
| Situs muncul di `dikawebid.github.io/link/`, bukan `dika.web.id/link/` | Custom domain belum dipasang di repo `dikawebid.github.io`, atau DNS belum menyebar. Setelah beres, jalankan **Deploy situs** lagi. |
| Tampilan berantakan (CSS hilang) atau link mengarah ke alamat lama | Situs dibangun sebelum domain dipasang. Jalankan **Deploy situs** lagi. |
| Workflow gagal saat `git push` | Branch `main` diproteksi. Izinkan GitHub Actions push. |
| Bot diam | Cek `getWebhookInfo`: alamat harus berakhiran `/telegram`, `secret_token` sama dengan `TELEGRAM_WEBHOOK_SECRET`, dan chat id ada di `ALLOWED_CHAT_IDS`. Log Worker: `npx wrangler tail`. |
| Bot bilang permintaan diterima, tapi link hasil tidak pernah datang | Secret `TELEGRAM_BOT_TOKEN` belum ada di repo GitHub, atau workflow-nya gagal (lihat tab Actions). |
| Bot atau form bilang GitHub menolak (401/403/404) | Token Worker kedaluwarsa, bukan untuk repo `dikawebid/link`, atau izin Actions bukan *Read and write*. |
| Pilihan "Paling banyak dibaca" tidak muncul | `endpoint` di `site/hugo.toml` masih kosong, atau `https://<worker>/views` tidak menjawab (404 berarti KV `VIEWS` belum terpasang di `wrangler.toml` atau Worker belum di-deploy ulang). |
| Hitungan baca tidak bertambah | Tunggu sampai 5 menit. Pengunjung yang sama hanya dihitung sekali sehari, dan pemblokir iklan bisa menahan kirimannya. Kalau situs dibuka dari domain selain `SITE_URL`, isi `VIEWS_ALLOWED_ORIGINS`. |
| Cek harian berhenti jalan | Repo 60 hari tanpa aktivitas. Aktifkan lagi di tab Actions. |

## 11. Menjalankan di komputer sendiri

Butuh Go 1.22+ dan Hugo 0.172+.

```bash
cp .env.example .env          # isi OPENAI_BASE_URL, OPENAI_API_KEY, OPENAI_MODEL
set -a; . ./.env; set +a
go run . gen https://github.com/pemilik/repo     # tulis site/content/repo/repo.md
hugo server --source site                        # pratinjau di http://localhost:1313
git add site && git commit -m "Review: pemilik/repo" && git push   # deploy jalan sendiri
```

Cara ini cocok kalau AI-mu hanya ada di jaringan rumah. Tes tanpa API key: `go test ./...`.
