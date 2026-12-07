# CyberStay — Yaqin Atrofdagi Ijara Xonadonlar va Hotellar Platformasi

`SPEC.md` va `docs/` hujjatlari asosida qurilgan **Go + Svelte + Tailwind CSS + SQLite (Cyber UI)** ilovasi.

## Tuzilishi

- `backend/` — Go REST API serveri, SQLite (`WAL`) ma'lumotlar bazasi, geo-qidiruv, `0.1/5.0` baholash, media fayl yuklash va admin boshqaruvi.
- `frontend/` — Svelte + Tailwind CSS + Leaflet Cyber xarita interfeysi.
- `docs/` — Arxitektura, DB sxemasi, API spetsifikatsiyasi, UI dizayn va biznes mantiq hujjatlari.

## Ishga Tushirish

### 1. Backend (Go 1.22+)

```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/server
```

Server `http://localhost:8080` da ishga tushadi va birinchi ishga tushirishda SQLite bazasini avtomatik yaratib boshlang'ich ma'lumotlarni (admin, demo hududlar va obyektlar) yuklaydi.

- **Boshlang'ich Admin**: `admin` / `admin12345`
- **Demo Ijarachi**: `cyber_host` / `host12345`

### 2. Frontend (Node.js 20+)

```bash
cd frontend
npm install
npm run dev
```

Frontend `http://localhost:5173` da ishga tushadi (`/api` va `/media` so'rovlari avtomatik `localhost:8080` ga proksi qilinadi).

Production build uchun:

```bash
cd frontend
npm run build
```

So'ng Go backend ishga tushirilsa, `frontend/dist` papkasidagi tayyor interfeysni to'g'ridan-to'g'ri `http://localhost:8080` orqali ham xizmat qiladi.
