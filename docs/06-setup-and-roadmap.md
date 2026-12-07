# 6. Loyihani Sozlash va Amalga Oshirish Rejasi (Setup & Roadmap)

## 1. Talab Qilinadigan Dasturlar

- **Go**: `1.22+`
- **Node.js**: `20+` va `npm` (yoki `pnpm`)
- **SQLite**: Alohida server o'rnatish shart emas (`modernc.org/sqlite` Go ichida ishlaydi; CLI tekshirish uchun `sqlite3` ixtiyoriy)

---

## 2. Muhit O'zgaruvchilari (`.env`)

`backend/.env` fayli uchun namuna:

```env
APP_PORT=8080
APP_ENV=development
DB_PATH=./data/app.db
UPLOAD_DIR=./uploads
JWT_SECRET=change_this_to_a_long_random_secret_key
JWT_EXPIRES_HOURS=72
CORS_ALLOWED_ORIGIN=http://localhost:5173
MAX_IMAGE_SIZE_MB=10
MAX_VIDEO_SIZE_MB=50
```

Dastur birinchi marta ishga tushganda:
1. SQLite migratsiyalarini avtomatik bajaradi.
2. Agar bazada birorta `admin` bo'lmasa, konfiguratsiya yoki CLI orqali boshlang'ich **Super Admin** hisobini yaratadi (masalan `ADMIN_INIT_LOGIN` / `ADMIN_INIT_PASSWORD`).

---

## 3. Ishlab Chiqish Muhitida Ishga Tushirish (Rejalashtirilgan)

**Backend (Go):**
```bash
cd backend
go mod tidy
go run ./cmd/server
```

**Frontend (Svelte + Tailwind):**
```bash
cd frontend
npm install
npm run dev
```

---

## 4. Bosqichma-Bosqich Rivojlantirish Rejasi (Roadmap)

### 1-Bosqich: Poydevor (Backend + DB + Auth)
- [ ] Go loyihasini yaratish (`go mod init`), konfiguratsiya va SQLite `WAL` ulanishini sozlash.
- [ ] `001_init.sql` migratsiyasini yozish (barcha jadvallar va indekslar).
- [ ] `POST /auth/register`, `POST /auth/login`, `GET /auth/me` va `AuthMiddleware` / `AdminMiddleware` yozish.
- [ ] Foydalanuvchini ID yoki login orqali topish (`/users/lookup`) endpointini qo'shish.

### 2-Bosqich: Hududlar, Obyektlar va Media
- [ ] Admin uchun hududlar (`regions`) CRUD API larini yaratish.
- [ ] Ijara xonadonlar va hotellar (`properties`) CRUD + geo-qidiruv (bounding box + Haversine) API larini yaratish.
- [ ] Media fayl yuklash (`multipart/form-data`), validatsiya va statik xizmat (`/media/...`) qo'shish.
- [ ] Dinamik funksiyalar (`features`) va `extra_data` boshqaruvini qo'shish.

### 3-Bosqich: Baholash va Admin Nazorati
- [ ] `0.1–5.0` baholash API (`POST /ratings`) va o'rtacha reytingni qayta hisoblash servisi.
- [ ] Admin tomonidan imtiyoz berish (`user_privileges`) va foydalanuvchini bloklash (`is_blocked`) mexanizmi.
- [ ] Backend unit va integratsiya testlari (geo-masofa, `0.1` reyting cheklovlari, RBAC).

### 4-Bosqich: Cyber Frontend (Svelte + Tailwind CSS)
- [ ] Svelte + Vite + Tailwind CSS loyihasini yaratish, Cyber rang palitrasi va shriftlarni ulash.
- [ ] Asosiy sahifa: Dark Cyber xarita (Leaflet/MapLibre), GPS joylashuv, radius filtri va obyekt kartochkalari.
- [ ] Obyekt tafsilotlari sahifasi (rasm/video galereya, funksiyalar, ijarachi reytingi).
- [ ] Foydalanuvchi qidiruvi (ID/login) va `0.1–5.0` Neon Slider baholash komponenti.
- [ ] Admin Panel (hudud chizish/belgilash, obyekt va media yuklash, foydalanuvchilarni boshqarish, yangi funksiya qo'shish).

### 5-Bosqich: Yakuniy Tekshiruv va Build
- [ ] Frontend build (`npm run build`) ni Go statik fayllar serveriga ulash.
- [ ] To'liq end-to-end tekshiruv (ro'yxatdan o'tish, admin obyekt qo'shishi, turist xaritadan topishi, baholash).
