# Go RBAC & IAM Starter Kit

Template backend **Go (Gin + GORM + PostgreSQL)** dengan sistem autentikasi **JWT**, keamanan password **bcrypt**, serta **Identity & Access Management (IAM)** berbasis **Role & Permission** (`User ↔ Role ↔ Permission`) lengkap dengan **in-memory permission cache (`sync.RWMutex`)** yang mudah dibongkar-pasang (*pluggable*).

Project ini dirancang sebagai **base / starter kit** untuk project-project baru agar Anda tidak perlu membangun ulang sistem login, role, permission, dan manajemen akses dari nol.

---

## Kegunaan & Fitur Utama

- **Permission-Based Access Control (`resource:action`):** Endpoint diproteksi berdasarkan izin aksi (misal `pages:create`, `pages:delete`, `iam:manage`), bukan hardcode nama role di router.
- **Role & Permission Fleksibel:** Buat role baru kapan saja (misal `editor`, `moderator`) dan atur permission-nya lewat API tanpa mengubah kode atau restart server.
- **Composable Middleware (`AND` & `OR`):**
  - `PermissionMiddleware("a", "b")` — wajib punya **semua** permission (logika **AND**).
  - `PermissionAnyMiddleware("a", "b")` — cukup punya **salah satu** permission (logika **OR**).
- **Real-Time Permission + Cache Ringan:** Evaluasi permission mengambil dari cache di RAM (`sync.RWMutex`) dan otomatis di-invalidate saat admin mengubah role/permission, sehingga pencabutan akses langsung berlaku seketika tanpa membebani database.
- **Arsitektur Cache Bongkar-Pasang:** Menggunakan interface `PermissionCacheStore`, sehingga mudah ditukar dari In-Memory ke Redis jika aplikasi di-scale ke multi-server.
- **Keamanan Password `bcrypt`:** Password di-hash menggunakan `golang.org/x/crypto/bcrypt` saat seeding, pembuatan user, dan verifikasi login.
- **Full CRUD IAM & Swagger UI:** Tersedia endpoint manajemen User, Role, dan Permission lengkap dengan dokumentasi interaktif Swagger.

---

## Tech Stack

- **Bahasa:** Go (`go 1.25.0`)
- **Web Framework:** [Gin](https://github.com/gin-gonic/gin)
- **ORM & Database:** [GORM](https://gorm.io/) + PostgreSQL
- **Auth & Security:** `golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt`
- **API Docs:** [Swaggo / gin-swagger](https://github.com/swaggo/gin-swagger)

---

## Struktur Direktori

```text
.
├── config/          # Load .env, inisialisasi JWTKey, dan koneksi PostgreSQL
├── docs/            # Dokumentasi Swagger hasil generate (swag init)
├── handler/         # HTTP handler (login, pages contoh, dan CRUD IAM)
├── iam/             # Helper bcrypt & PermissionCacheStore (in-memory cache + test)
├── middleware/      # AuthMiddleware, RoleMiddleware, PermissionMiddleware (AND/OR)
├── migrate/         # Script AutoMigrate tabel & seeder awal
├── models/          # Struct GORM (User, Role, Permission) & JWTClaim
├── router/          # Konfigurasi routing Gin & pemasangan middleware
├── test/            # Data seeder awal (permissions, roles, default users)
├── .env.example     # Contoh konfigurasi environment
└── main.go          # Entry point aplikasi (port :8700)
```

---

## Cara Menjalankan Aplikasi

### 1. Prasyarat
- Go terpasang
- PostgreSQL aktif dan database sudah dibuat (misal `rbac_sandbox`)

### 2. Konfigurasi Environment
Salin `.env.example` menjadi `.env`, lalu sesuaikan koneksi database dan secret key JWT Anda:
```bash
cp .env.example .env
```
Isi `.env`:
```env
DB_URL="host=localhost user=admin password=password dbname=rbac_sandbox port=5432 sslmode=disable"
JWT_KEY="ganti-dengan-secret-key-yang-aman"
```

### 3. Jalankan Migrasi & Seeder Awal
Perintah ini akan membuat tabel `users`, `roles`, `permissions`, `user_roles`, dan `role_permissions`, serta mengisi data awal:
```bash
go run migrate/migrate.go
```

**Akun bawaan hasil seeder:**
| Username | Password | Role | Keterangan |
|---|---|---|---|
| `admin` | `password` | `admin` | Akses penuh termasuk manajemen IAM |
| `budi_admin` | `123` | `admin` | Akses penuh termasuk manajemen IAM |
| `andi_user` | `123` | `user` | Hanya memiliki `pages:read` dan `pages:create` |

**Permission bawaan hasil seeder:**
- `pages:read`, `pages:create`, `pages:update`, `pages:delete`
- `iam:read`, `iam:manage`

### 4. Jalankan Server
```bash
go run main.go
```
Server berjalan di `http://localhost:8700` dan dokumentasi interaktif tersedia di:
- **Swagger UI:** `http://localhost:8700/swagger/index.html`

---

## Tahapan Menggunakan & Mengatur IAM Setelah Aplikasi Berjalan

1. **Login sebagai Admin:**
   Kirim `POST /login` dengan body:
   ```json
   {
     "username": "admin",
     "password": "password"
   }
   ```
   Salin `token` dari response, lalu klik tombol **Authorize** di Swagger UI dan masukkan `Bearer <token>`.

2. **Cek Hak Akses Diri Sendiri:**
   Panggil `GET /iam/me` untuk melihat `user_id`, `username`, `roles`, dan daftar `permissions` aktif milik akun yang sedang login.

3. **Membuat Permission & Role Baru (Opsional):**
   - Tambah permission baru via `POST /iam/permissions` (misal `products:create`).
   - Buat role baru via `POST /iam/roles` (misal `editor`) sekaligus menetapkan daftar permission-nya.
   - Ubah permission milik role kapan saja via `PUT /iam/roles/{id}/permissions`.

4. **Membuat User Baru & Mengatur Role-nya:**
   - Buat user baru via `POST /iam/users` (password otomatis di-hash `bcrypt`, dan role bisa langsung ditetapkan).
   - User baru **otomatis mewarisi** seluruh permission dari role yang diberikan—admin tidak perlu menempelkan permission satu per satu ke user.
   - Jika suatu saat jabatan/akses user berubah, cukup panggil `PUT /iam/users/{id}/roles`.

---

## Daftar Endpoint

### Auth & Publik
| Method | Path | Akses | Deskripsi |
|---|---|---|---|
| `POST` | `/login` | Publik | Login user (bcrypt) & dapatkan JWT token |
| `GET` | `/public/pages` | Publik | Contoh endpoint tanpa autentikasi |

### Contoh Resource Berbasis Permission (`/pages`)
| Method | Path | Permission Dibutuhkan | Deskripsi |
|---|---|---|---|
| `GET` | `/pages` | `pages:read` | Contoh read terproteksi |
| `POST` | `/pages` | `pages:create` | Contoh create terproteksi |
| `PUT` | `/pages/:id` | `pages:update` **ATAU** `pages:create` | Contoh `PermissionAnyMiddleware` (OR) |
| `DELETE` | `/pages/:id` | `pages:delete` | Contoh delete terproteksi |

*(Route `/user/pages` dan `/admin/pages/:id` juga tetap tersedia dengan guard `pages:create` dan `pages:delete`.)*

### Manajemen IAM (`/iam`)
| Method | Path | Permission Dibutuhkan | Deskripsi |
|---|---|---|---|
| `GET` | `/iam/me` | Login (JWT) | Cek role & permission user saat ini |
| `GET` | `/iam/permissions` | `iam:read` | List semua permission |
| `POST` | `/iam/permissions` | `iam:manage` | Buat permission baru |
| `PUT` | `/iam/permissions/:id` | `iam:manage` | Ubah nama/deskripsi permission |
| `DELETE` | `/iam/permissions/:id` | `iam:manage` | Hapus permission & bersihkan relasi |
| `GET` | `/iam/roles` | `iam:read` | List semua role beserta permission-nya |
| `POST` | `/iam/roles` | `iam:manage` | Buat role baru |
| `PUT` | `/iam/roles/:id` | `iam:manage` | Ubah nama role |
| `DELETE` | `/iam/roles/:id` | `iam:manage` | Hapus role & bersihkan relasi |
| `PUT` | `/iam/roles/:id/permissions` | `iam:manage` | Ganti daftar permission milik role |
| `GET` | `/iam/users` | `iam:read` | List semua user beserta role & permission |
| `POST` | `/iam/users` | `iam:manage` | Buat user baru (password di-hash bcrypt) |
| `DELETE` | `/iam/users/:id` | `iam:manage` | Hapus user & bersihkan relasi |
| `PUT` | `/iam/users/:id/roles` | `iam:manage` | Ganti role milik user |

---

## Penjelasan Teknis Pendukung

### 1. Model Data (`User ↔ Role ↔ Permission`)
```text
User ──(many2many: user_roles)──▶ Role ──(many2many: role_permissions)──▶ Permission
```
Setiap user bisa memiliki satu atau lebih role, dan setiap role memiliki kumpulan permission. Permission efektif user adalah gabungan unik dari seluruh permission milik role-nya.

### 2. Cara Menambah Modul Baru di Project Anda
1. Tambahkan permission baru di seeder (`test/test.go`) atau lewat API `POST /iam/permissions`, misalnya `"orders:read"` dan `"orders:create"`.
2. Daftarkan route baru di `router/router.go`:
   ```go
   ordersGroup := r.Group("/orders")
   ordersGroup.Use(middleware.AuthMiddleware())
   {
       ordersGroup.GET("", middleware.PermissionMiddleware("orders:read"), handler.ListOrders)
       ordersGroup.POST("", middleware.PermissionMiddleware("orders:create"), handler.CreateOrder)
   }
   ```

### 3. In-Memory Cache & Cara Ganti ke Redis (Bongkar-Pasang)
- Secara default, `iam.Cache` menggunakan `InMemoryPermissionCache` (`map[uint][]string` yang dilindungi `sync.RWMutex`), sehingga pembacaan paralel sangat cepat (*0 query DB* saat cache hit).
- Saat admin memanggil `PUT /iam/users/:id/roles` atau `DELETE /iam/users/:id`, cache user tersebut otomatis dihapus (`InvalidateUser`). Saat permission atau role berubah, seluruh cache dibersihkan (`InvalidateAll`).
- Jika suatu saat aplikasi dijalankan di banyak server/container sekaligus, buat struct baru yang mengimplementasikan interface `iam.PermissionCacheStore` (`Get`, `Set`, `InvalidateUser`, `InvalidateAll`) menggunakan Redis, lalu ganti `iam.Cache = NewRedisPermissionCache(...)` di `main.go` tanpa mengubah middleware maupun handler.

---

## Pengujian & Regenerasi Swagger

Jalankan unit test (dengan race detector) dan build check:
```bash
go test -race ./...
go build ./...
```

Jika Anda menambah atau mengubah anotasi Swagger pada handler, regenerasi dokumentasi dengan:
```bash
swag init
```
