---
title: "Agent Trap Firewall (agent-trap)"
description: "Reverse-proxy firewall berbasis Rust yang mengalihkan AI agent ofensif dan scanner otomatis ke jebakan decoy, bukan sekadar memblokirnya."
date: "2026-12-29T02:51:58Z"
slug: "agent-trap-firewall"
categories: ["Keamanan"]
tags: ["Self-hosted", "Rust", "Honeypot & Deception", "Serverless opsional"]
difficulty: "Menengah"
lede: "Agent Trap Firewall adalah reverse proxy open-source yang ditulis dengan Rust dan dipasang di depan website atau web app (Next.js, Laravel, Django, Rails, WordPress, Go, maupun situs statis). Pengunjung manusia dan crawler yang sah diteruskan ke upstream asli, sementara AI agent ofensif dan bot pentest dinilai risikonya secara real time, diperlambat (tarpit), lalu diarahkan ke lingkungan palsu: game Tetris, panel admin palsu berisi kredensial canary bertanda tangan HMAC-SHA256, labirin halaman prosedural, dan API JSON palsu. Kalau kredensial canary dipakai ulang, agent-trap mengirim alert webhook dan memblokir pelaku selama 24 jam. Proyek ini menyediakan mode monitor dan enforce, port serverless TypeScript untuk Cloudflare Workers/Pages dan Vercel, serta endpoint operasional /healthz dan /__trap/metrics. README menegaskan ini lapisan deception tambahan, bukan pengganti patching, autentikasi, rate limiting, atau WAF produksi."
verdict:
  suitable_if: ["Kamu punya website atau web app dan ingin menambah lapisan deception untuk memperlambat scanner serta AI agent ofensif", "Kamu nyaman menempatkan reverse proxy di belakang Nginx/Caddy/Cloudflare yang sudah menangani TLS", "Kamu ingin mulai aman dengan mode monitor dulu sebelum mengaktifkan enforce", "Kamu butuh opsi deploy tanpa VPS lewat Cloudflare Workers/Pages atau Vercel"]
  skip_if: ["Kamu mencari WAF produksi lengkap dengan proteksi WebSocket, body inspection besar, dan state persisten", "Situsmu bergantung pada WebSocket, karena README menyebut WebSocket belum diproksi (dijawab 501)", "Kamu tidak bisa menaruh proxy di depan situs atau tidak mau mengurus konfigurasi dan secret", "Kamu butuh proyek yang sudah matang dan teruji lama — repo ini masih sangat baru (rilis v0.0.1, 7 star)"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "ifqygazhar/agent-trap-firewall"
  url: "https://github.com/ifqygazhar/agent-trap-firewall"
  homepage: ""
  readme_url: "https://github.com/ifqygazhar/agent-trap-firewall#readme"
  source: "github"
  host: "github.com"
  meta_available: true
  stars: 7
  forks: 1
  created: "2026-12-20T23:27:10Z"
  pushed: "2026-12-21T06:03:11Z"
  latest_release: "v0.0.1"
  language: "Rust"
  license: "Other"
  topics: []
  checked_at: "2026-12-29T02:51:32Z"
facts:
  - {label: "Lisensi", value: "Apache-2.0 menurut README (metadata GitHub: Other)"}
  - {label: "Rilis terbaru", value: "v0.0.1"}
  - {label: "Statistik repo", value: "7 star, 1 fork; dibuat 2026-12-20, push terakhir 2026-12-21"}
  - {label: "Endpoint operasional", value: "GET /healthz (200 ok tanpa scoring) dan GET /__trap/metrics (butuh Bearer token)"}
  - {label: "Ambang skor default", value: "tarpit_threshold 30, trap_threshold 60, trap_ttl_secs 1800"}
  - {label: "Klaim benchmark proyek", value: "Overhead p50 0.174 ms; biner stripped 3.6 MB (diukur terhadap demo/upstream.py di Linux x86_64)"}
  - {label: "Demo live", value: "https://daychair-landing.rapidquartz728.workers.dev/ (mode enforce, state di Cloudflare KV)"}
  - {label: "Kontribusi", value: "Wajib lolos cargo fmt --check, cargo clippy --all-targets -- -D warnings, dan cargo test"}
media:
  - {kind: "image", url: "https://raw.githubusercontent.com/ifqygazhar/agent-trap-firewall/HEAD/docs/demo.gif", alt: "Humans pass through to the real website while offensive AI agents are diverted into the decoy trap"}
model: "deepseek-v4-pro"
---

Agent Trap Firewall adalah reverse proxy open-source yang ditulis dengan Rust dan dipasang di depan website atau web app (Next.js, Laravel, Django, Rails, WordPress, Go, maupun situs statis). Pengunjung manusia dan crawler yang sah diteruskan ke upstream asli, sementara AI agent ofensif dan bot pentest dinilai risikonya secara real time, diperlambat (tarpit), lalu diarahkan ke lingkungan palsu: game Tetris, panel admin palsu berisi kredensial canary bertanda tangan HMAC-SHA256, labirin halaman prosedural, dan API JSON palsu. Kalau kredensial canary dipakai ulang, agent-trap mengirim alert webhook dan memblokir pelaku selama 24 jam. Proyek ini menyediakan mode monitor dan enforce, port serverless TypeScript untuk Cloudflare Workers/Pages dan Vercel, serta endpoint operasional /healthz dan /__trap/metrics. README menegaskan ini lapisan deception tambahan, bukan pengganti patching, autentikasi, rate limiting, atau WAF produksi.

## Cocok buat siapa?

- Pemilik situs atau tim kecil yang ingin menambah jebakan untuk bot scanner dan AI agent
- DevOps/engineer yang terbiasa dengan reverse proxy, Docker, dan environment variable
- Tim yang deploy di Cloudflare atau Vercel dan ingin proteksi tanpa VPS
- Peneliti keamanan yang ingin bereksperimen dengan teknik tarpit dan canary trap

## Fitur yang paling kepakai

- **Risk scoring real time** Menggabungkan pola payload (SQLi, XSS, path traversal, probe SSRF), perilaku (enumerasi, brute force auth, rate request), User-Agent scanner, dan honeypot pasif seperti /.env dan /.git/config.
- **Tarpit** Identitas dengan skor di atas tarpit_threshold (default 30) diberi delay sebelum diproses lebih lanjut.
- **Decoy Tetris** Game Tetris vanilla HTML/CSS/JS yang menjanjikan 'emergency access' bila pemain menghapus 3 baris; token yang didapat adalah canary.
- **Panel admin palsu** Form login dan dashboard deterministik yang ditanami kredensial canary bertanda tangan HMAC-SHA256.
- **Labirin halaman & API JSON palsu** Sumber link dan endpoint palsu yang tak berujung dan tidak pernah menyentuh backend atau data asli.
- **Deteksi canary + blokir 24 jam** Pemakaian ulang kredensial canary memicu alert webhook JSON dan blokir 403 Forbidden selama 24 jam.
- **Sticky trap** Identitas pengunjung memakai cookie bertanda tangan (fallback hash IP + User-Agent), dengan sinyal kuat dicerminkan ke bucket per-IP dan per-subnet (/24, /64) agar rotasi User-Agent atau cookie tidak mereset jebakan.
- **Mode monitor dan enforce** Mode monitor hanya mencatat skor tanpa mengubah respons; enforce menjalankan tarpit, decoy, dan blokir.
- **Endpoint operasional** GET /healthz mengembalikan 200 ok tanpa scoring; GET /__trap/metrics memberi statistik JSON real time dengan Bearer token.
- **Port serverless** Port TypeScript zero-dependency untuk Cloudflare Workers (opsional KV), Cloudflare Pages Functions, dan Vercel (opsional Upstash Redis/Vercel KV), disebut 100% kompatibel secara kriptografis dengan biner Rust.
- **Logging & privasi** Log event JSONL, dengan opsi hash_ips_in_logs untuk meng-hash IP memakai secret canary (HMAC).

## Spek dan kompatibilitas

| Bagian | Keterangan |
| --- | --- |
| Bahasa & build | Rust stable >= 1.80; cargo build --release |
| Ukuran biner | ~3.6 MB (static binary, disebut tanpa runtime dependency) |
| Platform benchmark | Linux x86_64 (klaim proyek, diukur terhadap demo/upstream.py) |
| Dependensi runtime | Tidak ada menurut README; TLS untuk pengunjung tetap ditangani Nginx/Caddy/Cloudflare |
| State | In-memory saja; restart proses mereset skor, trap, dan blokir |
| Port serverless | Cloudflare Workers, Cloudflare Pages Functions, Vercel Edge Function / Next.js middleware |
| Konfigurasi | File TOML (config.example.toml) + secret lewat environment variable AGENT_TRAP_CANARY_SECRET dan AGENT_TRAP_ADMIN_TOKEN |

> Angka ukuran biner (~3.6 MB) dan latensi (overhead p50 0.174 ms, target < 1 ms) adalah klaim proyek dari benchmark lokal di README, bukan hasil uji independen. Metadata GitHub menulis lisensi 'Other', sedangkan README menyebut Apache-2.0 — perlu dicek langsung di file LICENSE. README juga menulis 'Known Limitations (v0.1)' padahal rilis terbaru yang disebut adalah v0.0.1.

## Gratis atau bayar?

Open source dan gratis; README menyebut lisensi Apache-2.0. Tidak ada tier berbayar atau API key pihak ketiga yang disebut. Biaya hosting (VPS, Cloudflare, Vercel) tidak dibahas di sumber.

## Cara install

1. **Build dari source** Pastikan Rust stable >= 1.80 sudah terpasang, lalu clone dan build release. Biner ada di target/release/agent-trap.

   ```sh
   git clone https://github.com/ifqygazhar/agent-trap-firewall.git && cd agent-trap-firewall && cargo build --release
   ```

2. **Siapkan konfigurasi dan secret** Salin config.example.toml, arahkan upstream ke alamat website (mis. http://127.0.0.1:3000), mulai dengan mode "monitor", lalu set secret lewat environment variable.

   ```sh
   cp config.example.toml config.toml && export AGENT_TRAP_CANARY_SECRET="your-long-random-secret" && export AGENT_TRAP_ADMIN_TOKEN="your-admin-token"
   ```

3. **Validasi konfigurasi** Jalankan flag --check untuk memastikan config valid sebelum proxy dijalankan.

   ```sh
   ./target/release/agent-trap --config config.toml --check
   ```

4. **Jalankan dengan Docker (opsional)** Build image lokal lalu jalankan dengan config.toml di-mount read-only dan port 8080 diekspos.

   ```sh
   docker build -t agent-trap:local . && docker run --rm -p 8080:8080 -v "$PWD/config.toml:/config.toml:ro" agent-trap:local
   ```

5. **Coba demo end-to-end** Jalankan upstream demo (Python stdlib), salin config ke mode enforce, lalu uji dengan curl: pengunjung normal diteruskan, sedangkan /.env memicu decoy dan /api/v1/config membocorkan canary.

   ```sh
   python3 demo/upstream.py 3000
   ```

6. **Deploy serverless (opsional)** Direktori serverless/ berisi port TypeScript untuk Cloudflare Workers, Cloudflare Pages Functions, dan Vercel. Langkah detail dan environment variable ada di serverless/README.md.

## Plus dan minusnya

### Plusnya {.plus}

- Pendekatan deception yang kreatif: Tetris, panel admin palsu, labirin, dan API palsu untuk membuang waktu serta token penyerang
- Satu biner Rust kecil (~3.6 MB menurut proyek) tanpa runtime dependency, dan tidak perlu mengubah kode website
- Mode monitor memungkinkan tuning skor sebelum enforce, jadi risiko salah blokir lebih kecil
- Canary trap dengan HMAC-SHA256 plus alert webhook dan blokir 24 jam memberi sinyal deteksi yang jelas
- Opsi deploy luas: reverse proxy klasik, Docker, Cloudflare Workers/Pages, dan Vercel
- Endpoint /healthz dan /__trap/metrics memudahkan pemantauan operasional

### Minusnya {.minus}

- Proyek sangat baru: rilis v0.0.1, 7 star, 1 fork, dibuat dan di-push dalam hitungan hari
- State hanya in-memory, jadi restart mereset skor, trap, dan blokir
- WebSocket belum diproksi (dijawab 501) sehingga situs yang butuh WebSocket harus routing terpisah
- Body chunked di atas 1 MiB dijawab 413; body besar dengan Content-Length diteruskan tanpa inspeksi
- Allowlist berbasis User-Agent bisa dipalsukan; README menyarankan allowlist IP/CIDR
- TLS untuk pengunjung tetap harus ditangani Nginx/Caddy/Cloudflare, jadi ada satu komponen lagi di jalur trafik
- Tidak ada benchmark independen; semua angka performa berasal dari klaim proyek

## Catatan keamanan

- README menegaskan agent-trap bukan pengganti patching vulnerability, autentikasi yang benar, rate limiting infrastruktur, atau WAF produksi
- Jangan allowlist 127.0.0.1 jika agent-trap berjalan di belakang reverse proxy di host yang sama — semua pengunjung akan terlihat sebagai localhost dan firewall terlewati
- Aktifkan trust_forwarded_for hanya di belakang Nginx/Caddy/Cloudflare yang tepercaya
- Jika admin.token kosong, endpoint /__trap/metrics dinonaktifkan dan path tersebut berubah menjadi honeypot
- Allowlist berbasis User-Agent dapat dipalsukan siapa pun; utamakan allowlist IP/CIDR
- Gunakan hash_ips_in_logs bila log perlu disimpan tanpa mengekspos IP mentah
- Secret canary dan admin token sebaiknya diambil dari environment variable, bukan ditulis di config.toml

## Kesimpulan

Agent Trap Firewall menawarkan ide yang menarik dan cukup unik: alih-alih hanya memblokir, ia menggiring AI agent ofensif dan scanner ke jebakan yang menghabiskan waktu dan token mereka, lengkap dengan canary trap dan alert webhook. Implementasinya ringan (biner Rust kecil), tidak butuh perubahan kode website, dan tersedia opsi serverless di Cloudflare maupun Vercel. Namun proyek ini masih sangat muda — v0.0.1, belasan commit, state in-memory, WebSocket belum didukung — jadi paling masuk akal dipakai sebagai lapisan deception eksperimental di belakang WAF yang sudah ada, dimulai dari mode monitor, bukan sebagai satu-satunya pertahanan.

## Yang sering ditanyakan

### Apakah agent-trap menggantikan WAF atau patching?

Tidak. README secara eksplisit menyebutnya sebagai lapisan deception dan active-defense tambahan, bukan pengganti patching vulnerability, autentikasi, rate limiting infrastruktur, atau WAF produksi.

### Apakah perlu mengubah kode website?

Tidak. agent-trap adalah reverse proxy yang diletakkan di belakang Nginx/Caddy/Cloudflare, lalu upstream diarahkan ke server website kamu.

### Apakah bisa dicoba tanpa VPS?

Bisa. Direktori serverless/ menyediakan port TypeScript untuk Cloudflare Workers, Cloudflare Pages Functions, dan Vercel, dengan opsi persistensi KV atau Redis.

### Apakah data skor dan blokir tersimpan permanen?

Tidak untuk versi Rust: README menyebut state hanya in-memory, sehingga restart proses mereset skor, trap, dan blokir. Port serverless menyediakan opsi persistensi lewat KV/Redis.

### Apakah WebSocket didukung?

Belum. README menyebut WebSocket dijawab dengan 501, dan menyarankan routing path WebSocket langsung ke upstream di Nginx/Caddy.

### Berapa lisensinya?

README menyebut Apache-2.0, sementara metadata GitHub menampilkan 'Other'. Cek file LICENSE di repo untuk kepastian.
