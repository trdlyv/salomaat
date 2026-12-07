# 1. Tizim Arxitekturasi

## Umumiy Arxitektura

Loyiha **Go Backend API** + **Svelte Frontend** + **SQLite** uchligiga asoslangan modul-monolit arxitekturada quriladi. Ishlab chiqishda (dev) backend va frontend alohida portlarda ishlaydi, production muhitida esa Go serveri Svelte build qilingan statik fayllarni ham tarqatishi (`embed` yoki `static` papka orqali) mumkin.

```text
+---------------------------------------------------------------+
|                    Client (Browser / Mobile)                  |
|            Svelte + Tailwind CSS (Cyber UI) + Map             |
+-------------------------------+-------------------------------+
                                | HTTPS / REST JSON + Multipart
                                v
+---------------------------------------------------------------+
|                         Go Backend                            |
|  +--------------+  +--------------+  +---------------------+  |
|  | Auth & RBAC  |  | Geo & Search |  | Media Upload Service|  |
|  | Middleware   |  | Service      |  | (Local Disk / Static|  |
|  +--------------+  +--------------+  +---------------------+  |
|  +--------------+  +--------------+  +---------------------+  |
|  | User & Admin |  | Rating (0.1) |  | Regions & Dynamic   |  |
|  | Service      |  | Service      |  | Features Service    |  |
|  +--------------+  +--------------+  +---------------------+  |
+-------------------------------+-------------------------------+
                                | SQL (database/sql + WAL)
                                v
+---------------------------------------------------------------+
|                     SQLite Database                           |
|          + Local Media Storage (./uploads/media/)             |
+---------------------------------------------------------------+
```

## Tavsiya Etilgan Loyiha Papka Tuzilishi

```text
.
├── SPEC.md
├── docs/                       # Loyiha hujjatlari
├── backend/                    # Go API serveri
│   ├── cmd/
│   │   └── server/
│   │       └── main.go         # Kirish nuqtasi, server va router ishga tushirish
│   ├── internal/
│   │   ├── config/             # Konfiguratsiya (.env, port, DB path, JWT secret)
│   │   ├── db/                 # SQLite ulanish va migratsiyalar
│   │   │   └── migrations/     # SQL migratsiya fayllari (001_init.sql, ...)
│   │   ├── models/             # Go structlar va DTOlar
│   │   ├── middleware/         # Auth (JWT), Admin/Privilege guard, CORS, Logger
│   │   ├── handlers/           # HTTP handlerlar (auth, users, properties, regions, ratings, admin)
│   │   ├── services/           # Biznes mantiq (geo hisoblash, reyting, media validation)
│   │   └── repository/         # SQLite so'rovlar qatlami
│   ├── uploads/                # Yuklangan rasm va video fayllar
│   └── go.mod
└── frontend/                   # Svelte + Tailwind CSS ilovasi
    ├── src/
    │   ├── lib/
    │   │   ├── api/            # Backend API client (fetch wrapper)
    │   │   ├── stores/         # Auth, user, map filter state (Svelte stores)
    │   │   ├── components/     # UI komponentlar (Map, PropertyCard, RatingModal, CyberButton)
    │   │   └── utils/          # Masofa formatlash, reyting validator, sana
    │   ├── routes/             # Sahifalar (Home/Map, Property Detail, Profile, Admin)
    │   ├── app.css             # Tailwind CSS va Cyber theme CSS o'zgaruvchilari
    │   └── App.svelte
    ├── package.json
    └── tailwind.config.js
```

## Asosiy Texnik Qarorlar (Tavsiya)

### 1. Go Backend
- **HTTP Router**: Standart `net/http` (Go 1.22+ metodli routing) yoki `chi` / `fiber` / `echo`. Oddiylik va uzoq muddatli barqarorlik uchun `chi` yoki Go 1.22+ `http.ServeMux` tavsiya etiladi.
- **SQLite Driver**: `modernc.org/sqlite` (CGO talab qilmaydi, Windows va Linuxda oson kompilyatsiya bo'ladi) yoki `github.com/mattn/go-sqlite3`.
- **SQLite Optimizatsiyasi**: Ishga tushganda quyidagi PRAGMA sozlamalari yoqilishi kerak:
  - `PRAGMA journal_mode = WAL;` (bir vaqtda o'qish va yozish tezligi uchun)
  - `PRAGMA foreign_keys = ON;` (jadvallararo yaxlitlik uchun)
  - `PRAGMA busy_timeout = 5000;`
- **Autentifikatsiya**: Parollar `bcrypt` (yoki `argon2id`) bilan xeshlanadi. Sessiya uchun `JWT` (Access Token) yoki HttpOnly cookie qo'llaniladi.

### 2. Xarita va Geolokatsiya
- **Xarita kutubxonasi**: **Leaflet** (`leaflet`) yoki **MapLibre GL JS** bilan OpenStreetMap / CartoDB Dark Matter (Cyber dizaynga juda mos to'q xarita) tile-laridan foydalanish tavsiya etiladi.
- **Foydalanuvchi joylashuvi**: Brauzerning `navigator.geolocation.getCurrentPosition()` API orqali foydalanuvchi koordinatalari (`lat`, `lng`) olinadi. Agar ruxsat berilmasa, tanlangan hudud (`region`) markazi standart koordinata sifatida ishlatiladi.
- **Yaqin obyektlarni topish**: Backend SQLite da bounding-box (kenglik/uzunlik oralig'i) bilan tez filtrlaydi va Go qatlamida (yoki SQLite math funksiyasi bilan) **Haversine** formulasi orqali aniq masofani (km/m) hisoblab tartiblaydi.

### 3. Media Fayllarni Saqlash
- Admin (yoki ruxsat berilgan ijarachi) yuklaydigan rasm/video fayllar MIME-turi (`image/jpeg`, `image/png`, `image/webp`, `video/mp4`) va hajmi bo'yicha tekshiriladi.
- Fayllar `uploads/properties/{property_id}/{uuid}.{ext}` ko'rinishida saqlanadi va backend `/media/...` URL orqali xizmat qiladi.
- SQLite da esa faqat fayl yo'li (`file_path`), turi (`image` / `video`), o'lchami va tartib raqami saqlanadi.

### 4. Kengaytiriluvchanlik (Yangi funksiya va ma'lumotlar qo'shish)
`SPEC.md` da admin **"yangi funksiya va ma'lumotlar qo'shish"** imkoniyatiga ega bo'lishi ko'rsatilgan. Buni kodni o'zgartirmasdan amalga oshirish uchun:
1. **Dinamik atributlar (`features`)**: Admin yangi xususiyatlar (masalan: `Wi-Fi`, `Konditsioner`, `Nonushta`, `24/7 Kirish`, `Parking`) qo'sha oladi va obyektlarga bog'laydi.
2. **Qo'shimcha JSON ma'lumotlar (`extra_data`)**: Obyektlar va foydalanuvchilar uchun ixtiyoriy kalit-qiymat juftliklarini saqlash imkoniyati (`JSON` ustuni).
