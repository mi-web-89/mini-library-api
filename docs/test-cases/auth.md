# Test Cases — Auth

**Endpoint:** 2  
**File:** `modules/auth/`, `api/handlers/auth.go`  
**Shared suites:** lihat [README](README.md#6-shared-test-suites)

---

## Preconditions

- Database test bersih atau berisi fixture yang disebut pada kasus.
- `JWT_SECRET_KEY=test-secret-key`, `JWT_EXPIRE_DURATION=60`.
- Handler test memakai mock `auth.Service`.
- Service test memakai `sqlmock` dengan pola `setupMockDB`.
- Integration test memakai PostgreSQL dengan enum `role`.

Payload register valid:

```json
{
  "username": "newuser",
  "email": "new@test.local",
  "password": "Password1!",
  "address": "Jl. Test No. 1",
  "province_id": 1,
  "city_id": 2,
  "district_id": 3
}
```

Payload login valid:

```json
{
  "email": "new@test.local",
  "password": "Password1!"
}
```

---

## 1. AUTH-REG — `POST /api/v1/auth/register`

**Akses:** public · **Priority:** P0 · **Layer:** H, S, I, E

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| AUTH-REG-01 | P0 | H, I, E | Kirim payload register valid | 201; `status=success`; `data.role=user`; password/hash tidak ada di response; row tersimpan |
| AUTH-REG-02 | P0 | S, I | Daftar dengan email yang sudah ada | 409; pesan field unik; saat ini 500 [BUG-09] |
| AUTH-REG-03 | P0 | S, I | Daftar dengan username yang sudah ada | 409 |
| AUTH-REG-04 | P0 | H | Hilangkan setiap field wajib satu per satu (`username`, `email`, `password`, `address`, `province_id`, `city_id`, `district_id`) | 422; `data` menyebut field yang gagal |
| AUTH-REG-05 | P1 | H | Email `bukan-email`, `a@`, `@b.com` | 422 |
| AUTH-REG-06 | P1 | H | Password: `<8` karakter; tanpa huruf besar; tanpa huruf kecil; tanpa angka; tanpa special char | 422 untuk masing-masing variasi |
| AUTH-REG-07 | P1 | H | Password 73 byte atau lebih | 422; saat ini berpotensi 500 [BUG-15] |
| AUTH-REG-08 | P1 | H | Username/address hanya berisi spasi | 422 |
| AUTH-REG-09 | P1 | H | `province_id`, `city_id`, atau `district_id` bernilai 0 | 422 |
| AUTH-REG-10 | P0 | H | Tambahkan `"role":"admin"` pada body | Field diabaikan; role tetap `user` |
| AUTH-REG-11 | P1 | H, I | Username/address berisi `' OR 1=1--` dan `<script>alert(1)</script>` | 201; tersimpan literal; response JSON ter-escape; tidak ada error SQL |
| AUTH-REG-12 | P1 | H | JSON malformed, body kosong, atau `Content-Type: text/plain` | 400 |
| AUTH-REG-13 | P0 | I | Dua request bersamaan dengan email sama | Satu 201, satu 409; hanya satu row |
| AUTH-REG-14 | P1 | S | Mock INSERT mengembalikan error | Return error; handler 500 generik; detail SQL tidak bocor |
| AUTH-REG-15 | P0 | I | Setelah register, baca row langsung dari DB | Kolom `password` berupa bcrypt hash, bukan plaintext |
| AUTH-REG-16 | P1 | H | Periksa response body | `data.password` dan hash tidak ada; field publik sesuai kontrak |
| AUTH-REG-17 | P2 | H | Kirim field tambahan `profile_picture`, `id`, `deleted_at` | Diabaikan; tidak masuk model |

### Catatan layer

- **S:** pastikan INSERT memakai 13 argumen; error INSERT; error query `Last` [BUG-07].
- **I:** uji unique constraint, hash password, dan race duplicate.
- **E:** jalankan lewat route sebenarnya, bukan hanya handler.

---

## 2. AUTH-LOGIN — `POST /api/v1/auth/login`

**Akses:** public · **Priority:** P0 · **Layer:** H, S, E

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| AUTH-LOGIN-01 | P0 | H, E | Login dengan email/password valid | 200; `data` token non-empty; `Content-Type: application/json` |
| AUTH-LOGIN-02 | P0 | H, S | Password salah | 401 dengan pesan generik; saat ini 500 [BUG-05] |
| AUTH-LOGIN-03 | P0 | H, S | Email tidak terdaftar | 401 dengan pesan **sama** dengan AUTH-LOGIN-02 [BUG-05] |
| AUTH-LOGIN-04 | P1 | S, I | Login sebagai user yang sudah soft-deleted | 401 |
| AUTH-LOGIN-05 | P1 | H | Email format invalid | 422 |
| AUTH-LOGIN-06 | P1 | H | Email atau password hilang | 422 |
| AUTH-LOGIN-07 | P1 | H | JSON malformed | 400 |
| AUTH-LOGIN-08 | P0 | H, I | Email `' OR 1=1--` atau password `' OR '1'='1` | 401; tidak ada bypass; tidak ada 500 |
| AUTH-LOGIN-09 | P1 | H | Password sangat panjang (>72 byte) | 401/422, bukan 500 |
| AUTH-LOGIN-10 | P1 | E | Lakukan percobaan login gagal berkali-kali | 429 setelah rate limit ditambahkan [S7-6] |
| AUTH-LOGIN-11 | P2 | H, I | Email memakai huruf besar/kecil berbeda (`User@test.local`) | Sesuai keputusan; dokumentasikan perilaku saat ini |
| AUTH-LOGIN-12 | P1 | H | Decode token hasil login | Claims `id`, `role` benar; `exp` sesuai `JWT_EXPIRE_DURATION`; tidak ada password |
| AUTH-LOGIN-13 | P1 | H | Login sukses lalu akses endpoint protected dengan token | 200; token valid |
| AUTH-LOGIN-14 | P1 | H | Login dengan user valid tetapi `JWT_SECRET_KEY` kosong | Perilaku error terkontrol; bukan panic |

### Catatan layer

- **H:** mock `Login` mengembalikan `bcrypt.ErrMismatchedHashAndPassword`; pastikan handler memetakan ke 401.
- **S:** verifikasi query `WHERE email = ?`, error record not found, compare password.
- **E:** login sukses → gunakan token untuk `GET /profile`.
