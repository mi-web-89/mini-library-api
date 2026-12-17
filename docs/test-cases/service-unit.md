# Phase 2 — Service Unit Tests (`sqlmock`)

**Status:** selesai  
**Scope:** `modules/auth`, `modules/users`, `modules/categories`, `modules/books`, `modules/rents`  
**Layer:** S (service/repository)  
**Tanggal:** 2026-12-16

---

## 1. Tujuan

Phase 2 mengunci perilaku service layer tanpa mengubah kode produksi:

- input service → output/error yang dikembalikan;
- query utama dan query relasi yang dijalankan GORM;
- propagasi error database;
- batas transaksi eksplisit (`BEGIN`/`COMMIT`/`ROLLBACK`);
- soft delete;
- characterization untuk bug yang belum diperbaiki.

Yang **tidak** diuji di phase ini: status HTTP, validasi handler, JWT middleware, Cloudinary, RajaOngkir, constraint PostgreSQL asli, dan race stok. Semua itu masuk phase handler/integration.

---

## 2. Cara Menjalankan

```sh
go test ./modules/... -count=1
go test ./modules/... -race -count=1
go test ./modules/... -shuffle=on -count=1

go test ./modules/... -coverprofile=/tmp/opencode/services.out -count=1
go tool cover -func=/tmp/opencode/services.out
```

Test dapat dijalankan tanpa database. Tidak ada perubahan pada kode produksi.

---

## 3. Hasil

| Package | Statement | Coverage | Test aktif | Skipped |
|---|---:|---:|---:|---:|
| `auth` | 20 | 100.0% | 10 | 1 |
| `users` | 14 | 100.0% | 7 | 0 |
| `categories` | 32 | 100.0% | 19 | 1 |
| `books` | 37 | 100.0% | 19 | 3 |
| `rents` | 66 | 100.0% | 30 | 4 |
| **Total** | **169** | **100.0%** | **85** | **9** |

Jumlah deklarasi test: **94** (85 aktif + 9 skipped).

Target awal (`auth/users/categories ≥90%`, `books ≥85%`, `rents ≥80%`) terlampaui. Coverage 100% berarti semua statement service pernah dieksekusi, bukan berarti semua kombinasi perilaku sudah benar.

---

## 4. Konvensi Test

- `setupMockDB(t)` membuat `sqlmock` baru per test dan memanggil `ExpectationsWereMet` di `t.Cleanup`.
- `SkipDefaultTransaction: true` mematikan transaksi implisit GORM. Transaksi eksplisit `rents` tetap menghasilkan `BEGIN`/`COMMIT`/`ROLLBACK`.
- `logger.Silent` mencegah log SQL error yang memang disengaja memenuhi output test.
- Argumen bisnis (`name`, `stock`, `status`, `user_id`, `book_id`, `courier`) diuji eksak. Timestamp/hash/deleted_at memakai `sqlmock.AnyArg()`.
- Regex query memakai prefix (`INSERT INTO "books"`, `SELECT * FROM "rents" WHERE`), bukan SQL penuh.
- Expectation transaksi dan preload dijaga berurutan. Urutan preload `rents` yang terverifikasi: main rent → `Book` → `Book.Category` → `User`.
- Test yang menguji bug belum diperbaiki memakai `t.Skip("BUG-XX: ...")`, bukan expected yang salah.

---

## 5. Inventory per Package

### 5.1 `auth` — 11 test (10 aktif, 1 skip)

| File | Test aktif | Skip | Fokus |
|---|---|---|---|
| `login_test.go` | `TestLogin_Success`, `TestLogin_UserNotFound`, `TestLogin_WrongPassword` | — | Query email, bcrypt cocok/tidak cocok. |
| `register_test.go` | `TestRegister_Success`, `TestRegister_ErrorOnInsert`, `TestRegister_ErrorOnLastQuery` | — | Insert user, hash password, `Last` setelah insert. |
| `hardening_test.go` | `TestRegister_PasswordTooLong`, `TestRegister_DuplicateKey`, `TestLogin_RecordNotFound`, `TestNew_WiresService` | `TestRegister_PasswordTooLongReturnsValidationError` | Error bcrypt, duplicate key, `gorm.ErrRecordNotFound`, wiring constructor. |

Mapping: `AUTH-REG-01`, `AUTH-REG-02`, `AUTH-REG-07`, `AUTH-REG-14`, `AUTH-REG-15`, `AUTH-LOGIN-01`, `AUTH-LOGIN-02`, `AUTH-LOGIN-03`, `AUTH-LOGIN-04`.

Catatan:
- `TestRegister_DuplicateKey` membuktikan service meneruskan `gorm.ErrDuplicatedKey`; pemetaan 409 tetap tanggung jawab handler (**BUG-09**).
- `TestRegister_PasswordTooLong` membuktikan password >72 byte gagal di bcrypt, bukan di validasi (**BUG-15**).

### 5.2 `users` — 7 test (7 aktif)

| File | Test | Fokus |
|---|---|---|
| `get_test.go` | `TestGetProfile_Success`, `TestGetProfile_NotFound`, `TestGetProfile_DBError` | `First` by ID, not found, error DB. |
| `update_test.go` | `TestUpdate_Success`, `TestUpdate_UpdateError`, `TestUpdate_GetAfterUpdateError`, `TestUpdate_DuplicateEmail` | `Updates`, re-read setelah update, error duplikat. |

Mapping: `USR-GET-01`, `USR-GET-04`, `USR-GET-05`, `USR-EDIT-01`, `USR-EDIT-10`, `USR-EDIT-13`.

Catatan: `TestUpdate_GetAfterUpdateError` menunjukkan update sudah dieksekusi walau service mengembalikan error karena re-read gagal.

### 5.3 `categories` — 20 test (19 aktif, 1 skip)

| File | Test aktif | Skip | Fokus |
|---|---|---|---|
| `getall_test.go` | `TestGetAll_Success`, `TestGetAll_Empty`, `TestGetAll_FindError`, `TestGetAll_CountErrorIgnored`, `TestGetAll_TotalCountIgnoresSearch` | — | Count + Find, empty rows, error Find, error Count ditelan, count global. |
| `get_test.go` | `TestGetByID_Success`, `TestGetByID_NotFound`, `TestGetByID_DBError` | — | `First` by ID. |
| `create_test.go` | `TestCreate_Success`, `TestCreate_InsertError`, `TestCreate_LastError` | `TestCreate_ConcurrentInsertReturnsWrongRow` | Insert + `Last`, error insert, error `Last`. |
| `update_test.go` | `TestUpdate_Success`, `TestUpdate_UpdateError`, `TestUpdate_GetAfterUpdateError`, `TestUpdate_DuplicateName` | — | `Updates` + re-read, error update, duplikat. |
| `delete_test.go` | `TestDelete_Success`, `TestDelete_NotFound`, `TestDelete_DeleteError`, `TestDelete_RowsAffectedZeroReturnsNil` | — | Get sebelum delete, soft delete, error delete, no-op delete. |

Mapping: `CAT-LIST-01`, `CAT-LIST-13`, `CAT-GET-01`, `CAT-GET-03`, `CAT-CREATE-01`, `CAT-CREATE-11`, `CAT-CREATE-12`, `CAT-UPDATE-01`, `CAT-UPDATE-10`, `CAT-DELETE-01`, `CAT-DELETE-03`, `CAT-DELETE-10`.

### 5.4 `books` — 22 test (19 aktif, 3 skip)

| File | Test aktif | Skip | Fokus |
|---|---|---|---|
| `get_test.go` | `TestGetByID_Success`, `TestGetByID_NotFound`, `TestGetByID_PreloadError` | — | Main query + preload `Category`, error preload. |
| `getall_test.go` | `TestGetAll_Success`, `TestGetAll_Empty`, `TestGetAll_FindError` | — | Count + Find + preload, empty, error Find. |
| `getbycategory_test.go` | `TestGetByCategory_Success`, `TestGetByCategory_Empty`, `TestGetByCategory_FindError` | — | Count ber-filter kategori, Find + preload, error Find. |
| `create_test.go` | `TestCreate_Success`, `TestCreate_InsertError`, `TestCreate_LastError`, `TestCreate_PreloadError` | `TestCreate_ConcurrentInsertReturnsWrongRow` | Insert + `Last` + preload, error insert/`Last`/preload. |
| `update_test.go` | `TestUpdate_Success`, `TestUpdate_UpdateError`, `TestUpdate_GetAfterUpdateError` | `TestUpdate_StockToZero` | `Updates` + re-read + preload, error update. |
| `delete_test.go` | `TestDelete_Success`, `TestDelete_NotFound`, `TestDelete_DeleteError` | `TestDelete_WithActiveRent` | Get + preload sebelum soft delete, error delete. |

Mapping: `BOOK-LIST-01`, `BOOK-LIST-06`, `BOOK-GET-01`, `BOOK-GET-03`, `BOOK-CAT-01`, `BOOK-CAT-02`, `BOOK-CAT-05`, `BOOK-CREATE-01`, `BOOK-CREATE-12`, `BOOK-UPDATE-01`, `BOOK-UPDATE-03`, `BOOK-UPDATE-16`, `BOOK-DELETE-01`, `BOOK-DELETE-03`, `BOOK-DELETE-07`, `BOOK-DELETE-12`.

### 5.5 `rents` — 34 test (30 aktif, 4 skip)

| File | Test aktif | Skip | Fokus |
|---|---|---|---|
| `get_test.go` | `TestGetByID_Success`, `TestGetByID_NotFound` | — | Main rent + preload `Book`, `Book.Category`, `User`. |
| `getall_test.go` | `TestGetAll_Success`, `TestGetAll_Empty`, `TestGetAll_FindError` | — | Count + Find + tiga preload; filter `courier`. |
| `getbyuser_test.go` | `TestGetByUser_Success`, `TestGetByUser_Empty`, `TestGetByUser_FindError`, `TestGetByUser_CountIsGlobalAndNotReturned` | — | Filter `user_id`, pagination, count global. |
| `create_test.go` | `TestCreate_Success`, `TestCreate_TwoBooks`, `TestCreate_BookQueryError`, `TestCreate_InsertRentError`, `TestCreate_BookRefreshError`, `TestCreate_UpdateStockError` | `TestCreate_BookNotFound`, `TestCreate_EmptyBooks`, `TestCreate_StockOne` | Transaksi multi-buku, rollback di setiap tahap, update stok. |
| `update_test.go` | `TestUpdate_OnDelivery`, `TestUpdate_ReturnedRestoresStock`, `TestUpdate_CancelledRestoresStock`, `TestUpdate_AlreadyReturned`, `TestUpdate_UpdateError`, `TestUpdate_RentLookupError`, `TestUpdate_BookLookupError`, `TestUpdate_StockUpdateError`, `TestUpdate_GetAfterCommitError` | `TestUpdate_InvalidStatus` | Transisi status, restore stok, rollback, re-read setelah commit. |
| `delete_test.go` | `TestDelete_ReturnedSuccess`, `TestDelete_CancelledSuccess`, `TestDelete_PendingRejected`, `TestDelete_NotFound`, `TestDelete_DeleteError`, `TestDelete_RowsAffectedZeroReturnsNil` | — | Guard status, soft delete, error delete. |

Mapping: `RENT-LIST-01`, `RENT-LIST-04`, `RENT-LIST-07`, `RENT-MINE-01`, `RENT-MINE-05`, `RENT-GET-01`, `RENT-GET-05`, `RENT-CREATE-01`, `RENT-CREATE-02`, `RENT-CREATE-03`, `RENT-CREATE-06`, `RENT-CREATE-07`, `RENT-CREATE-17`, `RENT-UPDATE-01`, `RENT-UPDATE-03`, `RENT-UPDATE-04`, `RENT-UPDATE-05`, `RENT-UPDATE-07`, `RENT-UPDATE-16`, `RENT-DELETE-01`, `RENT-DELETE-02`, `RENT-DELETE-03`, `RENT-DELETE-12`.

---

## 6. Temuan Baru Phase 2

| ID | Temuan | Bukti test | Dampak | Rekomendasi |
|---|---|---|---|---|
| P2-F01 | `utils.Paginate` menjalankan `Count` sebelum scope search/filter. `TotalRows`/`TotalPages` menjadi count global. | `TestGetAll_TotalCountIgnoresSearch`, `TestGetByUser_CountIsGlobalAndNotReturned` | Pagination search di list categories/books/rents tidak akurat; kontrak `CAT-LIST-13`/`BOOK-LIST-06` tidak terpenuhi. | Hitung count setelah filter, atau berikan scope filter ke `Paginate`. Kandidat BUG-17. |
| P2-F02 | Error `Count` di `utils.Paginate` diabaikan. | `TestGetAll_CountErrorIgnored` | Request bisa sukses dengan `total_rows=0` walau Find berhasil. | Kembalikan error Count dari `Paginate`. |
| P2-F03 | `Delete` tidak memeriksa `RowsAffected`. | `TestDelete_RowsAffectedZeroReturnsNil` (categories, rents) | Delete no-op tetap dianggap sukses. | Cek `RowsAffected == 0` dan kembalikan not found. |
| P2-F04 | Update/commit sukses lalu re-read gagal tetap membuat data berubah. | `TestUpdate_GetAfterUpdateError` (users/categories/books), `TestUpdate_GetAfterCommitError` (rents) | Caller menerima error padahal perubahan sudah tersimpan. | Pisahkan error re-read dari status operasi, atau gunakan transaksi bila response harus atomik. |
| P2-F05 | `GetByUser` tidak mengembalikan metadata pagination. | `TestGetByUser_CountIsGlobalAndNotReturned` | Handler `/rents/me` tidak bisa menampilkan total; signature hanya `[]Rent`. | Kembalikan `utils.Pagination` seperti `GetAll`. |

### Bug lama yang dikunci Phase 2

| Bug | Test / status |
|---|---|
| BUG-01 | `TestCreate_BookNotFound` (skip) |
| BUG-02 | `TestCreate_EmptyBooks` (skip) |
| BUG-06 | `TestUpdate_StockToZero` (books), `TestCreate_StockOne` (rents) — skip |
| BUG-07 | `TestCreate_ConcurrentInsertReturnsWrongRow` (categories/books) — skip; `TestCreate_LastError` aktif |
| BUG-09 | `TestUpdate_DuplicateEmail`, `TestUpdate_DuplicateName`, `TestRegister_DuplicateKey` |
| BUG-13 | `TestUpdate_InvalidStatus` — skip, butuh enum PostgreSQL asli |
| BUG-15 | `TestRegister_PasswordTooLong` aktif; regression handler skip |
| BUG-16 | `TestDelete_WithActiveRent` — skip |

---

## 7. Batas Phase 2

Test ini tidak membuktikan:

- rollback nyata dan constraint PostgreSQL (butuh integration test);
- race stok dua request bersamaan;
- validasi enum `role`/`rent_status`;
- mapping error DB ke status HTTP;
- perilaku upload Cloudinary dan RajaOngkir;
- bahwa `Last()` setelah `Create` selalu mengembalikan row yang benar.

Semua item di atas tetap menjadi scope Phase 3/4.
