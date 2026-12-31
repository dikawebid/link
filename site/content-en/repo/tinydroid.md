---
title: "Tinydroid"
description: "Android 11 compatibility layer in a single process that claims it can run in 50 MB of RAM, with no virtual machine."
date: "2026-12-31T01:03:37Z"
slug: "tinydroid"
categories: ["Dev Tools"]
tags: ["Experimental", "Free for personal use", "Noncommercial license", "Requires x86-64"]
difficulty: "Intermediate"
lede: "Tinydroid is a Rust project that runs Android 11 apps (API 30) without booting a kernel or the whole Android OS. Instead of a full emulator, it provides a compatibility layer — the author calls it Wine-like, but for Android apps — with the AOSP 11 framework running on its own DEX virtual machine complete with JIT, ARM64 libraries translated to x86-64 at runtime, plus system services, windowing, text, OpenGL ES, and video decoders rewritten in Rust and Java. The project claims a much smaller memory footprint than the Android Studio emulator (6 MB vs 2,962 MB for the Markor app), but calls itself experimental: of 368 F-Droid apps tried, 169 work fully, 179 only partially work, and 20 fail. Available for Windows, Linux, and a WebAssembly version in the browser, with adb support for development workflows."
verdict:
  suitable_if: ["You're a developer who wants to try or debug APKs without booting a heavy emulator", "You need adb, logcat, and APK installs on a machine with limited RAM", "You're curious about an Android compatibility approach without a kernel or virtualization", "You're a personal user or solo developer whose apps are free or paid"]
  skip_if: ["You need Google Play Services, camera, Bluetooth, or 32-bit libraries", "You want to run heavy 3D games or need a JDWP debugger", "You work at a company or want to embed Tinydroid into another product (requires a paid license)", "You plan to run it inside a VM, emulator, or container like Docker"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "zhinea/tinydroid"
  url: "https://github.com/zhinea/tinydroid"
  homepage: "https://tinydroid.biome.id"
  readme_url: "https://github.com/zhinea/tinydroid#readme"
  source: "github"
  host: "github.com"
  meta_available: true
  stars: 3664
  forks: 407
  created: "2026-12-28T04:20:34Z"
  pushed: "2026-12-30T23:32:13Z"
  latest_release: "v0.11.5"
  language: "Rust"
  license: "Other"
  topics: ["adb", "android", "android-emulator", "arm64", "emulator", "jit", "lightweight", "low-memory", "rust", "webassembly"]
  checked_at: "2026-12-31T01:03:09Z"
facts:
  - {label: "Main language", value: "Rust"}
  - {label: "Latest release", value: "v0.11.5"}
  - {label: "Repo stats", value: "3,664 stars, 407 forks"}
  - {label: "License", value: "PolyForm Noncommercial License 1.0.0 (marked 'Other' on GitHub) with an additional permission for solo developers"}
  - {label: "App test results", value: "368 F-Droid apps tried: 169 work, 179 partially work, 20 fail (according to the project)"}
  - {label: "Interface languages", value: "English, Indonesian, and Simplified Chinese; other languages just need one text file"}
  - {label: "Homepage", value: "https://tinydroid.biome.id"}
  - {label: "Development support", value: "GitHub Sponsors; reports of apps that fail are also considered meaningful help"}
model: "deepseek-v4-pro"
---

Tinydroid is a Rust project that runs Android 11 apps (API 30) without booting a kernel or the whole Android OS. Instead of a full emulator, it provides a compatibility layer — the author calls it Wine-like, but for Android apps — with the AOSP 11 framework running on its own DEX virtual machine complete with JIT, ARM64 libraries translated to x86-64 at runtime, plus system services, windowing, text, OpenGL ES, and video decoders rewritten in Rust and Java. The project claims a much smaller memory footprint than the Android Studio emulator (6 MB vs 2,962 MB for the Markor app), but calls itself experimental: of 368 F-Droid apps tried, 169 work fully, 179 only partially work, and 20 fail. Available for Windows, Linux, and a WebAssembly version in the browser, with adb support for development workflows.

## Who is it for?

- Android app developers who want fast iteration without a full emulator
- Personal users who want to try open source APKs on a computer
- Contributors interested in binary compatibility research and Rust runtimes
- App testers who need adb and logcat in a lightweight environment

## Key features

- **Single process, no kernel** The AOSP 11 framework runs on its own DEX virtual machine with JIT, alongside the app, with no guest kernel.
- **ARM64 to x86-64 translation** ARM64 libraries are translated at runtime, and their system calls are answered directly by Tinydroid.
- **adb support** adb connect localhost:5555, adb install, and adb logcat work; Android Studio, Gradle, Flutter, and React Native recognize the device. logcat, am instrument, run-as, forward, and reverse are supported.
- **Graphics and media** OpenGL ES 3, H.264 and H.265 video, audio, files, clipboard, split APKs, and networking are said to work.
- **Browser mode (WebAssembly)** The same runtime compiled to WebAssembly, slower and without JIT.
- **One device per computer** Enforced in source code, not just a setting: one Tinydroid per computer, and it won't run in a VM, emulator, or container.
- **Optional daily report** The package reports once a day how Tinydroid is running, which apps crash, and the type of computer; the start screen tells you before anything is sent and it can be turned off.

## Specs and compatibility

| Item | Details |
| --- | --- |
| OS | Windows 64-bit (Windows 10 1803 or later), Linux x86-64, and browser via WebAssembly |
| Target Android | Android 11 (API 30) |
| Architecture | x86-64 host; ARM64 libraries translated at runtime |
| Memory claim | The project title says 50 MB; the comparison table says 6 MB for Markor and an average of 25 MB for 84 open source apps (project claim, not an independent benchmark) |
| Disk claim | 120 MB (compared to 3.2 GB for the Android Studio emulator, according to the project) |
| Dependencies | Not detailed in the README; in-app pages that need a web view require Chrome or Chromium on the computer to render it |
| License | PolyForm Noncommercial License 1.0.0 with an additional permission for solo developers |

> All memory and disk size figures come from the project's claims in the README and their own measurement documents, not independent testing. The README does not detail minimum RAM, GPU, or build dependency requirements.

## Free or paid?

Free for personal and noncommercial use, and for solo developers building their own apps (including paid ones). Companies and anyone who wants to embed Tinydroid into another product need a paid license; contact info is in the README.

## How to install

1. **Windows: download and run** Download the ZIP from the Releases page, extract it, run tinydroid-v<version>.exe, then drag an APK into the window. The program isn't signed, so Windows may warn about an unknown publisher and Defender may block the download.

2. **Linux: extract or build** Extract the .tar.xz from the Releases page or build it yourself per docs/building.md. Run it in server mode then open http://localhost:8080 in a browser.

   ```sh
   ./tinydroid --serve 8080 --net
   ```

3. **Linux: window mode (versions after 0.11.5)** Versions after 0.11.5 have their own window; run it with no arguments then drag an APK into the window.

   ```sh
   ./tinydroid
   ```

4. **Connect adb for development** On Linux, run Tinydroid with the --adb flag. After that Android Studio, Gradle, Flutter, and React Native can detect the device like a regular emulator.

   ```sh
   adb connect localhost:5555 && adb install app-debug.apk && adb logcat
   ```

5. **Browser version** The same runtime compiled to WebAssembly; slower and without JIT. Build steps are in docs/building.md.

## Pros and cons

### Pros {.plus}

- Interesting architectural approach: no kernel, no virtualization, one process
- Claims much lower memory and disk use than the Android Studio emulator (project claim)
- adb support is fairly complete for everyday development workflows
- Available on Windows, Linux, and browser
- Documentation and app compatibility list are open in the repo
- Free for personal use and solo developers, including paid apps

### Cons {.minus}

- Experimental: 20 of 368 F-Droid apps tried don't work, 179 only partially work
- No camera, Bluetooth, Google Play, or 32-bit libraries
- No JDWP debugger yet
- Heavy 3D games stutter without a graphics card
- In-app web views need Chrome or Chromium on the computer
- Won't run in a VM, emulator, or container like Docker
- Noncommercial license limits use at companies
- Windows binary isn't signed, so it triggers security warnings

## Security notes

- The Windows binary isn't signed; Windows Defender may flag the download. The README provides an explanation and how to check in docs/usage.md.
- There is daily telemetry reporting (run results, crashing apps, computer type) announced on the start screen and can be turned off; details are in docs/privacy.md.
- The one-device-per-computer limit and the adb restriction to debuggable apps only are hardcoded in the source to prevent abuse like botting and mass account creation.
- The project states it is not affiliated with any token, coin, or crypto community using the Tinydroid name.
- No root and no Google services replacement; apps that require a certified device won't run.

## Alternatives

- **[Wine](https://www.winehq.org)** A compatibility layer with a similar approach, but for Windows apps, not Android. Cited in the README as an analogy.
- **Android Studio Emulator** A full emulator with virtualization; according to the project it uses much more memory and disk, but has more complete compatibility.

## Bottom line

Tinydroid is an ambitious and interesting experiment: instead of booting Android, it mimics what apps see, and according to the project itself the result is much lighter than the official emulator. For developers who often try open source APKs or need quick adb on a modest machine, it's worth a try. But don't expect a full emulator replacement: compatibility is still uneven, hardware features like camera and Bluetooth are missing, and its noncommercial license limits use at companies.

## FAQ

### Is Tinydroid really an emulator?

According to the README, no. There's no emulated computer, no kernel booted, and no virtualization to enable in the BIOS. The author calls it a compatibility layer like Wine, but for Android apps.

### Does it need virtualization or a GPU?

The README states virtualization isn't required. For graphics, OpenGL ES 3 is supported, but heavy 3D games are said to stutter without a graphics card. Minimum GPU requirements aren't detailed.

### Can it run in Docker or a VM?

No. The README says Tinydroid won't start inside a virtual machine, emulator, or container like Docker, and this is part of the source code, not a setting.

### Are Google Play and Google services supported?

No. The README states there's no Google services replacement, no root, and apps that require a certified device won't run.

### Is it free?

Free for personal and noncommercial use and for solo developers, including apps that are sold. Companies and use as part of another product need a paid license.

### Is there telemetry?

Yes. Once a day the package reports run results, crashing apps, and computer type; the start screen tells you before sending and how to turn it off is explained in docs/privacy.md.
