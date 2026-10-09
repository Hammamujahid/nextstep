<a id="readme-top"></a>

<<<<<<< HEAD
NextStep adalah *career workspace* untuk mengelola **goals, projects, tasks, dan job applications** dalam satu tempat. Aplikasi ini mendukung kerja bersama lewat **workspace**, **role member**, dan **permission per resource** (`none` / `viewer` / `editor`).

## Tech Stack

| Bagian   | Teknologi                                           |
| -------- | --------------------------------------------------- |
| Backend  | Go, Gin, pgx, PostgreSQL                            |
| Frontend | Next.js 16, React 19, Tailwind CSS 4                |
| Auth     | JWT di cookie HttpOnly (`ns_access` / `ns_refresh`) |
| Dev env  | Docker Compose                                      |

## Struktur Proyek

```
nextstep/
├── backend/              # REST API (Go + Gin)
├── frontend/             # Web app (Next.js)
├── docker-compose.yml    # Postgres + migrasi + backend + frontend
└── .env.example
```

## Menjalankan Secara Lokal (Docker, disarankan)

Cara ini menjalankan semuanya sekaligus: PostgreSQL, migrasi database, backend, dan frontend.

### Prasyarat

- [Docker](https://docs.docker.com/get-docker/) dan Docker Compose

### Langkah

1. Salin `.env.example` menjadi `.env` di **root** proyek.

   ```bash
   cp .env.example .env
   ```

2. Isi `.env`. **`DB_PASSWORD` wajib diisi**, kalau kosong Docker Compose akan gagal dengan pesan error. Variabel lain seperti `JWT_SECRET` dan `GOOGLE_*` juga dibaca dari file ini. Nilai `DB_HOST` tidak perlu diubah karena sudah di-override ke service `db` oleh Compose.

3. Jalankan dari root proyek:

   ```bash
   docker compose up --build
   ```

   Migrasi database berjalan otomatis, dan backend baru start setelah migrasi sukses.

4. Buka aplikasi di browser:

   | Layanan    | URL                     |
   | ---------- | ----------------------- |
   | Frontend   | http://localhost:3000   |
   | Backend    | http://localhost:8080   |
   | PostgreSQL | localhost:5432          |

### Perintah berguna

```bash
docker compose down              # hentikan semua service
docker compose down -v           # hentikan dan hapus data database
docker compose restart backend   # muat ulang perubahan kode backend
```

- **Backend:** source di-mount ke container, jadi perubahan kode cukup dengan `docker compose restart backend` tanpa rebuild image.
- **Frontend:** mendukung hot-reload, perubahan langsung terlihat di browser.

> **Catatan:** autentikasi memakai cookie HttpOnly, jadi akses aplikasi lewat browser di `http://localhost:3000`. Mengetes endpoint dengan `curl` tanpa cookie tidak akan berhasil untuk route yang butuh login.

## Menjalankan Tanpa Docker (manual)

### Prasyarat

- [Go](https://go.dev/dl/)
- [Node.js](https://nodejs.org/) dan npm
- [PostgreSQL](https://www.postgresql.org/download/) (berjalan lokal)
- [golang-migrate](https://github.com/golang-migrate/migrate) (CLI `migrate`)

### Langkah

1. Salin `.env.example` menjadi `.env` di root proyek dan sesuaikan nilainya (terutama konfigurasi database lokal).

2. Buat database `nextstep`, lalu jalankan backend dari folder `backend/`:

   ```bash
   createdb -U postgres nextstep
   cd backend

   migrate -path migrations -database "postgres://postgres:<password>@localhost:5432/nextstep?sslmode=disable" up

   go build -o server.exe ./cmd/server
   ./server.exe   # :8080
   ```

   Di Linux/macOS, ganti nama output menjadi `server`.

3. Jalankan frontend dari folder `frontend/` (terminal baru):

   ```bash
   cd frontend
   npm install
   npm run dev    # :3000
   ```

## Dokumentasi Lain

Detail arsitektur dan aturan pengembangan ada di [`AGENTS.md`](./AGENTS.md).
=======
<!-- PROJECT LOGO -->
<br />
<div align="center">
  <a href="https://github.com/Hammamujahid/nextstep">
    <img src="frontend/public/assets/images/logo.png" alt="Logo" width="80" height="80">
  </a>

  <h3 align="center">NextStep</h3>

  <p align="center">
    Career workspace: goals, projects, tasks, dan job applications dalam satu tempat.
    <br />
    <a href="https://github.com/Hammamujahid/nextstep"><strong>Explore the docs »</strong></a>
    <br />
    <br />
    <a href="https://github.com/Hammamujahid/nextstep/issues/new?labels=bug&template=bug-report---.md">Report Bug</a>
    &middot;
    <a href="https://github.com/Hammamujahid/nextstep/issues/new?labels=enhancement&template=feature-request---.md">Request Feature</a>
  </p>
</div>

<!-- TABLE OF CONTENTS -->
<details>
  <summary>Table of Contents</summary>
  <ol>
    <li>
      <a href="#about-the-project">About The Project</a>
      <ul>
        <li><a href="#built-with">Built With</a></li>
      </ul>
    </li>
    <li>
      <a href="#getting-started">Getting Started</a>
      <ul>
        <li><a href="#prerequisites">Prerequisites</a></li>
        <li><a href="#installation">Installation</a></li>
      </ul>
    </li>
  </ol>
</details>

<!-- ABOUT THE PROJECT -->
## About The Project

NextStep adalah career workspace untuk developer: goals, projects, tasks, dan job applications dikelola dalam satu tempat — dengan workspace, role member, dan permission per resource (`none` / `viewer` / `editor`).

Fitur utama:

* **Goals** dengan progress otomatis dari tasks & projects yang terhubung
* **Tasks** dengan prioritas, status, due date, estimasi, dan assignee
* **Projects** dengan status, progress, dan assignee
* **Job applications** dengan pipeline status (wishlist → offer), due date, dan link lowongan
* **Workspaces & members**: undang anggota, atur permission per resource, hapus member
* **Auth aman**: sesi cookie HttpOnly (`ns_access` / `ns_refresh`), refresh rotation, rate limiting, audit log, security headers

<p align="right">(<a href="#readme-top">back to top</a>)</p>

### Built With

* [![Go][Go.dev]][Go-url]
* [![Gin][Gin.dev]][Gin-url]
* [![PostgreSQL][PostgreSQL.org]][PostgreSQL-url]
* [![Next][Next.js]][Next-url]
* [![React][React.js]][React-url]
* [![TailwindCSS][Tailwind.com]][Tailwind-url]

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- GETTING STARTED -->
## Getting Started

Untuk menjalankan salinan lokal, ikuti langkah di bawah. Detail arsitektur dan aturan kerja ada di `AGENTS.md`.

### Prerequisites

* Go 1.27+
  ```sh
  go version
  ```
* Node.js 20+ & npm
  ```sh
  node --version
  npm --version
  ```
* PostgreSQL 15+ (database lokal `nextstep`)
* [golang-migrate](https://github.com/golang-migrate/migrate) CLI untuk migrasi
  ```sh
  migrate -version
  ```

### Installation

1. Clone repo
   ```sh
   git clone https://github.com/Hammamujahid/nextstep.git
   cd nextstep
   ```
2. Salin environment dan isi nilainya
   ```sh
   cp .env.example .env
   ```
   Isi minimal: `DB_*` (Postgres lokal), `JWT_SECRET` (acak, min. 32 char untuk production), `FRONTEND_URL=http://localhost:3000`, kredensial Google bila memakai login Google.
3. Buat database + jalankan migrasi (dari folder `backend/`)
   ```sh
   createdb -h localhost -U postgres nextstep
   migrate -path migrations -database "postgres://postgres:<password>@localhost:5432/nextstep?sslmode=disable" up
   ```
4. Jalankan backend (dari folder `backend/`)
   ```sh
   go build -o server.exe ./cmd/server
   ./server.exe   # :8080, satu instance saja — restart setiap rebuild
   ```
5. Install & jalankan frontend (dari folder `frontend/`)
   ```sh
   npm install
   npm run dev    # :3000
   ```
6. Buka `http://localhost:3000`, register akun pertama, dan mulai buat workspace.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- MARKDOWN LINKS & IMAGES -->
<!-- https://www.markdownguide.org/basic-syntax/#reference-style-links -->
[Go.dev]: https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white
[Go-url]: https://go.dev/
[Gin.dev]: https://img.shields.io/badge/Gin-00ACD7?style=for-the-badge&logo=gin&logoColor=white
[Gin-url]: https://gin-gonic.com/
[PostgreSQL.org]: https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white
[PostgreSQL-url]: https://www.postgresql.org/
[Next.js]: https://img.shields.io/badge/next.js-000000?style=for-the-badge&logo=nextdotjs&logoColor=white
[Next-url]: https://nextjs.org/
[React.js]: https://img.shields.io/badge/React-20232A?style=for-the-badge&logo=react&logoColor=61DAFB
[React-url]: https://reactjs.org/
[Tailwind.com]: https://img.shields.io/badge/Tailwind_CSS-38BDF8?style=for-the-badge&logo=tailwind-css&logoColor=white
[Tailwind-url]: https://tailwindcss.com/
>>>>>>> cf26ee27 (Seed, change password, settings redesign, claymorphism polish)
