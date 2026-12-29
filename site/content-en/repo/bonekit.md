---
title: "Bonekit"
description: "Animated vector characters (SVG + joint file) that turn straight into a ready-to-play scene in Godot 4 and a player for web pages."
date: "2026-12-29T04:27:01Z"
slug: "bonekit"
categories: ["Dev Tools"]
tags: ["Open source", "Godot 4", "Skeletal animation", "Alpha stage"]
difficulty: "Intermediate"
lede: "Bonekit is an open source tool (Rust) for making moving characters, mascots, and UI components from SVG images. You draw one character as SVG, mark its joints in one text file, then one build command turns it into one character file that in Godot 4 is treated as a ready-to-use scene: bones, animations, attacks, and a controller script. Basic movements such as idle, walk, run, jump, attack, hurt, fall and get up are already available for two-legged, four-legged, and custom skeletons. There is a separate desktop editor that can play all movements without Godot, plus a path for AI agents (via MCP or the `bonekit guide`/`check`/`look` commands). This project is still in early alpha: the README mentions alpha builds (e.g. v0.1.0-alpha.14), and the repo metadata notes there is no official release yet. Windows and Mac Intel builds are said to still be alpha and not heavily tested."
verdict:
  suitable_if: ["You're making a 2D game in Godot 4 and want vector characters that can be animated right away without manual rigging", "You have SVG images from Inkscape/Figma and want to use them as moving characters", "You're comfortable using a terminal and text files (TOML) to set up joints and poses", "You want an AI agent on your own computer to be able to draw and animate characters via MCP"]
  skip_if: ["You need a tool that's already stable and tested on many devices — the README itself calls this alpha and says it has only been tested on one Android phone", "You don't use Godot 4.7+ and don't want to set up a Rust toolchain to build from source", "You want to edit bones, waves, and effects entirely through a GUI — the README says those are still written in data files", "You're looking for a general animation tool for other engines — the only official runtimes provided are Godot and the web player"]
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
  - {label: "Repo", value: "mangerik/bonekit, main language Rust"}
  - {label: "Code license", value: "Apache-2.0 or MIT (user's choice); GitHub metadata lists Apache-2.0"}
  - {label: "Stats", value: "23 stars, 2 forks"}
  - {label: "Activity", value: "Created Dec 25, 2026, last push Dec 29, 2026"}
  - {label: "Release status", value: "Metadata says there is no official release yet; the README points to alpha builds such as v0.1.0-alpha.14"}
  - {label: "Homepage", value: "https://bonekit.com"}
  - {label: "Topics", value: "2d-animation, ai-agents, animation, godot, godot-addon, mascot, mcp-server, rust, skeletal-animation, svg-animation, ui-components, webgl"}
  - {label: "Ready-made components", value: "The `components/` folder contains switches, sliders, loaders, icons, and buttons for web pages that can be copied with `bonekit new --from`"}
  - {label: "Contact", value: "@bonekithq on X, erik@bonekit.com"}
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

Bonekit is an open source tool (Rust) for making moving characters, mascots, and UI components from SVG images. You draw one character as SVG, mark its joints in one text file, then one build command turns it into one character file that in Godot 4 is treated as a ready-to-use scene: bones, animations, attacks, and a controller script. Basic movements such as idle, walk, run, jump, attack, hurt, fall and get up are already available for two-legged, four-legged, and custom skeletons. There is a separate desktop editor that can play all movements without Godot, plus a path for AI agents (via MCP or the `bonekit guide`/`check`/`look` commands). This project is still in early alpha: the README mentions alpha builds (e.g. v0.1.0-alpha.14), and the repo metadata notes there is no official release yet. Windows and Mac Intel builds are said to still be alpha and not heavily tested.

## Who is it for?

- 2D game developers in Godot 4 who want characters/mascots moving quickly
- Web makers who need animated characters or UI components from SVG
- AI agent users (Claude Code, opencode, or other agents that can run commands) who want an automatic drawing-to-animation flow
- People who prefer a text-file and CLI flow over heavy GUI tools

## Key features

- **True vector** SVG images are turned into a polygon mesh with automatic outlines, claimed to stay sharp at any size.
- **Ready-made movements** Idle, walk, run, brake, jump, attack, hurt, fall, and get up work right away for two-legged, four-legged, and custom skeletons.
- **Feet don't slide** Steps follow the distance traveled, so feet don't slip on the ground (project claim).
- **Combat system** Attacks while standing, running, and in the air, attack chains, block, stun, with hit areas that turn themselves on.
- **Swinging parts** Hair, tails, and cloth follow the body on their own.
- **Living face** Blinking, eye glances, eyebrows, and mouth.
- **Script control** The README mentions 16 functions and 13 signals for controlling the character from GDScript, for example `move()`, `jump()`, `attack()`, and the `hit` signal.
- **Its own editor** A separate program (also Rust) that plays all movements without Godot, can draw on a blank canvas or inside a character, and sets joints, poses, keys, and timing by dragging.
- **Chat with an AI agent** In the editor you write the changes you want, then the AI agent on your computer does the work; every change is shown and can be undone.
- **Watch and quick preview** `bonekit watch` rebuilds every time a file is saved, and Godot shows the new character on its own.
- **Render without Godot** `bonekit look` draws all movements in one sheet or one clip per moment; the README claims the process takes under half a second.
- **Learn movements from film** `bonekit look jump.mp4` cuts the film into moments with their timestamps so an agent can imitate them.
- **Clear error messages** Every error names the file, line, and what should be correct, plus hints; the last good result is kept.

## Specs and compatibility

| Item | Details |
| --- | --- |
| Supported OS | macOS (Apple silicon; Intel still alpha), Windows x64 (alpha), Linux x64 (.deb for Ubuntu/Debian, or .tar.gz) |
| Main dependency | Godot 4.7 or newer to use the build output in a game |
| Build from source | Rust 1.89+ for the `bonekit` CLI, Rust 1.95 for the editor; test scripts need a Unix shell and Godot (default looked for at /opt/homebrew/bin/godot) |
| Web output | `bonekit-web-player.zip` (available since v0.1.0-alpha.8) contains a ready-to-use player and an example page |
| Language & license | Rust; code under Apache-2.0 or MIT (your choice), example characters are under a separate license |

> The README doesn't mention RAM, CPU, or file size requirements. It only mentions the Godot version, the Rust version for building, and the OS list. The repo metadata notes there is no official release yet, even though the README points to a releases page with alpha builds.

## Free or paid?

The program, editor, Godot addon, and web player are free and open source, with no account. There is an optional service called Bonekit AI (chat in the editor for people who don't have their own AI agent) that is paid with credits and requires an account; the README states that no Bonekit features have been moved behind a paywall, and prices aren't listed in the README (only a link to bonekit.com/pricing). If you already have an agent like Claude Code or Codex, the editor chat can use that without a Bonekit account.

## How to install

1. **Get the program and Godot addon** Download the file for your computer and `bonekit-godot-addon.zip` from the releases page. Alternatively use the GitHub CLI (example for Mac Apple silicon).

   ```sh
   gh release download v0.1.0-alpha.14 --repo mangerik/bonekit --pattern "bonekit-macos-arm64*" --pattern "*addon.zip"
   ```

2. **Unpack and add to PATH** It contains one program, `bonekit`, plus the license. Unpack into a `bin` folder, then add it to the terminal session PATH. In Windows PowerShell: `Expand-Archive bonekit-windows-x64.zip bin` then `$env:Path = "$PWD\bin;$env:Path"`.

   ```sh
   mkdir bin && tar -xzf bonekit-macos-arm64.tar.gz -C bin && export PATH="$PWD/bin:$PATH" && bonekit --version
   ```

3. **Build the example and run the demo** Clone the repo, build the example character Kirana into the Godot folder, import, then run the demo. Arrows to walk, Shift to run, space to jump, X to attack, Tab to switch characters.

   ```sh
   git clone https://github.com/mangerik/bonekit.git && cd bonekit && bonekit build characters/kirana -o godot/characters && godot --headless --path godot --import && godot --path godot
   ```

4. **Install the addon in your Godot project** Unpack the addon into the project folder so that `mygame/addons/bonekit/` exists. Then enable the plugin in Project Settings > Plugins > Bonekit, or create a new `project.godot` that already has it enabled.

   ```sh
   mkdir -p mygame && unzip bonekit-godot-addon.zip -d mygame
   ```

5. **Create your own character and build it into the project** `bonekit new hero` creates `hero/drawing.svg` and `hero/character.toml`; `bonekit build` produces `mygame/characters/hero.bonekit`.

   ```sh
   bonekit new hero && bonekit build hero -o mygame/characters
   ```

6. **See the result and turn on watch** Run import then preview. For automatic builds on every save, run `bonekit watch` in another terminal. To see all movements without pressing buttons, add `-- --show`.

   ```sh
   godot --headless --path mygame --import && godot --path mygame res://addons/bonekit/preview.tscn
   ```

7. **Optional: connect an AI agent via MCP** Agents that support the Model Context Protocol can use five tools (`guide`, `new`, `check`, `look`, `build`). Example for Claude Code; opencode uses `opencode mcp add bonekit -- bonekit mcp`.

   ```sh
   claude mcp add bonekit -- bonekit mcp
   ```

## Pros and cons

### Pros {.plus}

- Simple flow: one SVG + one joint text file, then one build command makes a ready-to-play Godot scene
- Basic movements (walk, run, jump, attack, hurt, fall, get up) are already available, including for four-legged bodies
- Free and open source for the program, editor, addon, and web player; no account
- Can be used without Godot to see results: `bonekit look` renders movement sheets, and the editor plays animations on its own
- AI-agent friendly: there's `bonekit guide`, `check`, `look`, an MCP server, and an `AGENTS.md` file in the new character folder
- Error messages name the file, line, and the correct fix, plus extra hints
- There's a web path (ready-to-use player) besides Godot

### Cons {.minus}

- Alpha stage: the README says Windows and Mac Intel builds are still alpha, and the Windows installer isn't signed yet
- Device testing is very limited — the README says it has only been tested on one fast Android phone; slow phones and iPhone haven't been tried
- Requires Godot 4.7 or newer, a version not many people may be using yet
- Adding bones, new parts, waves, and effects still has to go through data files, not the editor
- Building from source needs Rust 1.89+ (and 1.95 for the editor), plus test scripts that need a Unix shell
- Bonekit AI is paid and its server isn't open source (only the `crates/ai` client and its protocol are open)
- Repo metadata shows there is no official release yet and repo activity is still very new (23 stars, 2 forks)

## Security notes

- The Windows installer isn't signed; Windows may show a "Windows protected your PC" warning — the README suggests More info then Run anyway
- The macOS program is signed, but when first run from a browser macOS contacts Apple, so it needs internet once
- A `SHA256SUMS` file is available on the releases page to check download checksums
- Bonekit AI sends your words, images, film moment clips, and character files through their server to AI model providers; the README states it doesn't store that data and points to the privacy text at bonekit.com
- According to the README, the MCP tools (`guide`, `new`, `check`, `look`, `build`) only work in that folder, don't use the network, and don't run other programs
- The README asks that security vulnerabilities be reported privately via SECURITY.md, not through public issues
- License note: H.264/H.265, used to read films, is said to be patented in some countries; the README states this isn't legal advice

## Alternatives

- **Rive** Mentioned in the README only as a note that Bonekit is independent and not affiliated with Rive; no feature comparison is discussed in the source.

## Bottom line

Bonekit offers a neat idea: draw one character as SVG, mark its joints in a text file, and one build command produces a Godot 4 scene that already has bones, basic animations, an attack system, and a controller script — plus a player for web pages. What's interesting is that the whole flow is AI-agent friendly (guide, check, look, MCP) and can still be used by humans via CLI or editor. But honestly, this is a very young project: alpha, no official release according to the metadata, minimal device testing, and some things still have to be edited in data files. Worth trying if you're a Godot 4 developer who doesn't mind an experimental tool and likes a text-file flow; less suitable if you need a production tool that's already been tested or don't want to set up Godot 4.7 and a Rust toolchain.

## FAQ

### Is Bonekit free?

Yes. The program, editor, Godot addon, and web player are free and open source (Apache-2.0 or MIT, your choice), with no account. There is an optional Bonekit AI service that is paid with credits and requires an account, but the README states that no features have been moved behind a paywall.

### Do I have to have Godot?

To use characters in a Godot game, yes — you need Godot 4.7 or newer. But the editor and `bonekit look` can play and render movements without Godot, and there's a separate player for web pages.

### Does it need an API key or AI account?

No. The AI agent features work with an agent you already have on your computer (for example Claude Code or opencode) via MCP or regular commands. An account is only needed if you choose the paid Bonekit AI service.

### Can it be used for the web?

Yes. The releases page provides `bonekit-web-player.zip` (since v0.1.0-alpha.8) containing a ready-to-use player and an example page; how to put the image into a page is in docs/guide.md.

### Is it stable for production?

That can't be confirmed from the source. The README says Windows and Mac Intel builds are still alpha, testing has only been on one fast Android phone, and the repo metadata notes there is no official release yet. Treat this as an experimental tool.

### Are the example characters free to use?

Oren, Kirana, Gupala, Jalak, and Naga are free to use under CC BY 4.0 with the credit "Bonekit example characters by mangerik". Raka is not — it's a character from the game Lelembut, all rights reserved, and may only be built and studied inside the repo. Characters you make yourself remain yours.
