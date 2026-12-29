---
title: "Akal Starter"
description: "Paket starter dan panduan untuk menjalankan ekosistem model AI lokal Akal (LLM, embedding, TTS, sampai MCU) sepenuhnya offline tanpa GPU."
date: "2026-12-29T03:43:38Z"
slug: "akal-starter"
categories: ["AI & LLM"]
tags: ["Offline", "Tanpa GPU", "Bahasa Indonesia", "Self-hosted"]
difficulty: "Menengah"
lede: "Akal Starter adalah repo pendamping untuk keluarga model Akal, yaitu model AI ringan berbahasa Indonesia yang diklaim bisa jalan di perangkat berspesifikasi rendah. Isinya bukan model itu sendiri, melainkan kumpulan skrip installer (Ollama untuk Linux/macOS dan PowerShell untuk Windows), panduan GUI untuk pemula (PocketPal AI di HP, LM Studio/Jan.ai di laptop), Web UI RAG lokal yang bisa membaca file .txt/.md/.pdf, contoh port C99 untuk mikrokontroler seperti ESP8266/ESP32/RP2040/STM32, Web Studio TTS dengan voice cloning, dan template customer service WhatsApp berbasis GOWA + Akal-1B. Semua bobot model diunduh terpisah dari Hugging Face. README-nya cukup jujur soal batasan model 1B, dan menyebut skrip berlisensi MIT sementara bobot model berbasis Gemma mengikuti Gemma Terms of Use. Repo ini masih sangat baru (belum ada rilis resmi, 17 bintang) sehingga wajar kalau diperlakukan sebagai paket eksperimen yang sedang berkembang."
verdict:
  suitable_if: ["Kamu ingin mencoba LLM berbahasa Indonesia yang jalan penuh offline di laptop atau HP tanpa GPU", "Kamu butuh RAG lokal sederhana untuk tanya-jawab dokumen pribadi", "Kamu tertarik menaruh model bahasa kecil di mikrokontroler (ESP8266/ESP32/RP2040/STM32)", "Kamu ingin eksperimen TTS Bahasa Indonesia dan voice cloning di CPU"]
  skip_if: ["Kamu butuh model yang andal untuk matematika kompleks, coding besar, atau fakta ensiklopedis tanpa dokumen rujukan", "Kamu tidak mau berurusan dengan terminal, Python, atau dependensi seperti ffmpeg", "Kamu mencari proyek yang sudah matang dan stabil — repo ini belum punya rilis resmi", "Kamu butuh dukungan komersial atau SLA"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "luqni/akal-starter"
  url: "https://github.com/luqni/akal-starter"
  homepage: "https://huggingface.co/akal-lm"
  readme_url: "https://github.com/luqni/akal-starter#readme"
  source: "github"
  host: "github.com"
  meta_available: true
  stars: 17
  forks: 5
  created: "2026-12-22T09:44:58Z"
  pushed: "2026-12-28T23:22:58Z"
  latest_release: ""
  language: "C"
  license: "MIT"
  topics: ["llm", "llm-edge-deployment"]
  checked_at: "2026-12-29T03:43:04Z"
facts:
  - {label: "Bintang / Fork", value: "17 bintang, 5 fork"}
  - {label: "Bahasa utama", value: "C"}
  - {label: "Lisensi", value: "MIT"}
  - {label: "Topik", value: "llm, llm-edge-deployment"}
  - {label: "Dibuat / push terakhir", value: "22 Des 2026 / 28 Des 2026 (sesuai metadata GitHub)"}
  - {label: "Rilis resmi", value: "Belum ada"}
  - {label: "Homepage", value: "https://huggingface.co/akal-lm"}
  - {label: "Klaim uji hardware MCU", value: "README menyebut Wemos D1 Mini (ESP8266) teruji 21/21 = 100% pada 18,12 ms @ 160 MHz — ini klaim proyek, bukan hasil verifikasi independen"}
  - {label: "Port lokal yang dipakai", value: "8000 (Web RAG) dan 8010 (Web Studio TTS)"}
  - {label: "Model yang tercakup", value: "Akal-1B, Akal-Nano-270M, Akal-Embed-Indo, Akal-Islamic-1B, Akal-MCU, Akal-Voice-ID"}
model: "deepseek-v4-pro"
---

Akal Starter adalah repo pendamping untuk keluarga model Akal, yaitu model AI ringan berbahasa Indonesia yang diklaim bisa jalan di perangkat berspesifikasi rendah. Isinya bukan model itu sendiri, melainkan kumpulan skrip installer (Ollama untuk Linux/macOS dan PowerShell untuk Windows), panduan GUI untuk pemula (PocketPal AI di HP, LM Studio/Jan.ai di laptop), Web UI RAG lokal yang bisa membaca file .txt/.md/.pdf, contoh port C99 untuk mikrokontroler seperti ESP8266/ESP32/RP2040/STM32, Web Studio TTS dengan voice cloning, dan template customer service WhatsApp berbasis GOWA + Akal-1B. Semua bobot model diunduh terpisah dari Hugging Face. README-nya cukup jujur soal batasan model 1B, dan menyebut skrip berlisensi MIT sementara bobot model berbasis Gemma mengikuti Gemma Terms of Use. Repo ini masih sangat baru (belum ada rilis resmi, 17 bintang) sehingga wajar kalau diperlakukan sebagai paket eksperimen yang sedang berkembang.

## Cocok buat siapa?

- Pengguna yang peduli privasi dan ingin AI tetap di perangkat sendiri
- Developer yang mau eksperimen edge AI dan embedded (C99, ESP32, STM32)
- Pemilik usaha kecil yang ingin CS WhatsApp otomatis dengan data lokal
- Pemula yang mau coba LLM lokal lewat GUI tanpa koding

## Fitur yang paling kepakai

- **Installer Ollama otomatis** Skrip install.sh (Linux/macOS) dan install.ps1 (Windows) mengecek Ollama, mengunduh model Akal pilihan, memasang template percakapan, lalu membuka sesi obrolan.
- **Panduan GUI tanpa terminal** Panduan langkah demi langkah untuk PocketPal AI di Android/iPhone dan LM Studio atau Jan.ai di Windows/Mac/Linux.
- **Web UI RAG lokal** Skrip run_rag.sh / run_rag.ps1 menjalankan antarmuka web di http://localhost:8000 yang bisa membaca dokumen .txt, .md, dan .pdf; tersedia juga mode CLI interaktif dan contoh pemakaian Python.
- **Akal-MCU untuk mikrokontroler** Contoh sketch Arduino untuk Wemos D1 Mini (ESP8266) dan ESP32, plus port C99 portabel untuk STM32/RP2040/Linux/macOS. README menyebut ukuran model 9,3 KB–481 KB dengan kebutuhan SRAM 1,3 KB–132 KB.
- **Akal-Voice-ID TTS & voice cloning** Web Studio di http://localhost:8010 untuk TTS Bahasa Indonesia/Islami dan voice cloning dari sampel 5–10 detik, plus panel chat yang menghubungkan Akal-1B dengan suara.
- **Template CS WhatsApp** Folder whatsapp-cs berisi template CS berbasis GOWA + Akal-1B RAG dengan tiga penyesuaian yang disebut README: prompt positif anti false-refusal, ekspansi sinonim query, dan post-processing gaya bahasa.
- **Unduh model otomatis dari Web Studio** Panel chat mendeteksi kalau Akal-1B belum ada dan menawarkan tombol unduh (~769 MB) ke ~/.akal-models, lalu mendaftarkannya ke Ollama sebagai akal-1b bila Ollama terpasang.

## Spek dan kompatibilitas

| Bagian | Keterangan |
| --- | --- |
| Bahasa repo | C (utama), dengan skrip shell/PowerShell dan komponen Python untuk RAG/voice |
| Lisensi | MIT untuk skrip dan dokumentasi; bobot model berbasis Gemma mengikuti Gemma Terms of Use |
| Akal-1B | Ukuran file ~768 MB, butuh min. 2 GB RAM kosong, tanpa GPU |
| Akal-Nano-270M | ~240 MB, min. 1 GB RAM kosong, untuk HP atau laptop lawas (RAM 2–4 GB) |
| Akal-Embed-Indo | ~119 MB, ~300 MB RAM, untuk pencarian dan tanya-jawab dokumen lokal |
| Akal-Islamic-1B | ~768 MB, min. 2 GB RAM kosong |
| Akal-MCU | 9,3 KB–481 KB, SRAM 1,3 KB–132 KB; target ESP8266, ESP32, RP2040, STM32 |
| Akal-Voice-ID | ~105 MB–500 MB, ~1 GB RAM di CPU |
| Dependensi tambahan | Ollama (opsional), Python untuk RAG/voice, ffmpeg di PATH untuk voice cloning, Arduino IDE untuk sketch MCU |
| Backend LLM yang didukung | Endpoint OpenAI-compatible (llama.cpp, LM Studio) via AKAL_LLM_URL, atau Ollama via AKAL_OLLAMA_BASE |

> Semua angka ukuran model, kebutuhan RAM, dan SRAM berasal dari tabel README dan belum diverifikasi independen. Klaim 'RAM < 1 GB sudah bisa jalan' dan '100% offline' adalah klaim proyek. Repo belum punya rilis resmi sehingga belum ada versi yang bisa dicek kestabilannya.

## Gratis atau bayar?

Gratis. Skrip dan dokumentasi berlisensi MIT, model diunduh gratis dari Hugging Face (akal-lm). Tidak ada API key berbayar yang disebut. Perlu dicatat, bobot model berbasis Gemma mengikuti Gemma Terms of Use dari Google, jadi ada ketentuan penggunaan tersendiri di luar lisensi MIT repo.

## Cara install

1. **Clone repo** Ambil kode dari GitHub. Butuh git, atau unduh ZIP-nya kalau lebih nyaman.

   ```sh
   git clone https://github.com/luqni/akal-starter.git && cd akal-starter
   ```

2. **Jalankan installer Ollama (Linux/macOS)** Installer mengecek Ollama, mengunduh model Akal pilihan, memasang template percakapan, lalu membuka sesi obrolan.

   ```sh
   bash install.sh
   ```

3. **Jalankan installer (Windows PowerShell)** Versi Windows dari langkah yang sama. Perhatikan flag ExecutionPolicy Bypass — baca dulu isi skripnya sebelum menjalankan.

   ```sh
   powershell -ExecutionPolicy Bypass -File install.ps1
   ```

4. **Jalankan Web UI RAG lokal** Setelah selesai mengunduh model (README menyebut ~887 MB total untuk Akal-1B + Akal-Embed-Indo), buka http://localhost:8000. Ada juga mode CLI dengan flag --cli.

   ```sh
   cd web-rag && bash run_rag.sh
   ```

5. **Jalankan Web Studio TTS & voice cloning** Membuka studio di http://localhost:8010. Pastikan ffmpeg ada di PATH kalau mau pakai voice cloning.

   ```sh
   cd voice && bash run_voice.sh
   ```

6. **Coba contoh Akal-MCU** Untuk ESP8266/ESP32 buka file .ino di Arduino IDE. Untuk C99 portabel (STM32, RP2040, Linux/macOS) jalankan skrip demo.

   ```sh
   cd mcu/c99_portable_example && bash run_c99_demo.sh
   ```

7. **Jalankan template CS WhatsApp** Template CS berbasis GOWA + Akal-1B RAG. Ikuti panduan di guides/PANDUAN_CS_WHATSAPP.md sebelum dipakai di nomor produksi.

   ```sh
   cd whatsapp-cs && bash start.sh
   ```

## Plus dan minusnya

### Plusnya {.plus}

- Semua komponen dalam satu repo: installer, panduan GUI, RAG, MCU, TTS, dan template CS WhatsApp
- Fokus ke Bahasa Indonesia, termasuk varian keislaman dan TTS
- Jalur pemakaian lengkap dari yang tanpa terminal sampai yang menyentuh C99 di mikrokontroler
- README jujur soal batasan model 1B, tidak mengklaim kemampuan di luar itu
- Skrip MIT dan model gratis, tanpa API key berbayar

### Minusnya {.minus}

- Belum ada rilis resmi dan umur repo sangat muda (17 bintang, 5 fork), jadi API dan struktur folder masih mungkin berubah
- Banyak langkah bergantung pada skrip shell/PowerShell dan Python — tidak benar-benar 'tanpa terminal' kecuali lewat jalur GUI pihak ketiga
- Voice cloning butuh ffmpeg yang harus dipasang manual
- Kualitas model 1B terbatas untuk matematika, coding besar, dan fakta tanpa dokumen rujukan (diakui sendiri di README)
- Penomoran bagian di README ada dua 'Cara 5', indikasi dokumen masih dirapikan
- Bobot model tidak ikut lisensi MIT repo, ada Gemma Terms of Use yang perlu dibaca

## Catatan keamanan

- Klaim '100% offline' masuk akal untuk inferensi lokal, tapi proses instalasi tetap mengunduh model dari Hugging Face dan installer Ollama — pastikan kamu percaya sumbernya.
- Skrip PowerShell dijalankan dengan -ExecutionPolicy Bypass; sebaiknya baca isi install.ps1 dulu sebelum mengeksekusi.
- Web UI RAG dan Web Studio TTS berjalan di localhost (port 8000 dan 8010). Jangan diekspos ke jaringan publik tanpa autentikasi.
- Voice cloning 5 detik bisa disalahgunakan untuk meniru suara orang lain. Pastikan ada izin dari pemilik suara dan patuhi aturan yang berlaku.
- Template CS WhatsApp terhubung ke WhatsApp lewat GOWA; kredensial dan sesi WhatsApp perlu dijaga, dan pesan pelanggan akan diproses oleh sistem ini.
- Model diunduh ke folder lokal seperti ~/.akal-models; periksa izin folder kalau mesin dipakai bersama.

## Alternatif lain

- **Ollama** Runtime LLM lokal yang dipakai Akal Starter sebagai backend. Lebih umum dan matang, tapi tidak menyediakan paket RAG, MCU, atau TTS seperti repo ini.
- **LM Studio** Aplikasi GUI untuk menjalankan model GGUF di laptop. Disebut README sebagai jalur tanpa terminal, tapi tidak punya komponen embedded atau CS WhatsApp.
- **Jan.ai** Alternatif GUI desktop open source yang juga direkomendasikan di panduan Akal Starter.
- **PocketPal AI** Aplikasi HP untuk menjalankan model lokal di Android/iPhone; dipakai di panduan Akal Starter untuk perangkat mobile.
- **llama.cpp** Backend inferensi yang kompatibel dengan endpoint OpenAI di Web Studio Akal. Lebih rendah level, tanpa paket panduan.

## Kesimpulan

Akal Starter menarik karena mengumpulkan hampir semua yang dibutuhkan untuk AI lokal berbahasa Indonesia dalam satu repo: installer Ollama, panduan GUI, RAG dokumen, port C99 untuk mikrokontroler, TTS dengan voice cloning, sampai template CS WhatsApp. Yang perlu diingat, ini bukan model baru dan bukan framework matang — repo ini berumur beberapa hari, belum ada rilis resmi, dan kualitas akhirnya sangat bergantung pada model Akal yang diunduh dari Hugging Face. Kalau kamu tipe yang suka eksperimen dan nyaman dengan terminal, ini paket yang layak dicoba, terutama untuk RAG lokal dan eksperimen edge AI. Kalau kamu butuh sesuatu yang stabil untuk produksi, tunggu sampai repo ini lebih matang atau siapkan fallback ke Ollama/LM Studio biasa.

## Yang sering ditanyakan

### Apakah benar-benar bisa jalan tanpa GPU?

README mengklaim semua model bisa jalan di CPU, bahkan menyebut RAM di bawah 1 GB sudah bisa untuk model terkecil. Itu klaim proyek dan belum diverifikasi independen; kecepatan pastinya tidak disebutkan untuk tiap model.

### Apakah repo ini berisi modelnya?

Tidak. Repo ini berisi skrip, panduan, dan contoh kode. Bobot model diunduh dari Hugging Face (huggingface.co/akal-lm), dan Web Studio bahkan menyediakan tombol unduh otomatis untuk Akal-1B (~769 MB).

### Lisensinya bagaimana?

Skrip dan dokumentasi berlisensi MIT. Bobot model berbasis Gemma mengikuti Gemma Terms of Use dari Google, jadi ada dua set ketentuan yang berlaku.

### Apa bedanya Akal-1B dan Akal-Nano-270M?

Akal-1B ~768 MB dengan kebutuhan min. 2 GB RAM kosong dan direkomendasikan untuk laptop/PC standar. Akal-Nano-270M ~240 MB dengan min. 1 GB RAM kosong, ditujukan untuk HP atau laptop lawas ber-RAM 2–4 GB.

### Apakah bisa dipakai untuk CS WhatsApp beneran?

Repo menyediakan template di folder whatsapp-cs berbasis GOWA + Akal-1B RAG, lengkap dengan panduan. Tapi README sendiri mengingatkan model 1B bisa keliru, jadi sebaiknya diuji dulu dan tidak dipakai buta untuk pertanyaan penting.

### Kenapa ada dua bagian bernomor 'Cara 5' di README?

Itu memang ada di README: satu untuk Akal-Voice-ID dan satu lagi untuk CS WhatsApp. Kelihatannya sekadar salah nomor, bukan fitur yang hilang.
