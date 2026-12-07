# 2. Ma'lumotlar Bazasi Sxemasi (SQLite)

Ma'lumotlar bazasi **SQLite 3** da saqlanadi. Barcha jadvallarda `created_at` va `updated_at` ustunlari ISO-8601 (`TEXT`, masalan `2026-11-30T14:00:00Z`) formatida saqlanadi.

## ER Diagramma (Mantiqiy Bog'lanishlar)

```text
users (1) --------< (N) properties (owner_id / created_by)
  |                       |
  | (N)                   | (1)
  |---< user_privileges   |---< property_media
  |                       |
  |---< ratings >---------| (target_user_id / property_id)
  |
regions (1) ------< (N) properties
features (N) >----< (N) properties (property_features orqali)
```

## Jadvallar Spetsifikatsiyasi (SQL DDL)

```sql
PRAGMA foreign_keys = ON;

-- 1. Foydalanuvchilar jadvali
CREATE TABLE users (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    login           TEXT NOT NULL UNIQUE,          -- Login orqali qidirish va kirish uchun
    password_hash   TEXT NOT NULL,
    full_name       TEXT NOT NULL DEFAULT '',
    phone           TEXT NOT NULL DEFAULT '',
    role            TEXT NOT NULL DEFAULT 'user'   -- 'admin' | 'user'
                    CHECK (role IN ('admin', 'user')),
    is_blocked      INTEGER NOT NULL DEFAULT 0     -- 0 = faol, 1 = bloklangan
                    CHECK (is_blocked IN (0, 1)),
    block_reason    TEXT NOT NULL DEFAULT '',
    rating_avg      REAL NOT NULL DEFAULT 0.0,     -- 0.0 dan 5.0 gacha (0.1 aniqlikda)
    rating_count    INTEGER NOT NULL DEFAULT 0,
    extra_data      TEXT NOT NULL DEFAULT '{}',    -- Admin qo'shadigan qo'shimcha JSON ma'lumotlar
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX idx_users_login ON users(login);
CREATE INDEX idx_users_role ON users(role);

-- 2. Foydalanuvchiga berilgan qo'shimcha imtiyozlar (Admin tomonidan boshqariladi)
CREATE TABLE user_privileges (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    privilege_key   TEXT NOT NULL,                 -- Masalan: 'can_list_property', 'verified_host', 'vip_search', 'moderator'
    granted_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    note            TEXT NOT NULL DEFAULT '',
    expires_at      TEXT,                          -- NULL bo'lsa muddatsiz
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    UNIQUE (user_id, privilege_key)
);

-- 3. Hududlar jadvali (Admin hududni belgilaydi va yangilarini qo'shadi)
CREATE TABLE regions (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    name            TEXT NOT NULL UNIQUE,          -- Masalan: "Toshkent - Chilonzor", "Samarqand Markaz"
    slug            TEXT NOT NULL UNIQUE,
    description     TEXT NOT NULL DEFAULT '',
    center_lat      REAL NOT NULL,                 -- Xarita markazi kengligi
    center_lng      REAL NOT NULL,                 -- Xarita markazi uzunligi
    radius_km       REAL NOT NULL DEFAULT 5.0,     -- Hudud qamrov radiusi (km)
    polygon_geojson TEXT NOT NULL DEFAULT '',      -- Ixtiyoriy GeoJSON chegarasi (xaritada hududni chizish uchun)
    is_active       INTEGER NOT NULL DEFAULT 1,
    created_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- 4. Ijara xonadonlar va hotellar jadvali
CREATE TABLE properties (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    region_id       INTEGER REFERENCES regions(id) ON DELETE SET NULL,
    owner_id        INTEGER REFERENCES users(id) ON DELETE SET NULL, -- Ijarachi / mas'ul foydalanuvchi
    created_by      INTEGER NOT NULL REFERENCES users(id),
    type            TEXT NOT NULL CHECK (type IN ('apartment', 'hotel')), -- 'apartment' (ijara xonadon) | 'hotel'
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    address         TEXT NOT NULL,
    latitude        REAL NOT NULL,
    longitude       REAL NOT NULL,
    price_amount    REAL NOT NULL DEFAULT 0.0,
    price_currency  TEXT NOT NULL DEFAULT 'UZS',   -- 'UZS' | 'USD'
    price_period    TEXT NOT NULL DEFAULT 'night'  -- 'night' | 'month' | 'day'
                    CHECK (price_period IN ('night', 'day', 'month')),
    rooms_count     INTEGER NOT NULL DEFAULT 1,
    max_guests      INTEGER NOT NULL DEFAULT 2,
    contact_phone   TEXT NOT NULL DEFAULT '',
    is_available    INTEGER NOT NULL DEFAULT 1,
    is_published    INTEGER NOT NULL DEFAULT 1,
    rating_avg      REAL NOT NULL DEFAULT 0.0,
    rating_count    INTEGER NOT NULL DEFAULT 0,
    extra_data      TEXT NOT NULL DEFAULT '{}',    -- Admin qo'shadigan qo'shimcha ma'lumotlar (JSON)
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX idx_properties_geo ON properties(latitude, longitude);
CREATE INDEX idx_properties_region ON properties(region_id);
CREATE INDEX idx_properties_type ON properties(type);
CREATE INDEX idx_properties_owner ON properties(owner_id);

-- 5. Obyekt media fayllari (rasm va videolar)
CREATE TABLE property_media (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    property_id     INTEGER NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    media_type      TEXT NOT NULL CHECK (media_type IN ('image', 'video')),
    file_path       TEXT NOT NULL,                 -- Nisbiy yo'l: properties/12/uuid.webp
    original_name   TEXT NOT NULL DEFAULT '',
    mime_type       TEXT NOT NULL,
    file_size       INTEGER NOT NULL DEFAULT 0,
    sort_order      INTEGER NOT NULL DEFAULT 0,
    is_cover        INTEGER NOT NULL DEFAULT 0,    -- Asosiy muqova rasmi
    uploaded_by     INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX idx_property_media_prop ON property_media(property_id, sort_order);

-- 6. Dinamik funksiyalar / qulayliklar katalogi (Admin yangi funksiya qo'shadi)
CREATE TABLE features (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    key             TEXT NOT NULL UNIQUE,          -- Masalan: 'wifi', 'ac', 'breakfast'
    name            TEXT NOT NULL,                 -- Ko'rinadigan nomi: "Bepul Wi-Fi"
    icon            TEXT NOT NULL DEFAULT 'chip',  -- Cyber icon nomi
    category        TEXT NOT NULL DEFAULT 'general', -- 'amenity' | 'rule' | 'service' | 'general'
    value_type      TEXT NOT NULL DEFAULT 'boolean'
                    CHECK (value_type IN ('boolean', 'text', 'number')),
    is_active       INTEGER NOT NULL DEFAULT 1,
    created_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- 7. Obyekt va funksiyalar bog'lanishi
CREATE TABLE property_features (
    property_id     INTEGER NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    feature_id      INTEGER NOT NULL REFERENCES features(id) ON DELETE CASCADE,
    value           TEXT NOT NULL DEFAULT 'true',
    PRIMARY KEY (property_id, feature_id)
);

-- 8. Baholash jadvali (0.1 dan 5.0 gacha, 0.1 qadam)
CREATE TABLE ratings (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    rater_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- Baho beruvchi
    target_type     TEXT NOT NULL CHECK (target_type IN ('user', 'landlord', 'property')),
    target_user_id  INTEGER REFERENCES users(id) ON DELETE CASCADE,          -- Foydalanuvchi yoki ijarachi ID
    property_id     INTEGER REFERENCES properties(id) ON DELETE CASCADE,     -- Agar obyektga baho berilsa
    score           REAL NOT NULL CHECK (
                        score >= 0.1 AND score <= 5.0 AND
                        ABS(ROUND(score * 10) - (score * 10)) < 0.0001
                    ),
    comment         TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    CHECK (target_user_id IS NOT NULL OR property_id IS NOT NULL)
);

-- Bir foydalanuvchi aynan bir obyektni/foydalanuvchini bir marta baholashi (keyin yangilashi mumkin)
CREATE UNIQUE INDEX idx_ratings_unique_user
    ON ratings(rater_id, target_type, target_user_id)
    WHERE target_user_id IS NOT NULL;

CREATE UNIQUE INDEX idx_ratings_unique_property
    ON ratings(rater_id, target_type, property_id)
    WHERE property_id IS NOT NULL;
```

## Reytingni Saqlash va Hisoblash (0.1 / 5.0)

- `score` qiymati `0.1`, `0.2`, ..., `4.9`, `5.0` ko'rinishida bo'lishi shart.
- Floating-point xatoliklaridan qochish uchun backendda `math.Round(score*10)` orqali tekshiriladi va SQLite `CHECK` orqali nazorat qilinadi.
- Har safar yangi baho qo'shilganda yoki yangilanganda, tegishli `users.rating_avg` (yoki `properties.rating_avg`) `ROUND(AVG(score), 1)` sifatida qayta hisoblanadi.

## Geo-qidiruv Mantiqi

Foydalanuvchi koordinatasi `(userLat, userLng)` va radius `R` (km) berilganda:
1. Dastlab SQLite da tezkor bounding box filtr qo'llaniladi:
   - `lat_delta = R / 111.0`
   - `lng_delta = R / (111.0 * cos(radians(userLat)))`
   - `WHERE latitude BETWEEN userLat - lat_delta AND userLat + lat_delta`
   - `AND longitude BETWEEN userLng - lng_delta AND userLng + lng_delta`
2. Olingan natijalar ustida Go xizmatida aniq **Haversine** masofasi hisoblanadi, `distance_km <= R` bo'lganlar qoldiriladi va eng yaqinidan uzoqqa qarab saralanadi.
