---
title: "NetLab (mikrotiklab.net)"
description: "A 3D MikroTik network simulator in the browser, with a simulated WinBox for practicing router configuration."
date: "2026-12-29T02:39:06Z"
slug: "mikrotiklab"
categories: ["Dev Tools"]
tags: ["Browser-based", "Network simulation", "Learning MikroTik", "Has a donation link"]
difficulty: "Intermediate"
lede: "NetLab is a web app that lets you build a network topology on a 3D canvas, run cables between devices, then configure routers through a simulated WinBox, all inside the browser. The page mentions a device catalog (Ethernet, Fiber, Wi-Fi), ready-made WinBox practice scenarios, saved projects with version history and version comparison, and a step-by-step learning path from MTCNA (DHCP and NAT) and MTCRE (routing between offices) to Packet Flow. Because it runs in the browser and is described as a 'local simulation in the browser', there is no hardware or installation to prepare. Unfortunately, the page says very little about pricing, accounts, and technical details, so some of the claims below still need checking on the site itself."
verdict:
  suitable_if: ["You are learning MikroTik and want to practice WinBox without the risk of breaking a real router", "You need a place to test a network topology before deploying it in the field", "You do not want to install apps or set up your own virtual lab"]
  skip_if: ["You need a general network simulator for vendors other than MikroTik, since the page only covers MikroTik", "You want a tool that is clearly free with no account, since the page does not explain its pricing or account limits", "You need enterprise features such as physical lab integration or automation, which the source does not mention"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "mikrotiklab.net"
  url: "https://mikrotiklab.net"
  homepage: ""
  readme_url: "https://mikrotiklab.net"
  source: "web"
  host: "mikrotiklab.net"
  meta_available: false
  language: ""
  license: ""
  topics: []
  checked_at: "2026-12-29T02:38:41Z"
facts:
  - {label: "Product name", value: "NetLab (the mikrotiklab.net site)"}
  - {label: "Page title", value: "Simulator MikroTik 3D dan Latihan WinBox | NetLab"}
  - {label: "Device categories in the catalog", value: "Ethernet, Fiber, Wi-Fi"}
  - {label: "Device name limit", value: "Up to 28 characters for names in the topology"}
  - {label: "Main menu", value: "Network lab, MikroTik 3D, Donate, My projects, Account"}
  - {label: "Quick access", value: "Home lab, WinBox practice, My projects"}
  - {label: "Project features", value: "Version history and an option to compare saved versions"}
media:
  - {kind: "image", url: "https://mikrotiklab.net/media/netlab-social.png", alt: "Simulator MikroTik 3D dan Latihan WinBox | NetLab"}
model: "deepseek-v4-pro"
---

NetLab is a web app that lets you build a network topology on a 3D canvas, run cables between devices, then configure routers through a simulated WinBox, all inside the browser. The page mentions a device catalog (Ethernet, Fiber, Wi-Fi), ready-made WinBox practice scenarios, saved projects with version history and version comparison, and a step-by-step learning path from MTCNA (DHCP and NAT) and MTCRE (routing between offices) to Packet Flow. Because it runs in the browser and is described as a 'local simulation in the browser', there is no hardware or installation to prepare. Unfortunately, the page says very little about pricing, accounts, and technical details, so some of the claims below still need checking on the site itself.

## Who is it for?

- Beginners who want to get into MikroTik through the MTCNA path
- Network technicians or admins who want to test a topology design first
- Students who need a network lab without physical devices
- Instructors looking for ready-made WinBox practice scenarios

## Key features

- **3D topology canvas** Build a network topology, run cables, and see the devices in 3D in the browser.
- **Simulated WinBox** Configure routers through a WinBox-like interface, complete with a choice of practice scenarios.
- **Device catalog** Pick devices from the catalog to add to the canvas; the categories mentioned are Ethernet, Fiber, and Wi-Fi.
- **WinBox practice** Ready-made configuration scenarios to practice with, not just an empty canvas.
- **Home lab** Quick access to home network exercises as a simple starting point.
- **My projects** Save your work, open examples, and view a project's version history.
- **Compare versions** There is an option to compare one saved version with another ('From' and 'Compare with').
- **Step-by-step learning path** The page mentions a path through MTCNA (DHCP and NAT), MTCRE (routes between offices), then Packet Flow to inspect how packets travel.
- **Connection tests** The page says you can test connections right in the browser once the topology and configuration are done.
- **Rename devices** Change a device's display name in the topology, up to 28 characters; its login name and configuration stay the same.

## Specs and compatibility

| Item | Details |
| --- | --- |
| Platform | Web app that runs in the browser (the page says 'local simulation in the browser') |
| Installation | None needed, just open the site |
| Hardware | Not mentioned on the page |
| Dependencies | Not mentioned; it does not seem to need a real MikroTik router or VM |
| Account | There are 'Account' and 'My projects' menus, but the page does not explain whether an account is required |

> The page does not list browser, RAM, GPU, or OS requirements. Everything above is based only on wording on the page, not on official specifications.

## Free or paid?

The page does not list prices or paid plans. All it shows is a 'Donate' link and an 'Account' menu. So it is not clear yet whether every feature (such as project storage and version history) is free without limits or needs an account or donation.

## How to install

1. **Open the site** Visit mikrotiklab.net in a browser; no download or installation is mentioned.

2. **Wait for the simulator to load** The page shows the status 'Preparing NetLab…' before the canvas is ready to use.

3. **Start with an exercise or an empty canvas** Choose 'Start practice', 'Home lab', or 'WinBox practice' for ready-made scenarios; to start from scratch, open the catalog and pick your first device.

4. **Build the topology** Add Ethernet/Fiber/Wi-Fi devices to the canvas, run cables, then rename devices if needed (up to 28 characters).

5. **Configure through the simulated WinBox** Open the simulated WinBox to set up a router, for example DHCP and NAT for MTCNA practice, then test the connection.

6. **Save the project** Use the 'My projects' menu to save, open examples, and compare saved versions.

## Pros and cons

### Pros {.plus}

- No installation and no physical devices, just a browser
- Combines a 3D topology, cabling, and a simulated WinBox in one flow
- Ready-made practice scenarios plus an MTCNA/MTCRE/Packet Flow learning path
- Saves projects with version history and version comparison
- Good for trying out a network design before deploying it for real

### Cons {.minus}

- Very few technical details on the page: nothing about supported browsers, device limits, or which MikroTik features are covered
- Pricing and account rules are not explained
- MikroTik only, not a multi-vendor simulator
- The page says nothing about how accurate the simulation is (such as whether it supports particular RouterOS features)
- No mention of an offline mode or local storage

## Security notes

- The page mentions a 'local simulation in the browser' but does not explain whether configurations and projects are stored on your device or on a server.
- There are 'Account' and 'My projects' menus, so some data may be stored on the service's side; the page does not discuss privacy or data storage policies.
- Because this is a simulation, the configurations you make do not touch a real router; still, do not paste production credentials into practice scenarios.
- The page has no information about a license, source code, or security audits.

## Alternatives

- **GNS3** A general network simulator that can run device images, not just MikroTik; not mentioned on the page.
- **Cisco Packet Tracer** A network training tool focused on Cisco; not mentioned on the page.
- **MikroTik CHR + the real WinBox** Runs a virtual version of RouterOS that you access with the real WinBox; closer to production, but you have to set it up yourself. Not mentioned on the page.

## Bottom line

NetLab is interesting because it combines three things that are usually separate: building a topology, running cables, and configuring routers through WinBox, all in the browser with nothing to install. For anyone learning MikroTik through the MTCNA/MTCRE path or wanting to test a network design first, the practice flow and the save/compare project features sound handy. The downside is that the page gives almost no technical details or pricing information, so treat this review as a first impression and check the site itself to confirm what it covers and what it costs.

## FAQ

### Does NetLab need to be installed?

No. The page describes it as a simulation in the browser, so you just open the site. No installation steps are mentioned.

### Do I need an account?

The page shows 'Account' and 'My projects' menus but does not explain whether an account is required to use the simulator or only to save projects.

### Is it free?

The page does not list prices. There is only a 'Donate' link, so it is not clear whether it is completely free or has paid features.

### Which devices can I add?

The catalog mentions the categories Ethernet, Fiber, and Wi-Fi. The page does not show a list of specific models.

### Can I use it to practice for MTCNA and MTCRE?

The page mentions a learning path through MTCNA (DHCP and NAT), MTCRE (routes between offices), and Packet Flow, so yes, that is the material it is aimed at.

### Can I use it for vendors other than MikroTik?

The page only covers MikroTik and WinBox, so there is no sign of support for other vendors.
