# Test Cases — Rents

**Endpoint:** 6  
**File:** `modules/rents/`, `api/handlers/rent.go`  
**Shared suites:** lihat [README](README.md#6-shared-test-suites)

---

## Preconditions

- Fixture `userA` (district `3894`), `userB`, `admin`.
- Fixture `bookAvailable` (stok 1), `bookOutOfStock` (stok 0), `bookScience` (stok 5).
- Fixture `rentPendingA`, `rentReturnedA`, `rentCancelledA`, `rentB`.
- Fake RajaOngkir mengembalikan fee `15000` dan mencatat request.
- Token userA, userB, admin, dan token invalid tersedia.

Payload create valid:

```json
{
  "books": [1],
  "duration": 3,
  "courier": "jne"
}
```

Payload update valid:

```json
{
  "status": "on_delivery"
}
```

---

## 1. RENT-LIST — `GET /api/v1/rents`

**Akses:** admin · **Priority:** P1 · **Layer:** H, S, I  
**Shared:** S1, S2, S6

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| RENT-LIST-01 | P1 | H, I | Admin, tanpa query | 200; `data` array rent |
| RENT-LIST-02 | P0 | H | User biasa | 403 |
| RENT-LIST-03 | P0 | H | Tanpa token | 401 |
| RENT-LIST-04 | P1 | H, I | Tidak ada rent | `data: []` |
| RENT-LIST-05 | P1 | H, I | `page=2&limit=5` | Jumlah row benar |
| RENT-LIST-06 | P0 | H, I | `search=jne`; `sort` injection | Search courier benar; injection 400 [BUG-03] |
| RENT-LIST-07 | P1 | I | Periksa relasi | `User`, `Book`, `Book.Category` ada; password tidak ada |
| RENT-LIST-08 | P1 | I | Rent soft-deleted | Tidak muncul |
| RENT-LIST-09 | P1 | H | `limit=-1`; `limit=1000` | 400/capped [BUG-12] |
| RENT-LIST-10 | P2 | H | Periksa response | Saat ini tidak ada metadata pagination; kontrak disepakati |
| RENT-LIST-11 | P2 | H | `sort=kolom_tidak_ada` | 400 |
| RENT-LIST-12 | P2 | H | `page=abc&limit=abc` | 400 (rekomendasi; saat ini default) |

---

## 2. RENT-MINE — `GET /api/v1/rents/me`

**Akses:** user/admin · **Priority:** P0 · **Layer:** H, S, I  
**Shared:** S1, S6, S7

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| RENT-MINE-01 | P0 | H, I | Token userA | 200; hanya rent milik userA |
| RENT-MINE-02 | P1 | H, I | Token admin | 200; hanya rent milik admin, bukan semua |
| RENT-MINE-03 | P0 | H, I | Token userB | Tidak melihat rent userA [S7-3] |
| RENT-MINE-04 | P0 | H | Tanpa token | 401 |
| RENT-MINE-05 | P1 | H, I | User tanpa rent | `data: []` |
| RENT-MINE-06 | P1 | H, I | `page/limit/search` | Berfungsi |
| RENT-MINE-07 | P2 | I | Token user yang sudah dihapus | 200 kosong atau 404 sesuai keputusan |
| RENT-MINE-08 | P1 | H | Query `?user_id=<userA>` | Diabaikan; tetap memakai ID dari token |
| RENT-MINE-09 | P2 | H | `sort` injection | 400 |
| RENT-MINE-10 | P2 | H | `limit=-1` | 400/capped |

---

## 3. RENT-GET — `GET /api/v1/rents/:id`

**Akses:** owner/admin · **Priority:** P0 · **Layer:** H, S  
**Shared:** S1, S3, S7

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| RENT-GET-01 | P0 | H, S | Token pemilik rent | 200; data rent lengkap |
| RENT-GET-02 | P1 | H, S | Token admin, rent milik user lain | 200 |
| RENT-GET-03 | P0 | H, S | Token userB, rent milik userA | 403; tidak ada data rent [S2-4] |
| RENT-GET-04 | P1 | H | ID `abc`, `-1`, `1.5`, overflow | 400 |
| RENT-GET-05 | P1 | S, I | ID tidak ada | 404 |
| RENT-GET-06 | P1 | S, I | Rent soft-deleted | 404 |
| RENT-GET-07 | P0 | H | Tanpa token | 401 |
| RENT-GET-08 | P2 | H | Route `/rents/me` | Tidak dianggap `:id`; tetap 200 |
| RENT-GET-09 | P1 | I | Response nested | `user`, `book`, `book.category` ada; password tidak ada |
| RENT-GET-10 | P2 | I | Token user yang tidak ada | 403/404 sesuai kontrak |

---

## 4. RENT-CREATE — `POST /api/v1/rents`

**Akses:** user/admin · **Priority:** P0 · **Layer:** H, S, I, E  
**Shared:** S1, S4, S5, S7, S9  
**Prasyarat:** fake RajaOngkir fee `15000`; `userA.district_id=3894`.

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| RENT-CREATE-01 | P0 | H, I, E | Satu buku stok 1, payload valid | 201; rent `pending`; `user_id` dari token; stok jadi 0; fee 15000; `return_time ≈ now + duration` |
| RENT-CREATE-02 | P1 | I | Dua buku berbeda | Dua rent dibuat; stok masing-masing berkurang satu; kebijakan fee disepakati [BUG-13] |
| RENT-CREATE-03 | P0 | H, I | `books: []` | 422; saat ini 201 tanpa membuat rent [BUG-02] |
| RENT-CREATE-04 | P1 | H | `books` tidak dikirim | 422 |
| RENT-CREATE-05 | P1 | H | `books: [0]` | 422 |
| RENT-CREATE-06 | P0 | I | Buku tidak ada | 4xx; tidak ada rent baru; stok tidak berubah [BUG-01] |
| RENT-CREATE-07 | P0 | I | Buku stok 0 | 4xx; tidak ada rent baru [BUG-01] |
| RENT-CREATE-08 | P1 | H | ID buku duplikat dalam satu request | 422 (rekomendasi); saat ini bisa membuat dua rent |
| RENT-CREATE-09 | P1 | H | `duration=0` / hilang | 422 |
| RENT-CREATE-10 | P1 | H | `courier` hilang, `foo`, atau `JNE` | 422; courier valid lowercase diterima |
| RENT-CREATE-11 | P0 | H | Tanpa token | 401 |
| RENT-CREATE-12 | P2 | H | Admin membuat rent | Diizinkan, sama seperti user |
| RENT-CREATE-13 | P1 | H | Body berisi `user_id`, `fee`, `return_time` | Nilai body diabaikan; ditimpa server [S7-4] |
| RENT-CREATE-14 | P1 | S, I | Profil token tidak ditemukan | 401/404; saat ini 500 |
| RENT-CREATE-15 | P1 | H | Fake RajaOngkir error | 502/500; tidak ada rent dan stok tetap |
| RENT-CREATE-16 | P1 | H | RajaOngkir mengembalikan `data: []` | 502; bukan panic [BUG-08] |
| RENT-CREATE-17 | P1 | I | Buku kedua gagal di tengah transaksi | Semua rollback; tidak ada rent/stok berubah [S9-5] |
| RENT-CREATE-18 | P0 | I | Dua request bersamaan, stok 1 | Satu 201, satu 409/422; stok 0; hanya satu rent [S9-3] |
| RENT-CREATE-19 | P1 | H | Periksa request ke RajaOngkir | `origin=3493`, `destination=district_id user`, `courier` sesuai |
| RENT-CREATE-20 | P1 | H, I | Periksa `return_time` | Dalam toleransi; satuan hari |
| RENT-CREATE-21 | P1 | H | Courier berisi SQLi | 422; fake RajaOngkir tidak dipanggil |
| RENT-CREATE-22 | P2 | H | Periksa response | 201 envelope sukses; keputusan apakah data berisi ID rent |
| RENT-CREATE-23 | P2 | I | Multi-buku dan fee | Keputusan: fee per buku atau total sekali |
| RENT-CREATE-24 | P2 | H | `duration` sangat besar | 422/400; tidak overflow |

### Catatan

- Handler menetapkan `ReturnTime` dan `Fee` sebelum memanggil service; body klien tidak boleh memengaruhinya.
- Service memakai transaksi; test integration harus memverifikasi rollback penuh.
- `response.Data[0]` RajaOngkir harus dicek panjangnya [BUG-08].

---

## 5. RENT-UPDATE — `PATCH /api/v1/rents/:id`

**Akses:** admin · **Priority:** P0 · **Layer:** H, S, I  
**Shared:** S1, S2, S3, S9

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| RENT-UPDATE-01 | P1 | H, I | `pending → on_delivery` | 200; status berubah; stok tetap |
| RENT-UPDATE-02 | P1 | H, I | `on_delivery → rented` | 200; stok tetap |
| RENT-UPDATE-03 | P1 | H, I | `rented → returned` | 200; `returned_at` terisi; stok +1 |
| RENT-UPDATE-04 | P1 | H, I | `pending → cancelled` | 200; stok +1 |
| RENT-UPDATE-05 | P0 | H, I | Update rent yang sudah `returned` | 409; stok tidak bertambah lagi; saat ini 404 |
| RENT-UPDATE-06 | P1 | H, I | Update rent yang sudah `cancelled` | 409; stok tidak bertambah lagi |
| RENT-UPDATE-07 | P0 | H | Status `foo` / enum tidak valid | 422; saat ini error service dipetakan 404 [BUG-13] |
| RENT-UPDATE-08 | P2 | H | Status `"RETURNED"` uppercase | 422 |
| RENT-UPDATE-09 | P1 | H | `status` hilang / JSON malformed | 422 / 400 |
| RENT-UPDATE-10 | P1 | H | ID invalid / tidak ada | 400 / 404 |
| RENT-UPDATE-11 | P0 | H | User biasa / tanpa token | 403 / 401 |
| RENT-UPDATE-12 | P1 | I | Matriks transisi status | Sesuai keputusan (lihat README decision log) |
| RENT-UPDATE-13 | P1 | I | Buku sudah soft-deleted saat return | Perilaku transaksi disepakati; stok tetap konsisten |
| RENT-UPDATE-14 | P0 | I | Dua request `returned` bersamaan | Stok hanya +1; butuh row lock [S9-2] |
| RENT-UPDATE-15 | P2 | H | Periksa response | Data rent terbaru dengan preload |
| RENT-UPDATE-16 | P1 | H | Error DB | 500; saat ini handler memetakan semua error ke 404 |

### Catatan

- Transisi status saat ini hanya mengecualikan `returned`/`cancelled` sebagai status sumber; target status tidak divalidasi.
- Update ke `returned`/`cancelled` menambah stok satu kali.

---

## 6. RENT-DELETE — `DELETE /api/v1/rents/:id`

**Akses:** admin · **Priority:** P1 · **Layer:** H, S, I  
**Shared:** S1, S2, S3

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| RENT-DELETE-01 | P1 | H, I | Rent `returned` | 200; soft delete |
| RENT-DELETE-02 | P1 | H, I | Rent `cancelled` | 200; soft delete |
| RENT-DELETE-03 | P1 | H, I | Rent `pending/on_delivery/rented` | 409; saat ini 404 |
| RENT-DELETE-04 | P1 | H | ID invalid / tidak ada | 400 / 404 |
| RENT-DELETE-05 | P2 | H, I | Hapus dua kali | 404 |
| RENT-DELETE-06 | P0 | H | User biasa / tanpa token | 403 / 401 |
| RENT-DELETE-07 | P1 | I | Setelah delete | Tidak muncul di list dan `/rents/me` |
| RENT-DELETE-08 | P1 | I | Stok setelah delete | Tidak berubah; stok sudah dikembalikan saat update status |
| RENT-DELETE-09 | P1 | I | Delete rent `returned` dua kali | Tidak menambah stok dua kali |
| RENT-DELETE-10 | P2 | I | Buku sudah soft-deleted | Perilaku disepakati |
| RENT-DELETE-11 | P2 | H | Periksa response | 200 envelope sukses |
| RENT-DELETE-12 | P2 | S | DB delete error | 500; saat ini dipetakan 404 |
