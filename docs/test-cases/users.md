# Test Cases — Users / Profile

**Endpoint:** 2  
**File:** `modules/users/`, `api/handlers/users.go`  
**Shared suites:** lihat [README](README.md#6-shared-test-suites)

---

## Preconditions

- Fixture `userA`, `userB`, `admin`, `deletedUser` tersedia.
- Token userA dan admin bisa dibuat dengan `JWTConfig` test.
- Fake `fileupload.Uploader` bisa diatur sukses/gagal dan mencatat panggilan.
- File `testdata/cover.png`, `cover.jpg`, `cover.txt`, dan `fake.png` tersedia.

Payload edit profil valid:

```json
{
  "username": "user.a",
  "email": "user.a@test.local",
  "address": "Jl. Baru No. 2"
}
```

---

## 1. USR-GET — `GET /api/v1/profile`

**Akses:** user/admin · **Priority:** P0 · **Layer:** H, S  
**Shared:** S1, S2

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| USR-GET-01 | P0 | H, S, E | Request dengan token userA | 200; data milik userA; field publik lengkap |
| USR-GET-02 | P1 | H, E | Request dengan token admin | 200; profil admin sendiri |
| USR-GET-03 | P0 | H, E | Tanpa token; token malformed; token expired; signature diubah | 401 [S1] |
| USR-GET-04 | P1 | S, I | Token milik user yang sudah soft-deleted | 404 |
| USR-GET-05 | P1 | S | Token berisi ID yang tidak ada di DB | 404 |
| USR-GET-06 | P0 | H | Periksa response | `password` dan hash tidak ada; `profile_picture_id` sesuai keputusan |
| USR-GET-07 | P1 | H | Tambahkan query `?user_id=<id userB>` | Diabaikan; tetap profil dari token |

### Catatan

- Handler mengambil ID dari `middlewares.GetUserID(ctx)`, bukan dari input.
- Service `GetProfile` memakai `First(user, "id = ?", id)`.

---

## 2. USR-EDIT — `PATCH /api/v1/profile/edit`

**Akses:** user/admin · **Priority:** P1 · **Layer:** H, I, E  
**Shared:** S1, S4, S5, S8

| ID | P | Layer | Steps / Input | Expected |
|---|---|---|---|---|
| USR-EDIT-01 | P1 | H, I | Kirim JSON valid tanpa file | 200; username/email/address berubah; foto lama dipertahankan |
| USR-EDIT-02 | P1 | H, I | Multipart field valid + `cover.png` | 200; fake uploader dipanggil; foto lama dihapus; URL/ID baru tersimpan |
| USR-EDIT-03 | P1 | H, I | Multipart field valid tanpa file | 200; `ProfilePicture` dan `ProfilePictureID` lama tidak berubah |
| USR-EDIT-04 | P1 | H | Upload `cover.txt` | 422; uploader tidak dipanggil |
| USR-EDIT-05 | P1 | H | Upload `cover.PNG` (uppercase) | 200; ekstensi dinormalisasi |
| USR-EDIT-06 | P1 | H, I | Fake uploader mengembalikan error | 500; data user di DB tidak berubah |
| USR-EDIT-07 | P1 | H, I | Upload baru sukses, fake delete foto lama error | 500/rollback; file baru tidak menjadi orphan [BUG-10, S8-9] |
| USR-EDIT-08 | P1 | H, I | User lama tidak punya foto (`ProfilePictureID=""`), upload file baru | 200; delete file lama tidak dipanggil [BUG-10] |
| USR-EDIT-09 | P1 | H | Hilangkan `username`, `email`, atau `address` | 422 [S5-1] |
| USR-EDIT-10 | P1 | H, I | Email/username duplikat dengan user lain | 409; saat ini 500 [BUG-09] |
| USR-EDIT-11 | P0 | H, E | Tanpa token; token expired; token invalid | 401 [S1] |
| USR-EDIT-12 | P1 | H | Upload file > batas; upload `fake.png` | 413/422; perilaku MIME didokumentasikan [S8-6] |
| USR-EDIT-13 | P1 | I | DB update gagal setelah upload sukses | 500; file baru dibersihkan [S8-10] |
| USR-EDIT-14 | P1 | H | Body berisi `role`, `password`, `profile_picture_id` | Field diabaikan; tidak mengubah role/password |
| USR-EDIT-15 | P2 | H | JSON malformed | 400 |
| USR-EDIT-16 | P2 | H | Content-Type multipart tetapi nama field salah | 422 |
| USR-EDIT-17 | P2 | H | User A mencoba mengedit user B | Tidak ada parameter ID; hanya profil sendiri yang bisa diedit |

### Catatan

- Route memakai `ValidateBody(&users.EditProfileRequest{})`, lalu handler memanggil `ctx.Bind().All()` dan `utils.ValidateStruct` lagi. Test harus memastikan dua lapisan ini konsisten.
- Handler memanggil `ctx.FormFile("file")`; saat file tidak ada, alur harus masuk ke else dan mempertahankan data lama.
- Handler saat ini menghapus `ProfilePictureID` lama tanpa cek kosong [BUG-10].
