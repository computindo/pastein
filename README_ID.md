<div align="center">

  <img src="https://github.com/computindo/pastein/blob/main/static/icons/icon-512.png" width="160" height="160" alt="Logo Pastein" style="border-radius: 22%">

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
    <strong>Salin. Tempel. Lenyap dalam sejam.</strong>
    <br />
    <em>Pastebin self-hosted yang cepat dan privat dengan burn after read — dibuat untuk berbagi potongan teks dan file lintas perangkat.</em>
  </p>

  <p align="center">
    <a href="https://p1.naufalisme.my.id"><b>Demo Langsung</b></a> •
    <a href="#fitur"><b>Fitur</b></a> •
    <a href="#mulai-cepat"><b>Mulai Cepat</b></a> •
    <a href="#konfigurasi"><b>Konfigurasi</b></a> •
    <a href="#burn-after-read"><b>Burn After Read</b></a> •
    <a href="#screenshot"><b>Screenshot</b></a> •
    <a href="https://github.com/computindo/pastein/issues/new/choose"><b>Dukungan</b></a>
  </p>

  <div align="center">
    <img src="https://img.shields.io/github/v/release/computindo/pastein?style=for-the-badge&color=6366f1&labelColor=1e1e2e&logo=github" alt="Versi Terbaru" />
    <img src="https://img.shields.io/github/downloads/computindo/pastein/total?style=for-the-badge&color=6366f1&labelColor=1e1e2e&logo=github" alt="Unduhan" />
    <img src="https://img.shields.io/github/stars/computindo/pastein?style=for-the-badge&color=6366f1&labelColor=1e1e2e&logo=github" alt="Stars" />
    <img src="https://img.shields.io/github/license/computindo/pastein?style=for-the-badge&color=6366f1&labelColor=1e1e2e" alt="Lisensi" />
  </div>

</div>

<hr />

> [!CAUTION]
> **INSTANSI RESMI — PASTEIN ITU SELF-HOSTED**
>
> Satu-satunya instansi resmi adalah **[p1.naufalisme.my.id](https://p1.naufalisme.my.id)**. Situs atau mirror lain yang memakai nama Pastein bersifat tidak resmi, tidak berafiliasi, dan tidak dikelola proyek ini — jangan percayakan paste lo ke sana.
>
> Folder `data/` berisi upload pengguna dan **tidak boleh pernah** di-commit ke git.

---

> [!WARNING]
> **Self-hosted artinya lo yang menjalankan.**
> Atur `BASE_URL` ke URL publik lo sendiri, backup folder `data/` secara berkala, dan ingat: paste lo hanya seprivat instansi lo. Paste terbaru terlihat oleh siapa pun yang bisa membuka halamannya — **jangan pernah tempel kredensial atau API key di instansi publik.**

**Pastein** bukan sekadar klon pastebin lain. Ini satu biner Go dengan antarmuka yang bersih dan cepat, link yang kedaluwarsa, dan mode burn after read untuk pesan sekali baca.

---

> [!IMPORTANT]
> **Burn After Read bersifat first-delivery-wins:** pembaca pertama menerima isi, semua pembaca berikutnya mendapat `410` (hilang) atau `404`. TTL-nya dipaksa 1 jam di server.

---

## 📸 Showcase

<div align="center" id="screenshot">

<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/home.png" alt="Composer" width="30%" />
<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/burn.png" alt="Burn after read" width="30%" />
<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/view.png" alt="Melihat paste" width="30%" />
<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/recent.png" alt="Paste terbaru" width="30%" />
<img src="https://github.com/computindo/pastein/blob/main/docs/screenshots/mobile.png" alt="Composer mobile" width="30%" />

</div>

---

## ✨ Fitur

<div align="center" id="fitur">

<table>
  <tr>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Berbagi</h3>
        <ul>
          <li>Tempel teks atau upload file sampai 50 MB</li>
          <li>Link siap bagikan untuk setiap paste</li>
          <li>Daftar paste terbaru — balik lagi ke paste terakhir kapan saja</li>
          <li>Drag & drop file langsung ke composer</li>
        </ul>
      </div>
    </td>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Privasi & Kedaluwarsa</h3>
        <ul>
          <li>Burn after read — pengiriman pertama menang, setelah itu hilang</li>
          <li>Teks yang sudah diburn membalas 410, file yang sudah diburn 404</li>
          <li>Link kedaluwarsa dengan pembersihan otomatis</li>
          <li>Hitung mundur live di setiap halaman paste</li>
        </ul>
      </div>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Antarmuka</h3>
        <ul>
          <li>Shell gelap yang bersih, minimal dan cepat</li>
          <li>Enter untuk kirim di desktop (Shift+Enter untuk baris baru)</li>
          <li>Sepenuhnya responsif dengan target sentuh 44px</li>
          <li>Nyaman di HP, tablet, dan desktop</li>
        </ul>
      </div>
    </td>
    <td width="50%" valign="top">
      <div align="left">
        <h3>PWA</h3>
        <ul>
          <li>Bisa dipasang sebagai web app</li>
          <li>App shell ter-cache untuk mulai offline</li>
          <li>Ikon kustom dan aset maskable sudah termasuk</li>
        </ul>
      </div>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Self-Hosting</h3>
        <ul>
          <li>Satu image Docker dari GHCR (23 MB), tanpa server database</li>
          <li>Konfigurasi hanya lewat environment variable</li>
          <li>Pembersihan kedaluwarsa bawaan — atur sekali, beres</li>
        </ul>
      </div>
    </td>
    <td width="50%" valign="top">
      <div align="left">
        <h3>Pengembangan</h3>
        <ul>
          <li>Go 1.25 + router chi v5, codebase kecil</li>
          <li>GitHub Actions membangun image <code>:dev</code> dan <code>:latest</code></li>
          <li>Alur branch: fitur mendarat di <code>dev</code> dulu</li>
        </ul>
      </div>
    </td>
  </tr>
</table>

</div>

---

## 🔥 Burn After Read

<div id="burn-after-read"></div>

Centang **Burn after read** dan paste menghancurkan diri sendiri pada tampilan pertama. Server menandainya terbakar *sebelum* isi disajikan, jadi pembaca tercepat yang menang:

- **Paste teks** — baca pertama dapat isinya, baca berikutnya membalas HTTP `410` ("Sudah Diburn")
- **Paste file** — pembaca pertama mengunduh file sekali, request berikutnya membalas `404`
- Metadata disimpan sampai kedaluwarsa (1 jam, dipaksa di server) supaya daftar recent dan halaman error tetap jujur — item yang sudah diburn tidak pernah muncul di Recent

---

## 📥 Mulai Cepat

<div align="center" id="mulai-cepat">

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
        <a href="https://github.com/computindo/pastein/releases/latest">Rilis terbaru</a>
      </td>
    </tr>
  </tbody>
</table>

</div>

Clone repo dan jalankan dengan Docker Compose (`docker-compose.yml` bawaan membangun lokal; ganti `build: .` menjadi `image: ghcr.io/computindo/pastein:latest` untuk menarik image terbitan alih-alih build sendiri):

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
      - BASE_URL=https://domain-lo.example
      - MAX_UPLOAD_SIZE=52428800
      - DEFAULT_EXPIRY=86400
      - CLEANUP_INTERVAL=900
      - PORT=8282
      - STATIC_DIR=/app/static
```

Buka `http://localhost:8282` dan mulai menempel. Untuk pemakaian nyata, taruh di belakang reverse proxy lo sendiri dengan HTTPS.

> [!WARNING]
> **Unduhan resmi saja:** satu-satunya instansi resmi Pastein adalah [p1.naufalisme.my.id](https://p1.naufalisme.my.id), dan satu-satunya image resmi adalah `ghcr.io/computindo/pastein` dari repo ini. Mirror pihak ketiga tidak terverifikasi dan tidak didukung.

---

## ⚙️ Konfigurasi

<div id="konfigurasi"></div>

| Variabel | Default | Keterangan |
|---|---|---|
| `BASE_URL` | `http://localhost:8282` | URL publik dasar yang dipakai di link paste hasil generate |
| `PORT` | `8282` | Port listen |
| `DATA_DIR` | `./data` | Tempat metadata paste dan upload disimpan |
| `UPLOAD_DIR` | `/app/data/uploads` | Penyimpanan file upload (di dalam `DATA_DIR`) |
| `STATIC_DIR` | `./static` | Direktori aset statis frontend |
| `MAX_UPLOAD_SIZE` | `52428800` | Ukuran upload maksimum dalam byte (50 MB) |
| `DEFAULT_EXPIRY` | `86400` | Umur paste default dalam detik (fallback 24 jam) |
| `CLEANUP_INTERVAL` | `900` | Interval sweep paste kedaluwarsa dalam detik |
| `TZ` | `Asia/Jakarta` | Timezone container |

---

## ❓ Butuh Bantuan atau Ada Pertanyaan?

Menemukan bug atau ada pertanyaan? Buka issue — instansi yang dikelola maintainer didukung di sini, fork ditanggung sendiri.

[![GitHub Issues](https://img.shields.io/badge/GitHub%20Issues-6366f1?style=for-the-badge&logo=github&logoColor=white&labelColor=1e1e2e)](https://github.com/computindo/pastein/issues/new/choose)

---

### ✨ Kontributor Proyek

<a href="https://github.com/computindo/pastein/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=computindo/pastein&columns=6" />
</a>

### 🛠️ Pengembangan & Rekayasa

Tertarik membangun proyek atau berkontribusi? Pastein adalah codebase Go yang kecil — clone, jalankan, dan oprek:

```bash
git clone https://github.com/computindo/pastein.git
cd pastein
go run .            # berjalan di :8282
docker build -t pastein .
```

Fitur dan perbaikan mendarat di branch `dev` dulu; GitHub Actions membangun image `:dev` untuk review, dan `main` menerbitkan `:latest` plus tag versi.

---

### Ucapan Terima Kasih Open-Source

Pastein terwujud berkat kerja banyak proyek dan komunitas open-source:

- [go-chi/chi](https://github.com/go-chi/chi) — router yang menjadi fondasi semuanya.
- [Uiverse](https://uiverse.io) — checkbox burn `green-bobcat-29` dan label `chase2k25` (MIT).
- Setiap kontributor dan penguji yang menjaga aliran paste tetap lancar.

---

## ⚖️ Disclaimer Hukum

Pastein adalah tool self-hosted yang independen.

- Paste adalah konten pengguna. Operator bertanggung jawab atas apa yang disimpan dan disajikan instansinya.
- Proyek ini bukan layanan hosted — instansi demo disediakan apa adanya, tanpa garansi maupun jaminan uptime.
- Jangan tempel apa pun yang tidak akan lo tunjukkan ke orang asing di instansi publik.

## ⚖️ Lisensi, Hak Cipta, dan Pemberitahuan Merek

Pastein dilisensikan di bawah **Lisensi MIT**.

Lo boleh menyalin, memodifikasi, dan mendistribusikan ulang source code, termasuk untuk tujuan komersial, selama mematuhi ketentuan Lisensi MIT.

Copyright © 2026 Computindo untuk kontribusi asli masing-masing.

Lihat berkas [`LICENSE`](LICENSE) untuk ketentuan lengkapnya.

---

<div align="center">
  <img src="https://github.com/computindo/pastein/blob/main/static/icons/pastein-white.svg" alt="Banner Pastein" width="180">
  <p><b>Kalau Pastein bikin berbagi potongan jadi effortless, pertimbangkan kasih kami ⭐</b></p>
</div>
