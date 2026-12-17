# TeaterKu

Backend (REST API) untuk reservasi tiket bioskop, dibuat dengan Go, Fiber, dan MongoDB.

> Tugas Kelompok UAS Praktikum Pemrograman Backend Lanjut.
> **Status: dalam pengerjaan.** Film, genre, serta login dan hak akses sudah bisa dipakai. Rinciannya ada di tabel [Fitur](#fitur).

## Tentang Proyek

Pengguna dapat melihat film dan jadwal tayang, memilih kursi, lalu memesannya. Admin mengelola genre, film, studio, dan jadwal tayang, serta melihat laporan okupansi dan pendapatan.

Masalah utama yang diselesaikan adalah **pemesanan ganda**: satu kursi pada satu jadwal tayang tidak boleh dipesan dua orang, walaupun permintaannya datang hampir bersamaan.

Pembayaran online, upload poster, dan frontend berada di luar cakupan.

## Fitur

| Fitur                                   | Akses                 | Status   |
| --------------------------------------- | --------------------- | -------- |
| Register, login, refresh token, logout  | Semua                 | Selesai  |
| Daftar user dan ubah role               | Admin                 | Selesai  |
| Kelola film: tambah, lihat, ubah, hapus | Admin (lihat: publik) | Selesai  |
| Kelola genre                            | Admin (lihat: publik) | Selesai  |
| Studio dan denah kursi                  | Admin                 | Kerangka |
| Jadwal tayang                           | Admin (lihat: publik) | Kerangka |
| Pesan, lihat, dan batalkan reservasi    | User                  | Kerangka |
| Laporan okupansi dan pendapatan         | Admin                 | Kerangka |

**Kerangka** berarti model dan route-nya sudah ada, tetapi endpoint-nya masih menjawab `501 Not Implemented`.

## Role

| Role  | Hak akses                                                                                           |
| ----- | --------------------------------------------------------------------------------------------------- |
| Tamu  | Melihat film, genre, dan jadwal tayang                                                              |
| User  | Hak tamu, ditambah melihat denah kursi, memesan, serta melihat dan membatalkan reservasinya sendiri |
| Admin | Mengelola genre, film, studio, dan jadwal; melihat semua reservasi dan laporan; mengubah role user  |

Registrasi selalu menghasilkan role user. Admin pertama dibuat lewat seeder.

## Teknologi

| Kebutuhan            | Pilihan                               |
| -------------------- | ------------------------------------- |
| Bahasa dan framework | Go 1.25+, Fiber v2                    |
| Database             | MongoDB 9.0 dengan driver resmi Go v2 |
| Autentikasi          | JWT dan bcrypt                        |
| Validasi             | go-playground/validator v10           |
| Dokumentasi API      | Swagger (swaggo/swag)                 |
| Deployment           | Docker dan Docker Compose             |

## Cara Menjalankan

### 1. Siapkan konfigurasi

```bash
git clone https://github.com/aryaigede/TeaterKu.git
cd TeaterKu
cp .env.example .env
```

Buka `.env`, lalu isi tiga variabel yang masih kosong:

| Variabel              | Isi                                                           |
| --------------------- | ------------------------------------------------------------- |
| `JWT_SECRET`          | Teks acak minimal 32 karakter, lihat cara membuatnya di bawah |
| `SEED_ADMIN_EMAIL`    | Email untuk login sebagai admin, misalnya `admin@example.com` |
| `SEED_ADMIN_PASSWORD` | Password admin, 8 sampai 72 karakter                          |

Kalau email dan password admin dikosongkan, aplikasi tetap berjalan tetapi akun admin tidak dibuat.

Membuat `JWT_SECRET` di Linux, macOS, atau Git Bash:

```bash
openssl rand -hex 32
```

Di PowerShell:

```powershell
$b = New-Object byte[] 32; [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b); -join ($b | ForEach-Object { $_.ToString('x2') })
```

### 2a. Dengan Docker

Hanya butuh Docker, tanpa memasang Go atau MongoDB.

```bash
docker compose run --rm --build api -role=seed
docker compose up -d --build
```

Buka <http://localhost:8080/api/v1/health>. Jawabannya harus `"success":true`.

| Keperluan                                    | Perintah                       |
| -------------------------------------------- | ------------------------------ |
| Melihat log                                  | `docker compose logs -f api`   |
| Menerapkan perubahan `.env`                  | `docker compose up -d`         |
| Menerapkan perubahan kode                    | `docker compose up -d --build` |
| Menghentikan aplikasi, data tetap ada        | `docker compose down`          |
| Menghentikan aplikasi dan **menghapus data** | `docker compose down -v`       |

`docker compose restart` tidak membaca ulang `.env`.

### 2b. Tanpa Docker

Butuh Go 1.25 atau lebih baru dan MongoDB yang berjalan di `localhost:27017`.

```bash
go run . -role=seed
go run . -role=api
```

Buka <http://localhost:3000/api/v1/health>. Jawabannya harus `"success":true`. Tekan `Ctrl+C` untuk menghentikan server.

### Tentang seed

Seed mengisi role, sepuluh genre awal, dan akun admin, dan aman dijalankan berulang kali. Jalankan seed **sebelum** server, karena daftar role hanya dibaca saat server menyala. Kalau urutannya terbalik, admin ditolak 403 sampai server dinyalakan ulang.

### Konfigurasi lain

Seluruh variabel ada di `.env.example`, dan nilai bawaannya bisa langsung dipakai. Yang mungkin perlu diubah:

| Variabel                      | Keterangan                                                                        |
| ----------------------------- | --------------------------------------------------------------------------------- |
| `APP_PORT`                    | Port server tanpa Docker. Dengan Docker, ubah `ports` di `docker-compose.yml`     |
| `MONGO_URI`, `MONGO_DATABASE` | Alamat dan nama database. Di Docker, `MONGO_URI` diatur oleh `docker-compose.yml` |
| `APP_TIMEZONE`                | Zona waktu untuk filter tanggal jadwal, bawaannya `Asia/Jakarta`                  |
| `SWAGGER_ENABLED`             | `true` untuk menyalakan Swagger UI                                                |

### Pengujian

Unit test tidak butuh database:

```bash
go test ./...
```

Integration test butuh MongoDB di `localhost:27017`. Nama database wajib berakhiran `_test` karena isinya dikosongkan:

```bash
MONGO_DATABASE=teaterku_test go test -tags integration ./tests/integration
```

Di PowerShell:

```powershell
$env:MONGO_DATABASE = "teaterku_test"; go test -tags integration ./tests/integration; Remove-Item Env:MONGO_DATABASE
```

Pengujian API dengan Postman dijelaskan di [docs/postman](docs/postman/README.md).

## Dokumentasi API

Isi `SWAGGER_ENABLED=true` di `.env`, lalu nyalakan ulang server (dengan Docker: `docker compose up -d`). Setelah itu buka:

- Dengan Docker: <http://localhost:8080/swagger/index.html>
- Tanpa Docker: <http://localhost:3000/swagger/index.html>

Dengan nilai `false`, alamat itu dijawab 404.

Untuk mencoba endpoint bertanda gembok:

1. Jalankan `POST /auth/login` dengan akun admin dari seeder, lalu salin `access_token`.
2. Tekan **Authorize** dan isi `Bearer <access_token>`, termasuk kata `Bearer` dan spasinya.
3. Ambil `id` genre dari `GET /genres` untuk mengisi `genre_id` saat menambah film.

Isi Swagger berasal dari komentar `// @...` di `app/service`. Setelah mengubahnya, jalankan `go tool swag init` dan commit folder `docs/`.

Semua endpoint diawali `/api/v1`. Endpoint yang butuh login memakai header `Authorization: Bearer <access_token>`.

| Method                   | Endpoint                                                         | Akses              | Status   |
| ------------------------ | ---------------------------------------------------------------- | ------------------ | -------- |
| GET                      | `/health`                                                        | Publik             | Selesai  |
| POST                     | `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | Publik             | Selesai  |
| GET                      | `/auth/me`                                                       | Login              | Selesai  |
| GET, PATCH               | `/users`, `/users/:id/role`                                      | Admin              | Selesai  |
| GET                      | `/movies`, `/movies/:id`                                         | Publik             | Selesai  |
| POST, PUT, PATCH, DELETE | `/movies`, `/movies/:id`                                         | Admin              | Selesai  |
| GET                      | `/genres`                                                        | Publik             | Selesai  |
| POST, PUT, DELETE        | `/genres`, `/genres/:id`                                         | Admin              | Selesai  |
| GET, POST                | `/studios`                                                       | Admin              | Kerangka |
| GET                      | `/showtimes`                                                     | Publik             | Kerangka |
| POST, PATCH, DELETE      | `/showtimes`, `/showtimes/:id`                                   | Admin              | Kerangka |
| GET                      | `/showtimes/:id/seats`                                           | Login              | Kerangka |
| POST                     | `/reservations`                                                  | Login              | Kerangka |
| GET                      | `/reservations/mine`                                             | Login              | Kerangka |
| GET                      | `/reservations/:id`                                              | Pemilik atau admin | Kerangka |
| PATCH                    | `/reservations/:id`                                              | Pemilik            | Kerangka |
| GET                      | `/reservations`                                                  | Admin              | Kerangka |
| GET                      | `/reports/occupancy`, `/reports/revenue`                         | Admin              | Kerangka |

Endpoint kerangka belum memeriksa login. Kolom Akses pada baris itu adalah rencananya.

Contoh respons:

```json
{ "success": true, "message": "film berhasil dibuat", "data": {} }
```

```json
{
  "success": false,
  "code": "VALIDATION_ERROR",
  "message": "validasi gagal",
  "fields": { "title": "wajib diisi" },
  "request_id": "10338117-..."
}
```

## Rancangan Database

Data disimpan dalam delapan koleksi MongoDB. Kursi disimpan langsung di dalam dokumen reservasi, dan ringkasan film serta studio disalin ke jadwal supaya bisa ditampilkan tanpa menggabungkan koleksi.

```mermaid
erDiagram
    ROLES ||--o{ USERS : "dimiliki"
    USERS ||--o{ REFRESH_TOKENS : "punya"
    USERS ||--o{ RESERVATIONS : "membuat"
    GENRES ||--o{ MOVIES : "mengelompokkan"
    MOVIES ||--o{ SHOWTIMES : "punya jadwal"
    STUDIOS ||--o{ SHOWTIMES : "tempat tayang"
    SHOWTIMES ||--o{ RESERVATIONS : "dipesan"

    ROLES {
        string _id PK "admin, user"
        string description
        array permissions "disarangkan"
    }
    USERS {
        ObjectID _id PK
        string username UK
        string email UK
        string password "hash bcrypt"
        string role FK
        bool is_active
        date created_at
    }
    REFRESH_TOKENS {
        ObjectID _id PK
        ObjectID user_id FK
        string token_hash UK
        date expires_at "TTL index"
        date revoked_at
        date created_at
    }
    GENRES {
        ObjectID _id PK
        string name UK
        date created_at
        date deleting_at "sementara, saat dihapus"
    }
    MOVIES {
        ObjectID _id PK
        string title
        string description
        string poster_url
        int duration_minutes
        object genre FK "_id, name"
        date created_at
        date updated_at
        date deleted_at "soft delete"
    }
    STUDIOS {
        ObjectID _id PK
        string name UK
        int rows
        int seats_per_row
        date created_at
    }
    SHOWTIMES {
        ObjectID _id PK
        object movie FK "_id, title, duration_minutes"
        object studio FK "_id, name, rows, seats_per_row"
        date start_time
        date end_time
        array time_slots "unik per studio"
        int price
        string status "scheduled, cancelling, cancelled"
        int version
        date created_at
    }
    RESERVATIONS {
        ObjectID _id PK
        ObjectID user_id FK
        object showtime FK "_id, movie_title, studio_name, start_time"
        array seats "unik per jadwal"
        int price_per_seat
        int total_price
        string status "confirmed, cancelled"
        date created_at
        date cancelled_at
    }
```

### Mencegah Pemesanan Ganda

Bagian ini masih rancangan dan dibuat bersama fitur reservasi.

Memeriksa kursi lalu menyimpan reservasi dalam dua langkah tidak aman: dua permintaan bisa sama-sama lolos pemeriksaan. Karena itu penjagaannya akan diserahkan ke database, lewat index unik pada pasangan jadwal dan kursi yang hanya berlaku untuk reservasi aktif. Jika salah satu kursi sudah dipesan, seluruh reservasi ditolak dengan `409 Conflict`. Saat reservasi dibatalkan, kursinya otomatis bisa dipesan lagi.

## Struktur Proyek

```
app/
  model/         entitas, request, dan response
  repository/    akses data ke MongoDB
  service/       aturan bisnis dan penerima request
config/          environment, logger, perakitan aplikasi
database/        koneksi MongoDB
docs/            hasil generate Swagger, gambar ERD
  postman/       koleksi Postman dan cara memakainya
helper/          respons, error, validasi, JWT
middleware/      autentikasi, hak akses, log request
route/           pemetaan URL
tests/           integration test dengan MongoDB sungguhan
main.go          titik masuk aplikasi
seed.go          data awal
```

Arah dependency: `route → service → repository → model`.

## Anggota dan Pembagian Kerja

| Nama | NIM | Sudah dikerjakan                                                                           | Berikutnya            |
| ---- | --- | ------------------------------------------------------------------------------------------ | --------------------- |
| Arya | 127 | Git Master, kerangka aplikasi, helper, koneksi database, film, Swagger, kerangka reservasi | Reservasi             |
| Isa  | 130 | Docker, koleksi Postman, kerangka dan aturan waktu studio dan jadwal tayang                | Studio, jadwal tayang |
| Ryan | 129 | Genre, kerangka laporan, gambar ERD                                                        | Laporan               |
| Fina | 128 | Keamanan (bcrypt, JWT, hak akses), auth, user dan role, unit test film                     | –                     |

## Sumber Bantuan

| Bagian                      | Alat bantu | Bantuan yang diberikan                                                               |
| --------------------------- | ---------- | ------------------------------------------------------------------------------------ |
| Rancangan sistem dan README | Claude     | Penyusunan rancangan, pengujian pola pencegah pemesanan ganda, dan penulisan dokumen |

## Referensi

- Modul Praktikum Pemrograman Backend Lanjut
- [Movie Reservation System, roadmap.sh](https://roadmap.sh/projects/movie-reservation-system)
- [yeboahd24/movie-reservation-system](https://github.com/yeboahd24/movie-reservation-system) sebagai referensi fitur
