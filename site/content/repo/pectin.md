---
title: "Pectin"
description: "Jalankan macOS langsung di Raspberry Pi 5, Compute Module 5 dan Raspberry Pi 500+, tanpa mesin virtual."
date: "2026-12-24T16:44:20Z"
slug: "pectin"
categories: ["Sistem & HP"]
tags: ["Gratis, open-source", "Tanpa API key", "Eksperimental", "Butuh Mac Apple silicon"]
difficulty: "Teknis"
lede: "Pectin adalah proyek open-source eksperimental yang membuat macOS berjalan native di Raspberry Pi. macOS dipasang di drive tersendiri, jadi Raspberry Pi OS kamu tidak tersentuh dan kembali ke sistem lama cukup dengan mencabut drive-nya. Hasil uji di README mencakup macOS 27.2.1 (26B131), lengkap dengan grafis Metal, dua layar, Wi-Fi, Bluetooth sampai GPIO."
verdict:
  suitable_if: ["Kamu punya Raspberry Pi 5, CM5 atau Pi 500+ dan suka ngoprek", "Kamu punya Mac Apple silicon untuk menyiapkan drive", "Kamu penasaran macOS di hardware ARM kecil, termasuk akses GPIO"]
  skip_if: ["Kamu butuh komputer harian yang stabil", "Kamu tidak punya Mac Apple silicon", "Kamu butuh Apple Pay, media berproteksi FairPlay atau fitur Neural Engine"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "Cosmo/pectin"
  url: "https://github.com/Cosmo/pectin"
  homepage: ""
  readme_url: "https://github.com/Cosmo/pectin/blob/HEAD/README.md"
  source: "github"
  host: "github.com"
  meta_available: false
  language: ""
  license: ""
  topics: []
  checked_at: "2026-12-24T16:44:20Z"
facts:
  - {label: "Lisensi", value: "MIT untuk kode asli Pectin"}
  - {label: "Biaya", value: "Gratis, tanpa API key"}
  - {label: "Board", value: "Pi 5, CM5, Pi 500+"}
  - {label: "macOS diuji", value: "27.2.1 (26B131)"}
media:
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/overview.webp", alt: "Pectin, macOS on a Raspberry Pi: Metal, dual display, Wi-Fi and Bluetooth, up to 120 fps, 40-pin GPIO header, easy to undo, open source"}
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/io.webp", alt: "The ports of a Raspberry Pi 5: 40 pins with GPIO, UART, I2C and SPI, PCIe for NVMe SSDs, two HDMI ports, four USB ports, Ethernet, camera, Wi-Fi with Bluetooth, and microSD"}
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/displays.webp", alt: "Two screens, one Pi: 4K at 60 Hz, 1440p at 144 Hz, ultrawide at 120 Hz, hot-plug any time"}
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/graphics.webp", alt: "Metal: GPU-accelerated graphics on VideoCore VII, up to 120 fps, HiDPI and Liquid Glass"}
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/network.webp", alt: "Wi-Fi with WPA3 and WPA2, Gigabit Ethernet, Bluetooth and SSH"}
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/storage.webp", alt: "Boot from anywhere: NVMe at over 500 MB/s, USB or microSD. Easy to swap, one drive per system"}
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/cooling.webp", alt: "Quiet when idle, fast when busy: up to 2.4 GHz, your fan curve from config.txt, and readings in Stats"}
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/system.webp", alt: "System Information on a Raspberry Pi 5: BCM2712 with 4 cores, 8 GB LPDDR4X, RP1 Gigabit Ethernet and CYW43455 Wi-Fi"}
  - {kind: "image", url: "https://raw.githubusercontent.com/Cosmo/pectin/HEAD/assets/readme/start.webp", alt: "One command: ./pectin-prepare. For Pi 5, 500+ and CM5, and easy to undo"}
model: "Claude, menggantikan AI yang dikonfigurasi"
---

Pectin adalah proyek open-source eksperimental yang membuat macOS berjalan native di Raspberry Pi. macOS dipasang di drive tersendiri, jadi Raspberry Pi OS kamu tidak tersentuh dan kembali ke sistem lama cukup dengan mencabut drive-nya. Hasil uji di README mencakup macOS 27.2.1 (26B131), lengkap dengan grafis Metal, dua layar, Wi-Fi, Bluetooth sampai GPIO.

## Cocok buat siapa?

- Penghobi Raspberry Pi yang ingin mencoba desktop macOS di papan kecil
- Pembuat proyek elektronik yang ingin GPIO, I²C dan SPI dari macOS
- Developer yang tertarik pada porting kernel dan driver Apple ke hardware lain

## Fitur yang paling kepakai

- **Native, bukan VM.** macOS berjalan langsung di hardware Pi dari drive sendiri.
- **Grafis Metal.** Desktop dengan akselerasi GPU VideoCore VII, menurut proyeknya sampai 120 fps di layar refresh tinggi. Kompatibilitas aplikasi Metal masih bervariasi.
- **Dua layar.** Contoh di README: 4K 60 Hz dan 1440p 144 Hz sekaligus, plus hot-plug.
- **Jaringan lengkap.** Wi-Fi WPA2 dan WPA3, Bluetooth, Gigabit Ethernet dan SSH.
- **Pin 40 GPIO.** Input, output, pull resistor dan interrupt sudah jalan. UART0, I²C1 dan SPI0 tersedia, sisanya masih dikerjakan.
- **Boot dari mana saja.** USB SSD, NVMe (di atas 500 MB/s lewat PCIe HAT di Pi 5) atau microSD.
- **Pendinginan otomatis.** CPU 1,5 sampai 2,4 GHz sesuai beban, kipas mengikuti pengaturan Raspberry Pi, suhu terbaca di Stats.

## Spek dan kompatibilitas

| Bagian | Keterangan |
| --- | --- |
| Raspberry Pi 5 | Diuji dengan RAM 8 GB, boot dari USB SSD atau microSD |
| Compute Module 5 | Di CM5 IO Board, RAM 4 GB, boot dari NVMe atau USB SSD |
| Raspberry Pi 500+ | RAM 16 GB, boot dari NVMe internal, SD di pembaca USB atau USB SSD |
| Drive | Minimal 32 GB, seluruh isinya akan dihapus |
| Komputer penyiap | Mac dengan Apple silicon |
| Versi macOS diuji | macOS 27.2.1 (26B131) |
| Belum didukung | Apple Pay, FairPlay, Secure Enclave, Neural Engine |

> Status fitur diambil dari tabel di README. Beberapa fitur (kamera, Wi-Fi, boot CM5 dari USB) ditandai proyeknya sebagai didemokan di build sebelumnya. Audio HDMI, Safari dan aplikasi Metal masih parsial.

## Gratis atau bayar?

Pectin gratis dan open-source. Kode aslinya berlisensi MIT, sedangkan komponen pihak ketiga punya ketentuan sendiri. macOS diunduh installer dari server Apple. Biaya nyatanya ada di hardware: papan Raspberry Pi yang didukung, drive minimal 32 GB, dan Mac Apple silicon untuk menyiapkannya.

## Cara install

1. **Siapkan perangkat** Papan yang didukung, Mac Apple silicon, dan USB drive, NVMe SSD atau kartu SD minimal 32 GB yang boleh dihapus.

2. **Baca panduan installer** Panduan ada di tools/prepare/README.md di repo. Persiapan menghapus seluruh isi drive.

3. **Tulis drive dari Mac** Installer mengunduh macOS dari Apple, memeriksanya, lalu menulis drive.

   ```sh
   ./pectin-prepare
   ```

4. **Pasang dan nyalakan** Colok drive ke Pi lalu nyalakan. Startup pertama bisa sekitar 15 menit.

## Plus dan minusnya

### Plusnya {.plus}

- Native di hardware, bukan emulasi atau VM
- Gampang dibatalkan: cabut drive, Pi kembali ke sistem lama
- Fitur sudah cukup luas: Metal, dua layar, Wi-Fi, Bluetooth, NVMe, GPIO
- Installer satu perintah dengan pilihan bawaan yang sederhana
- Kode asli berlisensi MIT dan dikembangkan bersama Project Malum

### Minusnya {.minus}

- Masih eksperimental, belum ada rilis resmi yang disebut di README
- Wajib punya Mac Apple silicon untuk menyiapkan drive
- Audio HDMI, Safari dan aplikasi Metal masih parsial, jendela besar bisa patah-patah
- Bluetooth kadang butuh beberapa kali dicoba untuk menyala
- Fitur yang butuh Secure Enclave dan Neural Engine tidak jalan

## Catatan keamanan

- Persiapan menghapus seluruh isi drive tujuan. Pastikan drive yang dipilih benar.
- Fitur keamanan yang bergantung pada Secure Enclave tidak tersedia, jadi jangan simpan data sensitif dengan asumsi perlindungan setara Mac asli.
- Proyek ini independen dan tidak berafiliasi dengan Apple. Cek sendiri ketentuan lisensi macOS sebelum memakainya.
- Baca skrip installer sebelum menjalankannya, seperti untuk proyek eksperimental lain.

## Alternatif lain

- **[Project Malum](https://github.com/Cam396/ProjectMalum)** Proyek saudara dengan tujuan sama. Menurut README, Malum memberi lebih banyak opsi untuk disetel, sedangkan Pectin memilihkan default.
- **Raspberry Pi OS** Sistem resmi untuk Raspberry Pi, jauh lebih stabil untuk dipakai harian.
- **Mac Apple silicon** Kalau yang kamu butuhkan macOS yang lengkap dan stabil, Mac aslinya tetap pilihan yang aman.

## Kesimpulan

Pectin adalah salah satu proyek Raspberry Pi paling menarik: macOS dengan grafis Metal, dua layar dan GPIO di papan seukuran telapak tangan. Karena masih eksperimental dan butuh Mac Apple silicon untuk persiapan, ini cocoknya untuk ngoprek dan eksperimen, bukan komputer kerja harian. Kalau kamu punya drive cadangan, mencobanya cukup aman karena sistem lama tidak tersentuh.

## Yang sering ditanyakan

### Apakah Pectin pakai mesin virtual?

Tidak. macOS berjalan langsung di hardware Raspberry Pi dari drive tersendiri.

### Bisa disiapkan dari Windows atau Linux?

Menurut README, kamu butuh Mac Apple silicon untuk menjalankan installer.

### Kalau tidak cocok, bagaimana kembali ke Raspberry Pi OS?

Cabut drive macOS. Karena macOS punya drive sendiri, sistem lama tetap utuh.

### Bedanya dengan Project Malum apa?

Tujuannya sama dan keduanya berbagi kode. Malum memberi lebih banyak pengaturan, Pectin lebih sederhana dengan default yang sudah dipilihkan. Keduanya bisa dicoba di drive berbeda.

### Apa yang belum bisa?

Apple Pay, media berproteksi FairPlay, fitur lain yang butuh Secure Enclave, dan Neural Engine.
