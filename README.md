# Mini Trading System — Golang

## Cara Menjalankan

```bash
git clone 
cd 
go mod tidy
go run cmd/main.go
```

Server jalan di `http://localhost:8080`

---

## Arsitektur
/internal
/model       → struct Order, Trade
/repository  → penyimpanan data + mutex
/engine      → matching engine logic
/handler     → HTTP handler
main.go        → inisialisasi & dependency injection

---

## Flow System
Client → POST /order → Handler → orderCh → Matching Engine
↓
tradeCh → Repository → GET /trades

---

## Asumsi

- Storage menggunakan in-memory (slice)
- Matching engine menggunakan single goroutine via channel
- 1 order hanya bisa match dengan 1 order lawan (no partial fill)
- Harga match: BUY price >= SELL price

---

## Race Condition & Solusi

**Potensi race condition:**
- Concurrent order submission dari banyak HTTP request
- Goroutine penyimpan trade dan HTTP handler `/trades` akses slice bersamaan

**Solusi:**
- Matching engine menggunakan single goroutine yang membaca dari channel — hanya 1 proses match berjalan pada satu waktu, tanpa mutex
- `trades` slice dilindungi `sync.Mutex` — lock saat write di `ListenAndSave`, lock saat read di `GetAll`

---

## Strategi Non-blocking Broadcast

*(WebSocket — in progress)*

---

## 3 Bottleneck Utama

1. **Matching Engine single goroutine** — semua order diproses satu per satu. Solusi: sharding engine per stock symbol
2. **In-memory storage** — data hilang saat restart. Solusi: tambah Redis atau database sebagai persistent storage
3. **HTTP handler blocking** — `orderCh <- order` blocking sampai engine baca. Solusi: pakai buffered channel `make(chan Order, 1000)`

---

## API Documentation

### POST /order
Membuat order baru

**Request:**
```json
{
  "stock": "BBCA",
  "side": "BUY",
  "price": 9500,
  "quantity": 10
}
```

**Response:**
200 OK

### GET /trades
Mengambil semua trade yang sudah terjadi

**Response:**
```json
[
  {
    "ID": "uuid",
    "Stock": "BBCA",
    "Price": 9500,
    "Quantity": 10,
    "Timestamp": "2026-06-05T18:13:53Z"
  }
]
```

---

## Keterbatasan & Pengembangan Selanjutnya

- WebSocket untuk realtime broadcast belum diimplementasi
- Partial fill belum dihandle
- Authentication belum diimplementasi
- Storage masih in-memory


## Status Implementasi

- [x] POST /order — create order dengan concurrent-safe matching engine
- [x] GET /trades — trade history
- [x] Matching engine — thread-safe via channel
- [x] Clean architecture
- [x] GET /orders

- [ ] WebSocket — belum diimplementasi
- [ ] Price simulation — belum diimplementasi