---
title: "ONCE (One Calm Experience)"
description: "Launcher Android TV dan aplikasi TV online gratis yang tenang, tanpa iklan dan tanpa akun."
date: "2026-12-25T03:49:44Z"
slug: "once-home"
categories: ["Media"]
tags: ["Gratis tanpa API", "Android TV", "Self-hosted opsional", "Tanpa iklan"]
difficulty: "Menengah"
lede: "ONCE adalah proyek open-source (GPL-3.0) yang menggabungkan launcher Android TV dengan aplikasi live TV. Tujuannya sederhana: mengganti layar utama TV bawaan yang penuh iklan dengan tampilan rapi, lalu menyajikan saluran TV publik dari playlist terbuka sehingga terasa seperti TV biasa — ▲ ▼ pindah saluran, ada jadwal acara (EPG), dan pemilih server otomatis. Selain aplikasi TV, repo ini juga berisi aplikasi HP (remote + nonton TV), aplikasi desktop untuk macOS/Windows/Linux dengan DVR dan server IPTV rumahan, aplikasi LG webOS, pemutar di browser, serta server Node + SQLite untuk check-in, push, dan saluran 000 milik ONCE sendiri. Menurut README, proyek ini dikembangkan dan diuji di Xiaomi Mi TV Stick (Android 9, RAM 1 GB), jadi fokusnya memang perangkat kelas bawah. Semua klaim kelancaran di perangkat 1 GB adalah klaim proyek, bukan hasil benchmark independen."
verdict:
  suitable_if: ["Punya Android TV atau TV box lama (RAM 1 GB) yang launcher bawaannya penuh iklan", "Ingin nonton saluran TV publik gratis dengan panduan jadwal ala TV biasa", "Butuh remote dari HP dan pemasangan APK ke TV lewat Wi-Fi tanpa komputer", "Mau aplikasi TV online juga di Mac, Windows, Linux, atau langsung di browser"]
  skip_if: ["Butuh launcher yang bisa mengganti asisten sistem, popup volume, atau aplikasi Settings (ONCE tanpa root dan tidak bisa)", "Mengharapkan layanan streaming berbayar atau saluran DRM dengan kunci resmi bawaan", "Tidak nyaman memasang APK di luar Play Store atau menyalakan USB debugging", "Butuh jaminan stabilitas saluran — sumbernya playlist publik yang bisa berubah atau mati"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "fk0u/once-home"
  url: "https://github.com/fk0u/once-home"
  homepage: "https://once.kousozo.tech"
  readme_url: "https://github.com/fk0u/once-home#readme"
  source: "github"
  host: "github.com"
  meta_available: true
  stars: 233
  forks: 3
  created: "2026-10-23T13:53:20Z"
  pushed: "2026-12-25T03:31:32Z"
  latest_release: "v4.0.9"
  language: "Kotlin"
  license: "GPL-3.0"
  topics: ["adb", "android-tv", "android-tv-launcher", "compose-multiplatform", "debloat", "dvr", "epg", "exoplayer", "google-tv", "indonesia", "iptv", "jetpack-compose", "kotlin", "launcher", "liquid-glass", "live-tv", "macos-tahoe", "media3", "mi-tv-stick", "tvos"]
  checked_at: "2026-12-25T03:49:15Z"
facts:
  - {label: "Nama sebelumnya", value: "Tahoe TV"}
  - {label: "Rilis terbaru", value: "v4.0.9"}
  - {label: "Jumlah bintang", value: "233 (3 fork) saat data diambil"}
  - {label: "Struktur repo", value: "launcher/, companion/, desktop/, core/, webos/, server/, website/, motion/, data/, tools/"}
  - {label: "API publik saluran 000", value: "https://once.kousozo.tech/api/public/channel000 dan .../epg.xml"}
  - {label: "Kontribusi", value: "Terbuka untuk semua bahasa; tersedia label good first issue dan SECURITY.md untuk laporan keamanan"}
media:
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/tv/01-home.jpg", alt: "ONCE Home di Mi TV Stick"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/web/watch.jpg", alt: "Nonton TV di browser"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/web/home-id.jpg", alt: "Situs once.kousozo.tech"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/mobile-v4/04-tv-live.jpg", alt: "TV di HP"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/mobile-v4/01-beranda.jpg", alt: "Beranda aplikasi HP"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/v3/mitv-live-guide-v34.png", alt: "Jadwal acara di TV"}
model: "deepseek-v4-pro"
---

ONCE adalah proyek open-source (GPL-3.0) yang menggabungkan launcher Android TV dengan aplikasi live TV. Tujuannya sederhana: mengganti layar utama TV bawaan yang penuh iklan dengan tampilan rapi, lalu menyajikan saluran TV publik dari playlist terbuka sehingga terasa seperti TV biasa — ▲ ▼ pindah saluran, ada jadwal acara (EPG), dan pemilih server otomatis. Selain aplikasi TV, repo ini juga berisi aplikasi HP (remote + nonton TV), aplikasi desktop untuk macOS/Windows/Linux dengan DVR dan server IPTV rumahan, aplikasi LG webOS, pemutar di browser, serta server Node + SQLite untuk check-in, push, dan saluran 000 milik ONCE sendiri. Menurut README, proyek ini dikembangkan dan diuji di Xiaomi Mi TV Stick (Android 9, RAM 1 GB), jadi fokusnya memang perangkat kelas bawah. Semua klaim kelancaran di perangkat 1 GB adalah klaim proyek, bukan hasil benchmark independen.

## Cocok buat siapa?

- Pengguna Android TV, Google TV, dan STB lama seperti ZTE B860H atau Fiberhome HG680-P
- Keluarga yang ingin layar utama sederhana untuk orang tua dan anak (ada profil Anak dengan PIN)
- Pengguna yang ingin nonton TV di HP atau desktop tanpa memasang banyak aplikasi
- Kontributor open-source yang tertarik pada Kotlin, Compose Multiplatform, atau proyek launcher TV

## Fitur yang paling kepakai

- **Tiga gaya layar utama** Modern (ubin kaca, dock, Launchpad, Control Center), Compact (jam besar, poster Untukmu), dan Classic (TV langsung menyala ke siaran).
- **Live TV dengan EPG** Saluran publik dari banyak negara, jadwal acara, dan pemilih server yang menguji semua sumber lalu memutar yang terbaik.
- **Dukungan format dan DRM** HLS, DASH, serta DRM ClearKey, Widevine, dan PlayReady (butuh kunci valid dari sumbernya).
- **Saluran 000** Siaran milik ONCE sendiri dengan jadwal dari server; semua perangkat menonton detik yang sama. Data acara tersedia lewat API publik.
- **Modul Music & Karkade** Modul bawaan yang tampil redup di dock sampai dipasang; tekan OK dan ONCE mengunduh serta memasangnya sendiri.
- **Profil keluarga** Profil Saya, Tamu, dan Anak dengan PIN serta daftar aplikasi dan saluran yang diizinkan.
- **Pengingat ibadah** Waktu salat untuk Islam, doa harian dan ibadah Minggu/Misa untuk Kristen dan Katolik, pengingat Buddha dan Hindu, atau tanpa pengingat.
- **HP sebagai remote** Remote lengkap, mengetik di TV, nonton TV di HP, dan memasang ONCE ke TV lewat Wi-Fi tanpa komputer.
- **Aplikasi desktop** TV online, rekam acara (DVR), server IPTV rumahan untuk VLC/Kodi/TiviMate, dan remote TV dengan mirroring.
- **Pemutar browser** once.kousozo.tech/watch memutar saluran HLS terbuka tanpa memasang apa pun.
- **Mode ringan** Mengurangi animasi dan efek untuk TV dan box yang lambat.
- **16 bahasa** Termasuk Bahasa Indonesia, English, 中文, العربية, हिन्दी, 한국어, 日本語, dan lainnya.
- **Pembaruan aman** APK rilis disertai checksum SHA-256; admin bisa memblokir versi lama dan TV menampilkan layar pembaruan.

## Spek dan kompatibilitas

| Bagian | Keterangan |
| --- | --- |
| Platform | Android TV 6+, HP/tablet Android 8+, macOS (Apple Silicon & Intel), Windows 10/11, Linux (deb amd64), LG webOS, browser |
| Bahasa kode | Kotlin (utama), Java untuk launcher TV, Node 22 untuk server dan situs |
| Build dari kode | JDK 17 dan Android SDK platform 36; Gradle wrapper mengunduh Gradle sendiri |
| Lisensi | GPL-3.0 |
| Perangkat uji | Xiaomi Mi TV Stick (Android 9, RAM 1 GB) menurut README |
| Rilis terbaru | v4.0.9 |

> README tidak menyebut kebutuhan RAM minimum untuk desktop maupun ukuran file rilis. Angka 'lancar di 1 GB' adalah klaim proyek, bukan hasil pengukuran independen.

## Gratis atau bayar?

Gratis dan open-source di bawah GPL-3.0. Tidak ada akun wajib dan tidak ada iklan. README menyebut layanan akun bersifat opsional; tidak ada informasi harga berbayar di sumber.

## Cara install

1. **Pasang di Android TV dari HP (disarankan)** Nyalakan Opsi pengembang dan USB debugging di TV, pasang ONCE-Phone-and-Tablet.apk di HP, lalu buka ONCE → Install dan pilih TV di Wi-Fi yang sama. Terima dialog izin debugging di TV.

2. **Pasang di Android TV lewat ADB** Nyalakan USB debugging, catat IP TV, pasang Android platform-tools, lalu unduh ONCE-Android-TV.apk dan install lewat ADB.

   ```sh
   adb connect 192.168.1.20:5555
   adb install -r ONCE-Android-TV.apk
   ```

3. **Pasang di HP atau tablet** Unduh ONCE-Phone-and-Tablet.apk, izinkan instal aplikasi tak dikenal, lalu instal. Tab Live untuk nonton, tab Remote untuk mengendalikan TV.

4. **Pasang di Mac, Windows, atau Linux** Unduh file sesuai sistem: ONCE-macos-arm64.dmg, ONCE-macos-intel.dmg, ONCE-windows.msi, atau ONCE-linux-amd64.deb. Di macOS pertama kali klik kanan → Open; di Windows jika SmartScreen muncul pilih More info → Run anyway.

   ```sh
   sudo apt install ./ONCE-linux-amd64.deb
   ```

5. **Pasang di LG webOS** Pasang aplikasi Developer Mode dari LG Content Store, aktifkan Dev Mode Status dan Key Server, lalu pasang ONCE-webOS.ipk dengan ares-install atau webOS Dev Manager.

6. **Cek keaslian file (opsional)** Bandingkan checksum SHA-256 dengan SHA256SUMS dari rilis terbaru.

   ```sh
   curl -LO https://github.com/fk0u/once-home/releases/latest/download/SHA256SUMS
   shasum -a 256 -c SHA256SUMS --ignore-missing
   ```

7. **Build dari kode** Butuh JDK 17 dan Android SDK platform 36. Untuk situs dan server butuh Node 22.

   ```sh
   git clone https://github.com/fk0u/once-home.git
   cd once-home
   ./gradlew -PpublicBuild :core:test
   ./gradlew -PpublicBuild :launcher:assembleDebug
   ```

## Plus dan minusnya

### Plusnya {.plus}

- Gratis, open-source GPL-3.0, tanpa iklan dan tanpa akun wajib
- Dirancang untuk perangkat lemah: README menyebut diuji di Mi TV Stick dengan RAM 1 GB
- Cakupan platform luas: Android TV, HP, macOS, Windows, Linux, webOS, dan browser
- Pemasangan dari HP lewat Wi-Fi tanpa perlu komputer
- Fitur keluarga lengkap: profil Anak dengan PIN, pengingat ibadah, dan 16 bahasa
- APK rilis disertai checksum SHA-256 dan ada mekanisme blokir versi lama
- Dokumentasi dan struktur repo rapi, dengan tes di modul core

### Minusnya {.minus}

- Tanpa root, jadi tidak bisa mengganti asisten sistem, popup volume, atau aplikasi Settings
- Tidak menyimpan video; saluran bergantung pada playlist publik yang bisa berubah atau mati
- Saluran DRM butuh kunci valid dari sumbernya, tidak dijamin jalan
- Pemutar browser hanya untuk saluran HLS terbuka
- Notifikasi TV diblokir sebagian firmware RAM kecil
- Instalasi di Android TV tetap butuh USB debugging atau ADB, dan webOS butuh Developer Mode
- Aplikasi melapor telemetri dasar (ID perangkat acak, versi, model, negara/bahasa) ke server proyek

## Catatan keamanan

- Aplikasi mengirim laporan check-in berisi ID perangkat acak, versi aplikasi, platform, versi OS, model perangkat, arsitektur CPU, serta negara dan bahasa pilihan. README menyatakan tidak ada nama, e-mail, lokasi, riwayat tontonan, atau IP mentah.
- Layanan akun bersifat opsional dan menyimpan e-mail serta profil hanya untuk yang mendaftar.
- Pemasangan dari HP memerlukan USB debugging aktif di TV; matikan kembali setelah selesai jika tidak dipakai.
- Verifikasi file dengan SHA256SUMS sebelum memasang, terutama karena APK diunduh dari luar Play Store.
- Saluran berasal dari playlist publik pihak ketiga; kualitas dan legalitas tiap sumber tidak dijamin proyek (ada dokumen kebijakan takedown).
- Laporkan masalah keamanan secara pribadi sesuai SECURITY.md, bukan lewat issue publik.

## Alternatif lain

- **[cleanyourtv](https://github.com/Gathin23/cleanyourtv)** Proyek yang disebut README sebagai inspirasi ONCE; tidak dijelaskan detail perbedaannya di sumber.
- **Launcher bawaan TV** Sudah terpasang, tapi menurut README penuh iklan dan membingungkan bagi orang tua.
- **TiviMate / Kodi / VLC** Disebut sebagai klien yang bisa memakai server IPTV rumahan dari aplikasi desktop ONCE; bukan pengganti launcher.

## Kesimpulan

ONCE menarik karena menyatukan dua hal yang biasanya terpisah: launcher TV yang bersih dan aplikasi live TV gratis, lalu menyebarkannya ke HP, desktop, webOS, dan browser. Fokusnya pada perangkat kelas bawah dan pengalaman keluarga (profil Anak, pengingat ibadah, 16 bahasa) terlihat konsisten di README. Yang perlu diingat, ONCE tidak menyimpan video dan tidak punya root, jadi kualitas tontonan sangat bergantung pada playlist publik dan kunci DRM dari sumbernya. Kalau kamu punya Android TV atau STB lama dan tidak keberatan memasang APK lewat ADB atau dari HP, ini layak dicoba; kalau butuh launcher yang mengubah sistem lebih dalam atau jaminan saluran stabil, cari opsi lain.

## Yang sering ditanyakan

### Apakah ONCE benar-benar gratis?

Ya. Kode berlisensi GPL-3.0 dan README menyatakan tanpa iklan serta tanpa akun. Layanan akun disebut opsional.

### Apakah butuh root?

Tidak. README menyebut ONCE berjalan tanpa root, dengan konsekuensi tidak bisa mengganti asisten sistem, popup volume, atau aplikasi Settings.

### Dari mana saluran TV-nya berasal?

Dari playlist dan jadwal publik seperti iptv-org, iptv-indonesia, dhanytv, dan epg.pw, atau URL yang kamu tambahkan sendiri. ONCE tidak menyimpan stream.

### Bisa dipakai di TV lama dengan RAM 1 GB?

Menurut README, ONCE dikembangkan dan diuji di Xiaomi Mi TV Stick (Android 9, RAM 1 GB) dan menyediakan Mode ringan. Itu klaim proyek, bukan benchmark independen.

### Apakah ada versi untuk PC?

Ada. Rilis menyediakan DMG untuk macOS (Apple Silicon dan Intel), MSI untuk Windows 10/11, dan paket .deb untuk Linux amd64.

### Apakah bisa nonton tanpa memasang apa pun?

Bisa lewat once.kousozo.tech/watch di browser, tapi menurut README pemutar browser hanya memutar saluran HLS terbuka.

### Data apa yang dikirim ke server ONCE?

ID perangkat acak, versi aplikasi, platform, versi OS, model perangkat, arsitektur CPU, serta negara dan bahasa pilihan. README menyatakan tidak ada nama, e-mail, lokasi, riwayat tontonan, atau IP mentah.
