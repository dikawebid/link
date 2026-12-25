# Worker repo-review: bot Telegram dan form web

Cloudflare Worker ini punya dua pintu masuk yang sama-sama menjalankan workflow **Buat review** di GitHub Actions:

- **Bot Telegram** (`POST /telegram`): kirim link repo ke bot, workflow mengirim link halaman review ke chat yang sama.
- **Form web** (`GET /`): buka alamat Worker di browser, tempel link, isi kata sandi, lalu kirim.

Kamu boleh memakai salah satu saja. Form mati kalau `FORM_PASSWORD` kosong; bot mati kalau `TELEGRAM_WEBHOOK_SECRET` kosong.

```
Telegram -> Worker (cek secret + chat id) -> GitHub API workflow_dispatch -> Actions: gen + commit + deploy -> pesan link
```

## 1. Buat bot (lewati kalau hanya pakai form)

Chat dengan @BotFather, `/newbot`, simpan token bot-nya.

## 2. Token GitHub untuk Worker

GitHub > Settings > Developer settings > Fine-grained tokens > Generate new token:
- Repository access: **Only select repositories**, pilih repo situs saja.
- Permissions > Repository > **Actions: Read and write** (yang lain tidak perlu).

## 3. Pasang Worker

Butuh Node 18+ dan akun Cloudflare (paket gratis cukup).

```bash
cd telegram-worker
# ubah GITHUB_REPO di wrangler.toml jadi pemilik/nama-repo situs kamu
npx wrangler login
npx wrangler secret put GITHUB_TOKEN              # token dari langkah 2
npx wrangler secret put FORM_PASSWORD             # kata sandi form, pakai yang panjang
npx wrangler secret put TELEGRAM_WEBHOOK_SECRET   # string acak, mis. hasil: openssl rand -hex 32
npx wrangler secret put ALLOWED_CHAT_IDS          # chat id kamu (lihat langkah 5), boleh beberapa dipisah koma
npx wrangler deploy                               # catat URL-nya, mis. https://repo-review-telegram.<akun>.workers.dev
```

## 4. Sambungkan bot ke Worker

```bash
curl -sS "https://api.telegram.org/bot<TOKEN_BOT>/setWebhook" \
  --data-urlencode "url=https://repo-review-telegram.<akun>.workers.dev/telegram" \
  --data-urlencode "secret_token=<TELEGRAM_WEBHOOK_SECRET yang sama>" \
  --data-urlencode 'allowed_updates=["message"]'
```

Cek dengan `curl "https://api.telegram.org/bot<TOKEN_BOT>/getWebhookInfo"`.

## 5. Cari chat id kamu

Kirim `/start` ke bot sebelum ALLOWED_CHAT_IDS diisi (atau dengan id yang salah): bot membalas
"Bot ini privat. Chat id kamu: 12345". Isi angka itu dengan `npx wrangler secret put ALLOWED_CHAT_IDS`;
secret baru langsung berlaku tanpa deploy ulang.

## 6. Secret di repo GitHub

Settings > Secrets and variables > Actions > Secrets: tambahkan `TELEGRAM_BOT_TOKEN` (token bot),
supaya workflow bisa mengirim link hasilnya. Opsional, variable `SITE_URL` kalau situsmu memakai domain sendiri.

## Form web

Buka `https://repo-review-telegram.<akun>.workers.dev/`. Isi `SITE_URL` di wrangler.toml supaya halaman hasil
menautkan ke situsmu. Isi `FORM_NOTIFY_CHAT_ID` kalau ingin kiriman dari form juga dikabari lewat bot Telegram.

Pengaman form:
- kata sandi dibandingkan setelah di-hash, jadi tidak bocor lewat waktu respons;
- maksimal 5 kiriman per menit per IP (binding Rate Limiting Cloudflare, dengan cadangan di memori);
- kiriman dari situs lain ditolak (cek header Origin), halaman tidak bisa dibuka di dalam iframe;
- hanya link http/https publik yang diterima (bukan localhost atau jaringan lokal), maksimal 5.

Untuk lapisan tambahan, kamu bisa memasang Cloudflare Access (gratis sampai 50 pengguna) di depan Worker,
supaya form hanya terbuka setelah login email.

## Penghitung baca (opsional)

Worker juga bisa menghitung berapa kali halaman review dibaca, untuk urutan "Paling banyak dibaca" di halaman depan:
`POST /hit/<slug>` dari halaman review dan `GET /views` (JSON) untuk halaman depan. Hitungan disimpan di KV `VIEWS`.

```bash
npx wrangler kv namespace create VIEWS   # salin id-nya ke blok [[kv_namespaces]] di wrangler.toml
npx wrangler deploy
```

Lalu isi `[params.views] endpoint` di `site/hugo.toml` dengan alamat Worker. Tanpa binding `VIEWS`, kedua alamat itu menjawab 404.
Satu pengunjung dihitung sekali per review per hari (hash di cache Cloudflare, bukan IP), bot tidak dihitung,
dan hanya asal `SITE_URL` (atau `VIEWS_ALLOWED_ORIGINS`) yang diterima.

## Pemakaian bot

- `https://github.com/Cosmo/pectin` : tulis review (boleh juga link GitLab, Codeberg atau halaman web)
- beberapa link sekaligus (maks 5)
- tambahkan `/force` untuk menulis ulang review yang sudah ada
- `/arsip <slug atau link>` : sembunyikan review dari situs
- `/pulihkan <slug atau link>` : tampilkan lagi
- `/daftar_arsip` : daftar review yang diarsipkan
- `/help` : bantuan

Supaya perintah muncul di menu bot, kirim ke @BotFather `/setcommands` lalu:
```
arsip - Sembunyikan review dari situs
pulihkan - Tampilkan lagi review yang diarsipkan
daftar_arsip - Lihat review yang diarsipkan
help - Bantuan
```

Orang lain yang menemukan bot kamu tidak bisa memakainya: pesan dari chat yang tidak terdaftar diabaikan.

## Tes

```bash
npm test     # node --test, GitHub API di-mock
```
