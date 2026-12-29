---
title: "Tako"
description: "Platform deploy self-hosted: push ke GitHub, Tako build dan sajikan app di server sendiri dengan HTTPS."
date: "2026-12-29T07:15:23Z"
slug: "gettako"
categories: ["Self-hosted"]
tags: ["Self-hosted", "Gratis open source", "Pre-1.0", "Butuh Docker"]
difficulty: "Menengah"
lede: "Tako adalah platform deploy self-hosted yang diklaim gratis dan open source. Alurnya sederhana: push ke branch GitHub memicu build Dockerfile di server yang menjalankan app, lalu Tako mengecek health path sebelum memindahkan domain ke versi baru. Kalau health check gagal, versi lama tetap melayani. Tako menyediakan console untuk mengelola beberapa server, domain dengan sertifikat HTTPS otomatis, database, backup terjadwal ke S3-compatible storage, log dan alert, serta fitur tim seperti invite, passkey, 2FA, dan audit log. Halaman ini menyebut Tako masih pre-1.0 sehingga update bisa membawa breaking changes. Tidak termasuk app templates, automatic failover, dan Kubernetes. Ada add-on eksperimental bernama Fugu untuk firewall request web dengan CrowdSec, tetapi hanya tersedia di nightly builds."
verdict:
  suitable_if: ["Punya satu atau beberapa server Linux kecil dan ingin deploy dari GitHub tanpa platform eksternal", "Butuh HTTPS otomatis, database, backup, dan alert dasar dalam satu console", "Server berada di belakang NAT atau kamu tidak ingin menyimpan SSH key", "Ingin mencoba alternatif self-hosted seperti Coolify atau Dokploy"]
  skip_if: ["Butuh platform yang stabil untuk produksi karena Tako masih pre-1.0", "Butuh app templates, automatic failover, atau Kubernetes", "Butuh firewall web yang sudah matang; Fugu masih eksperimental dan nightly-only", "Server hanya punya RAM di bawah 2 GB, karena itu ukuran terkecil yang disebut sudah diuji"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "gettako.dev"
  url: "https://gettako.dev"
  homepage: ""
  readme_url: "https://gettako.dev"
  source: "web"
  host: "gettako.dev"
  meta_available: false
  language: ""
  license: ""
  topics: []
  checked_at: "2026-12-29T07:15:00Z"
facts:
  - {label: "Status", value: "Pre-1.0; update bisa membawa breaking changes."}
  - {label: "Lisensi kode", value: "Apache 2.0. Nama dan logo Tako/Fugu tidak termasuk."}
  - {label: "Pemilik", value: "Octopy ID."}
  - {label: "Fugu", value: "Add-on eksperimental, nightly builds only, butuh 512 MB memori bebas."}
  - {label: "Tidak termasuk", value: "App templates, automatic failover, Kubernetes."}
  - {label: "Perbandingan memori", value: "Klaim maintainer Tako: Tako 70.8 MiB, Dokploy 203.4 MiB, Deplo 303.6 MiB, Coolify 479.7 MiB, semua container idle di server fresh. Platform pembanding tidak punya fitur yang sama."}
media:
  - {kind: "image", url: "https://gettako.dev/og.png", alt: "Tako: deploy to all your servers from one console"}
  - {kind: "image", url: "https://gettako.dev/_astro/dashboard.BueiObu6_ZJvwl2.webp", alt: "The dashboard: the servers with their load, the backups and the recent activity."}
  - {kind: "image", url: "https://gettako.dev/_astro/nodes.DgMFhNpZ_OtpBc.webp", alt: "The nodes as a map: the master linked to its four workers, with the services on each."}
  - {kind: "image", url: "https://gettako.dev/_astro/service.DaJJYqd5_Z1HBY9j.webp", alt: "The page of a service: CPU, memory and network, its health per hour and per day, and its containers."}
  - {kind: "image", url: "https://gettako.dev/_astro/monitor.DJ6RNYE4_Z2uHixU.webp", alt: "The monitoring page: CPU, memory, network and storage of all servers over the last hour."}
  - {kind: "image", url: "https://gettako.dev/_astro/live.BjgscdH7_7HXER.webp", alt: "The live page: a world map with the servers above the requests as they arrive."}
  - {kind: "image", url: "https://gettako.dev/_astro/fugu.BVlRxEN3_Z1M0q5x.webp", alt: "The Fugu page of the console: caught requests per hour, and a list with the result, the kind of attack, the request and the service"}
model: "deepseek-v4-pro"
---

Tako adalah platform deploy self-hosted yang diklaim gratis dan open source. Alurnya sederhana: push ke branch GitHub memicu build Dockerfile di server yang menjalankan app, lalu Tako mengecek health path sebelum memindahkan domain ke versi baru. Kalau health check gagal, versi lama tetap melayani. Tako menyediakan console untuk mengelola beberapa server, domain dengan sertifikat HTTPS otomatis, database, backup terjadwal ke S3-compatible storage, log dan alert, serta fitur tim seperti invite, passkey, 2FA, dan audit log. Halaman ini menyebut Tako masih pre-1.0 sehingga update bisa membawa breaking changes. Tidak termasuk app templates, automatic failover, dan Kubernetes. Ada add-on eksperimental bernama Fugu untuk firewall request web dengan CrowdSec, tetapi hanya tersedia di nightly builds.

## Cocok buat siapa?

- Developer atau ops kecil yang mengelola server sendiri
- Tim kecil yang ingin self-host deploy platform
- Pengguna server Linux dengan RAM sekitar 2 GB
- Orang yang membandingkan Tako dengan Coolify dan Dokploy

## Fitur yang paling kepakai

- **Deploy dari GitHub** Push ke branch memicu deploy; server yang menjalankan app melakukan build dari Dockerfile.
- **Health check sebelum switch** Versi baru dijalankan di samping versi lama dan Tako meminta health path yang kamu set. Kalau lolos, domain pindah; kalau gagal, versi lama tetap melayani.
- **Apps** Mendukung app dari Dockerfile, Compose file, atau image.
- **Domains dan HTTPS** Sertifikat HTTPS diterbitkan dan diperbarui otomatis.
- **Databases** PostgreSQL, MySQL, MariaDB, MongoDB, dan Redis.
- **Backups** Backup terjadwal dengan salinan di S3-compatible storage.
- **Logs dan alerts** Log dan metrik live, dengan alert ke Discord, Slack, atau Telegram.
- **Team** Invite, passkey, two-factor sign-in, dan audit log.
- **Fugu (opsional, eksperimental)** Firewall request web yang mengecek tiap request dengan CrowdSec di server sendiri. Hanya tersedia di nightly builds.

## Spek dan kompatibilitas

| Bagian | Keterangan |
| --- | --- |
| OS / hardware | Server Linux. Halaman menyebut ukuran terkecil yang sudah diuji adalah 2 GB RAM. |
| Dependensi | Docker; installer akan memasang Docker jika belum ada. |
| Jaringan | Port 80 dan 443 hanya dibutuhkan di server tempat visitor mengakses app. Server bisa berada di belakang NAT. |
| Fugu | Butuh 512 MB memori bebas; sejauh ini hanya dijalankan di test server. |

> Spesifikasi diambil dari halaman gettako.dev. Halaman tidak menyebut daftar distro Linux yang didukung atau kebutuhan disk.

## Gratis atau bayar?

Gratis dan open source. Kode berlisensi Apache 2.0; nama dan logo Tako serta Fugu tidak termasuk lisensi tersebut.

## Cara install

1. **Install Tako di server** Jalankan sebagai root di server. Installer memasang Docker jika perlu dan membuat akun kamu.

   ```sh
   curl -fsSL https://gettako.dev/install.sh | bash
   ```

2. **Buka console** Jalankan dari komputer kamu, lalu buka localhost:3000. Domain bisa diatur belakangan.

   ```sh
   ssh -L 3000:127.0.0.1:3000 root@YOUR_SERVER
   ```

3. **Deploy app pertama** Buat service, pilih repository, lalu klik Deploy.

## Plus dan minusnya

### Plusnya {.plus}

- Alur deploy jelas: push, build di server, health check, lalu switch domain.
- Tidak menyimpan SSH key; agen kecil di tiap server yang terhubung ke Tako.
- Bisa dipakai di server di belakang NAT karena port 80/443 hanya perlu di server yang menerima visitor.
- Server tidak bergantung pada master untuk tetap melayani app; kalau master down, deploy berhenti tetapi app di server lain tetap online.
- Fitur dasarnya cukup lengkap: HTTPS otomatis, database, backup, log, alert, dan fitur tim.

### Minusnya {.minus}

- Masih pre-1.0, jadi update bisa membawa breaking changes.
- Tidak termasuk app templates, automatic failover, dan Kubernetes.
- Fugu masih eksperimental, nightly-only, dan belum matang untuk produksi.
- Halaman tidak menyebut dukungan distro Linux secara rinci.
- Perbandingan memori di halaman diukur oleh maintainer Tako sendiri dan platform pembanding tidak punya fitur yang sama.

## Catatan keamanan

- Tako tidak menyimpan SSH key; agen di server yang melakukan koneksi ke Tako.
- Fugu memakai CrowdSec di server sendiri, tetapi halaman menyebut Strict rules juga bisa memblokir request yang wajar.
- Fugu tidak menghentikan traffic flood atau guessed passwords.
- Fugu hanya untuk nightly builds dan sejauh ini baru dijalankan di test server.
- Fitur tim mencakup passkey, two-factor sign-in, dan audit log.

## Alternatif lain

- **Coolify** Disebut di halaman sebagai pembanding. Halaman Tako menegaskan platform pembanding tidak punya fitur yang sama.
- **Dokploy** Disebut di halaman sebagai pembanding dan masuk perbandingan memori. Fitur tidak sama dengan Tako.
- **Deplo** Disebut di grafik perbandingan memori halaman. Tidak dijelaskan lebih lanjut.

## Kesimpulan

Tako menarik untuk kamu yang ingin deploy dari GitHub ke server sendiri dengan console terpusat, HTTPS otomatis, database, backup, dan alert tanpa harus menyimpan SSH key. Alur health check-nya masuk akal untuk server kecil, dan dukungan NAT membuatnya fleksibel. Namun Tako masih pre-1.0, belum punya app templates, automatic failover, atau Kubernetes, dan Fugu masih eksperimental. Kalau kamu butuh platform yang sudah matang untuk produksi, sebaiknya tunggu atau bandingkan dulu dengan Coolify dan Dokploy.

## Yang sering ditanyakan

### Apakah Tako gratis?

Ya. Halaman menyebut Tako gratis dan open source, dengan kode berlisensi Apache 2.0. Nama dan logo Tako serta Fugu tidak termasuk lisensi.

### Apakah Tako butuh SSH key?

Tidak. Halaman menyebut tidak ada SSH key yang disimpan; agen kecil di tiap server yang terhubung ke Tako.

### Bisa dipakai di server belakang NAT?

Bisa. Port 80 dan 443 hanya dibutuhkan di server tempat visitor mengakses app.

### Apakah Tako mendukung Kubernetes?

Tidak. Halaman menyebut Kubernetes, automatic failover, dan app templates tidak termasuk.

### Apakah Tako stabil untuk produksi?

Halaman menyebut Tako masih pre-1.0, jadi update bisa membawa breaking changes.

### Apa itu Fugu?

Add-on opsional dan eksperimental untuk firewall request web dengan CrowdSec. Hanya tersedia di nightly builds dan butuh 512 MB memori bebas.
