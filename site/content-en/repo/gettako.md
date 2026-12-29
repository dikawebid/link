---
title: "Tako"
description: "Self-hosted deploy platform: push to GitHub, Tako builds and serves the app on your own server with HTTPS."
date: "2026-12-29T07:15:23Z"
slug: "gettako"
categories: ["Self-hosted"]
tags: ["Self-hosted", "Free open source", "Pre-1.0", "Requires Docker"]
difficulty: "Intermediate"
lede: "Tako is a self-hosted deploy platform claimed to be free and open source. The flow is simple: pushing to a GitHub branch triggers a Dockerfile build on the server running the app, then Tako checks the health path before moving the domain to the new version. If the health check fails, the old version keeps serving. Tako provides a console to manage multiple servers, domains with automatic HTTPS certificates, databases, scheduled backups to S3-compatible storage, logs and alerts, plus team features like invite, passkey, 2FA, and audit log. This page says Tako is still pre-1.0 so updates may bring breaking changes. Not included are app templates, automatic failover, and Kubernetes. There is an experimental add-on named Fugu for a web request firewall with CrowdSec, but it is only available in nightly builds."
verdict:
  suitable_if: ["Have one or a few small Linux servers and want to deploy from GitHub without an external platform", "Need automatic HTTPS, databases, backups, and basic alerts in one console", "Server is behind NAT or you don't want to store SSH keys", "Want to try a self-hosted alternative like Coolify or Dokploy"]
  skip_if: ["Need a stable platform for production because Tako is still pre-1.0", "Need app templates, automatic failover, or Kubernetes", "Need a mature web firewall; Fugu is still experimental and nightly-only", "Server only has under 2 GB RAM, because that's the smallest size mentioned as tested"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "gettako.dev"
  url: "https://gettako.dev"
  homepage: ""
  readme_url: "https://gettako.dev"
  source: "web"
  host: "gettako.dev"
  meta_available: false
  language: ""
  license: ""
  topics: []
  checked_at: "2026-12-29T07:15:00Z"
facts:
  - {label: "Status", value: "Pre-1.0; updates may bring breaking changes."}
  - {label: "Code license", value: "Apache 2.0. Tako/Fugu names and logos are not included."}
  - {label: "Owner", value: "Octopy ID."}
  - {label: "Fugu", value: "Experimental add-on, nightly builds only, requires 512 MB free memory."}
  - {label: "Not included", value: "App templates, automatic failover, Kubernetes."}
  - {label: "Memory comparison", value: "Tako maintainer claim: Tako 70.8 MiB, Dokploy 203.4 MiB, Deplo 303.6 MiB, Coolify 479.7 MiB, all idle containers on a fresh server. Comparison platforms don't have the same features."}
media:
  - {kind: "image", url: "https://gettako.dev/og.png", alt: "Tako: deploy to all your servers from one console"}
  - {kind: "image", url: "https://gettako.dev/_astro/dashboard.BueiObu6_ZJvwl2.webp", alt: "The dashboard: the servers with their load, the backups and the recent activity."}
  - {kind: "image", url: "https://gettako.dev/_astro/nodes.DgMFhNpZ_OtpBc.webp", alt: "The nodes as a map: the master linked to its four workers, with the services on each."}
  - {kind: "image", url: "https://gettako.dev/_astro/service.DaJJYqd5_Z1HBY9j.webp", alt: "The page of a service: CPU, memory and network, its health per hour and per day, and its containers."}
  - {kind: "image", url: "https://gettako.dev/_astro/monitor.DJ6RNYE4_Z2uHixU.webp", alt: "The monitoring page: CPU, memory, network and storage of all servers over the last hour."}
  - {kind: "image", url: "https://gettako.dev/_astro/live.BjgscdH7_7HXER.webp", alt: "The live page: a world map with the servers above the requests as they arrive."}
  - {kind: "image", url: "https://gettako.dev/_astro/fugu.BVlRxEN3_Z1M0q5x.webp", alt: "The Fugu page of the console: caught requests per hour, and a list with the result, the kind of attack, the request and the service"}
model: "deepseek-v4-pro"
---

Tako is a self-hosted deploy platform claimed to be free and open source. The flow is simple: pushing to a GitHub branch triggers a Dockerfile build on the server running the app, then Tako checks the health path before moving the domain to the new version. If the health check fails, the old version keeps serving. Tako provides a console to manage multiple servers, domains with automatic HTTPS certificates, databases, scheduled backups to S3-compatible storage, logs and alerts, plus team features like invite, passkey, 2FA, and audit log. This page says Tako is still pre-1.0 so updates may bring breaking changes. Not included are app templates, automatic failover, and Kubernetes. There is an experimental add-on named Fugu for a web request firewall with CrowdSec, but it is only available in nightly builds.

## Who is it for?

- Developer or small ops managing their own server
- Small team wanting a self-hosted deploy platform
- Linux server users with around 2 GB RAM
- People comparing Tako with Coolify and Dokploy

## Key features

- **Deploy from GitHub** Push to branch triggers deploy; the server running the app builds from the Dockerfile.
- **Health check before switch** New version runs alongside old version and Tako requests the health path you set. If it passes, domain moves; if it fails, old version keeps serving.
- **Apps** Supports apps from Dockerfile, Compose file, or image.
- **Domains and HTTPS** HTTPS certificates are issued and renewed automatically.
- **Databases** PostgreSQL, MySQL, MariaDB, MongoDB, and Redis.
- **Backups** Scheduled backups with copies in S3-compatible storage.
- **Logs and alerts** Live logs and metrics, with alerts to Discord, Slack, or Telegram.
- **Team** Invite, passkey, two-factor sign-in, and audit log.
- **Fugu (optional, experimental)** Web request firewall that checks each request with CrowdSec on your own server. Only available in nightly builds.

## Specs and compatibility

| Item | Details |
| --- | --- |
| OS / hardware | Linux server. The page says the smallest size tested is 2 GB RAM. |
| Dependencies | Docker; installer will install Docker if not present. |
| Network | Ports 80 and 443 are only needed on the server where visitors access the app. Servers can be behind NAT. |
| Fugu | Requires 512 MB free memory; so far only run on test servers. |

> Specs are taken from the gettako.dev page. The page does not mention supported Linux distros or disk requirements.

## Free or paid?

Free and open source. Code is licensed under Apache 2.0; the Tako and Fugu names and logos are not included in that license.

## How to install

1. **Install Tako on the server** Run as root on the server. The installer installs Docker if needed and creates your account.

   ```sh
   curl -fsSL https://gettako.dev/install.sh | bash
   ```

2. **Open the console** Run from your computer, then open localhost:3000. Domain can be set up later.

   ```sh
   ssh -L 3000:127.0.0.1:3000 root@YOUR_SERVER
   ```

3. **Deploy first app** Create a service, choose a repository, then click Deploy.

## Pros and cons

### Pros {.plus}

- Clear deploy flow: push, build on server, health check, then switch domain.
- Doesn't store SSH keys; a small agent on each server connects to Tako.
- Can be used on servers behind NAT because ports 80/443 are only needed on the server receiving visitors.
- Servers don't depend on the master to keep serving apps; if the master is down, deploys stop but apps on other servers stay online.
- Core features are fairly complete: automatic HTTPS, databases, backups, logs, alerts, and team features.

### Cons {.minus}

- Still pre-1.0, so updates may bring breaking changes.
- Doesn't include app templates, automatic failover, and Kubernetes.
- Fugu is still experimental, nightly-only, and not mature for production.
- The page doesn't mention Linux distro support in detail.
- Memory comparison on the page is measured by Tako's own maintainers and the comparison platforms don't have the same features.

## Security notes

- Tako doesn't store SSH keys; the agent on the server makes the connection to Tako.
- Fugu uses CrowdSec on your own server, but the page says Strict rules can also block legitimate requests.
- Fugu doesn't stop traffic floods or guessed passwords.
- Fugu is only for nightly builds and so far has only been run on test servers.
- Team features include passkey, two-factor sign-in, and audit log.

## Alternatives

- **Coolify** Mentioned on the page as a comparison. Tako's page emphasizes the comparison platforms don't have the same features.
- **Dokploy** Mentioned on the page as a comparison and included in the memory comparison. Features are not the same as Tako.
- **Deplo** Mentioned in the page's memory comparison chart. Not explained further.

## Bottom line

Tako is interesting for you if you want to deploy from GitHub to your own server with a centralized console, automatic HTTPS, databases, backups, and alerts without having to store SSH keys. Its health check flow makes sense for small servers, and NAT support makes it flexible. However, Tako is still pre-1.0, doesn't yet have app templates, automatic failover, or Kubernetes, and Fugu is still experimental. If you need a mature platform for production, you should wait or compare with Coolify and Dokploy first.

## FAQ

### Is Tako free?

Yes. The page says Tako is free and open source, with code licensed under Apache 2.0. The Tako and Fugu names and logos are not included in the license.

### Does Tako need SSH keys?

No. The page says no SSH keys are stored; a small agent on each server connects to Tako.

### Can it be used on servers behind NAT?

Yes. Ports 80 and 443 are only needed on the server where visitors access the app.

### Does Tako support Kubernetes?

No. The page says Kubernetes, automatic failover, and app templates are not included.

### Is Tako stable for production?

The page says Tako is still pre-1.0, so updates may bring breaking changes.

### What is Fugu?

An optional and experimental add-on for a web request firewall with CrowdSec. Only available in nightly builds and requires 512 MB free memory.
