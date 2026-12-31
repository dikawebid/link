---
title: "character-3d"
description: "Collection of 500+ Indonesian-themed 3D assets (characters, ghosts, vehicles, buildings) in GLB format, ready to use in games or 3D scenes."
date: "2026-12-31T00:50:47Z"
slug: "character-3d"
categories: ["Media"]
tags: ["3D Assets", "GLB", "Free with credit", "three.js"]
difficulty: "Intermediate"
lede: "character-3d is a repo collecting distinctive Indonesian 3D assets made by chalidade. It includes characters of residents, ghosts, animals, vehicles like becak and angkot, buildings like warung and ruko, up to furniture and small props. All models are in GLB format, and according to the README the characters already have skeletons, animations, and facial expressions. The repo provides a demo page in the browser to try the assets, a Node.js-based downloader script so you don't need to clone the roughly 2 GB repo, and three.js control code for playing animations and riding vehicles. For other engines like Unity, Godot, Unreal, or Blender, the GLB files can be opened like regular models, but the control code is only available for three.js. The license is free including for commercial works, with the condition that you write credit."
verdict:
  suitable_if: ["You need Indonesian-themed 3D assets for a game or animation and don't want to make everything from scratch", "You use three.js and want ready-made controls for character and vehicle animation", "You need GLB models that can be opened directly in Blender, Unity, Godot, or Unreal"]
  skip_if: ["You need assets with a style or setting outside the Indonesian theme", "You can't write credit in your final work", "You want to resell the 3D assets as your own product", "You need a stability guarantee from a mature project — this repo is still very new and has no official release"]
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
  - {label: "Official release", value: "None yet"}
  - {label: "License on GitHub", value: "Other"}
  - {label: "Demo page", value: "https://chalidade.github.io/character-3d/"}
  - {label: "Launch video", value: "42 seconds with sound, available on the demo page"}
  - {label: "AI guide", value: "AGENTS.md and katalog.json in the repo"}
  - {label: "Documentation", value: "docs/pakai.md (tutorial), docs/teknis.md (technical notes), docs/aset.md (explanation of each asset), tools/character/README.md (how to make your own models)"}
model: "deepseek-v4-pro"
---

character-3d is a repo collecting distinctive Indonesian 3D assets made by chalidade. It includes characters of residents, ghosts, animals, vehicles like becak and angkot, buildings like warung and ruko, up to furniture and small props. All models are in GLB format, and according to the README the characters already have skeletons, animations, and facial expressions. The repo provides a demo page in the browser to try the assets, a Node.js-based downloader script so you don't need to clone the roughly 2 GB repo, and three.js control code for playing animations and riding vehicles. For other engines like Unity, Godot, Unreal, or Blender, the GLB files can be opened like regular models, but the control code is only available for three.js. The license is free including for commercial works, with the condition that you write credit.

## Who is it for?

- Indie game developers making Indonesian-themed games
- 3D animation creators or Blender content creators who need models quickly
- three.js users who want characters and vehicles ready for animation
- AI coding assistant users (Claude Code, Cursor, Copilot) who want to automatically fetch assets

## Key features

- **500+ GLB assets** According to the README, the collection consists of 84 characters, 11 wardrobes, 32 ghosts, 39 animals, 45 vehicles, 109 buildings, 43 stalls and signs, 27 furniture items, 54 props, and 62 small items.
- **Rigged and animated characters** The README states characters already have skeletons, animations, and facial expressions. The three.js control code provides wave(), jump(), dance(), sit(), talk(), and express().
- **Vehicle controls** The Vehicle class in three.js supports passengers getting into vehicles via ride(), parked status, and speed in meters per second.
- **Per-asset downloader** The ambil.mjs script can search for assets with --cari and download multiple ids at once to a destination folder, without cloning the repo.
- **AI-specific guide** There is AGENTS.md and katalog.json so AI coding assistants can search, download, and install assets on request.
- **Browser demo** A demo page on GitHub Pages to search, try, and inspect models before downloading.

## Specs and compatibility

| Item | Details |
| --- | --- |
| Asset format | GLB |
| Repo language | Python (according to GitHub metadata); downloader script and demo use Node.js |
| Asset download dependency | Node.js 18 or newer |
| Control code dependency | three.js (npm install three) |
| Repo size | About 2 GB if fully cloned (README recommends not cloning) |
| Supported engines | GLB can be opened in Unity, Godot, Unreal, Blender; control code is only for three.js |
| License | Other (according to GitHub metadata); README says free for commercial use with credit |

> The README does not mention GPU, RAM, or minimum Blender/engine version requirements. The asset counts come from cards in the README and were not independently verified.

## Free or paid?

Free, including for commercial works. The condition is to write the credit 'Aset 3D oleh chalidade, https://github.com/chalidade/character-3d' in a visible place. The assets may not be resold and may not be claimed as your own. Full details are in LICENSE.md, third-party materials in CREDITS.md.

## How to install

1. **Get the downloader script** Run from your project folder. This is just one small file, so the 2 GB repo does not need to be cloned.

   ```sh
   curl -O https://raw.githubusercontent.com/chalidade/character-3d/main/tools/ambil.mjs
   ```

2. **Search for assets** The first word on each line of search results is the asset id that can be used in the next step.

   ```sh
   node ambil.mjs --cari motor
   ```

3. **Download assets** Multiple ids are allowed at once. The model, control code, and license go into the destination folder.

   ```sh
   node ambil.mjs pemuda motor-matic warung-bu-tini --ke public/aset-3d
   ```

4. **Use in three.js** Install three.js, move the src folder into your project code, then import Character and Vehicle. A full example is in the README.

   ```sh
   npm install three
   ```

5. **Run the demo on your own computer (optional)** To view the demo catalog locally. After adding assets in demo/katalog.js, the README mentions the steps node tools/gambar.mjs <id>, node tools/katalog-json.mjs, node tools/kartu.mjs, then npm test.

   ```sh
   npm install && npm run dev
   ```

## Pros and cons

### Pros {.plus}

- Indonesian theme that is rare in other 3D asset collections: warung, angkot, becak, pocong, kuntilanak, komodo
- Standard GLB format, so it can be used in many engines without conversion
- Per-asset downloader avoids cloning the 2 GB repo
- Ready-to-use three.js control code for character animation and riding vehicles
- Free for commercial works, only need credit
- There is an AGENTS.md guide and katalog.json for workflows with AI coding assistants

### Cons {.minus}

- Repo is still very new: created at the end of December 2026, 1 star, 0 forks, no official release yet
- Control code is only for three.js; Unity, Godot, or Unreal users have to set up animations themselves
- License is marked 'Other' on GitHub, so you need to read LICENSE.md and CREDITS.md before serious use
- Repo is about 2 GB if fully cloned
- README does not mention model quality, polygon counts, or engine version compatibility in detail

## Security notes

- ambil.mjs script is run directly from raw.githubusercontent.com; it's best to open and read its contents before executing
- License prohibits reselling assets and claiming ownership; make sure credit is written in the final work
- There are third-party materials listed in CREDITS.md; check their licenses if you need legal certainty
- The project has no official release and very few contributions, so there is no guarantee of long-term maintenance

## Bottom line

character-3d is an Indonesian-themed 3D asset pack that is practical for quick prototypes or indie game projects: the format is standard GLB, there is a per-asset downloader, and three.js control code for animation and vehicles. Keep in mind, this repo is still very new and has no official release, so treat it as a useful but not yet widely tested collection. Read LICENSE.md and CREDITS.md, and don't forget to write credit if you use it.

## FAQ

### Can the assets be used for commercial games?

Yes. The README states it is free including for commercial works, with the condition that you write the credit 'Aset 3D oleh chalidade, https://github.com/chalidade/character-3d' in a visible place. The assets may not be resold or claimed as your own.

### Do I have to clone the repo?

No. The README recommends using the ambil.mjs script because the full repo is about 2 GB. The script needs Node.js 18 or newer.

### Can it be used in Unity, Godot, or Unreal?

According to the README, GLB files can be opened like regular models and the skeleton, animations, expressions, and textures come along. The control code is only available for three.js.

### Does it need an API key or subscription?

No. No API key or cost is mentioned; the README only provides an optional donation link.

### How many assets are there exactly?

The README says '500+ assets' with a breakdown of 84 characters, 11 wardrobes, 32 ghosts, 39 animals, 45 vehicles, 109 buildings, 43 stalls and signs, 27 furniture items, 54 props, and 62 small items.
