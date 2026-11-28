# Latihan Docker: Go + PostgreSQL dengan Docker Compose

Catatan latihan belajar Docker dari nol, dijalankan di GitHub Codespaces. Latihan ini menjalankan aplikasi Go kecil bersama PostgreSQL lewat Docker Compose, dengan urutan start yang diatur: database sehat dulu, migrasi berjalan, baru aplikasi dimulai.

## Struktur folder

```
.
├── latihan-go/
│   ├── .dockerignore
│   ├── Dockerfile
│   ├── Dockerfile.multi
│   ├── Dockerfile.aman
│   ├── Dockerfile.pin
│   ├── go.mod
│   └── main.go
└── latihan-compose/
    ├── compose.yaml
    └── migrations/
        ├── 000001_buat_tabel.up.sql
        └── 000001_buat_tabel.down.sql
```

| Berkas | Fungsi |
|---|---|
| `Dockerfile` | Build satu tahap dari `golang:1.21` (image besar, hanya untuk perbandingan) |
| `Dockerfile.multi` | Multi-stage: kompilasi di `golang:1.21`, jalan di `alpine:3.20` dengan biner statis |
| `Dockerfile.aman` | Varian multi-stage yang berjalan sebagai pengguna non-root |
| `Dockerfile.pin` | Varian non-root dengan image dasar dikunci memakai digest |
| `.dockerignore` | Mencegah `.env` dan berkas `Dockerfile*` ikut masuk konteks build |

## Layanan di `compose.yaml`

| Layanan | Image | Peran |
|---|---|---|
| `db` | `postgres:16-alpine` | Database dengan healthcheck `pg_isready` dan named volume `data-db` |
| `migrate` | `migrate/migrate:v4.15.2` | Menjalankan file SQL di `migrations/`, lalu selesai |
| `cek` | `postgres:16-alpine` | Menampilkan daftar tabel dengan `\dt` setelah migrasi selesai |
| `app` | dibangun dari `latihan-go/Dockerfile.multi` | Server Go di port 8080, dimulai setelah `migrate` sukses |

## Prasyarat

- Docker dengan plugin Compose (sudah tersedia di GitHub Codespaces)
- Port 8080 bebas di mesin yang menjalankan Docker

## Cara menjalankan

Dari folder `latihan-compose`:

```
docker compose up -d --build
docker compose ps -a
curl http://localhost:8080
docker compose down
```

Hasil yang diharapkan:

- `db` berstatus `Up (healthy)`
- `migrate` dan `cek` berstatus `Exited (0)` karena keduanya pekerja sekali jalan
- `app` berstatus `Up` dengan pemetaan `0.0.0.0:8080->8080/tcp`
- `curl` mencetak `halo dari container Go`

Untuk menghapus data database beserta volumenya:

```
docker compose down -v
```

## compose.yaml

```
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: latihan
      POSTGRES_PASSWORD: rahasia-palsu
      POSTGRES_DB: latihandb
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -h 127.0.0.1 -U latihan -d latihandb"]
      interval: 2s
      timeout: 3s
      retries: 15
      start_period: 5s
    volumes:
      - data-db:/var/lib/postgresql/data
  migrate:
    image: migrate/migrate:v4.15.2
    depends_on:
      db:
        condition: service_healthy
    volumes:
      - ./migrations:/migrations
    command: ["-path", "/migrations", "-database", "postgres://latihan:rahasia-palsu@db:5432/latihandb?sslmode=disable", "up"]
  cek:
    image: postgres:16-alpine
    depends_on:
      migrate:
        condition: service_completed_successfully
    environment:
      PGPASSWORD: rahasia-palsu
    command: ["psql", "-h", "db", "-U", "latihan", "-d", "latihandb", "-c", "\\dt"]
  app:
    build:
      context: ../latihan-go
      dockerfile: Dockerfile.multi
    depends_on:
      migrate:
        condition: service_completed_successfully
    ports:
      - "8080:8080"

volumes:
  data-db:
```

## Dockerfile.multi

```
FROM golang:1.21 AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server .

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/server ./server
CMD ["./server"]
```

## Yang dipelajari dari latihan ini

- **Multi-stage build**: image akhir turun dari 1.29GB (`Dockerfile`) menjadi 22.8MB (`Dockerfile.multi`) karena kompiler Go tidak ikut terbawa.
- **Cache layer**: `go.mod` disalin dan dependensi diunduh sebelum `COPY . .`, supaya dependensi tidak diunduh ulang setiap kode berubah.
- **Urutan start**: `service_healthy` menunggu database siap menerima koneksi, `service_completed_successfully` menunggu migrasi selesai dengan kode 0.
- **Named volume**: data PostgreSQL tetap ada setelah `docker compose down` dan hanya terhapus dengan `down -v`.
- **Port database tidak dibuka ke host**: `db` tidak punya `ports:`. Layanan lain tetap menjangkaunya lewat nama `db` di jaringan Compose.
- **Pengguna non-root dan digest**: dipraktikkan di `Dockerfile.aman` dan `Dockerfile.pin`.

## Catatan keamanan

- Kata sandi `rahasia-palsu` hanya untuk latihan. Jangan memakai nilai seperti ini di proyek nyata.
- Jangan meng-commit berkas `.env` ke Git. Tambahkan `.env` ke `.gitignore`. Berkas `.dockerignore` hanya melindungi image Docker, bukan repositori Git.
- Rahasia sebaiknya diberikan saat container dijalankan, misalnya lewat `--env-file`, dan tidak ditulis dengan `ENV` di Dockerfile karena nilainya tersimpan di image.
