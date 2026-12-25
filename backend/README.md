# Warehouse Express 3D - Golang Game Server

Modul backend resmi untuk game **Warehouse Express 3D: Connected City**. Menyediakan engine validasi pergerakan anti-cheat, dispatcher acak anti-duplicate berbasis mutex thread-safe, katalog kendaraan dealer, serta sinkronisasi state profil pemain ke cloud.

---

## 🛠️ Tech Stack Backend

- **Bahasa & Runtime**: **Golang (Go 1.20+)**
- **Library**: Standar Library `net/http`, `sync`, `encoding/json` (Zero External Vendor Dependencies)
- **Arsitektur**: Modular (`internal/api`, `internal/dispatcher`, `internal/physics`, `internal/models`)
- **Fitur Utama**:
  - High concurrency & ultra-low latency response.
  - Built-in mutex synchronization untuk `Dispatcher.NextTargetHouse`.
  - Authoritative physics validator untuk mendeteksi speed hack / pergerakan anomali.
  - Dynamic CORS header support.
  - Graceful shutdown handler.

---

## 🚀 Cara Menjalankan

### 1. Menjalankan Langsung (Development)
Pastikan berada di folder `backend/`:
```bash
go run cmd/server/main.go
```
Server akan aktif di `http://localhost:8080`.

### 2. Kompilasi Binary (Production)
```bash
go build -o bin/server.exe cmd/server/main.go
./bin/server.exe
```

---

## 📡 Daftar Endpoint REST API (Sesuai docs/API_SPEC.md)

| Method | Endpoint | Keterangan |
| :--- | :--- | :--- |
| `GET` | `/health` | Status health check server |
| `GET` | `/api/v1/vehicles` | Katalog kendaraan dealer mobil |
| `POST` | `/api/v1/dispatch/next` | Menentukan rumah target berikutnya (Anti-Duplicate) |
| `POST` | `/api/v1/telemetry/verify` | Validasi posisi pemain & anti-cheat speed multiplier |
| `POST` | `/api/v1/player/save` | Menyimpan progres profil, saldo, level, mobil |
| `GET` | `/api/v1/player/load?playerId=...` | Memuat data progres pemain |
| `GET` | `/api/v1/leaderboard` | Papan peringkat kurir terbaik |
