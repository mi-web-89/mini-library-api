# Test Cases — mini-library-api

**Versi:** 1.0  
**Tanggal:** 2026-12-12  
**Basis analisis:** commit `c477a2d`  
**Scope:** 21 endpoint API v1, middleware, service, dan integrasi PostgreSQL  
**Status:** dokumen test case siap dieksekusi; tidak ada perubahan kode pada pembuatan dokumen ini.

---

## 1. Cara Pakai Dokumen

- Setiap file berisi test case untuk satu modul.
- Kolom **Expected** adalah kontrak yang dituju. Beberapa test akan gagal saat pertama dijalankan karena masih berupa regression test untuk bug yang sudah ditemukan.
- Jangan mengubah expected hanya agar test hijau. Perbaiki kode, bukan test.
- ID test case bersifat stabil dan bisa dipakai di issue tracker, laporan test, atau nama fungsi test.

---

## 2. Legend

### Prioritas

| Kode | Arti |
|---|---|
| **P0** | Wajib; keamanan, integritas data, atau alur utama |
| **P1** | Penting; CRUD dan aturan bisnis |
| **P2** | Pelengkap; konsistensi kontrak dan kenyamanan |

### Layer

| Kode | Arti | Alat |
|---|---|---|
| **H** | Handler contract test | `fiber.App.Test()` + mock Service |
| **S** | Service/repository test | `sqlmock` |
| **I** | Integration test | PostgreSQL asli |
| **E** | End-to-end API | App lengkap + DB test + fake external service |

### Referensi Bug

| ID | Ringkasan |
|---|---|
| BUG-01 | Rent untuk buku tidak ada / stok 0 tidak ditolak eksplisit |
| BUG-02 | `books: []` lolos validasi dan menghasilkan 201 tanpa rent |
| BUG-03 | Query `sort` diteruskan mentah ke `ORDER BY` (SQL injection) |
| BUG-04 | Endpoint `/books/category/:id` membaca parameter yang salah |
| BUG-05 | Login gagal menghasilkan 500 dan pesan berbeda (enumerasi akun) |
| BUG-06 | Update stok ke 0 diabaikan oleh GORM |
| BUG-07 | `Last()` setelah `Create` berpotensi mengambil record yang salah |
| BUG-08 | `response.Data[0]` RajaOngkir tanpa cek panjang |
| BUG-09 | Duplikat unik menghasilkan 500, bukan 409 |
| BUG-10 | Edit profil menghapus foto lama tanpa cek ID kosong |
| BUG-11 | Role admin di JWT bisa basi |
| BUG-12 | Pagination tanpa batas atas / nilai negatif |
| BUG-13 | Status rent tidak divalidasi; fee disalin per buku |
| BUG-14 | `Scan()` enum memakai type assertion tanpa cek |
| BUG-15 | Password >72 byte tidak divalidasi |
| BUG-16 | Buku bisa dihapus saat masih ada rent aktif |

---

## 3. Environment Test

| Komponen | Nilai test |
|---|---|
| Go | 1.27 |
| Database | PostgreSQL 16 (Docker/testcontainers) |
| `JWT_SECRET_KEY` | `test-secret-key` |
| `JWT_EXPIRE_DURATION` | `60` menit |
| Cloudinary | Fake `fileupload.Uploader` |
| RajaOngkir | Fake service / `httptest.Server` |
| Log | Zap; dicek tidak membocorkan password/token |

### Setup database integration

1. Buat database khusus test, misalnya `mini_library_test`.
2. Buat enum `role` dan `rent_status` sebelum `AutoMigrate`.
3. Jalankan `AutoMigrate` untuk `User`, `Category`, `Book`, `Rent`.
4. Bersihkan data antar-test dengan `TRUNCATE ... RESTART IDENTITY CASCADE`.
5. Jangan memakai `drivers.MigrateDB()` karena memanggil `log.Fatalf`.
6. Integration test memakai build tag `//go:build integration`.
7. Jalankan `-p 1` sampai isolasi database stabil.

### File test

| File | Kegunaan |
|---|---|
| `testdata/cover.png` | PNG valid kecil |
| `testdata/cover.jpg` | JPEG valid kecil |
| `testdata/cover.txt` | Ekstensi tidak diizinkan |
| `testdata/fake.png` | File teks yang di-rename `.png` |
| file besar | Dibuat saat test dengan `t.TempDir()` |

---

## 4. Fixtures Minimal

Gunakan builder dengan nilai default yang bisa dioverride.

| Fixture | Data |
|---|---|
| `admin` | `admin@test.local` / `Admin123!`, role `admin` |
| `userA` | `user.a@test.local` / `User1234!`, role `user`, district `3894` |
| `userB` | `user.b@test.local` / `User1234!`, role `user` |
| `deletedUser` | User dengan `deleted_at` terisi |
| `categoryFiction` | `Fiction` |
| `categoryScience` | `Science` |
| `bookAvailable` | stok 1, category Fiction |
| `bookOutOfStock` | stok 0, category Fiction |
| `bookScience` | stok 5, category Science |
| `bookDeleted` | soft-deleted |
| `rentPendingA` | milik userA, status `pending` |
| `rentReturnedA` | milik userA, status `returned` |
| `rentCancelledA` | milik userA, status `cancelled` |
| `rentB` | milik userB, status `rented` |

### Fake service

- **Fake uploader:** bisa mengatur hasil sukses/gagal, mencatat file yang di-upload/dihapus.
- **Fake RajaOngkir:** mengembalikan fee `15000` atau error, mencatat request `origin/destination/courier`.
- **JWT config test:** secret dan expiry tetap agar token bisa dibuat/dicek.
- **Clock:** tidak perlu fake; `return_time` diuji dengan toleransi waktu.

---

## 5. Kontrak Global

### 5.1 Response envelope

```json
{
  "status": "success|failed",
  "message": "string",
  "data": {}
}
```

Yang harus diperiksa:

- `Content-Type: application/json`.
- `status` dan `message` selalu ada.
- `data` boleh `omitempty`, tetapi shape konsisten.
- Password, hash password, token, dan field internal tidak bocor.

### 5.2 Target status code

| Kondisi | Kode target |
|---|---|
| GET/PATCH/DELETE sukses | 200 |
| POST create sukses | 201 |
| JSON malformed / ID tidak valid | 400 |
| Token hilang, invalid, expired | 401 |
| Login gagal | 401 |
| Terautentikasi tetapi role tidak boleh | 403 |
| Resource tidak ditemukan / soft-deleted | 404 |
| Duplikat unik / konflik transisi state | 409 |
| Content-Type tidak didukung | 415 |
| Validasi field gagal | 422 |
| Rate limit | 429 |
| Error tak terduga | 500 |
| RajaOngkir/Cloudinary gagal | 502/503 (rekomendasi) |

**Perilaku saat ini yang berbeda dari target:** token hilang → 400, login gagal → 500, beberapa error service → 404, duplikat → 500. Test case memakai target di atas.

### 5.3 Authorization matrix

| Endpoint | Public | User | Admin |
|---|---|---|---|
| `POST /auth/register` | ✅ | — | — |
| `POST /auth/login` | ✅ | — | — |
| `GET /profile` | — | ✅ | ✅ |
| `PATCH /profile/edit` | — | ✅ | ✅ |
| `GET /categories`, `GET /categories/:id` | — | ✅ | ✅ |
| `POST/PATCH/DELETE /categories` | — | — | ✅ |
| `GET /books`, `GET /books/:id`, `GET /books/category/:id` | — | ✅ | ✅ |
| `POST/PATCH/DELETE /books` | — | — | ✅ |
| `GET /rents` | — | — | ✅ |
| `GET /rents/me` | — | ✅ | ✅ |
| `POST /rents` | — | ✅ | ✅ |
| `GET /rents/:id` | — | ✅ hanya miliknya | ✅ semua |
| `PATCH/DELETE /rents/:id` | — | — | ✅ |

---

## 6. Shared Test Suites

Suite ini dipakai ulang di banyak endpoint.

### S1 — Token & Authentication

| ID | Skenario | Expected |
|---|---|---|
| S1-1 | Tanpa header `Authorization` | 401 |
| S1-2 | `Authorization: Bearer` kosong | 401 |
| S1-3 | Token acak / malformed | 401 |
| S1-4 | Token expired | 401 |
| S1-5 | Signature diubah | 401 |
| S1-6 | `alg=none` atau algoritma salah | 401 |
| S1-7 | Token valid milik user yang sudah dihapus | 401/404 sesuai kontrak endpoint |

### S2 — Role & Authorization

| ID | Skenario | Expected |
|---|---|---|
| S2-1 | User biasa mengakses endpoint admin | 403 |
| S2-2 | Admin mengakses endpoint user | 200 data milik sendiri |
| S2-3 | Admin diturunkan di DB, memakai token lama | 403 (saat ini masih 200; BUG-11) |
| S2-4 | User A mengakses resource milik user B | 403 |

### S3 — Path ID

| ID | Input | Expected |
|---|---|---|
| S3-1 | `abc` | 400 |
| S3-2 | `-1` | 400 |
| S3-3 | `1.5` | 400 |
| S3-4 | Angka overflow | 400 |
| S3-5 | ID valid tetapi tidak ada | 404 |
| S3-6 | ID milik record soft-deleted | 404 |

### S4 — Request Body & Content-Type

| ID | Skenario | Expected |
|---|---|---|
| S4-1 | JSON malformed | 400 |
| S4-2 | Body kosong | 400/422 |
| S4-3 | Content-Type tidak cocok | 400/415 |
| S4-4 | Field tambahan (`role`, `user_id`, `fee`) | Diabaikan |
| S4-5 | Body melebihi limit | 413 |
| S4-6 | `null` untuk field wajib | 422 |

### S5 — Validasi Field

| ID | Skenario | Expected |
|---|---|---|
| S5-1 | Setiap field required dihilangkan satu per satu | 422, `data` menyebut field |
| S5-2 | String kosong / hanya spasi | 422 |
| S5-3 | Tipe salah / angka negatif untuk `uint` | 400/422 |
| S5-4 | Panjang melebihi batas | 422 |
| S5-5 | Duplikat nilai unik | 409 |
| S5-6 | Enum/allowlist tidak valid | 422 |

### S6 — Pagination, Search, Sort

| ID | Skenario | Expected |
|---|---|---|
| S6-1 | Tanpa query | `page=1`, `limit=10` |
| S6-2 | `page=2&limit=5` | Offset dan jumlah row benar |
| S6-3 | `page=0&limit=0` | Memakai default |
| S6-4 | `page=-1` | 400 |
| S6-5 | `limit=-1` | 400 |
| S6-6 | `limit=1000` | Dibatasi max (misal 100) atau 400 |
| S6-7 | `page=abc` / `limit=abc` | 400 (rekomendasi; saat ini default) |
| S6-8 | Page melewati halaman terakhir | `rows: []`, total tetap |
| S6-9 | Search cocok / tidak cocok | Row dan total sesuai |
| S6-10 | `sort=name asc`, `sort=id desc` | Urutan benar |
| S6-11 | `sort=(case when ... then pg_sleep(5) else id end)` | 400, tidak dieksekusi (BUG-03) |
| S6-12 | `sort=kolom_tidak_ada` | 400 |
| S6-13 | Record soft-deleted | Tidak masuk rows dan total |
| S6-14 | `total_rows` dan `total_pages` | Sesuai jumlah data |

### S7 — Security

| ID | Skenario | Expected |
|---|---|---|
| S7-1 | SQLi di email, search, sort, courier, filename | Tidak ada bypass; 4xx atau hasil aman |
| S7-2 | Payload XSS di nama/deskripsi | Tersimpan literal, response JSON ter-escape |
| S7-3 | IDOR antar-user | 403 |
| S7-4 | Mass assignment `role`, `user_id`, `fee`, `return_time` | Diabaikan |
| S7-5 | Password/hash/token di response dan log | Tidak ada |
| S7-6 | Brute force login | 429 setelah rate limit ditambahkan |
| S7-7 | JWT tampering / alg none | 401 |
| S7-8 | Helmet headers | Header keamanan ada |
| S7-9 | CORS preflight | Sesuai keputusan; saat ini belum ada CORS |

### S8 — File Upload

| ID | Skenario | Expected |
|---|---|---|
| S8-1 | File wajib tidak dikirim | 422 |
| S8-2 | File opsional tidak dikirim | Data lama dipertahankan |
| S8-3 | PNG/JPEG valid | Sukses, URL dan public ID tersimpan |
| S8-4 | Ekstensi uppercase `.PNG` | Sukses |
| S8-5 | Ekstensi tidak diizinkan | 422 |
| S8-6 | File `.txt` di-rename `.png` | Sesuai keputusan MIME; minimal tercatat |
| S8-7 | File terlalu besar | 413/422 |
| S8-8 | Upload ke Cloudinary gagal | 500, DB tidak berubah |
| S8-9 | Hapus file lama gagal | 500/rollback; tidak ada orphan |
| S8-10 | DB gagal setelah upload | File baru dibersihkan; tidak ada orphan |
| S8-11 | ID file lama kosong | Tetap sukses |

### S9 — Business State

| ID | Skenario | Expected |
|---|---|---|
| S9-1 | Transisi status rent | Hanya transisi yang diizinkan |
| S9-2 | Stok berkurang/bertambah | Tepat satu kali per rent |
| S9-3 | Dua request menyewa stok terakhir | Satu sukses, satu 409/422; stok 0 |
| S9-4 | Soft delete resource yang masih dipakai | 409 atau perilaku yang disepakati |
| S9-5 | Transaksi gagal di tengah | Semua perubahan rollback |
| S9-6 | `return_time` dan `fee` | Sesuai durasi dan hasil RajaOngkir |

---

## 7. Index Test Case

| Modul | Endpoint | File | Fokus |
|---|---|---|---|
| Auth | 2 | [auth.md](auth.md) | Register, login, JWT, keamanan kredensial |
| Users | 2 | [users.md](users.md) | Profil, upload foto, validasi |
| Categories | 5 | [categories.md](categories.md) | CRUD, pagination, duplikat, role |
| Books | 6 | [books.md](books.md) | CRUD, filter kategori, upload, stok |
| Rents | 6 | [rents.md](rents.md) | Create, stok, transaksi, status, ownership |
| Global | — | [global.md](global.md) | Envelope, header, 404/405, rate limit, panic |

### Implementasi Unit/Service

- Phase 2 — service unit test dengan `sqlmock`: [service-unit.md](service-unit.md). Berisi inventory test, coverage, dan temuan P2-F01 s.d. P2-F05.

---

## 8. Urutan Eksekusi

1. **Baseline:** perbaiki mock dan test register yang merah; `go build`, `go vet`, `go test` harus hijau.
2. **Shared helpers:** fixture builder, fake uploader, fake RajaOngkir, JWT helper, DB setup.
3. **Auth:** service + handler + integration duplicate.
4. **Categories:** CRUD + pagination.
5. **Books:** CRUD + kategori + upload + stok 0.
6. **Rents:** create, stok, transaksi, status, ownership.
7. **Global/security:** JWT, header, 404/405, rate limit.
8. **CI:** unit dan integration dipisah; coverage dilaporkan.

---

## 9. Exit Criteria

- Semua test P0 lulus.
- Semua endpoint punya minimal satu test sukses dan satu test error.
- Semua bug BUG-01 s.d. BUG-16 punya regression test.
- `go test ./... -race -count=1` hijau.
- `-shuffle=on` hijau (tidak ada ketergantungan urutan).
- Unit test selesai < 2 menit; integration < 5 menit.
- Coverage awal minimal 60%, target berikutnya 75%.
- Service inti (`auth`, `rents`, `books`) minimal 80%.
- CI wajib lulus sebelum merge.

---

## 10. Matriks CI

| Job | Perintah | Database |
|---|---|---|
| Static | `gofmt -l .`, `go vet ./...`, `go build ./...` | — |
| Unit | `go test ./... -race -coverprofile=coverage.out` | — |
| Integration | `go test -tags=integration ./... -race` | PostgreSQL service |
| Coverage | `go tool cover -func=coverage.out` | — |
| Sonar | kirim `coverage.out` dan report test | — |

---

## 11. Traceability Bug → Test

| Bug | Test case utama |
|---|---|
| BUG-01 | RENT-CREATE-06, RENT-CREATE-07 |
| BUG-02 | RENT-CREATE-03 |
| BUG-03 | CAT-LIST-10, BOOK-LIST-08, RENT-LIST-06, S6-11 |
| BUG-04 | BOOK-CAT-01 |
| BUG-05 | AUTH-LOGIN-02, AUTH-LOGIN-03 |
| BUG-06 | BOOK-UPDATE-03, `TestUpdate_StockToZero`, `TestCreate_StockOne` |
| BUG-07 | Service test `Last()` di auth/books/categories |
| BUG-08 | RENT-CREATE-16 |
| BUG-09 | AUTH-REG-02, CAT-CREATE-06, USR-EDIT-10 |
| BUG-10 | USR-EDIT-07, USR-EDIT-08 |
| BUG-11 | S2-3, GLO-16 |
| BUG-12 | S6-4, S6-5, S6-6 |
| BUG-13 | RENT-CREATE-02, RENT-UPDATE-07, RENT-UPDATE-05 |
| BUG-14 | Unit test model `Scan`/`Value` |
| BUG-15 | AUTH-REG-07, `TestRegister_PasswordTooLong` |
| BUG-16 | BOOK-DELETE-07, `TestDelete_WithActiveRent` |

Temuan baru dari Phase 2 (pagination count, error Count, delete no-op, re-read setelah update, metadata `/rents/me`) dicatat sebagai **P2-F01 s.d. P2-F05** di [service-unit.md](service-unit.md#6-temuan-baru-phase-2). Belum masuk daftar BUG-01 s.d. BUG-16 karena keputusan perbaikannya belum diambil.

---

## 12. Decision Log

Keputusan berikut perlu dikonfirmasi sebelum test dianggap final:

| Topik | Pertanyaan |
|---|---|
| PATCH semantics | Apakah `PATCH /books/:id` dan `/profile/edit` boleh parsial, atau semua field wajib? |
| Transisi rent | Matriks status mana saja yang valid? |
| Hapus kategori | Boleh jika masih ada buku, atau 409? |
| Hapus buku | Boleh jika masih ada rent aktif, atau 409? |
| Fee multi-buku | Fee per buku atau sekali per transaksi? |
| Email | Case-sensitive atau dinormalisasi lowercase? |
| Token hilang | 400 atau 401? |
| Pagination max | Batas maksimal limit berapa? |
| Judul buku | Boleh duplikat atau harus unik? |
| Rate limit | Berapa percobaan dan durasi lockout? |
| External error | 500, 502, atau 503? |
| Role | Dari JWT saja atau dicek ulang ke DB? |
| `profile_picture_id` | Boleh tampil di response publik? |

---

## 13. Out of Scope

- Pengujian UI/web/mobile.
- Load test kapasitas produksi.
- Pengujian keamanan pihak ketiga (penetration test formal).
- Pengujian layanan Cloudinary dan RajaOngkir asli.
- Deployment dan infrastruktur produksi.
