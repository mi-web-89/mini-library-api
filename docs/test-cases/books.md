# Test Cases — Books

**Endpoint:** 6  
**File:** `modules/books/`, `api/handlers/books.go`  
**Shared suites:** lihat [README](README.md#6-shared-test-suites)

---

## Preconditions

- Fixture kategori `categoryFiction` dan `categoryScience`.
- Fixture `bookAvailable` (stok 1), `bookOutOfStock` (stok 0), `bookScience` (stok 5), `bookDeleted`.
- Token `admin`, `userA`, dan token invalid tersedia.
- Fake uploader dan file test tersedia.

Field multipart create/update:

| Field | Contoh |
|---|---|
| `title` | `Buku Test` |
| `description` | `Deskripsi buku` |
| `publisher` | `Penerbit Test` |
| `year` | `2024` |
| `stock` | `5` |
| `category_id` | ID `categoryFiction` |
| `file` | `cover.png` |

---

## 1. BOOK-LIST — `GET /api/v1/books`

**Akses:** user/admin · **Priority:** P1 · **Layer:** H, S, I  
**Shared:** S1, S6

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| BOOK-LIST-01 | P1 | H, I | Token valid, tanpa query | 200; pagination + rows; kategori ter-preload |
| BOOK-LIST-02 | P0 | H | Tanpa token / invalid | 401 |
| BOOK-LIST-03 | P1 | H | `page=1&limit=10` default | 10 row maksimal |
| BOOK-LIST-04 | P1 | H, I | `page=2&limit=5` | Offset dan jumlah row benar |
| BOOK-LIST-05 | P1 | H | `search=Buku` | Judul yang cocok muncul |
| BOOK-LIST-06 | P1 | H | `search=TidakAda` | `rows: []`, `total_rows: 0` |
| BOOK-LIST-07 | P1 | H | `sort=title asc`; `sort=id desc` | Urutan benar |
| BOOK-LIST-08 | P0 | H, I | `sort=(case when ... then pg_sleep(5) else id end)` | 400; tidak dieksekusi [BUG-03] |
| BOOK-LIST-09 | P1 | H | `page=-1`; `limit=-1` | 400 [BUG-12] |
| BOOK-LIST-10 | P1 | H | `limit=1000` | Dibatasi max atau 400 [BUG-12] |
| BOOK-LIST-11 | P1 | I | Ada buku soft-deleted | Tidak muncul di rows/total |
| BOOK-LIST-12 | P1 | H, I | Periksa relasi | `Category` terisi; `ImageLink`/`ImageID` sesuai |
| BOOK-LIST-13 | P2 | H | `search=%` atau `_` | Perilaku wildcard didokumentasikan |
| BOOK-LIST-14 | P2 | H | Search beda huruf besar/kecil | Perilaku `LIKE` Postgres didokumentasikan |

---

## 2. BOOK-GET — `GET /api/v1/books/:id`

**Akses:** user/admin · **Priority:** P1 · **Layer:** H, S  
**Shared:** S1, S3

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| BOOK-GET-01 | P1 | H, S | ID buku valid | 200; data + kategori + image |
| BOOK-GET-02 | P1 | H | ID `abc`, `-1`, `1.5`, overflow | 400 |
| BOOK-GET-03 | P1 | S, I | ID valid tetapi tidak ada | 404 |
| BOOK-GET-04 | P1 | S, I | Buku soft-deleted | 404 |
| BOOK-GET-05 | P0 | H | Tanpa token | 401 |

---

## 3. BOOK-CAT — `GET /api/v1/books/category/:id`

**Akses:** user/admin · **Priority:** P0 · **Layer:** H, S, I  
**Shared:** S1, S3, S6  
**Known bug:** handler membaca `categoryId`, route memakai `:id` [BUG-04].

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| BOOK-CAT-01 | P0 | H, I | Kategori valid yang berisi buku | 200; hanya buku kategori tersebut; **saat ini 400** [BUG-04] |
| BOOK-CAT-02 | P1 | H, I | Kategori valid tanpa buku | 200; `rows: []` |
| BOOK-CAT-03 | P1 | H | ID kategori `abc`, `-1`, `1.5` | 400 |
| BOOK-CAT-04 | P2 | H, I | Kategori tidak ada | 200 kosong atau 404 sesuai keputusan |
| BOOK-CAT-05 | P1 | H, I | `page/limit/search/sort` | Berfungsi seperti list |
| BOOK-CAT-06 | P0 | H | `sort` injection | 400 |
| BOOK-CAT-07 | P0 | H | Tanpa token | 401 |
| BOOK-CAT-08 | P1 | I | Buku soft-deleted dalam kategori | Tidak muncul |
| BOOK-CAT-09 | P2 | H | `/books/category` tanpa ID | 400, bukan panic |
| BOOK-CAT-10 | P1 | I | Total rows/pages | Hanya menghitung kategori tersebut |

### Catatan

- Tambahkan test yang memverifikasi `ctx.Params("id")` terbaca; gunakan route sebenarnya via `app.Test`, bukan handler langsung.
- Count pada `PaginateByBookCategory` sudah memfilter kategori; pastikan search juga konsisten.

---

## 4. BOOK-CREATE — `POST /api/v1/books`

**Akses:** admin · **Priority:** P1 · **Layer:** H, I, E  
**Shared:** S2, S4, S5, S8  
**Format:** `multipart/form-data`

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| BOOK-CREATE-01 | P1 | H, E | Admin, semua field valid + `cover.png` | 201; image URL/ID tersimpan; kategori benar |
| BOOK-CREATE-02 | P0 | H | User biasa | 403 |
| BOOK-CREATE-03 | P0 | H | Tanpa token | 401 |
| BOOK-CREATE-04 | P1 | H | Field valid tanpa `file` | 422; uploader tidak dipanggil |
| BOOK-CREATE-05 | P1 | H | `file=cover.txt` | 422 |
| BOOK-CREATE-06 | P1 | H | `file=cover.PNG` | 200/201 |
| BOOK-CREATE-07 | P1 | H | `file=fake.png` (isi teks) | Sesuai keputusan MIME; minimal tercatat |
| BOOK-CREATE-08 | P1 | H | Hilangkan `title`, `description`, `publisher`, `year`, `stock`, atau `category_id` | 422 |
| BOOK-CREATE-09 | P1 | H | `year=0` atau `stock=0` | 422 |
| BOOK-CREATE-10 | P2 | H, I | `category_id` tidak ada | 422/404; tambahkan validasi eksplisit |
| BOOK-CREATE-11 | P1 | H | Fake uploader error | 500; DB tidak berubah |
| BOOK-CREATE-12 | P1 | I | DB error setelah upload | 500; file baru dibersihkan [S8-10] |
| BOOK-CREATE-13 | P2 | H | Kirim JSON (bukan multipart) | 422 file not found |
| BOOK-CREATE-14 | P1 | H | File melebihi limit | 413/422 |
| BOOK-CREATE-15 | P1 | H | Judul/deskripsi berisi SQLi/XSS | Aman; response ter-escape |
| BOOK-CREATE-16 | P2 | H, I | Judul duplikat | Sesuai keputusan; saat ini tidak unique |
| BOOK-CREATE-17 | P2 | H | Content-Type multipart, nama field salah | 422 |

### Catatan

- Route memakai `ValidateBody` untuk multipart, lalu handler memanggil `ctx.FormFile("file")`. Test E2E harus memastikan body multipart tetap bisa dibaca setelah middleware.
- Service `Create` memakai `Last()` setelah insert [BUG-07].

---

## 5. BOOK-UPDATE — `PATCH /api/v1/books/:id`

**Akses:** admin · **Priority:** P1 · **Layer:** H, I, E  
**Shared:** S2, S3, S5, S8

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| BOOK-UPDATE-01 | P1 | H, I | Admin, semua field valid tanpa file | 200; image lama dipertahankan |
| BOOK-UPDATE-02 | P1 | H, I | Dengan `cover.png` baru | 200; fake uploader dipanggil; image lama dihapus |
| BOOK-UPDATE-03 | P0 | H, I | Update stok dari 5 menjadi 0 | 200; GET menampilkan stok 0; **saat ini stok tidak berubah** [BUG-06] |
| BOOK-UPDATE-04 | P1 | H | ID invalid | 400 |
| BOOK-UPDATE-05 | P1 | S, I | ID tidak ada / soft-deleted | 404 |
| BOOK-UPDATE-06 | P0 | H | User biasa | 403 |
| BOOK-UPDATE-07 | P0 | H | Tanpa token | 401 |
| BOOK-UPDATE-08 | P1 | H | Field wajib hilang | 422 (atau PATCH parsial — keputusan) |
| BOOK-UPDATE-09 | P1 | H | Ekstensi invalid | 422 |
| BOOK-UPDATE-10 | P1 | H | File terlalu besar | 413/422 |
| BOOK-UPDATE-11 | P1 | H | Upload error | 500; DB tidak berubah |
| BOOK-UPDATE-12 | P1 | H | Delete image lama error | 500; tidak ada orphan [S8-9] |
| BOOK-UPDATE-13 | P1 | I | DB update gagal setelah upload | 500; file baru dibersihkan [S8-10] |
| BOOK-UPDATE-14 | P2 | H | `category_id` tidak ada | 422 |
| BOOK-UPDATE-15 | P1 | H | `ImageID` lama kosong + file baru | 200; delete file lama tidak dipanggil |
| BOOK-UPDATE-16 | P1 | H | DB error | 500; saat ini handler memetakan ke 404 |

### Catatan

- `Update` memakai `Updates(&book)` dengan struct; field zero-value dilewati [BUG-06].
- Handler hanya menghapus image lama jika `ImageID != ""`; test guard ini.

---

## 6. BOOK-DELETE — `DELETE /api/v1/books/:id`

**Akses:** admin · **Priority:** P1 · **Layer:** H, I  
**Shared:** S2, S3, S9

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| BOOK-DELETE-01 | P1 | H, I | Admin, ID valid | 200; buku soft-deleted |
| BOOK-DELETE-02 | P1 | H | ID invalid | 400 |
| BOOK-DELETE-03 | P1 | S, I | ID tidak ada | 404 |
| BOOK-DELETE-04 | P2 | H, I | Hapus dua kali | 404 |
| BOOK-DELETE-05 | P0 | H | User biasa | 403 |
| BOOK-DELETE-06 | P0 | H | Tanpa token | 401 |
| BOOK-DELETE-07 | P1 | I | Buku masih punya rent aktif | 409 (keputusan; saat ini diizinkan) [BUG-16] |
| BOOK-DELETE-08 | P1 | H | Cloudinary delete error | Tetap 200 + log; perilaku saat ini |
| BOOK-DELETE-09 | P2 | H | `ImageID` kosong | Skip delete file |
| BOOK-DELETE-10 | P1 | I | Setelah delete | Tidak muncul di list; row soft-deleted |
| BOOK-DELETE-11 | P2 | I, E | Detail rent memakai buku terhapus | `Book` kosong; perilaku disepakati |
| BOOK-DELETE-12 | P2 | S | DB delete error | 500; saat ini dipetakan 404 |
