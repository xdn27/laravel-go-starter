# Laravel for Go Starter Kit

Starter kit full-stack berbasis [Laravel for Go](https://laravel.com/go/docs) dengan Inertia + React + TypeScript + Tailwind. Isinya:

- autentikasi lengkap dengan 2FA,
- role & permission ala `spatie/laravel-permission`,
- log aktivitas, notifikasi, impersonate, token API, dan feature flags,
- mode gelap,
- Docker dan CI.

Seluruh UI dan pesan berbahasa Indonesia.

## Fitur

**Autentikasi**
- Masuk, daftar, keluar, dan "ingat saya", dengan batas 5 percobaan gagal per menit.
- Lupa & atur ulang kata sandi lewat email.
- Verifikasi email, wajib untuk halaman admin. Bisa dimatikan lewat `EMAIL_VERIFICATION_ENABLED`.
- Login sosial lewat Google, GitHub, dan Microsoft. Tombol hanya muncul untuk provider yang dikonfigurasi.
- **Autentikasi dua langkah (TOTP)** dengan aplikasi autentikator dan 8 kode pemulihan. Bisa diwajibkan untuk admin.
- **Konfirmasi kata sandi** sebelum aksi sensitif, berlaku selama `PASSWORD_TIMEOUT` menit.

**Pengaturan akun** (`/settings`)
- Profil: foto profil, nama, dan email. Jika email diganti, alamat baru perlu diverifikasi ulang.
- Kata sandi. Pengguna login sosial bisa membuat kata sandi tanpa kata sandi lama.
- 2FA: aktifkan, lihat atau buat ulang kode pemulihan, dan nonaktifkan.
- Sesi: daftar browser/perangkat yang sedang masuk, keluarkan satu per satu atau semuanya sekaligus.
- Token API: buat token pribadi untuk skrip dan integrasi, lalu cabut kapan saja.
- Hapus akun. Admin terakhir tidak bisa menghapus akunnya sendiri.
- Tema terang, gelap, atau ikuti sistem.
- Notifikasi di dalam aplikasi (ikon lonceng) dan lewat email.

**Administrasi**
- `/users`: cari, filter per role, undang, ubah (nama, email, role), nonaktifkan, hapus, dan **masuk sebagai** pengguna lain.
- `/roles`: buat, ubah, dan hapus role beserta permission-nya.
- `/activities`: log aktivitas admin dengan filter pelaku, aksi, dan tanggal, serta **ekspor CSV**.
- `/features`: nyalakan/matikan fitur tanpa deploy ulang, misalnya menutup pendaftaran agar aplikasi hanya bisa diakses lewat undangan.

## Memulai

Kebutuhan: Go 1.27+, Node 22+, PostgreSQL.

```sh
cp .env.example .env               # lalu sesuaikan DATABASE_URL
laravel key:generate
npm install
laravel migrate --seed             # tabel, permission, admin test@example.com / password, dan data demo
npm run dev                        # server, queue worker, dan Vite sekaligus
```

Buka <http://localhost:8000>. Jika CLI `laravel` belum terpasang, gunakan `go run .` sebagai gantinya, misalnya `go run . migrate --seed`.

> Email (reset kata sandi, verifikasi, undangan, notifikasi) dikirim lewat **queue**, jadi queue worker harus berjalan. `npm run dev` sudah menjalankannya. Dengan `MAIL_MAILER=log`, isi email muncul di log server.

### Dengan Docker

```sh
cp .env.example .env && go run . key:generate
docker compose up --build                              # app, worker, scheduler, PostgreSQL
docker compose run --rm app db:seed --force            # opsional: admin + data demo
```

Migrasi dijalankan otomatis sebelum app start. Jika port 8000 sedang dipakai, jalankan `APP_PORT=8080 docker compose up`.

- Image-nya berupa satu binary statis di atas distroless dan berjalan sebagai user non-root.
- Upload (foto profil) disimpan di volume `storage`.
- Email tampil di `docker compose logs worker`. Framework ini belum punya mailer SMTP, jadi Mailpit tidak bisa langsung dipakai.

### Data demo

Seeder `demo` membuat:

- 40 pengguna dengan role contoh `editor`, `support`, dan `viewer`, termasuk beberapa yang dinonaktifkan atau belum terverifikasi,
- 60 entri log aktivitas,
- notifikasi untuk admin.

Datanya selalu sama setiap kali dijalankan ulang. Seeder ini **dilewati otomatis di production**, jadi `migrate --seed` di server hanya membuat admin. Untuk mengulang dari awal, jalankan `laravel migrate:fresh --seed`.

## Konfigurasi

Selain variabel bawaan Laravel, starter kit ini membaca:

| Variabel | Default | Fungsi |
|---|---|---|
| `EMAIL_VERIFICATION_ENABLED` | `true` | Wajibkan verifikasi email (lihat [di bawah](#verifikasi-email)) |
| `PASSWORD_TIMEOUT` | `15` | Menit sebelum aksi sensitif meminta kata sandi lagi |
| `TWO_FACTOR_REQUIRED_FOR_ADMINS` | `false` | Admin harus mengaktifkan 2FA sebelum membuka halaman admin |
| `TRUSTED_PROXIES` | kosong | IP/CIDR load balancer yang dipercaya (pisahkan dengan koma), atau `*` |
| `GOOGLE_CLIENT_ID`, `GITHUB_CLIENT_ID`, `MICROSOFT_CLIENT_ID` (+ `_SECRET`) | kosong | Mengaktifkan login sosial per provider |

## Role & permission

Konsepnya mengikuti spatie/laravel-permission:

| spatie/laravel-permission | Starter kit ini |
|---|---|
| `->middleware('permission:users.view')` | `can(models.PermissionViewUsers)` di `routes/web.go` |
| `$user->can('users.view')` | `auth.Authorize(r, models.HasPermission(models.PermissionViewUsers))` |
| `@can('users.view')` | `useCan()('users.view')` di React |
| Super-Admin lewat `Gate::before` | Role `admin` otomatis memiliki semua permission |

Beberapa aturan penting:

- **Permission didefinisikan di kode** (`models/permission.go`), bukan dibuat lewat UI, karena kode memeriksa nama permission yang tetap.
- Role `admin` tidak bisa diubah atau dihapus.
- Pengguna tidak bisa mengubah, menonaktifkan, atau menghapus akunnya sendiri dari halaman `/users`. Akun sendiri dikelola di `/settings`.
- Hanya admin yang bisa mengubah, menonaktifkan, atau menghapus admin lain, dan **tidak ada yang bisa masuk sebagai admin**.
- Membuka form tambah/ubah serta semua aksi yang mengubah data di halaman admin memerlukan konfirmasi kata sandi.

### Menambah permission baru

1. Tambahkan konstanta dan deskripsinya di `models/permission.go`:

   ```go
   const PermissionExportReports = "reports.export"

   var Permissions = []Permission{
       // ...
       {Name: PermissionExportReports, Description: "Mengekspor laporan"},
   }
   ```

2. Lindungi route-nya di `routes/web.go`:

   ```go
   route.Middleware(can(models.PermissionExportReports)).Get("/reports/export", reportexports.Index)
   ```

3. Tulis permission ke database: `laravel permission:sync`
4. Centang permission tersebut pada role yang diinginkan di `/roles`.

Agar kelompoknya punya label di form role, tambahkan juga ke `groupLabels` di `resources/js/components/RoleForm.tsx`.

### Perintah konsol

```sh
laravel permission:sync                        # sinkronkan permission + buat role admin (aman diulang)
laravel user:assign-role email@contoh.com admin
laravel user:verify-email a@contoh.com b@contoh.com   # verifikasi email secara manual
laravel user:verify-email --all                # verifikasi semua yang belum terverifikasi
laravel user:reset-two-factor email@contoh.com # matikan 2FA pengguna yang kehilangan ponsel + kode pemulihan
```

## Verifikasi email

Atur di `.env`:

```ini
EMAIL_VERIFICATION_ENABLED=true   # default
```

| | `true` | `false` |
|---|---|---|
| Email verifikasi saat daftar / ganti email | Dikirim | Tidak dikirim |
| Halaman admin (`/users`, `/roles`, `/activities`) | Wajib email terverifikasi | Terbuka tanpa verifikasi |
| Banner "email belum diverifikasi" di dashboard | Tampil | Disembunyikan |

Ganti email tetap mengosongkan `email_verified_at`, meskipun fitur sedang dimatikan, karena alamat baru memang belum terbukti. Jadi kalau fitur dinyalakan lagi, pengguna yang belum terverifikasi akan diminta verifikasi. Untuk membebaskan mereka sekaligus, jalankan `laravel user:verify-email --all`.

## Autentikasi dua langkah

Pengguna mengaktifkannya di **Pengaturan → 2FA**: scan kode QR, lalu masukkan kode 6 digit untuk konfirmasi.

- **Saat login**, setelah kata sandi atau login sosial berhasil, pengguna diminta kode dari aplikasi autentikator atau salah satu kode pemulihan.
- **Kode TOTP hanya berlaku sekali.** Kode yang sudah dipakai ditolak meskipun masih dalam 30 detiknya.
- **Setiap kode pemulihan juga hanya berlaku sekali**, lalu dihapus.
- **Secret dan kode pemulihan disimpan terenkripsi** dengan `APP_KEY`. Jangan ganti `APP_KEY` tanpa memasukkan key lama ke `APP_PREVIOUS_KEYS`.
- **Kehilangan ponsel dan kode pemulihan?** Admin menjalankan `laravel user:reset-two-factor EMAIL`.

TOTP (RFC 6238) diimplementasikan di paket `twofactor/` dengan standard library Go dan diuji dengan test vector dari RFC. Kode QR dibuat sebagai SVG di server.

## Token API

Pengguna membuat token di **Pengaturan → Token API**, dengan masa berlaku 30 hari, 90 hari, 1 tahun, atau tanpa kedaluwarsa. Token hanya ditampilkan sekali.

```sh
curl -H "Authorization: Bearer pat_..." http://localhost:8000/api/user
```

- **Token bertindak sebagai pemiliknya**, jadi permission dan role tetap berlaku. Jika akun dinonaktifkan atau dihapus, tokennya ikut tidak berlaku.
- **Yang tersimpan di database hanya hash SHA-256 token.** Prefix `pat_` membuat token mudah dikenali oleh secret scanner.
- **Route API** ditambahkan di `routes/api.go`, di dalam grup `auth.Via(actions.APITokenUser)`. Grup ini dibatasi 60 request per menit.

## Notifikasi

Notifikasi ada di `notifications/`, dan setiap notifikasi menentukan kanalnya sendiri:

| Notifikasi | Email | Lonceng |
|---|---|---|
| Role diubah (`RolesChanged`) | ✓ | ✓ |
| Akun dinonaktifkan (`AccountSuspended`) | ✓ | (pengguna tidak bisa login) |
| Akun aktif kembali (`AccountReactivated`) | ✓ | ✓ |

Kanal lonceng (`notifications.Database`) adalah kanal milik aplikasi yang menyimpan notifikasi ke tabel `notifications`. Kirim notifikasi dengan `notification.Queue(ctx, notifikasi, &user)`. Kalau dipanggil di dalam transaksi, notifikasi baru dikirim setelah commit.

## Feature flags

Flag ada di `features/features.go`. Bawaannya ada satu flag global:

- `registration` (default **aktif**). Jika dimatikan dari `/features`, halaman daftar ditutup, link "Daftar" disembunyikan, dan login sosial tidak membuat akun baru. Pengguna yang sudah punya akun tetap bisa masuk.

Untuk menambah flag yang bisa diatur admin, definisikan dengan `feature.Define`, masukkan ke `All`, lalu tambahkan ke `Toggles`. Flag per pengguna juga didukung, karena `User` sudah punya `FeatureScope`. Lihat [dokumentasi feature flags](https://laravel.com/go/docs/feature-flags).

## Keamanan

- **Content Security Policy dengan nonce per request.** Hanya script dari Vite dan script yang memakai `{{cspNonce}}` yang boleh berjalan. Kalau menambah `<script>` inline di view, beri atribut `nonce="{{cspNonce}}"`.
- **Header tambahan.** Laravel sudah mengirim `X-Frame-Options` dan `X-Content-Type-Options`. Starter kit ini menambahkan `Referrer-Policy`, `Permissions-Policy`, `Cross-Origin-Opener-Policy`, dan HSTS (khusus HTTPS).
- **Di balik load balancer**, isi `TRUSTED_PROXIES`. Tanpa itu, IP pengunjung, URL `https://`, dan HSTS tidak terdeteksi dengan benar.
- **Ekspor CSV aman dari formula injection.** Sel yang diawali `=`, `+`, `-`, atau `@` diberi awalan `'`.
- **Impersonate tidak bisa dipakai untuk membuat pintu belakang.** Selama masuk sebagai pengguna lain, `/settings` bersifat read-only, jadi admin tidak bisa mengganti email atau kata sandi, membuat token API, atau mengubah 2FA milik pengguna itu. Konfirmasi kata sandi admin juga tidak ikut terbawa.
- **Upload foto profil dicek dari isi file**, bukan dari namanya. SVG ditolak karena bisa membawa script.

## Struktur

| Lokasi | Isi |
|---|---|
| `handlers/` | Satu paket per resource (`users`, `roles`, `suspensions`, `impersonations`, `apitokens`, …) |
| `models/` | Model beserta policy-nya (`HasPermission`, `UpdateUser`, `ImpersonateUser`, …) |
| `actions/` | Operasi domain, satu file per domain: login + 2FA, token API, avatar, permission, email |
| `twofactor/` | TOTP, kode pemulihan, dan kode QR |
| `notifications/` | Notifikasi dan kanal lonceng |
| `features/` | Feature flags dan middleware `features.OpenRegistration()` |
| `rules/` | Aturan validasi dengan pesan berbahasa Indonesia |
| `events/`, `listeners/` | Event admin per domain (`users.go`, `roles.go`, `features.go`) dan listener yang mencatat log aktivitas |
| `mails/`, `resources/views/mails/` | Email reset kata sandi, undangan, verifikasi, dan notifikasi |
| `access/` | Siapa boleh masuk area admin: `access.Permission`, `access.VerifiedEmail`, `access.TwoFactorForAdmins` |
| `sudo/` | Konfirmasi kata sandi sebelum aksi sensitif: `sudo.Required{}`, `sudo.Confirm` |
| `impersonation/` | Masuk sebagai pengguna lain: `impersonation.Start`, `Stop`, dan `ReadOnly{}` untuk `/settings` |
| `security/` | `security.Headers{}`: CSP dengan nonce dan header keamanan lain |
| `resources/js/components/` | `Button`, `Table`, `Alert`, `Avatar`, `ConfirmDialog`, `Toaster`, `OneTimeCodeField`, … |
| `resources/js/layouts/` | `AppLayout`, `AuthLayout`, `SettingsLayout` |
| `resources/css/app.css` | Token tema (`ink`, `muted`, `line`, `surface`, …) untuk mode terang & gelap |

Tidak ada folder `middleware/`. Sesuai [panduan framework](https://laravel.com/go/docs/structure), setiap middleware tinggal di paket fitur pemiliknya, sehingga route terbaca seperti `sudo.Required{}` atau `access.Permission{...}`. Paket bernama `middleware` juga akan bentrok dengan `go.laravel.com/middleware`.

Saat menambah domain bisnis (misalnya pesanan), sebar kodenya per jenis seperti yang sudah ada: `models/order.go` (model + policy), `handlers/orders/`, `actions/orders.go`, `events/orders.go`, `notifications/orders.go`, dan `tests/feature/orders_test.go`. Buat paket domain sendiri hanya untuk logika yang berdiri tanpa HTTP, seperti `twofactor/`.

### Tema

Warna memakai token semantik, bukan kode hex. Untuk mengganti warna brand atau palet, ubah nilai variabel di `:root` (terang) dan `.dark` (gelap) di `resources/css/app.css`. Semua komponen otomatis mengikuti.

## Pengembangan

```sh
go test ./...           # tes fitur
go vet ./...
npm run types:check     # TypeScript
npm run check           # lint & format frontend
npm run build           # build aset produksi
```

GitHub Actions (`.github/workflows/ci.yml`) menjalankan semua perintah di atas di setiap push ke `main` dan setiap pull request, termasuk tes dengan PostgreSQL dan build image Docker.

## Lisensi

Dirilis di bawah [lisensi MIT](https://opensource.org/licenses/MIT).
