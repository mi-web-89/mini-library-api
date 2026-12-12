# Test Cases — Categories

**Endpoint:** 5  
**File:** `modules/categories/`, `api/handlers/categories.go`  
**Shared suites:** lihat [README](README.md#6-shared-test-suites)

---

## Preconditions

- Fixture `categoryFiction` dan `categoryScience`.
- Token `admin`, `userA`, dan token invalid tersedia.
- Database test bersih; soft-deleted category tersedia untuk kasus khusus.
- Kategori yang masih memiliki buku disiapkan untuk kasus delete.

Payload create/update valid:

```json
{
  "name": "History",
  "description": "Buku sejarah"
}
```

---

## 1. CAT-LIST — `GET /api/v1/categories`

**Akses:** user/admin · **Priority:** P1 · **Layer:** H, S, I  
**Shared:** S1, S6

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| CAT-LIST-01 | P1 | H, I | Request dengan token userA/admin | 200; `data` berisi `page`, `limit`, `total_rows`, `total_pages`, `rows` |
| CAT-LIST-02 | P0 | H, E | Tanpa token; token malformed/expired | 401 [S1] |
| CAT-LIST-03 | P1 | H | Tanpa query pagination | `page=1`, `limit=10` |
| CAT-LIST-04 | P1 | H, I | `page=2&limit=5` | Offset dan jumlah row benar |
| CAT-LIST-05 | P1 | H | `page=0&limit=0` | Memakai default |
| CAT-LIST-06 | P1 | H | `page=-1` | 400 [BUG-12] |
| CAT-LIST-07 | P1 | H | `limit=-1` | 400; saat ini bisa mengambil semua [BUG-12] |
| CAT-LIST-08 | P1 | H | `limit=1000` | Dibatasi max atau 400 [BUG-12] |
| CAT-LIST-09 | P2 | H | `page=abc&limit=abc` | 400 (rekomendasi; saat ini default) |
| CAT-LIST-10 | P0 | H, I | `sort=(case when ... then pg_sleep(5) else id end)` | 400; query tidak dieksekusi [BUG-03] |
| CAT-LIST-11 | P1 | H, I | `sort=name asc`; `sort=id desc` | Urutan benar |
| CAT-LIST-12 | P2 | H | `sort=kolom_tidak_ada` | 400 |
| CAT-LIST-13 | P1 | H, I | `search=Fic`; `search=TidakAda` | Match prefix; no-match menghasilkan `rows: []`, total 0 |
| CAT-LIST-14 | P1 | I | Ada kategori soft-deleted | Tidak muncul di rows dan total [S6-13] |
| CAT-LIST-15 | P2 | H | `search=%` atau `search=_` | Perilaku wildcard didokumentasikan |
| CAT-LIST-16 | P2 | H | `page` melewati halaman terakhir | `rows: []`, total tidak berubah |

### Catatan

- `utils.Paginate` memakai `Keyword` yang di-hardcode `name`; search menggunakan prefix `LIKE ?`, bukan contains.
- Count query di `Paginate` memakai repository tanpa context request; test integration tetap harus memastikan hasil konsisten.

---

## 2. CAT-GET — `GET /api/v1/categories/:id`

**Akses:** user/admin · **Priority:** P1 · **Layer:** H, S  
**Shared:** S1, S3

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| CAT-GET-01 | P1 | H, S | ID kategori valid | 200; data sesuai |
| CAT-GET-02 | P1 | H | `abc`, `-1`, `1.5`, overflow | 400 [S3] |
| CAT-GET-03 | P1 | H, S | ID valid tetapi tidak ada | 404 |
| CAT-GET-04 | P1 | S, I | Kategori soft-deleted | 404 |
| CAT-GET-05 | P0 | H | Tanpa token | 401 |
| CAT-GET-06 | P2 | H | Periksa response | Field `id`, `name`, `description`, timestamp ada |

---

## 3. CAT-CREATE — `POST /api/v1/categories`

**Akses:** admin · **Priority:** P1 · **Layer:** H, S, I  
**Shared:** S2, S4, S5

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| CAT-CREATE-01 | P1 | H, I | Admin, body valid | 201; data tersimpan dan response sesuai |
| CAT-CREATE-02 | P0 | H, E | User biasa | 403 [S2-1] |
| CAT-CREATE-03 | P0 | H, E | Tanpa token | 401 |
| CAT-CREATE-04 | P1 | H | `name` atau `description` hilang | 422 [S5-1] |
| CAT-CREATE-05 | P1 | H | JSON malformed | 400 |
| CAT-CREATE-06 | P1 | S, I | Nama sudah ada | 409; saat ini 500 [BUG-09] |
| CAT-CREATE-07 | P1 | H | `name` hanya spasi | 422 |
| CAT-CREATE-08 | P2 | H | `name` sangat panjang | 422/400; tambahkan batas max |
| CAT-CREATE-09 | P1 | H, I | `name`/`description` berisi SQLi/XSS | Tersimpan aman; response ter-escape [S7-1] |
| CAT-CREATE-10 | P2 | H | Field tambahan `id`, `created_at` | Diabaikan |
| CAT-CREATE-11 | P2 | S | Mock `Create` error | Handler 500 generik |
| CAT-CREATE-12 | P2 | S | Mock query `Last` error setelah create | Error dikembalikan; test [BUG-07] |

### Catatan

- Service `Create` memakai `Last(record)` setelah insert [BUG-07]; test service harus memverifikasi record yang dikembalikan adalah record yang baru dibuat.
- Handler memakai `ctx.Locals("validatedBody")`, bukan bind ulang.

---

## 4. CAT-UPDATE — `PATCH /api/v1/categories/:id`

**Akses:** admin · **Priority:** P1 · **Layer:** H, S, I  
**Shared:** S2, S3, S4, S5

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| CAT-UPDATE-01 | P1 | H, I | Admin, body valid, ID valid | 200; data berubah |
| CAT-UPDATE-02 | P2 | H, I | Update dengan nama yang sama seperti dirinya | 200 |
| CAT-UPDATE-03 | P1 | I | Nama sama dengan kategori lain | 409 |
| CAT-UPDATE-04 | P1 | H | ID `abc`, `-1`, `1.5` | 400 |
| CAT-UPDATE-05 | P1 | S, I | ID tidak ada / soft-deleted | 404 |
| CAT-UPDATE-06 | P0 | H | User biasa | 403 |
| CAT-UPDATE-07 | P0 | H | Tanpa token | 401 |
| CAT-UPDATE-08 | P1 | H | Field wajib hilang | 422 |
| CAT-UPDATE-09 | P1 | H | JSON malformed | 400 |
| CAT-UPDATE-10 | P2 | S | DB update error | 500; saat ini handler memetakan ke 404 |
| CAT-UPDATE-11 | P2 | H | Field tambahan | Diabaikan |

### Catatan

- `PATCH` saat ini berperilaku seperti full update karena DTO mewajibkan `name` dan `description`.

---

## 5. CAT-DELETE — `DELETE /api/v1/categories/:id`

**Akses:** admin · **Priority:** P1 · **Layer:** H, S, I  
**Shared:** S2, S3, S9

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| CAT-DELETE-01 | P1 | H, I | Admin, ID valid | 200; record soft-deleted |
| CAT-DELETE-02 | P1 | H | ID invalid | 400 |
| CAT-DELETE-03 | P1 | S, I | ID tidak ada | 404 |
| CAT-DELETE-04 | P2 | H, I | Hapus dua kali | 404 |
| CAT-DELETE-05 | P0 | H | User biasa | 403 |
| CAT-DELETE-06 | P0 | H | Tanpa token | 401 |
| CAT-DELETE-07 | P1 | I | Kategori masih punya buku | **Keputusan:** 409 atau soft delete diizinkan [S9-4] |
| CAT-DELETE-08 | P1 | I | Setelah delete | Row masih ada dengan `deleted_at`; tidak muncul di list |
| CAT-DELETE-09 | P2 | I, E | Buku yang memakai kategori terhapus | Perilaku relasi `Book.Category` sesuai keputusan |
| CAT-DELETE-10 | P2 | S | DB delete error | 500; saat ini handler memetakan ke 404 |
