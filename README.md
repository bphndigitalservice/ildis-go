# ILDIS Go

**ILDIS Go** adalah versi *spin-off* dari **ILDIS (Indonesian Legal Documentation and Information System)** yang sebelumnya dibangun menggunakan **Yii 2 (PHP + MySQL)**, kini ditulis ulang dengan **Go** menggunakan **Laravel for Go**, **PostgreSQL 15+**, **Inertia v3**, **React 19**, **TypeScript**, dan **Tailwind CSS v4**.

Aplikasi ini berfungsi sebagai portal **JDIH (Jaringan Dokumentasi dan Informasi Hukum)** sekaligus CMS staf yang dapat dikonfigurasi untuk berbagai instansi anggota JDIH, dengan tetap mempertahankan kompatibilitas tautan berkas lama (`/common/dokumen/{filename}`) dan integrasi *feed* JDIHN.

## Tangkapan Layar

| Beranda (Mode Terang) | Beranda (Mode Gelap) |
| --- | --- |
| ![Beranda Publik Mode Terang](docs/screenshots/public-home-light.png) | ![Beranda Publik Mode Gelap](docs/screenshots/public-home-dark.png) |

| Katalog Peraturan (`/peraturan`) | Tentang Kami (`/tentang-kami`) |
| --- | --- |
| ![Katalog Peraturan Perundang-undangan](docs/screenshots/public-regulations.png) | ![Halaman Tentang Kami](docs/screenshots/public-about.png) |

---

## Teknologi

- **Backend:** Go 1.27, Laravel for Go, `spatie/laravel-permission-go`
- **Database:** PostgreSQL 15+ (`tsvector`, `pg_trgm`, `unaccent`) + driver MySQL (hanya baca, untuk migrasi dari ILDIS Yii 2)
- **Frontend:** Inertia v3, React 19, TypeScript, Tailwind CSS v4, shadcn/ui (`@base-ui/react`), Vite Plus
- **Penyimpanan Berkas:** Disk lokal (`FILESYSTEM_DISK=local`) atau object storage kompatibel S3 (`FILESYSTEM_DISK=s3` — AWS S3, MinIO, Cloudflare R2)

---

## Fitur yang Sudah Berjalan

### Portal Publik JDIH
- **Beranda (`/`)**: Pencarian dokumen hukum, ringkasan jumlah koleksi, dokumen terbaru, dan berita terbaru.
- **Katalog & Pencarian Dokumen Hukum** untuk empat jenis dokumen JDIH:
  - Peraturan Perundang-undangan (`/peraturan`)
  - Monografi Hukum (`/monografi`)
  - Artikel Hukum (`/artikel`)
  - Putusan Pengadilan (`/putusan`)
  - Pencarian terpadu (`/dokumen`) dengan *full-text search* PostgreSQL, filter, dan halaman detail berbasis *slug* kanonik (`/peraturan/{slug}`, dll.).
- **Pembentukan PUU (`/pembentukan-puu`)**: Daftar dan halaman detail rancangan peraturan perundang-undangan.
- **Berita (`/berita`)**: Daftar berita, halaman detail, dan gambar sampul (`/berita/{slug}/cover`, `/berita/{slug}/cover/thumb`).
- **Profil, Statistik & Partisipasi Masyarakat**: Tentang Kami (`/tentang-kami`), statistik dokumen & pengunjung (`/statistik`), masukan masyarakat (`/masukan-masyarakat`), dan survei kepuasan (`/survey-kepuasan`).
- **SEO & Kompatibilitas Lama**:
  - Sitemap XML dinamis (`/sitemap.xml`).
  - Feed JSON JDIHN (`/feed/document.json`).
  - Tautan berkas lama (`/common/dokumen/{filename}`) dengan kontrol akses ketat (berkas dokumen yang belum dipublikasikan/terbatas mengembalikan `403 Forbidden` untuk tamu, serta proteksi *path traversal*).

### Wizard Instalasi Awal (`/setup`)
- Wizard web 4 langkah untuk instalasi pertama kali (otomatis terkunci setelah pengguna pertama dibuat).
- Mendukung mode **Instalasi Baru** (profil instansi, katalog jenis anggota JDIHN, pembuatan superadmin) dan **Migrasi dari ILDIS Yii 2** (uji koneksi MySQL langsung serta migrasi data & berkas otomatis).

### Autentikasi Staf & RBAC
- Login staf menggunakan *username* (`/login`, `/logout`), kompatibel dengan hash kata sandi bcrypt `$2y$` hasil migrasi dari Yii 2.
- Hak akses berbasis peran (`superadmin`, Regulation Officer, Librarian, Coordinating Librarian, Library Head) yang diterapkan pada middleware rute admin.

### Admin CMS (`/admin`)
- **Dashboard (`/admin`)**: Ringkasan untuk staf yang sudah masuk.
- **Dokumen (`/admin/documents`)**: CRUD lengkap untuk seluruh 4 jenis dokumen, metadata khusus tiap tipe, penyusunan judul otomatis untuk peraturan non-nasional, unggah PDF/abstrak/sampul, pengelolaan lampiran tambahan, serta pengaturan status publikasi & unggulan.
- **Tipe Dokumen (`/admin/document-types`)**: CRUD lengkap beserta *redirect* dari rute lama `/tipe-dokumen/*`.
- **Pembentukan PUU (`/admin/legislation`)**: Melihat daftar, menambah, dan menghapus rancangan peraturan, serta melihat daftar usulan rancangan.
- **Data Referensi (`/admin/reference/*`)**: Menambah dan menghapus Bidang Hukum; melihat daftar Bahasa, Penerbit, dan Pemrakarsa.
- **CMS (`/admin/cms/*`)**: CRUD Berita (daftar, lihat, tambah, ubah, hapus, dengan unggah sampul), mengubah Pengaturan Situs (nama instansi, jenis anggota, situs web, kontak), dan menyetujui Masukan Masyarakat.
- **Pengguna (`/admin/users`)**: Melihat daftar pengguna/peran/izin, menambah akun staf beserta perannya, serta mengaktifkan/menonaktifkan akun.
- **Laporan (`/admin/reports`)**: Melihat catatan verifikasi, log aktivitas, statistik pengunjung, dan memicu pembuatan ulang *feed* `document.json` JDIHN.

### CLI, Migrasi & Operasional
- Perintah CLI migrasi idempoten dari ILDIS Yii 2 ke PostgreSQL + storage (`ildis:migrate`, `ildis:migrate-db`, `ildis:migrate-files`) dengan dukungan `--dry-run`.
- Tugas terjadwal (`feed:generate-document` setiap jam, `visitor:aggregate` setiap hari) dan perintah bantu (`user:create`, `documents:backfill-slugs`, `feed:export`).
- `Dockerfile` *multi-stage* siap produksi dan endpoint *healthcheck* `/up`.

---

## Yang Belum Berjalan / Keterbatasan

### CRUD Admin yang Belum Lengkap
- **Data Referensi (`/admin/reference/*`)**: Bahasa, Penerbit, dan Pemrakarsa saat ini masih **hanya baca (*read-only*)** di antarmuka admin (belum ada tambah, ubah, atau hapus). Bidang Hukum baru mendukung tambah dan hapus (belum ada ubah).
- **Pembentukan PUU (`/admin/legislation`)**: Baru mendukung lihat daftar, tambah, dan hapus rancangan; **ubah rancangan** serta pengelolaan tahapan/usulan belum tersedia.
- **Moderasi Masukan (`/admin/cms/feedback`)**: Baru mendukung aksi **setujui**; aksi tolak, hapus, atau balas masukan belum tersedia.
- **Pengguna & Peran (`/admin/users`)**: Baru mendukung tambah pengguna dan aktif/nonaktifkan status; **ubah profil pengguna, reset kata sandi, hapus pengguna, serta kelola peran/izin dari UI** belum tersedia.
- **Laporan (`/admin/reports`)**: Belum ada fitur ekspor laporan ke CSV, Excel, atau PDF.

### Fitur ILDIS Yii 2 yang Sengaja Tidak Dibawa
- **Perpustakaan Fisik & Sirkulasi**: Peminjaman buku, pengembalian, denda, dan keanggotaan perpustakaan fisik dari ILDIS lama tidak dipindahkan.
- **Akun Anggota Publik**: Autentikasi hanya untuk staf internal; tidak ada pendaftaran publik maupun fitur lupa kata sandi mandiri.

### Batasan Teknis
- **Wajib PostgreSQL 15+**: Tidak dapat berjalan menggunakan MySQL atau SQLite sebagai database utama (memerlukan `UNIQUE NULLS NOT DISTINCT`, `tsvector`, `pg_trgm`, dan `unaccent`). MySQL hanya digunakan sebagai sumber baca saat migrasi data lama.
- **API Publik Terbatas**: Selain `/feed/document.json`, `/sitemap.xml`, dan `/api/version`, belum tersedia REST/GraphQL API publik yang lengkap.

---

## Menjalankan Secara Lokal

### Prasyarat
- Go 1.27+
- Node.js 22.18+ (atau 24.11+)
- PostgreSQL 15+

### Instalasi
```bash
cp .env.example .env
# Sesuaikan DATABASE_URL (PostgreSQL 15+) dan APP_KEY di file .env

npm install
go run . migrate
npm run dev
```

`laravel migrate` (atau `go run . migrate`) harus membuat tabel `media` yang dipakai Media Library untuk sampul berita.

Buka `http://localhost:8000` di browser. Pada database kosong, aplikasi akan mengarahkan ke wizard `/setup` untuk mengatur profil instansi dan akun superadmin awal (atau langsung migrasi dari database ILDIS Yii 2).

---

## Deployment Produksi

### 1. Docker Compose (Full Stack: Distroless App + PostgreSQL 16 + Caddy)

Image container dibangun menggunakan runtime **distroless** (`gcr.io/distroless/static-debian12:nonroot`, UID `65532`) dengan *read-only root filesystem*, `cap_drop: [ALL]`, `no-new-privileges`, dan *healthcheck* biner statis.

```bash
cd deploy/docker
./install.sh --domain jdih.instansi.go.id --email admin@instansi.go.id
```

Script ini akan membuat `.env` dengan `APP_KEY` dan password PostgreSQL acak, mengatur izin volume storage untuk user `nonroot` (`65532:65532`), menjalankan migrasi database, serta menyalakan `app`, `queue`, `scheduler`, `postgres`, dan `caddy` (HTTPS otomatis).

### 2. Native Linux (`amd64`) — One-Click Shell Install (systemd + Caddy)

Setiap rilis menghasilkan arsip statis `ildis-go-<tag>-linux-amd64.tar.gz` beserta checksum SHA-256 di GitHub Releases. Anda dapat langsung memasang dan mengaktifkan seluruh layanan `systemd` dengan satu perintah:

```bash
curl -fsSL https://raw.githubusercontent.com/bphndigitalservice/ildis-go/main/deploy/native/install.sh \
  | sudo bash -s -- \
      --domain jdih.instansi.go.id \
      --email admin@instansi.go.id \
      --setup-postgres \
      --setup-caddy
```

Perintah di atas otomatis:
- Membuat user sistem `ildis` dan direktori `/opt/ildis`
- Mengunduh rilis `linux-amd64` terbaru beserta verifikasi checksum SHA-256
- Membuat `/opt/ildis/.env` (`APP_KEY` & password PostgreSQL acak), menyiapkan database PostgreSQL (`pg_trgm`, `unaccent`), dan menjalankan migrasi
- Memasang, mengaktifkan (`enable --now`), dan menjalankan seluruh unit `systemd`:
  - `ildis.service` — server web utama (`127.0.0.1:8000`)
  - `ildis-queue.service` — worker antrean (`queue:work`)
  - `ildis-schedule.timer` + `ildis-schedule.service` — penjadwal tiap menit (`schedule:run` untuk *feed* JDIHN per jam & agregasi pengunjung harian)
- Mengonfigurasi Caddy reverse proxy dengan HTTPS otomatis

Periksa status seluruh layanan `systemd`:
```bash
systemctl status ildis ildis-queue ildis-schedule.timer
journalctl -u ildis -f
```

Opsi alternatif untuk lingkungan tanpa akses internet (*air-gapped*) atau build lokal:
- Dari arsip lokal: `sudo ./deploy/native/install.sh --archive /path/to/ildis-go-v0.1.0-linux-amd64.tar.gz`
- Dari source lokal: `sudo ./deploy/native/install.sh --from-source /path/to/ildis-go`

---

## Migrasi dari ILDIS Lama (Yii 2)

Migrasi dapat dilakukan melalui wizard web `/setup` atau lewat CLI:

```bash
go build -o ildis .
./ildis migrate
./ildis ildis:migrate \
  --mysql-dsn="readonly:pass@tcp(mysql-host:3306)/ildis_legacy?parseTime=true" \
  --source-dir="/var/www/ildis-legacy/common/dokumen" \
  --disk="${FILESYSTEM_DISK:-local}" \
  --dry-run
```

Hapus flag `--dry-run` untuk menjalankan migrasi penuh. Panduan lengkap cutover produksi dan rollback tersedia di [docs/migration-runbook.md](docs/migration-runbook.md).

---

## Pengujian & Pemeriksaan

```bash
# Backend
go test ./...
go vet ./...

# Frontend
npm run types:check
npm run check
npm run build
```

---

## Lisensi

Proyek ini berlisensi [MIT](LICENSE.md).
