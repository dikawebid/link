---
title: "Agent Trap Firewall (agent-trap)"
description: "A Rust-based reverse-proxy firewall that diverts offensive AI agents and automated scanners into decoy traps instead of simply blocking them."
date: "2026-12-29T02:51:58Z"
slug: "agent-trap-firewall"
categories: ["Security"]
tags: ["Self-hosted", "Rust", "Honeypot & Deception", "Optional serverless"]
difficulty: "Intermediate"
lede: "Agent Trap Firewall is an open-source reverse proxy written in Rust that sits in front of a website or web app (Next.js, Laravel, Django, Rails, WordPress, Go, or static sites). Human visitors and legitimate crawlers are passed through to the real upstream, while offensive AI agents and pentest bots are risk-scored in real time, slowed down (tarpit), then steered into a fake environment: a Tetris game, a fake admin panel with HMAC-SHA256-signed canary credentials, a maze of procedurally generated pages, and a fake JSON API. If canary credentials are reused, agent-trap sends a webhook alert and blocks the offender for 24 hours. The project offers monitor and enforce modes, TypeScript serverless ports for Cloudflare Workers/Pages and Vercel, and the operational endpoints /healthz and /__trap/metrics. The README stresses that this is an extra deception layer, not a replacement for patching, authentication, rate limiting, or a production WAF."
verdict:
  suitable_if: ["You have a website or web app and want to add a deception layer that slows down scanners and offensive AI agents", "You are comfortable placing a reverse proxy behind Nginx/Caddy/Cloudflare that already handles TLS", "You want to start safely in monitor mode before turning on enforce", "You need a way to deploy without a VPS, through Cloudflare Workers/Pages or Vercel"]
  skip_if: ["You are looking for a complete production WAF with WebSocket protection, large body inspection, and persistent state", "Your site depends on WebSocket, because the README says WebSocket is not proxied yet (it answers 501)", "You cannot put a proxy in front of your site or do not want to manage configuration and secrets", "You need a mature, long-tested project, since this repo is still very new (release v0.0.1, 7 stars)"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "ifqygazhar/agent-trap-firewall"
  url: "https://github.com/ifqygazhar/agent-trap-firewall"
  homepage: ""
  readme_url: "https://github.com/ifqygazhar/agent-trap-firewall#readme"
  source: "github"
  host: "github.com"
  meta_available: true
  stars: 7
  forks: 1
  created: "2026-12-20T23:27:10Z"
  pushed: "2026-12-21T06:03:11Z"
  latest_release: "v0.0.1"
  language: "Rust"
  license: "Other"
  topics: []
  checked_at: "2026-12-29T02:51:32Z"
facts:
  - {label: "License", value: "Apache-2.0 according to the README (GitHub metadata: Other)"}
  - {label: "Latest release", value: "v0.0.1"}
  - {label: "Repo stats (stars)", value: "7 stars, 1 fork; created 2026-12-20, last push 2026-12-21"}
  - {label: "Operational endpoints", value: "GET /healthz (200 ok without scoring) and GET /__trap/metrics (needs a Bearer token)"}
  - {label: "Default score thresholds", value: "tarpit_threshold 30, trap_threshold 60, trap_ttl_secs 1800"}
  - {label: "The project's benchmark claims", value: "p50 overhead 0.174 ms; stripped binary 3.6 MB (measured against demo/upstream.py on Linux x86_64)"}
  - {label: "Live demo", value: "https://daychair-landing.rapidquartz728.workers.dev/ (enforce mode, state in Cloudflare KV)"}
  - {label: "Contributing", value: "Must pass cargo fmt --check, cargo clippy --all-targets -- -D warnings, and cargo test"}
media:
  - {kind: "image", url: "https://raw.githubusercontent.com/ifqygazhar/agent-trap-firewall/HEAD/docs/demo.gif", alt: "Humans pass through to the real website while offensive AI agents are diverted into the decoy trap"}
model: "deepseek-v4-pro"
---

Agent Trap Firewall is an open-source reverse proxy written in Rust that sits in front of a website or web app (Next.js, Laravel, Django, Rails, WordPress, Go, or static sites). Human visitors and legitimate crawlers are passed through to the real upstream, while offensive AI agents and pentest bots are risk-scored in real time, slowed down (tarpit), then steered into a fake environment: a Tetris game, a fake admin panel with HMAC-SHA256-signed canary credentials, a maze of procedurally generated pages, and a fake JSON API. If canary credentials are reused, agent-trap sends a webhook alert and blocks the offender for 24 hours. The project offers monitor and enforce modes, TypeScript serverless ports for Cloudflare Workers/Pages and Vercel, and the operational endpoints /healthz and /__trap/metrics. The README stresses that this is an extra deception layer, not a replacement for patching, authentication, rate limiting, or a production WAF.

## Who is it for?

- Site owners or small teams who want to add traps for scanner bots and AI agents
- DevOps people and engineers used to reverse proxies, Docker, and environment variables
- Teams that deploy on Cloudflare or Vercel and want protection without a VPS
- Security researchers who want to experiment with tarpit and canary trap techniques

## Key features

- **Real-time risk scoring** Combines payload patterns (SQLi, XSS, path traversal, SSRF probes), behavior (enumeration, auth brute force, request rate), scanner User-Agents, and passive honeypots such as /.env and /.git/config.
- **Tarpit** Identities that score above tarpit_threshold (default 30) are delayed before being processed further.
- **Tetris decoy** A vanilla HTML/CSS/JS Tetris game that promises 'emergency access' if the player clears 3 lines; the token they get is a canary.
- **Fake admin panel** A deterministic login form and dashboard planted with HMAC-SHA256-signed canary credentials.
- **Page maze & fake JSON API** An endless source of fake links and endpoints that never touch the real backend or data.
- **Canary detection + 24-hour block** Reusing canary credentials triggers a JSON webhook alert and a 403 Forbidden block for 24 hours.
- **Sticky trap** Visitor identity uses a signed cookie (falling back to a hash of IP + User-Agent), with strong signals mirrored to per-IP and per-subnet buckets (/24, /64) so that rotating the User-Agent or cookie does not reset the trap.
- **Monitor and enforce modes** Monitor mode only logs scores without changing responses; enforce runs the tarpit, decoys, and blocks.
- **Operational endpoints** GET /healthz returns 200 ok without scoring; GET /__trap/metrics gives real-time JSON statistics with a Bearer token.
- **Serverless ports** Zero-dependency TypeScript ports for Cloudflare Workers (optional KV), Cloudflare Pages Functions, and Vercel (optional Upstash Redis/Vercel KV), described as 100% cryptographically compatible with the Rust binary.
- **Logging & privacy** JSONL event logs, with a hash_ips_in_logs option that hashes IPs with the canary secret (HMAC).

## Specs and compatibility

| Item | Details |
| --- | --- |
| Language & build | Rust stable >= 1.80; cargo build --release |
| Binary size | ~3.6 MB (static binary, described as having no runtime dependencies) |
| Benchmark platform | Linux x86_64 (project claim, measured against demo/upstream.py) |
| Runtime dependencies | None according to the README; TLS for visitors is still handled by Nginx/Caddy/Cloudflare |
| State | In-memory only; restarting the process resets scores, traps, and blocks |
| Serverless ports | Cloudflare Workers, Cloudflare Pages Functions, Vercel Edge Function / Next.js middleware |
| Configuration | A TOML file (config.example.toml) + secrets through the environment variables AGENT_TRAP_CANARY_SECRET and AGENT_TRAP_ADMIN_TOKEN |

> The binary size (~3.6 MB) and latency (p50 overhead 0.174 ms, target < 1 ms) are the project's claims from a local benchmark in the README, not independent test results. GitHub metadata lists the license as 'Other' while the README says Apache-2.0, so check the LICENSE file directly. The README also says 'Known Limitations (v0.1)' even though the latest release mentioned is v0.0.1.

## Free or paid?

Open source and free; the README states the Apache-2.0 license. No paid tier or third-party API key is mentioned. Hosting costs (VPS, Cloudflare, Vercel) are not covered in the source.

## How to install

1. **Build from source** Make sure Rust stable >= 1.80 is installed, then clone and make a release build. The binary ends up in target/release/agent-trap.

   ```sh
   git clone https://github.com/ifqygazhar/agent-trap-firewall.git && cd agent-trap-firewall && cargo build --release
   ```

2. **Prepare the configuration and secrets** Copy config.example.toml, point upstream to your website's address (e.g. http://127.0.0.1:3000), start in "monitor" mode, then set the secrets through environment variables.

   ```sh
   cp config.example.toml config.toml && export AGENT_TRAP_CANARY_SECRET="your-long-random-secret" && export AGENT_TRAP_ADMIN_TOKEN="your-admin-token"
   ```

3. **Validate the configuration** Run the --check flag to make sure the config is valid before starting the proxy.

   ```sh
   ./target/release/agent-trap --config config.toml --check
   ```

4. **Run with Docker (optional)** Build a local image, then run it with config.toml mounted read-only and port 8080 exposed.

   ```sh
   docker build -t agent-trap:local . && docker run --rm -p 8080:8080 -v "$PWD/config.toml:/config.toml:ro" agent-trap:local
   ```

5. **Try the end-to-end demo** Run the demo upstream (Python stdlib), copy the config to enforce mode, then test with curl: normal visitors pass through, while /.env triggers a decoy and /api/v1/config leaks a canary.

   ```sh
   python3 demo/upstream.py 3000
   ```

6. **Deploy serverless (optional)** The serverless/ directory contains TypeScript ports for Cloudflare Workers, Cloudflare Pages Functions, and Vercel. Detailed steps and environment variables are in serverless/README.md.

## Pros and cons

### Pros {.plus}

- A creative deception approach: Tetris, a fake admin panel, a maze, and a fake API to waste attackers' time and tokens
- One small Rust binary (~3.6 MB according to the project) with no runtime dependencies, and no website code changes needed
- Monitor mode lets you tune scores before enforcing, which lowers the risk of wrongful blocks
- Canary traps with HMAC-SHA256 plus webhook alerts and 24-hour blocks give a clear detection signal
- Broad deployment options: classic reverse proxy, Docker, Cloudflare Workers/Pages, and Vercel
- The /healthz and /__trap/metrics endpoints make operational monitoring easier

### Cons {.minus}

- Very new project: release v0.0.1, 7 stars, 1 fork, created and pushed within a matter of days
- State is in-memory only, so a restart resets scores, traps, and blocks
- WebSocket is not proxied yet (it answers 501), so sites that need it must route it separately
- Chunked bodies over 1 MiB get a 413; large bodies with Content-Length are forwarded without inspection
- User-Agent allowlists can be spoofed; the README recommends IP/CIDR allowlists
- TLS for visitors still has to be handled by Nginx/Caddy/Cloudflare, so there is one more component in the traffic path
- No independent benchmarks; every performance figure is the project's own claim

## Security notes

- The README stresses that agent-trap is not a replacement for patching vulnerabilities, proper authentication, infrastructure rate limiting, or a production WAF
- Do not allowlist 127.0.0.1 if agent-trap runs behind a reverse proxy on the same host: every visitor will look like localhost and bypass the firewall
- Turn on trust_forwarded_for only behind a trusted Nginx/Caddy/Cloudflare
- If admin.token is empty, the /__trap/metrics endpoint is disabled and that path becomes a honeypot
- Anyone can spoof a User-Agent allowlist; prefer IP/CIDR allowlists
- Use hash_ips_in_logs if you need to keep logs without exposing raw IPs
- Take the canary secret and admin token from environment variables rather than writing them in config.toml

## Bottom line

Agent Trap Firewall offers an interesting and fairly unusual idea: instead of only blocking, it herds offensive AI agents and scanners into traps that use up their time and tokens, complete with canary traps and webhook alerts. The implementation is light (a small Rust binary), needs no website code changes, and comes with serverless options on both Cloudflare and Vercel. Still, the project is very young (v0.0.1, a dozen or so commits, in-memory state, no WebSocket support yet), so it makes the most sense as an experimental deception layer behind an existing WAF, starting in monitor mode, not as your only defense.

## FAQ

### Does agent-trap replace a WAF or patching?

No. The README explicitly calls it an extra deception and active-defense layer, not a replacement for patching vulnerabilities, authentication, infrastructure rate limiting, or a production WAF.

### Do I need to change my website code?

No. agent-trap is a reverse proxy that sits behind Nginx/Caddy/Cloudflare, with its upstream pointed at your website server.

### Can I try it without a VPS?

Yes. The serverless/ directory provides TypeScript ports for Cloudflare Workers, Cloudflare Pages Functions, and Vercel, with optional KV or Redis persistence.

### Are scores and blocks stored permanently?

Not in the Rust version: the README says state is in-memory only, so restarting the process resets scores, traps, and blocks. The serverless ports offer optional persistence through KV/Redis.

### Is WebSocket supported?

Not yet. The README says WebSocket gets a 501 and suggests routing WebSocket paths straight to the upstream in Nginx/Caddy.

### What is the license?

The README says Apache-2.0, while GitHub metadata shows 'Other'. Check the LICENSE file in the repo to be sure.
