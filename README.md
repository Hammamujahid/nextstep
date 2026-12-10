# NextStep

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