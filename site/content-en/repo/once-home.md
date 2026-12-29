---
title: "ONCE (One Calm Experience)"
description: "A calm, free Android TV launcher and online TV app, with no ads and no account."
date: "2026-12-25T03:49:44Z"
slug: "once-home"
categories: ["Media"]
tags: ["Free, no API", "Android TV", "Optional self-hosting", "No ads"]
difficulty: "Intermediate"
lede: "ONCE is an open-source project (GPL-3.0) that combines an Android TV launcher with a live TV app. The goal is simple: replace the ad-filled default TV home screen with a tidy one, then serve public TV channels from open playlists so it feels like ordinary TV, with ▲ ▼ to change channels, a program guide (EPG), and automatic server selection. Besides the TV app, the repo also includes a phone app (remote + watching TV), a desktop app for macOS/Windows/Linux with DVR and a home IPTV server, an LG webOS app, a browser player, and a Node + SQLite server for check-in, push, and ONCE's own channel 000. According to the README, the project is developed and tested on a Xiaomi Mi TV Stick (Android 9, 1 GB RAM), so its focus really is low-end hardware. Every claim about running smoothly on 1 GB devices is the project's own, not an independent benchmark."
verdict:
  suitable_if: ["You have an Android TV or an old TV box (1 GB RAM) whose default launcher is full of ads", "You want to watch free public TV channels with a guide like ordinary TV", "You need a phone remote and APK installs to the TV over Wi-Fi without a computer", "You also want an online TV app on Mac, Windows, Linux, or right in the browser"]
  skip_if: ["You need a launcher that can replace the system assistant, volume popup, or Settings app (ONCE runs without root and cannot)", "You expect paid streaming services or DRM channels with official keys built in", "You are not comfortable installing APKs from outside the Play Store or turning on USB debugging", "You need guaranteed channel stability, since the sources are public playlists that can change or go down"]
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
  - {label: "Previous name", value: "Tahoe TV"}
  - {label: "Latest release", value: "v4.0.9"}
  - {label: "Star count", value: "233 (3 forks) when the data was collected"}
  - {label: "Repo structure", value: "launcher/, companion/, desktop/, core/, webos/, server/, website/, motion/, data/, tools/"}
  - {label: "Channel 000 public API", value: "https://once.kousozo.tech/api/public/channel000 and .../epg.xml"}
  - {label: "Contributing", value: "Open to every language; there is a good first issue label and a SECURITY.md for security reports"}
media:
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/tv/01-home.jpg", alt: "ONCE Home di Mi TV Stick"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/web/watch.jpg", alt: "Nonton TV di browser"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/web/home-id.jpg", alt: "Situs once.kousozo.tech"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/mobile-v4/04-tv-live.jpg", alt: "TV di HP"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/mobile-v4/01-beranda.jpg", alt: "Beranda aplikasi HP"}
  - {kind: "image", url: "https://raw.githubusercontent.com/fk0u/once-home/HEAD/docs/screenshots/v3/mitv-live-guide-v34.png", alt: "Jadwal acara di TV"}
model: "deepseek-v4-pro"
---

ONCE is an open-source project (GPL-3.0) that combines an Android TV launcher with a live TV app. The goal is simple: replace the ad-filled default TV home screen with a tidy one, then serve public TV channels from open playlists so it feels like ordinary TV, with ▲ ▼ to change channels, a program guide (EPG), and automatic server selection. Besides the TV app, the repo also includes a phone app (remote + watching TV), a desktop app for macOS/Windows/Linux with DVR and a home IPTV server, an LG webOS app, a browser player, and a Node + SQLite server for check-in, push, and ONCE's own channel 000. According to the README, the project is developed and tested on a Xiaomi Mi TV Stick (Android 9, 1 GB RAM), so its focus really is low-end hardware. Every claim about running smoothly on 1 GB devices is the project's own, not an independent benchmark.

## Who is it for?

- People with Android TV, Google TV, or older set-top boxes such as the ZTE B860H or Fiberhome HG680-P
- Families who want a simple home screen for parents and children (there is a Kids profile with a PIN)
- People who want to watch TV on a phone or desktop without installing many apps
- Open-source contributors interested in Kotlin, Compose Multiplatform, or a TV launcher project

## Key features

- **Three home screen styles** Modern (glass tiles, dock, Launchpad, Control Center), Compact (large clock, For You posters), and Classic (the TV starts straight on a broadcast).
- **Live TV with EPG** Public channels from many countries, a program guide, and a server picker that tests every source and plays the best one.
- **Format and DRM support** HLS, DASH, plus ClearKey, Widevine, and PlayReady DRM (you need valid keys from the source).
- **Channel 000** ONCE's own broadcast with a schedule from the server; every device watches the same second. Program data is available through a public API.
- **Music & Karkade modules** Built-in modules that appear dimmed in the dock until installed; press OK and ONCE downloads and installs them itself.
- **Family profiles** Me, Guest, and Kids profiles with a PIN and a list of allowed apps and channels.
- **Worship reminders** Prayer times for Islam, daily prayers and Sunday service/Mass for Protestants and Catholics, reminders for Buddhists and Hindus, or no reminders.
- **Phone as a remote** A full remote, typing on the TV, watching TV on the phone, and installing ONCE to the TV over Wi-Fi without a computer.
- **Desktop app** Online TV, program recording (DVR), a home IPTV server for VLC/Kodi/TiviMate, and a TV remote with mirroring.
- **Browser player** once.kousozo.tech/watch plays open HLS channels without installing anything.
- **Lite mode** Reduces animations and effects for slow TVs and boxes.
- **16 languages** Including Indonesian, English, 中文, العربية, हिन्दी, 한국어, 日本語, and more.
- **Safe updates** Release APKs come with SHA-256 checksums; the admin can block old versions and the TV shows an update screen.

## Specs and compatibility

| Item | Details |
| --- | --- |
| Platforms | Android TV 6+, Android 8+ phones/tablets, macOS (Apple Silicon & Intel), Windows 10/11, Linux (deb amd64), LG webOS, browser |
| Code language | Kotlin (main), Java for the TV launcher, Node 22 for the server and website |
| Building from source | JDK 17 and Android SDK platform 36; the Gradle wrapper downloads Gradle itself |
| License | GPL-3.0 |
| Test device | Xiaomi Mi TV Stick (Android 9, 1 GB RAM) according to the README |
| Latest release | v4.0.9 |

> The README does not mention a minimum RAM requirement for desktop or the size of the release files. The 'smooth on 1 GB' figure is the project's claim, not an independent measurement.

## Free or paid?

Free and open-source under GPL-3.0. No account is required and there are no ads. The README says account services are optional; the source has no information about paid pricing.

## How to install

1. **Install on Android TV from a phone (recommended)** Turn on Developer options and USB debugging on the TV, install ONCE-Phone-and-Tablet.apk on your phone, then open ONCE → Install and pick the TV on the same Wi-Fi. Accept the debugging permission dialog on the TV.

2. **Install on Android TV with ADB** Turn on USB debugging, note the TV's IP address, install Android platform-tools, then download ONCE-Android-TV.apk and install it with ADB.

   ```sh
   adb connect 192.168.1.20:5555
   adb install -r ONCE-Android-TV.apk
   ```

3. **Install on a phone or tablet** Download ONCE-Phone-and-Tablet.apk, allow installs from unknown apps, then install it. Use the Live tab to watch and the Remote tab to control the TV.

4. **Install on Mac, Windows, or Linux** Download the file for your system: ONCE-macos-arm64.dmg, ONCE-macos-intel.dmg, ONCE-windows.msi, or ONCE-linux-amd64.deb. On macOS, right-click → Open the first time; on Windows, if SmartScreen appears, choose More info → Run anyway.

   ```sh
   sudo apt install ./ONCE-linux-amd64.deb
   ```

5. **Install on LG webOS** Install the Developer Mode app from the LG Content Store, turn on Dev Mode Status and Key Server, then install ONCE-webOS.ipk with ares-install or webOS Dev Manager.

6. **Verify the files (optional)** Compare the SHA-256 checksum with SHA256SUMS from the latest release.

   ```sh
   curl -LO https://github.com/fk0u/once-home/releases/latest/download/SHA256SUMS
   shasum -a 256 -c SHA256SUMS --ignore-missing
   ```

7. **Build from source** You need JDK 17 and Android SDK platform 36. The website and server need Node 22.

   ```sh
   git clone https://github.com/fk0u/once-home.git
   cd once-home
   ./gradlew -PpublicBuild :core:test
   ./gradlew -PpublicBuild :launcher:assembleDebug
   ```

## Pros and cons

### Pros {.plus}

- Free, open-source GPL-3.0, with no ads and no required account
- Designed for weak hardware: the README says it is tested on a Mi TV Stick with 1 GB of RAM
- Broad platform coverage: Android TV, phones, macOS, Windows, Linux, webOS, and browser
- Installs from a phone over Wi-Fi without a computer
- Full set of family features: Kids profile with a PIN, worship reminders, and 16 languages
- Release APKs come with SHA-256 checksums and there is a way to block old versions
- Tidy documentation and repo structure, with tests in the core module

### Cons {.minus}

- No root, so it cannot replace the system assistant, volume popup, or Settings app
- Does not host video; channels depend on public playlists that can change or go down
- DRM channels need valid keys from the source and are not guaranteed to work
- The browser player only handles open HLS channels
- Some low-RAM firmware blocks TV notifications
- Installing on Android TV still needs USB debugging or ADB, and webOS needs Developer Mode
- The app reports basic telemetry (random device ID, version, model, country/language) to the project server

## Security notes

- The app sends check-in reports with a random device ID, app version, platform, OS version, device model, CPU architecture, and the chosen country and language. The README says there are no names, emails, locations, viewing history, or raw IP addresses.
- Account services are optional and store an email and profile only for people who sign up.
- Installing from a phone requires USB debugging to be on; turn it off again afterwards if you do not use it.
- Verify the files with SHA256SUMS before installing, especially since the APKs are downloaded from outside the Play Store.
- Channels come from third-party public playlists; the project does not guarantee the quality or legality of each source (there is a takedown policy document).
- Report security issues privately as described in SECURITY.md, not through public issues.

## Alternatives

- **[cleanyourtv](https://github.com/Gathin23/cleanyourtv)** The project the README credits as the inspiration for ONCE; the source does not explain the differences in detail.
- **The TV's default launcher** Already installed, but according to the README it is full of ads and confusing for parents.
- **TiviMate / Kodi / VLC** Mentioned as clients that can use the home IPTV server from the ONCE desktop app; not a launcher replacement.

## Bottom line

ONCE is interesting because it brings together two things that are usually separate, a clean TV launcher and a free live TV app, and then takes them to phones, desktops, webOS, and the browser. Its focus on low-end hardware and the family experience (Kids profile, worship reminders, 16 languages) is consistent throughout the README. Keep in mind that ONCE does not host video and has no root access, so viewing quality depends heavily on public playlists and DRM keys from the source. If you have an Android TV or an old set-top box and do not mind installing an APK through ADB or from a phone, it is worth a try; if you need a launcher that changes the system more deeply or guaranteed stable channels, look for another option.

## FAQ

### Is ONCE really free?

Yes. The code is licensed under GPL-3.0 and the README says there are no ads and no account. Account services are described as optional.

### Does it need root?

No. The README says ONCE runs without root, which means it cannot replace the system assistant, volume popup, or Settings app.

### Where do the TV channels come from?

From public playlists and guides such as iptv-org, iptv-indonesia, dhanytv, and epg.pw, or URLs you add yourself. ONCE does not host streams.

### Does it work on an old TV with 1 GB of RAM?

According to the README, ONCE is developed and tested on a Xiaomi Mi TV Stick (Android 9, 1 GB RAM) and offers a Lite mode. That is the project's claim, not an independent benchmark.

### Is there a PC version?

Yes. Releases include a DMG for macOS (Apple Silicon and Intel), an MSI for Windows 10/11, and a .deb package for Linux amd64.

### Can I watch without installing anything?

Yes, at once.kousozo.tech/watch in a browser, but according to the README the browser player only plays open HLS channels.

### What data is sent to the ONCE server?

A random device ID, app version, platform, OS version, device model, CPU architecture, and the chosen country and language. The README says there are no names, emails, locations, viewing history, or raw IP addresses.
