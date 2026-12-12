# Test Cases — Global / Cross-Cutting

**Scope:** middleware, routing, envelope, security, observability  
**Shared suites:** lihat [README](README.md#6-shared-test-suites)

---

## Preconditions

- App test dibuat lewat route sebenarnya (`api.NewApp` atau helper test yang setara).
- Database test berisi fixture admin, userA, userB, dan resource terkait.
- Fake external service terpasang.
- Test tidak memanggil jaringan asli.

---

## 1. Routing & Error Contract

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| GLO-01 | P1 | H, E | `GET /api/v1/tidak-ada` | 404 JSON envelope; bukan text/plain |
| GLO-02 | P1 | H, E | `POST /api/v1/auth/login` dengan method yang salah, misalnya `GET` | 405 JSON envelope |
| GLO-03 | P2 | E | Request ke `/api/v1/categories/` (trailing slash) | Perilaku konsisten dengan tanpa slash |
| GLO-04 | P2 | E | Path dengan huruf besar (`/API/V1/BOOKS`) | Sesuai konfigurasi Fiber; dokumentasikan |
| GLO-05 | P1 | H, E | Response sukses dan error | `Content-Type: application/json`; `status`/`message` konsisten |
| GLO-06 | P2 | E | Request `OPTIONS` untuk CORS preflight | Sesuai keputusan; saat ini belum ada CORS |
| GLO-07 | P2 | E | Route root `/` | 404 JSON, bukan panic |

---

## 2. Authentication & Authorization

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| GLO-08 | P0 | H, E | Akses route protected tanpa header | 401 [S1-1] |
| GLO-09 | P0 | H, E | `Authorization: Bearer` kosong | 401 |
| GLO-10 | P0 | H, E | Token malformed/acak | 401 |
| GLO-11 | P0 | H, E | Token expired | 401 |
| GLO-12 | P0 | H, E | Signature token diubah | 401 |
| GLO-13 | P0 | H, E | Token `alg=none` / algoritma salah | 401 |
| GLO-14 | P0 | H, E | User biasa mengakses semua endpoint admin | 403 untuk masing-masing |
| GLO-15 | P0 | H, E | User A mengakses rent milik user B | 403 |
| GLO-16 | P1 | I | Admin diturunkan menjadi user di DB, memakai token lama | 403; saat ini masih 200 [BUG-11] |
| GLO-17 | P1 | I | Token valid untuk user yang sudah dihapus | 401/404 sesuai endpoint |

### Matriks role yang harus diuji

| Endpoint | User | Admin |
|---|---|---|
| `GET /profile` | 200 | 200 |
| `PATCH /profile/edit` | 200 | 200 |
| `GET /categories` | 200 | 200 |
| `POST/PATCH/DELETE /categories` | 403 | 200 |
| `GET /books` | 200 | 200 |
| `POST/PATCH/DELETE /books` | 403 | 200 |
| `GET /rents` | 403 | 200 |
| `GET /rents/me` | 200 | 200 |
| `POST /rents` | 200 | 200 |
| `GET /rents/:id` | 200 milik sendiri / 403 orang lain | 200 |
| `PATCH/DELETE /rents/:id` | 403 | 200 |

---

## 3. Security

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| GLO-18 | P0 | H, I | Kirim payload SQLi di email, search, sort, courier, nama, judul | Tidak ada bypass; tidak ada 500; query aman [S7-1] |
| GLO-19 | P1 | H | Kirim payload XSS di username, nama kategori, judul buku | Tersimpan literal; JSON ter-escape [S7-2] |
| GLO-20 | P0 | H | Mass assignment `role`, `user_id`, `fee`, `return_time` | Diabaikan [S7-4] |
| GLO-21 | P0 | H, E | Periksa response semua endpoint | Password/hash/token tidak bocor [S7-5] |
| GLO-22 | P1 | E | Periksa log request | Password/token tidak tercatat [S7-5] |
| GLO-23 | P1 | E | Brute force login berkali-kali | 429 setelah rate limit ditambahkan [S7-6] |
| GLO-24 | P1 | E | Periksa header Helmet | `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy` ada [S7-8] |
| GLO-25 | P2 | E | Body melebihi limit | 413 |
| GLO-26 | P2 | H, E | Handler sengaja panic (mis. fake service panic) | JSON 500; server tetap hidup |
| GLO-27 | P2 | E | Request dengan `Authorization` sangat panjang | 401, bukan panic/500 |

---

## 4. Pagination & Query Global

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| GLO-28 | P1 | H | `page=-1`, `limit=-1` pada list categories/books/rents | 400 [S6-4/S6-5] |
| GLO-29 | P1 | H | `limit=1000` pada list | Dibatasi max/400 [S6-6] |
| GLO-30 | P1 | H | `sort` injection pada semua list | 400; query tidak dieksekusi [S6-11] |
| GLO-31 | P2 | H | `page=abc`, `limit=abc` | 400 (rekomendasi) |
| GLO-32 | P2 | H | `search` berisi wildcard `%`/`_` | Perilaku didokumentasikan |
| GLO-33 | P1 | I | Record soft-deleted | Tidak muncul di list/detail [S6-13] |

---

## 5. Observability & Response

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| GLO-34 | P2 | E | Request sukses | Log berisi method, path, status, durasi |
| GLO-35 | P2 | E | Request error | Log tidak membocorkan stack trace ke client |
| GLO-36 | P2 | H, E | Periksa semua response | Tidak ada field internal (`password`, hash, `deleted_at` mentah bila tidak disepakati) |
| GLO-37 | P2 | E | Request ID | Jika ditambahkan, konsisten di log dan response |
| GLO-38 | P2 | E | Graceful shutdown | Server berhenti tanpa panic; koneksi DB ditutup |

---

## 6. External Service Failure

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| GLO-39 | P1 | H | Fake uploader error | 500; DB tidak berubah |
| GLO-40 | P1 | H | Fake RajaOngkir error | 502/500; tidak ada rent/stok berubah |
| GLO-41 | P1 | H | RajaOngkir mengembalikan `data: []` | 502; bukan panic [BUG-08] |
| GLO-42 | P2 | H | Cloudinary delete error | Sesuai kontrak endpoint; tidak ada panic |
| GLO-43 | P2 | H | Timeout external service | Error terkontrol; bukan hang |
