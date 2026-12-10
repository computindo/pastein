<div align="center">

  <img src="https://github.com/computindo/pastein/blob/main/static/icons/icon-512.png" width="160" height="160" alt="Pastein Logo" style="border-radius: 22%">

  <h1>Pastein</h1>

  <p align="center">
    <a href="README.md">
      <img src="https://img.shields.io/badge/🇺🇸%20English-6366f1?style=for-the-badge&labelColor=1e1e2e" />
    </a>
    <a href="README_ID.md">
      <img src="https://img.shields.io/badge/🇮🇩%20Indonesia-6366f1?style=for-the-badge&labelColor=1e1e2e" />
    </a>
  </p>

  <p align="center">
    <strong>Copy. Paste. Gone in an hour.</strong>
    <br />
    <em>A fast, private, self-hosted pastebin with burn-after-read — built for sharing snippets and files across devices.</em>
  </p>

  <p align="center">
    <a href="https://p1.naufalisme.my.id"><b>Live Demo</b></a> •
    <a href="#features"><b>Features</b></a> •
    <a href="#quick-start"><b>Quick Start</b></a> •
    <a href="#configuration"><b>Configuration</b></a> •
    <a href="#burn-after-read"><b>Burn After Read</b></a> •
    <a href="#screenshots"><b>Screenshots</b></a> •
    <a href="https://github.com/computindo/pastein/issues/new/choose"><b>Support</b></a>
  </p>

  <div align="center">
    <img src="https://img.shields.io/github/v/release/computindo/pastein?style=for-the-badge&color=6366f1&labelColor=1e1e2e&logo=github" alt="Latest Version" />
    <img src="https://img.shields.io/github/downloads/computindo/pastein/total?style=for-the-badge&color=6366f1&labelColor=1e1e2e&logo=github" alt="Downloads" />
    <img src="https://img.shields.io/github/stars/computindo/pastein?style=for-the-badge&color=6366f1&labelColor=1e1e2e&logo=github" alt="Stars" />
    <img src="https://img.shields.io/github/license/computindo/pastein?style=for-the-badge&color=6366f1&labelColor=1e1e2e" alt="License" />
  </div>

</div>

<hr />

> [!CAUTION]
> **OFFICIAL INSTANCE — PASTEIN IS SELF-HOSTED**
>
> The only official instance is **[p1.naufalisme.my.id](https://p1.naufalisme.my.id)**. Any other site or mirror using the Pastein name is unofficial, unaffiliated, and not maintained by this project — don't trust it with your pastes.
>
> The `data/` folder holds your uploads and must **never** be committed to git.

---

> [!WARNING]
> **Self-hosted means you run it.**
> Set `BASE_URL` to your own public URL, back up the `data/` folder regularly, and remember: your pastes are only as private as your instance. Recent pastes are visible to anyone who can open the page — **never paste credentials or API keys into a public instance.**

**Pastein** isn't just another pastebin clone. It's a single Go binary with a clean, fast interface, expiring links, and a burn-after-read mode for one-time messages.

---

> [!IMPORTANT]
> **Burn After Read is first-delivery-wins:** the first reader receives the content, everyone after that gets `410` (gone) or `404`. Its TTL is forced to 1 hour on the server.

---

## 📸 Showcase

<div align="center" id="screenshots">

<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/home.png" alt="Composer" width="30%" />
<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/burn.png" alt="Burn after read" width="30%" />
<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/view.png" alt="Viewing a paste" width="30%" />
<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/recent.png" alt="Recent pastes" width="30%" />
<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/mobile.png" alt="Mobile composer" width="30%" />

</div>

---

## ✨ Features

<div align="center" id="features">

<table>
  <tr>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Sharing</h3>
        <ul>
          <li>Paste text or upload files up to 50 MB</li>
          <li>Instant shareable link for every paste</li>
          <li>Recent pastes list — jump back to anything recent</li>
          <li>Drag & drop files straight into the composer</li>
        </ul>
      </div>
    </td>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Privacy & Expiry</h3>
        <ul>
          <li>Burn after read — first delivery wins, then it's gone</li>
          <li>Burned text returns 410, burned files 404</li>
          <li>Expiring links with automatic cleanup</li>
          <li>Live countdown on every paste page</li>
        </ul>
      </div>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Interface</h3>
        <ul>
          <li>Clean dark shell, minimal and fast</li>
          <li>Enter to send on desktop (Shift+Enter for a new line)</li>
          <li>Fully responsive with 44px touch targets</li>
          <li>Works great on phones, tablets, and desktops</li>
        </ul>
      </div>
    </td>
    <td width="50%" valign="top">
      <div align="left">
        <h3>PWA</h3>
        <ul>
          <li>Installable as a web app</li>
          <li>App shell cached for offline starts</li>
          <li>Custom icons and maskable assets included</li>
        </ul>
      </div>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Self-Hosting</h3>
        <ul>
          <li>One Docker image from GHCR (23 MB), no database server</li>
          <li>Configuration via environment variables only</li>
          <li>Expiry cleanup built in — set it and forget it</li>
        </ul>
      </div>
    </td>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Development</h3>
        <ul>
          <li>Go 1.25 + chi v5 router, tiny codebase</li>
          <li>GitHub Actions builds <code>:dev</code> and <code>:latest</code> images</li>
          <li>Branch workflow: features land on <code>dev</code> first</li>
        </ul>
      </div>
    </td>
  </tr>
</table>

</div>

---

## 🔥 Burn After Read

<div id="burn-after-read"></div>

Tick **Burn after read** and the paste self-destructs on first view. The server marks it burned *before* serving the content, so the fastest reader wins the race:

- **Text pastes** — first read gets the content, later reads return HTTP `410` ("Sudah Diburn")
- **File pastes** — first reader downloads the file once, later requests return `404`
- Metadata is kept until expiry (1 hour, forced server-side) so recent lists and error pages stay honest — burned items never appear in Recent

---

## 📥 Quick Start

<div align="center" id="quick-start">

<table>
  <thead>
    <tr>
      <th align="center">Docker Image</th>
      <th align="center">GitHub</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">
        <code>ghcr.io/computindo/pastein:latest</code>
      </td>
      <td align="center">
        <a href="https://github.com/computindo/pastein/releases/latest">Latest release</a>
      </td>
    </tr>
  </tbody>
</table>

</div>

Clone the repo and start it with Docker Compose (the included `docker-compose.yml` builds locally; switch `build: .` to `image: ghcr.io/computindo/pastein:latest` to pull the published image instead):

```yaml
services:
  pastein:
    image: ghcr.io/computindo/pastein:latest
    container_name: pastein
    restart: unless-stopped
    ports:
      - "8282:8282"
    volumes:
      - ./data:/app/data
      - ./static:/app/static
      - /etc/localtime:/etc/localtime:ro
      - /usr/share/zoneinfo:/usr/share/zoneinfo:ro
    environment:
      - TZ=Asia/Jakarta
      - DATA_DIR=/app/data
      - UPLOAD_DIR=/app/data/uploads
      - BASE_URL=https://your-domain.example
      - MAX_UPLOAD_SIZE=52428800
      - DEFAULT_EXPIRY=86400
      - CLEANUP_INTERVAL=900
      - PORT=8282
      - STATIC_DIR=/app/static
```

Open `http://localhost:8282` and start pasting. Put it behind your own reverse proxy with HTTPS for real use.

> [!WARNING]
> **Official downloads only:** the only official Pastein instance is [p1.naufalisme.my.id](https://p1.naufalisme.my.id), and the only official image is `ghcr.io/computindo/pastein` from this repository. Third-party mirrors are not verified or supported.

---

## ⚙️ Configuration

<div id="configuration"></div>

| Variable | Default | Description |
|---|---|---|
| `BASE_URL` | `http://localhost:8282` | Public base URL used in generated paste links |
| `PORT` | `8282` | Listen port |
| `DATA_DIR` | `./data` | Where paste metadata and uploads are stored |
| `UPLOAD_DIR` | `/app/data/uploads` | Uploaded file storage (inside `DATA_DIR`) |
| `STATIC_DIR` | `./static` | Static frontend assets directory |
| `MAX_UPLOAD_SIZE` | `52428800` | Max upload size in bytes (50 MB) |
| `DEFAULT_EXPIRY` | `86400` | Default paste lifetime in seconds (24 h fallback) |
| `CLEANUP_INTERVAL` | `900` | Expired paste sweep interval in seconds |
| `TZ` | `Asia/Jakarta` | Container timezone |

---

## ❓ Need Help or Have Questions?

Found a bug or have a question? Open an issue — maintainer-run instances are supported here, forks at your own risk.

[![Issues](https://img.shields.io/badge/GitHub%20Issues-6366f1?style=for-the-badge&logo=github&logoColor=white&labelColor=1e1e2e)](https://github.com/computindo/pastein/issues/new/choose)

---

### ✨ Project Contributors

<a href="https://github.com/computindo/pastein/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=computindo/pastein&columns=6" />
</a>

### 🛠️ Development & Engineering

Interested in building the project or contributing? Pastein is a small Go codebase — clone, run, and hack:

```bash
git clone https://github.com/computindo/pastein.git
cd pastein
go run .            # serves on :8282
docker build -t pastein .
```

Features and fixes land on the `dev` branch first; GitHub Actions builds a `:dev` image for review, and `main` publishes `:latest` plus version tags.

---

### Open-Source Acknowledgments

Pastein is made possible by the work of many open-source projects and communities:

- [go-chi/chi](https://github.com/go-chi/chi) — the router everything hangs off.
- [Uiverse](https://uiverse.io) — `green-bobcat-29` burn checkbox and `chase2k25` label (MIT).
- Every contributor and tester who keeps the pastes flowing.

---

## ⚖️ Legal Disclaimer

Pastein is an independent self-hosted tool.

- Pastes are user content. Operators are responsible for what their instance stores and serves.
- This project is not a hosted service — the demo instance is provided as-is, without warranty or uptime guarantees.
- Don't paste anything you wouldn't show a stranger on a public instance.

## ⚖️ License, Copyright, and Trademark Notice

Pastein is licensed under the **MIT License**.

You may copy, modify, and redistribute the source code, including commercially, provided that you comply with the MIT License terms.

Copyright © 2026 Computindo for their respective original contributions.

See the [`LICENSE`](LICENSE) file for the complete terms.

---

<div align="center">
  <img src="https://github.com/computindo/pastein/blob/main/static/icons/pastein-white.svg" alt="Pastein Banner" width="180">
  <p><b>If Pastein made sharing snippets effortless, please consider giving us a ⭐</b></p>
</div>
