---
title: "Pectin"
description: "Run macOS directly on a Raspberry Pi 5, Compute Module 5 or Raspberry Pi 500+, with no virtual machine."
date: "2026-12-24T16:44:20Z"
slug: "pectin"
categories: ["System & Mobile"]
tags: ["Free, open-source", "No API key", "Experimental", "Needs an Apple silicon Mac"]
difficulty: "Technical"
lede: "Pectin is an experimental open-source project that runs macOS natively on a Raspberry Pi. macOS is installed on its own drive, so your Raspberry Pi OS stays untouched and going back to the old system is as simple as unplugging that drive. The test results in the README cover macOS 27.2.1 (26B131), complete with Metal graphics, two displays, Wi-Fi, Bluetooth and even GPIO."
verdict:
  suitable_if: ["You have a Raspberry Pi 5, CM5 or Pi 500+ and like to tinker", "You have an Apple silicon Mac to prepare the drive", "You are curious about macOS on small ARM hardware, including GPIO access"]
  skip_if: ["You need a stable everyday computer", "You do not have an Apple silicon Mac", "You need Apple Pay, FairPlay-protected media or Neural Engine features"]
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
  - {label: "License", value: "MIT for the original Pectin code"}
  - {label: "Cost", value: "Free, no API key"}
  - {label: "Boards", value: "Pi 5, CM5, Pi 500+"}
  - {label: "macOS tested", value: "27.2.1 (26B131)"}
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
model: "Claude, standing in for the configured AI"
---

Pectin is an experimental open-source project that runs macOS natively on a Raspberry Pi. macOS is installed on its own drive, so your Raspberry Pi OS stays untouched and going back to the old system is as simple as unplugging that drive. The test results in the README cover macOS 27.2.1 (26B131), complete with Metal graphics, two displays, Wi-Fi, Bluetooth and even GPIO.

## Who is it for?

- Raspberry Pi hobbyists who want to try the macOS desktop on a small board
- Electronics makers who want GPIO, I²C and SPI from macOS
- Developers interested in porting the Apple kernel and drivers to other hardware

## Key features

- **Native, not a VM.** macOS runs directly on the Pi hardware from its own drive.
- **Metal graphics.** A desktop with VideoCore VII GPU acceleration, up to 120 fps on high-refresh displays according to the project. Compatibility with Metal apps still varies.
- **Two displays.** The example in the README: 4K at 60 Hz and 1440p at 144 Hz at the same time, plus hot-plug.
- **Full networking.** Wi-Fi with WPA2 and WPA3, Bluetooth, Gigabit Ethernet and SSH.
- **40-pin GPIO.** Input, output, pull resistors and interrupts already work. UART0, I²C1 and SPI0 are available, and the rest is still in progress.
- **Boot from anywhere.** USB SSD, NVMe (over 500 MB/s through a PCIe HAT on the Pi 5) or microSD.
- **Automatic cooling.** The CPU runs at 1.5 to 2.4 GHz depending on load, the fan follows the Raspberry Pi settings, and temperatures show up in Stats.

## Specs and compatibility

| Item | Details |
| --- | --- |
| Raspberry Pi 5 | Tested with 8 GB of RAM, booting from a USB SSD or microSD |
| Compute Module 5 | On the CM5 IO Board, 4 GB of RAM, booting from NVMe or a USB SSD |
| Raspberry Pi 500+ | 16 GB of RAM, booting from the internal NVMe, an SD card in a USB reader or a USB SSD |
| Drive | At least 32 GB, everything on it will be erased |
| Computer for setup | A Mac with Apple silicon |
| macOS version tested | macOS 27.2.1 (26B131) |
| Not supported yet | Apple Pay, FairPlay, Secure Enclave, Neural Engine |

> Feature status comes from the table in the README. The project marks some features (camera, Wi-Fi, booting the CM5 from USB) as demonstrated on earlier builds. HDMI audio, Safari and Metal apps are still partial.

## Free or paid?

Pectin is free and open-source. The original code is under the MIT license, while third-party components have their own terms. The installer downloads macOS from Apple's servers. The real cost is the hardware: a supported Raspberry Pi board, a drive of at least 32 GB, and an Apple silicon Mac to prepare it.

## How to install

1. **Get the hardware ready** A supported board, an Apple silicon Mac, and a USB drive, NVMe SSD or SD card of at least 32 GB that you can erase.

2. **Read the installer guide** The guide is in tools/prepare/README.md in the repo. Preparation erases everything on the drive.

3. **Write the drive from your Mac** The installer downloads macOS from Apple, verifies it, then writes the drive.

   ```sh
   ./pectin-prepare
   ```

4. **Plug it in and power on** Connect the drive to the Pi and turn it on. The first startup can take around 15 minutes.

## Pros and cons

### Pros {.plus}

- Native on the hardware, not emulation or a VM
- Easy to undo: unplug the drive and the Pi goes back to its old system
- A fairly broad feature set already: Metal, two displays, Wi-Fi, Bluetooth, NVMe, GPIO
- A one-command installer with simple defaults
- Original code is MIT-licensed and developed together with Project Malum

### Cons {.minus}

- Still experimental, with no official release mentioned in the README
- You must have an Apple silicon Mac to prepare the drive
- HDMI audio, Safari and Metal apps are still partial, and large windows can stutter
- Bluetooth sometimes needs a few tries to turn on
- Features that need the Secure Enclave and Neural Engine do not work

## Security notes

- Preparation erases everything on the target drive. Make sure you pick the right one.
- Security features that depend on the Secure Enclave are not available, so do not store sensitive data assuming the protection of a real Mac.
- This project is independent and not affiliated with Apple. Check the macOS license terms yourself before using it.
- Read the installer script before running it, as with any experimental project.

## Alternatives

- **[Project Malum](https://github.com/Cam396/ProjectMalum)** A sister project with the same goal. According to the README, Malum gives you more options to tune, while Pectin picks the defaults for you.
- **Raspberry Pi OS** The official system for the Raspberry Pi, far more stable for daily use.
- **An Apple silicon Mac** If what you need is complete, stable macOS, a real Mac is still the safe choice.

## Bottom line

Pectin is one of the most interesting Raspberry Pi projects around: macOS with Metal graphics, two displays and GPIO on a board the size of your palm. Because it is still experimental and needs an Apple silicon Mac for setup, it suits tinkering and experiments, not daily work. If you have a spare drive, trying it is fairly safe because your old system is not touched.

## FAQ

### Does Pectin use a virtual machine?

No. macOS runs directly on the Raspberry Pi hardware from its own drive.

### Can I prepare it from Windows or Linux?

According to the README, you need an Apple silicon Mac to run the installer.

### If I do not like it, how do I go back to Raspberry Pi OS?

Unplug the macOS drive. Because macOS has its own drive, the old system stays intact.

### How is it different from Project Malum?

They share the same goal and some code. Malum gives you more settings, while Pectin is simpler with defaults already chosen. You can try both on separate drives.

### What does not work yet?

Apple Pay, FairPlay-protected media, other features that need the Secure Enclave, and the Neural Engine.
