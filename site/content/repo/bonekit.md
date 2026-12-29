---
title: "Bonekit"
description: "Karakter vektor beranimasi (SVG + file sendi) yang langsung jadi scene siap main di Godot 4 dan player untuk halaman web."
date: "2026-12-29T04:27:01Z"
slug: "bonekit"
categories: ["Dev Tools"]
tags: ["Open source", "Godot 4", "Animasi skeletal", "Tahap alpha"]
difficulty: "Menengah"
lede: "Bonekit adalah tool open source (Rust) untuk membuat karakter, maskot, dan komponen UI bergerak dari gambar SVG. Kamu menggambar satu karakter sebagai SVG, menandai sendi-sendinya di satu file teks, lalu satu perintah build mengubahnya jadi satu file karakter yang di Godot 4 diperlakukan sebagai scene siap pakai: tulang, animasi, serangan, dan skrip pengendali. Gerakan dasar seperti idle, jalan, lari, lompat, serang, kena pukul, jatuh dan bangun sudah tersedia untuk tubuh dua kaki, empat kaki, maupun skeleton buatan sendiri. Ada editor desktop terpisah yang bisa memutar semua gerakan tanpa Godot, plus jalur untuk agen AI (lewat MCP atau perintah `bonekit guide`/`check`/`look`). Proyek ini masih tahap alpha awal: README menyebut build alpha (mis. v0.1.0-alpha.14), dan metadata repo mencatat belum ada rilis resmi. Build Windows dan Mac Intel disebut masih alpha dan belum banyak diuji."
verdict:
  suitable_if: ["Kamu membuat game 2D di Godot 4 dan ingin karakter vektor yang bisa langsung dianimasikan tanpa rigging manual", "Kamu punya gambar SVG dari Inkscape/Figma dan ingin memakainya sebagai karakter bergerak", "Kamu nyaman memakai terminal dan file teks (TOML) untuk mengatur sendi dan pose", "Kamu ingin agen AI di komputermu sendiri bisa menggambar dan menganimasikan karakter lewat MCP"]
  skip_if: ["Kamu butuh tool yang sudah stabil dan teruji di banyak perangkat — README sendiri menyebut ini alpha dan baru diuji di satu HP Android", "Kamu tidak memakai Godot 4.7+ dan tidak mau menyiapkan toolchain Rust untuk build dari source", "Kamu ingin mengedit tulang, gelombang, dan efek sepenuhnya lewat GUI — README menyebut itu masih ditulis di file data", "Kamu mencari tool animasi umum untuk engine lain — runtime resmi yang disediakan baru Godot dan player web"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "mangerik/bonekit"
  url: "https://github.com/mangerik/bonekit"
  homepage: "https://bonekit.com"
  readme_url: "https://github.com/mangerik/bonekit#readme"
  source: "github"
  host: "github.com"
  meta_available: true
  stars: 23
  forks: 2
  created: "2026-12-25T03:34:01Z"
  pushed: "2026-12-29T03:55:59Z"
  latest_release: ""
  language: "Rust"
  license: "Apache-2.0"
  topics: ["2d-animation", "ai-agents", "animation", "godot", "godot-addon", "mascot", "mcp-server", "rust", "skeletal-animation", "svg-animation", "ui-components", "webgl"]
  checked_at: "2026-12-29T04:26:32Z"
facts:
  - {label: "Repo", value: "mangerik/bonekit, bahasa utama Rust"}
  - {label: "Lisensi kode", value: "Apache-2.0 atau MIT (pilihan pengguna); metadata GitHub mencatat Apache-2.0"}
  - {label: "Statistik", value: "23 star, 2 fork"}
  - {label: "Aktivitas", value: "Dibuat 25 Des 2026, push terakhir 29 Des 2026"}
  - {label: "Status rilis", value: "Metadata menyebut belum ada rilis resmi; README merujuk build alpha seperti v0.1.0-alpha.14"}
  - {label: "Homepage", value: "https://bonekit.com"}
  - {label: "Topik", value: "2d-animation, ai-agents, animation, godot, godot-addon, mascot, mcp-server, rust, skeletal-animation, svg-animation, ui-components, webgl"}
  - {label: "Komponen siap pakai", value: "Folder `components/` berisi switch, slider, loader, ikon, dan tombol untuk halaman web yang bisa disalin dengan `bonekit new --from`"}
  - {label: "Kontak", value: "@bonekithq di X, erik@bonekit.com"}
media:
  - {kind: "image", url: "https://raw.githubusercontent.com/mangerik/bonekit/HEAD/docs/cover.webp", alt: "The sign of Bonekit, a white K whose upright is a bone on a black square, with the name beside it, and under both \"Vector characters for Godot 4 and the web\". In a sunny landscape with a volcano and palm trees the serpent Naga flicks its tongue, Oren the cat leaps, Raka swings his bell and Kirana strikes from the air at the stone giant Gupala, who raises his club while the white bird Jalak sits on his crown"}
  - {kind: "image", url: "https://raw.githubusercontent.com/mangerik/bonekit/HEAD/docs/duel.webp", alt: "Kirana fights Gupala"}
  - {kind: "image", url: "https://raw.githubusercontent.com/mangerik/bonekit/HEAD/docs/media/v2-oren-lari.png", alt: "Oren runs"}
  - {kind: "image", url: "https://raw.githubusercontent.com/mangerik/bonekit/HEAD/docs/media/v2-kirana-serang.png", alt: "Kirana attacks"}
  - {kind: "image", url: "https://raw.githubusercontent.com/mangerik/bonekit/HEAD/docs/media/uji-gupala-serang.png", alt: "Gupala attacks"}
  - {kind: "image", url: "https://raw.githubusercontent.com/mangerik/bonekit/HEAD/docs/media/uji-lelembut-keris.png", alt: "Raka attacks on the run"}
  - {kind: "image", url: "https://raw.githubusercontent.com/mangerik/bonekit/HEAD/docs/media/jalak.webp", alt: "Jalak flies up"}
  - {kind: "image", url: "https://raw.githubusercontent.com/mangerik/bonekit/HEAD/docs/media/naga.webp", alt: "Naga breathes fire"}
model: "deepseek-v4-pro"
---

Bonekit adalah tool open source (Rust) untuk membuat karakter, maskot, dan komponen UI bergerak dari gambar SVG. Kamu menggambar satu karakter sebagai SVG, menandai sendi-sendinya di satu file teks, lalu satu perintah build mengubahnya jadi satu file karakter yang di Godot 4 diperlakukan sebagai scene siap pakai: tulang, animasi, serangan, dan skrip pengendali. Gerakan dasar seperti idle, jalan, lari, lompat, serang, kena pukul, jatuh dan bangun sudah tersedia untuk tubuh dua kaki, empat kaki, maupun skeleton buatan sendiri. Ada editor desktop terpisah yang bisa memutar semua gerakan tanpa Godot, plus jalur untuk agen AI (lewat MCP atau perintah `bonekit guide`/`check`/`look`). Proyek ini masih tahap alpha awal: README menyebut build alpha (mis. v0.1.0-alpha.14), dan metadata repo mencatat belum ada rilis resmi. Build Windows dan Mac Intel disebut masih alpha dan belum banyak diuji.

## Cocok buat siapa?

- Developer game 2D di Godot 4 yang ingin karakter/maskot bergerak cepat
- Pembuat web yang butuh karakter atau komponen UI beranimasi dari SVG
- Pengguna agen AI (Claude Code, opencode, atau agen lain yang bisa menjalankan perintah) yang ingin alur gambar-ke-animasi otomatis
- Orang yang lebih suka alur file teks dan CLI daripada tool GUI berat

## Fitur yang paling kepakai

- **Vektor asli** Gambar SVG diubah jadi polygon mesh dengan outline otomatis, diklaim tetap tajam di ukuran berapa pun.
- **Gerakan siap pakai** Idle, walk, run, brake, jump, attack, hurt, fall, dan get up langsung berfungsi untuk tubuh dua kaki, empat kaki, dan skeleton yang kamu tentukan sendiri.
- **Kaki tidak meluncur** Langkah mengikuti jarak yang ditempuh, jadi kaki tidak tergelincir di tanah (klaim proyek).
- **Sistem bertarung** Serangan saat berdiri, lari, dan di udara, rantai serangan, block, stun, dengan area pukul yang menyalakan dirinya sendiri.
- **Bagian yang berayun** Rambut, ekor, dan kain mengikuti tubuh dengan sendirinya.
- **Wajah hidup** Kedip, lirikan mata, alis, dan mulut.
- **Kontrol dari skrip** README menyebut 16 fungsi dan 13 signal untuk mengendalikan karakter dari GDScript, misalnya `move()`, `jump()`, `attack()`, dan signal `hit`.
- **Editor sendiri** Program terpisah (juga Rust) yang memutar semua gerakan tanpa Godot, bisa menggambar di kanvas kosong atau di dalam karakter, dan mengatur sendi, pose, key, serta timing dengan drag.
- **Chat dengan agen AI** Di editor kamu menuliskan perubahan yang diinginkan, lalu agen AI di komputermu mengerjakannya; setiap perubahan ditampilkan dan bisa dibatalkan.
- **Watch dan preview cepat** `bonekit watch` build ulang setiap kali file disimpan, dan Godot menampilkan karakter baru dengan sendirinya.
- **Render tanpa Godot** `bonekit look` menggambar semua gerakan dalam satu lembar atau satu klip per momen; README mengklaim prosesnya di bawah setengah detik.
- **Belajar gerakan dari film** `bonekit look jump.mp4` memotong film jadi momen beserta detiknya agar agen bisa menirunya.
- **Pesan kesalahan jelas** Setiap kesalahan menyebut file, baris, dan apa yang seharusnya benar, plus petunjuk; hasil bagus terakhir tetap dipertahankan.

## Spek dan kompatibilitas

| Bagian | Keterangan |
| --- | --- |
| OS yang didukung | macOS (Apple silicon; Intel masih alpha), Windows x64 (alpha), Linux x64 (.deb untuk Ubuntu/Debian, atau .tar.gz) |
| Dependensi utama | Godot 4.7 atau lebih baru untuk memakai hasil build di game |
| Build dari source | Rust 1.89+ untuk `bonekit` CLI, Rust 1.95 untuk editor; skrip tes butuh Unix shell dan Godot (default dicari di /opt/homebrew/bin/godot) |
| Output web | `bonekit-web-player.zip` (tersedia sejak v0.1.0-alpha.8) berisi player siap pakai dan contoh halaman |
| Bahasa & lisensi | Rust; kode di bawah Apache-2.0 atau MIT (pilihanmu), contoh karakter diatur lisensi terpisah |

> README tidak menyebut kebutuhan RAM, CPU, atau ukuran file. Yang disebut hanya versi Godot, versi Rust untuk build, dan daftar OS. Metadata repo mencatat belum ada rilis resmi, padahal README merujuk ke halaman releases dengan build alpha.

## Gratis atau bayar?

Program, editor, addon Godot, dan player web gratis dan open source, tanpa akun. Ada layanan opsional bernama Bonekit AI (chat di editor untuk orang yang tidak punya agen AI sendiri) yang berbayar dengan kredit dan butuh akun; README menegaskan tidak ada fitur Bonekit yang dipindah ke balik pembayaran, dan harga tidak dicantumkan di README (hanya tautan ke bonekit.com/pricing). Kalau kamu sudah punya agen seperti Claude Code atau Codex, chat editor bisa memakai itu tanpa akun di Bonekit.

## Cara install

1. **Ambil program dan addon Godot** Unduh file sesuai komputermu dan `bonekit-godot-addon.zip` dari halaman releases. Alternatifnya pakai GitHub CLI (contoh untuk Mac Apple silicon).

   ```sh
   gh release download v0.1.0-alpha.14 --repo mangerik/bonekit --pattern "bonekit-macos-arm64*" --pattern "*addon.zip"
   ```

2. **Unpack dan daftarkan ke PATH** Isinya satu program `bonekit` plus lisensi. Unpack ke folder `bin`, lalu tambahkan ke PATH sesi terminal. Di Windows PowerShell: `Expand-Archive bonekit-windows-x64.zip bin` lalu `$env:Path = "$PWD\bin;$env:Path"`.

   ```sh
   mkdir bin && tar -xzf bonekit-macos-arm64.tar.gz -C bin && export PATH="$PWD/bin:$PATH" && bonekit --version
   ```

3. **Build contoh dan jalankan demo** Clone repo, build karakter contoh Kirana ke folder Godot, import, lalu jalankan demo. Panah untuk jalan, Shift lari, spasi lompat, X serang, Tab ganti karakter.

   ```sh
   git clone https://github.com/mangerik/bonekit.git && cd bonekit && bonekit build characters/kirana -o godot/characters && godot --headless --path godot --import && godot --path godot
   ```

4. **Pasang addon di project Godot-mu** Unpack addon ke folder project sehingga `mygame/addons/bonekit/` ada. Lalu aktifkan plugin di Project Settings > Plugins > Bonekit, atau buat `project.godot` baru yang sudah mengaktifkannya.

   ```sh
   mkdir -p mygame && unzip bonekit-godot-addon.zip -d mygame
   ```

5. **Buat karakter sendiri dan build ke project** `bonekit new hero` membuat `hero/drawing.svg` dan `hero/character.toml`; `bonekit build` menghasilkan `mygame/characters/hero.bonekit`.

   ```sh
   bonekit new hero && bonekit build hero -o mygame/characters
   ```

6. **Lihat hasilnya dan aktifkan watch** Jalankan import lalu preview. Untuk build otomatis setiap simpan, jalankan `bonekit watch` di terminal lain. Untuk melihat semua gerakan tanpa menekan tombol, tambahkan `-- --show`.

   ```sh
   godot --headless --path mygame --import && godot --path mygame res://addons/bonekit/preview.tscn
   ```

7. **Opsional: sambungkan agen AI lewat MCP** Agen yang mendukung Model Context Protocol bisa memakai lima tool (`guide`, `new`, `check`, `look`, `build`). Contoh untuk Claude Code; opencode memakai `opencode mcp add bonekit -- bonekit mcp`.

   ```sh
   claude mcp add bonekit -- bonekit mcp
   ```

## Plus dan minusnya

### Plusnya {.plus}

- Alur sederhana: satu SVG + satu file teks sendi, lalu satu perintah build jadi scene Godot siap main
- Gerakan dasar (jalan, lari, lompat, serang, kena pukul, jatuh, bangun) sudah tersedia, termasuk untuk tubuh empat kaki
- Gratis dan open source untuk program, editor, addon, dan player web; tanpa akun
- Bisa dipakai tanpa Godot untuk melihat hasil: `bonekit look` merender lembar gerakan, dan editor memutar animasi sendiri
- Ramah agen AI: ada `bonekit guide`, `check`, `look`, MCP server, dan file `AGENTS.md` di folder karakter baru
- Pesan kesalahan menyebut file, baris, dan perbaikan yang benar, plus petunjuk tambahan
- Ada jalur web (player siap pakai) selain Godot

### Minusnya {.minus}

- Tahap alpha: README menyebut build Windows dan Mac Intel masih alpha, dan installer Windows belum ditandatangani
- Pengujian perangkat sangat terbatas — README menyebut baru diuji di satu HP Android cepat; ponsel lambat dan iPhone belum dicoba
- Butuh Godot 4.7 atau lebih baru, versi yang belum tentu sudah dipakai banyak orang
- Menambah tulang, bagian baru, gelombang, dan efek masih harus lewat file data, belum lewat editor
- Build dari source butuh Rust 1.89+ (dan 1.95 untuk editor), plus skrip tes yang butuh Unix shell
- Bonekit AI berbayar dan server-nya tidak open source (hanya klien `crates/ai` dan protokolnya yang dibuka)
- Metadata repo menunjukkan belum ada rilis resmi dan aktivitas repo masih sangat baru (23 star, 2 fork)

## Catatan keamanan

- Installer Windows belum ditandatangani; Windows bisa memunculkan peringatan "Windows protected your PC" — README menyarankan More info lalu Run anyway
- Program macOS ditandatangani, tapi saat pertama dijalankan dari browser macOS menghubungi Apple sehingga butuh internet sekali
- Tersedia file `SHA256SUMS` di halaman releases untuk memeriksa checksum unduhan
- Bonekit AI mengirim kata-katamu, gambarmu, potongan momen film, dan file karakter lewat server mereka ke penyedia model AI; README menyatakan tidak menyimpan data itu dan merujuk ke teks privasi di bonekit.com
- Tool MCP (`guide`, `new`, `check`, `look`, `build`) menurut README hanya bekerja di folder itu, tidak memakai jaringan, dan tidak menjalankan program lain
- README meminta celah keamanan dilaporkan secara privat lewat SECURITY.md, bukan lewat issue publik
- Catatan lisensi: H.264/H.265 yang dipakai untuk membaca film disebut berpaten di beberapa negara; README menegaskan itu bukan nasihat hukum

## Alternatif lain

- **Rive** Disebut di README hanya sebagai catatan bahwa Bonekit independen dan tidak berafiliasi dengan Rive; perbandingan fitur tidak dibahas di sumber.

## Kesimpulan

Bonekit menawarkan ide yang rapi: gambar satu karakter sebagai SVG, tandai sendinya di file teks, dan satu perintah build menghasilkan scene Godot 4 yang sudah punya tulang, animasi dasar, sistem serangan, dan skrip pengendali — plus player untuk halaman web. Yang menarik, seluruh alurnya ramah agen AI (guide, check, look, MCP) dan tetap bisa dipakai manusia lewat CLI atau editor. Tapi jujur saja, ini proyek yang sangat muda: alpha, belum ada rilis resmi menurut metadata, pengujian perangkat minim, dan beberapa hal masih harus diedit di file data. Cocok dicoba kalau kamu developer Godot 4 yang tidak keberatan dengan tool eksperimental dan suka alur file teks; kurang cocok kalau kamu butuh tool produksi yang sudah teruji atau tidak mau menyiapkan Godot 4.7 dan toolchain Rust.

## Yang sering ditanyakan

### Apakah Bonekit gratis?

Ya. Program, editor, addon Godot, dan player web gratis dan open source (Apache-2.0 atau MIT, pilihanmu), tanpa akun. Ada layanan opsional Bonekit AI yang berbayar dengan kredit dan butuh akun, tapi README menegaskan tidak ada fitur yang dipindah ke balik pembayaran.

### Apakah wajib punya Godot?

Untuk memakai karakter di game Godot, ya — butuh Godot 4.7 atau lebih baru. Tapi editor dan `bonekit look` bisa memutar dan merender gerakan tanpa Godot, dan ada player terpisah untuk halaman web.

### Apakah butuh API key atau akun AI?

Tidak. Fitur agen AI bekerja dengan agen yang sudah kamu punya di komputermu (misalnya Claude Code atau opencode) lewat MCP atau perintah biasa. Akun hanya diperlukan kalau kamu memilih layanan berbayar Bonekit AI.

### Apakah bisa dipakai untuk web?

Bisa. Halaman releases menyediakan `bonekit-web-player.zip` (sejak v0.1.0-alpha.8) berisi player siap pakai dan contoh halaman; cara memasukkan gambar ke halaman ada di docs/guide.md.

### Sudah stabil untuk produksi?

Belum bisa dipastikan dari sumber. README menyebut build Windows dan Mac Intel masih alpha, pengujian baru di satu HP Android cepat, dan metadata repo mencatat belum ada rilis resmi. Anggap ini tool eksperimental.

### Apakah contoh karakternya bebas dipakai?

Oren, Kirana, Gupala, Jalak, dan Naga bebas dipakai di bawah CC BY 4.0 dengan kredit "Bonekit example characters by mangerik". Raka tidak — itu karakter game Lelembut, semua hak dilindungi, hanya boleh di-build dan dipelajari di dalam repo. Karakter buatanmu sendiri tetap milikmu.
