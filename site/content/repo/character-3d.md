---
title: "character-3d"
description: "Koleksi 500+ aset 3D bertema Indonesia (karakter, hantu, kendaraan, bangunan) dalam format GLB, siap dipakai di game atau adegan 3D."
date: "2026-12-31T00:50:47Z"
slug: "character-3d"
categories: ["Media"]
tags: ["Aset 3D", "GLB", "Gratis dengan kredit", "three.js"]
difficulty: "Menengah"
lede: "character-3d adalah repo kumpulan aset 3D khas Indonesia yang dibuat oleh chalidade. Isinya mencakup karakter warga, hantu, hewan, kendaraan seperti becak dan angkot, bangunan seperti warung dan ruko, sampai perabot dan properti kecil. Semua model berformat GLB, dan menurut README karakternya sudah punya rangka, animasi, serta ekspresi wajah. Repo ini menyediakan halaman demo di browser untuk mencoba aset, skrip pengunduh berbasis Node.js supaya kamu tidak perlu clone repo yang ukurannya sekitar 2 GB, serta kode kontrol three.js untuk memutar animasi dan menaiki kendaraan. Untuk engine lain seperti Unity, Godot, Unreal, atau Blender, file GLB bisa dibuka seperti model biasa, tapi kode kontrolnya hanya tersedia untuk three.js. Lisensinya gratis termasuk untuk karya komersial, dengan syarat menulis kredit."
verdict:
  suitable_if: ["Kamu butuh aset 3D berlatar Indonesia untuk game atau animasi dan tidak mau membuat semuanya dari nol", "Kamu memakai three.js dan ingin kontrol siap pakai untuk animasi karakter dan kendaraan", "Kamu butuh model GLB yang bisa langsung dibuka di Blender, Unity, Godot, atau Unreal"]
  skip_if: ["Kamu butuh aset dengan gaya atau latar di luar tema Indonesia", "Kamu tidak bisa menulis kredit di karya akhirmu", "Kamu ingin menjual ulang aset 3D-nya sebagai produk sendiri", "Kamu butuh jaminan stabilitas dari proyek yang sudah mapan — repo ini masih sangat baru dan belum punya rilis resmi"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "chalidade/character-3d"
  url: "https://github.com/chalidade/character-3d"
  homepage: ""
  readme_url: "https://github.com/chalidade/character-3d#readme"
  source: "github"
  host: "github.com"
  meta_available: true
  stars: 1
  forks: 0
  created: "2026-12-27T01:49:44Z"
  pushed: "2026-12-31T00:17:35Z"
  latest_release: ""
  language: "Python"
  license: "Other"
  topics: []
  checked_at: "2026-12-31T00:50:28Z"
facts:
  - {label: "Rilis resmi", value: "Belum ada"}
  - {label: "Lisensi di GitHub", value: "Other"}
  - {label: "Halaman demo", value: "https://chalidade.github.io/character-3d/"}
  - {label: "Video peluncuran", value: "42 detik dengan suara, tersedia di halaman demo"}
  - {label: "Panduan AI", value: "AGENTS.md dan katalog.json di repo"}
  - {label: "Dokumentasi", value: "docs/pakai.md (tutorial), docs/teknis.md (catatan teknis), docs/aset.md (penjelasan tiap aset), tools/character/README.md (cara membuat model sendiri)"}
model: "deepseek-v4-pro"
---

character-3d adalah repo kumpulan aset 3D khas Indonesia yang dibuat oleh chalidade. Isinya mencakup karakter warga, hantu, hewan, kendaraan seperti becak dan angkot, bangunan seperti warung dan ruko, sampai perabot dan properti kecil. Semua model berformat GLB, dan menurut README karakternya sudah punya rangka, animasi, serta ekspresi wajah. Repo ini menyediakan halaman demo di browser untuk mencoba aset, skrip pengunduh berbasis Node.js supaya kamu tidak perlu clone repo yang ukurannya sekitar 2 GB, serta kode kontrol three.js untuk memutar animasi dan menaiki kendaraan. Untuk engine lain seperti Unity, Godot, Unreal, atau Blender, file GLB bisa dibuka seperti model biasa, tapi kode kontrolnya hanya tersedia untuk three.js. Lisensinya gratis termasuk untuk karya komersial, dengan syarat menulis kredit.

## Cocok buat siapa?

- Pengembang game indie yang membuat game bertema Indonesia
- Kreator animasi 3D atau konten Blender yang butuh model cepat
- Pengguna three.js yang ingin karakter dan kendaraan siap animasi
- Pengguna AI coding assistant (Claude Code, Cursor, Copilot) yang mau otomatis mengambil aset

## Fitur yang paling kepakai

- **500+ aset GLB** Menurut README, koleksinya terdiri dari 84 karakter, 11 lemari baju, 32 hantu, 39 hewan, 45 kendaraan, 109 bangunan, 43 lapak dan papan, 27 perabot, 54 properti, dan 62 perintilan.
- **Karakter berangka dan beranimasi** README menyebut karakter sudah punya rangka, animasi, dan ekspresi wajah. Kode kontrol three.js menyediakan wave(), jump(), dance(), sit(), talk(), dan express().
- **Kontrol kendaraan** Kelas Vehicle di three.js mendukung penumpang naik kendaraan lewat ride(), status parked, dan kecepatan dalam meter per detik.
- **Pengunduh per aset** Skrip ambil.mjs bisa mencari aset dengan --cari dan mengunduh beberapa id sekaligus ke folder tujuan, tanpa clone repo.
- **Panduan khusus AI** Ada AGENTS.md dan katalog.json supaya AI coding assistant bisa mencari, mengunduh, dan memasang aset sesuai permintaan.
- **Demo di browser** Halaman demo di GitHub Pages untuk mencari, mencoba, dan membedah model sebelum diunduh.

## Spek dan kompatibilitas

| Bagian | Keterangan |
| --- | --- |
| Format aset | GLB |
| Bahasa repo | Python (menurut metadata GitHub); skrip pengunduh dan demo memakai Node.js |
| Dependensi unduh aset | Node.js 18 atau lebih baru |
| Dependensi kode kontrol | three.js (npm install three) |
| Ukuran repo | Sekitar 2 GB jika di-clone penuh (README menyarankan tidak clone) |
| Engine yang didukung | GLB bisa dibuka di Unity, Godot, Unreal, Blender; kode kontrol hanya untuk three.js |
| Lisensi | Other (menurut metadata GitHub); README menyebut gratis untuk komersial dengan kredit |

> README tidak menyebut kebutuhan GPU, RAM, atau versi Blender/engine minimum. Angka jumlah aset berasal dari kartu di README dan tidak diverifikasi terpisah.

## Gratis atau bayar?

Gratis, termasuk untuk karya komersial. Syaratnya menulis kredit 'Aset 3D oleh chalidade, https://github.com/chalidade/character-3d' di tempat yang terlihat. Aset tidak boleh dijual ulang dan tidak boleh diklaim sebagai buatan sendiri. Detail lengkap ada di LICENSE.md, bahan pihak ketiga di CREDITS.md.

## Cara install

1. **Ambil skrip pengunduh** Jalankan dari folder project-mu. Ini hanya satu file kecil, jadi repo 2 GB tidak perlu di-clone.

   ```sh
   curl -O https://raw.githubusercontent.com/chalidade/character-3d/main/tools/ambil.mjs
   ```

2. **Cari aset** Kata pertama di tiap baris hasil pencarian adalah id aset yang bisa dipakai di langkah berikutnya.

   ```sh
   node ambil.mjs --cari motor
   ```

3. **Unduh aset** Boleh beberapa id sekaligus. Model, kode kontrol, dan lisensinya masuk ke folder tujuan.

   ```sh
   node ambil.mjs pemuda motor-matic warung-bu-tini --ke public/aset-3d
   ```

4. **Pakai di three.js** Pasang three.js, pindahkan folder src ke kode project, lalu impor Character dan Vehicle. Contoh lengkap ada di README.

   ```sh
   npm install three
   ```

5. **Jalankan demo di komputer sendiri (opsional)** Untuk melihat katalog demo secara lokal. Setelah menambah aset di demo/katalog.js, README menyebut langkah node tools/gambar.mjs <id>, node tools/katalog-json.mjs, node tools/kartu.mjs, lalu npm test.

   ```sh
   npm install && npm run dev
   ```

## Plus dan minusnya

### Plusnya {.plus}

- Tema Indonesia yang jarang ada di koleksi aset 3D lain: warung, angkot, becak, pocong, kuntilanak, komodo
- Format GLB standar, jadi bisa dipakai di banyak engine tanpa konversi
- Pengunduh per aset menghindari clone repo 2 GB
- Kode kontrol three.js siap pakai untuk animasi karakter dan naik kendaraan
- Gratis untuk karya komersial, hanya perlu kredit
- Ada panduan AGENTS.md dan katalog.json untuk alur kerja dengan AI coding assistant

### Minusnya {.minus}

- Repo masih sangat baru: dibuat akhir Desember 2026, 1 bintang, 0 fork, belum ada rilis resmi
- Kode kontrol hanya untuk three.js; pengguna Unity, Godot, atau Unreal harus mengatur animasi sendiri
- Lisensi ditandai 'Other' di GitHub, jadi perlu membaca LICENSE.md dan CREDITS.md sebelum dipakai serius
- Repo berukuran sekitar 2 GB kalau di-clone penuh
- README tidak menyebut kualitas model, jumlah poligon, atau kompatibilitas versi engine secara detail

## Catatan keamanan

- Skrip ambil.mjs dijalankan langsung dari raw.githubusercontent.com; sebaiknya buka dan baca isinya dulu sebelum dieksekusi
- Lisensi melarang penjualan ulang aset dan klaim kepemilikan; pastikan kredit tertulis di karya akhir
- Ada bahan pihak lain yang dicatat di CREDITS.md; cek lisensinya jika kamu butuh kepastian hukum
- Proyek belum punya rilis resmi dan kontribusinya sangat sedikit, jadi belum ada jaminan pemeliharaan jangka panjang

## Kesimpulan

character-3d adalah paket aset 3D bertema Indonesia yang praktis untuk prototipe cepat atau proyek game indie: formatnya GLB standar, ada pengunduh per aset, dan kode kontrol three.js untuk animasi serta kendaraan. Yang perlu diingat, repo ini masih sangat baru dan belum punya rilis resmi, jadi anggap sebagai koleksi yang berguna tapi belum teruji luas. Baca LICENSE.md dan CREDITS.md, dan jangan lupa tulis kredit kalau kamu memakainya.

## Yang sering ditanyakan

### Apakah asetnya boleh dipakai untuk game komersial?

Boleh. README menyatakan gratis termasuk untuk karya komersial, dengan syarat menulis kredit 'Aset 3D oleh chalidade, https://github.com/chalidade/character-3d' di tempat yang terlihat. Aset tidak boleh dijual ulang atau diklaim sebagai buatanmu.

### Apakah harus clone repo-nya?

Tidak. README menyarankan pakai skrip ambil.mjs karena repo penuh berukuran sekitar 2 GB. Skrip itu butuh Node.js 18 atau lebih baru.

### Bisa dipakai di Unity, Godot, atau Unreal?

Menurut README, file GLB bisa dibuka seperti model biasa dan rangka, animasi, ekspresi, serta teksturnya ikut. Kode kontrolnya hanya tersedia untuk three.js.

### Apakah butuh API key atau langganan?

Tidak. Tidak ada API key atau biaya yang disebutkan; README hanya menyediakan tautan donasi opsional.

### Berapa jumlah asetnya persis?

README menyebut '500+ aset' dengan rincian 84 karakter, 11 lemari baju, 32 hantu, 39 hewan, 45 kendaraan, 109 bangunan, 43 lapak dan papan, 27 perabot, 54 properti, dan 62 perintilan.
