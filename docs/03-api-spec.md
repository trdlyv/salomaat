# 3. REST API Spetsifikatsiyasi

Barcha API endpointlar `/api/v1` prefiksi bilan ishlaydi. Ma'lumot almashinuvi `application/json` (media yuklashda `multipart/form-data`) formatida bo'ladi.

## Umumiy Javob Formati

Muvaffaqiyatli javob:
```json
{
  "success": true,
  "data": { ... },
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 45
  }
}
```

Xato javobi:
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Reyting 0.1 dan 5.0 gacha va 0.1 qadamda bo'lishi kerak"
  }
}
```

**Autentifikatsiya sarlavhasi**:
`Authorization: Bearer <jwt_token>`

---

## 1. Autentifikatsiya (`/api/v1/auth`)

| Metod | Endpoint | Kirish | Tavsif |
| :--- | :--- | :--- | :--- |
| `POST` | `/auth/register` | Ochiq | Yangi foydalanuvchi ro'yxatdan o'tishi |
| `POST` | `/auth/login` | Ochiq | `login` va `password` bilan kirish (JWT qaytaradi) |
| `GET` | `/auth/me` | Auth | Joriy foydalanuvchi profili va imtiyozlari |

### `POST /api/v1/auth/register`
**Request:**
```json
{
  "login": "ali_99",
  "password": "StrongPassword123",
  "full_name": "Ali Valiyev",
  "phone": "+998901234567"
}
```
> Eslatma: Bloklangan foydalanuvchi (`is_blocked = 1`) `/auth/login` orqali kira olmaydi (`403 USER_BLOCKED` qaytadi).

---

## 2. Foydalanuvchilar (`/api/v1/users`)

| Metod | Endpoint | Kirish | Tavsif |
| :--- | :--- | :--- | :--- |
| `GET` | `/users/lookup?id=12` yoki `?login=ali_99` | Auth | Foydalanuvchini ID yoki login orqali topish |
| `GET` | `/users/{id}` | Auth | Foydalanuvchi ochiq profili va reytingi |
| `PATCH` | `/users/me` | Auth | O'z profilini (ism, telefon) yangilash |

### `GET /api/v1/users/lookup?login=ali_99`
**Response (`200 OK`):**
- Oddiy foydalanuvchiga: `id`, `login`, `full_name`, `rating_avg`, `rating_count`, `privileges` (masalan `verified_host`).
- Adminga qo'shimcha ravishda: `phone`, `role`, `is_blocked`, `block_reason`, `extra_data`, `created_at`.

---

## 3. Hududlar (`/api/v1/regions`)

| Metod | Endpoint | Kirish | Tavsif |
| :--- | :--- | :--- | :--- |
| `GET` | `/regions` | Ochiq | Faol hududlar ro'yxati (xarita markazi va radiusi bilan) |
| `GET` | `/regions/{id}` | Ochiq | Bitta hudud ma'lumotlari |
| `POST` | `/admin/regions` | Admin | Yangi hudud qo'shish va belgilash |
| `PATCH` | `/admin/regions/{id}` | Admin | Hudud koordinatasi, radiusi yoki polygonini tahrirlash |
| `DELETE` | `/admin/regions/{id}` | Admin | Hududni o'chirish/nofaol qilish |

### `POST /api/v1/admin/regions`
**Request:**
```json
{
  "name": "Toshkent - Amir Temur",
  "slug": "toshkent-amir-temur",
  "description": "Turistlar uchun markaziy hudud",
  "center_lat": 41.311081,
  "center_lng": 69.279737,
  "radius_km": 4.5,
  "polygon_geojson": ""
}
```

---

## 4. Ijara Xonadonlar va Hotellar (`/api/v1/properties`)

| Metod | Endpoint | Kirish | Tavsif |
| :--- | :--- | :--- | :--- |
| `GET` | `/properties` | Ochiq | Xarita va qidiruv bo'yicha ro'yxat (`lat`, `lng`, `radius_km`, `type`, `region_id`, `q`, `min_price`, `max_price`, `features`) |
| `GET` | `/properties/map-markers` | Ochiq | Xarita uchun yengillashtirilgan pinlar (`id`, `type`, `title`, `lat`, `lng`, `price_amount`, `rating_avg`) |
| `GET` | `/properties/{id}` | Ochiq | Obyektning barcha ochiq ma'lumotlari, media va funksiyalari |
| `POST` | `/admin/properties` | Admin / Imtiyozli* | Yangi ijara xonadon yoki hotel qo'shish |
| `PATCH` | `/admin/properties/{id}` | Admin / Imtiyozli* | Obyekt ma'lumotlarini tahrirlash |
| `DELETE` | `/admin/properties/{id}` | Admin | Obyektni o'chirish |
| `POST` | `/admin/properties/{id}/media` | Admin / Imtiyozli* | Media fayllar (rasm/video) yuklash (`multipart/form-data`) |
| `DELETE` | `/admin/properties/{id}/media/{mediaId}` | Admin | Media faylni o'chirish |

*\*Imtiyozli*: Admin `can_list_property` imtiyozini bergan foydalanuvchi faqat o'ziga tegishli obyektlarni qo'sha/tahrirlay oladi.

### `GET /api/v1/properties?lat=41.311&lng=69.279&radius_km=3&type=hotel`
**Response (`200 OK`):**
```json
{
  "success": true,
  "data": [
    {
      "id": 101,
      "type": "hotel",
      "title": "CyberStay Tashkent",
      "address": "Amir Temur ko'chasi 14",
      "latitude": 41.3125,
      "longitude": 69.2810,
      "distance_km": 0.21,
      "price_amount": 450000,
      "price_currency": "UZS",
      "price_period": "night",
      "rating_avg": 4.7,
      "rating_count": 18,
      "cover_image": "/media/properties/101/cover.webp",
      "owner": {
        "id": 5,
        "login": "cyber_host",
        "rating_avg": 4.9
      },
      "features": [
        { "key": "wifi", "name": "Bepul Wi-Fi", "value": "true" }
      ]
    }
  ]
}
```

---

## 5. Baholash Tizimi (`/api/v1/ratings`)

| Metod | Endpoint | Kirish | Tavsif |
| :--- | :--- | :--- | :--- |
| `POST` | `/ratings` | Auth | Foydalanuvchi, ijarachi yoki obyektga `0.1–5.0` baho qo'yish |
| `GET` | `/ratings/user/{id}` | Ochiq | Foydalanuvchi/ijarachi olgan baholar ro'yxati |
| `GET` | `/ratings/property/{id}` | Ochiq | Obyektga berilgan baholar ro'yxati |

### `POST /api/v1/ratings`
**Request:**
```json
{
  "target_type": "landlord",
  "target_user_id": 5,
  "score": 4.6,
  "comment": "Xonadon toza, ijarachi juda samimiy."
}
```
Validatsiya qoidalari:
- `score`: `0.1 <= score <= 5.0` va `0.1` ga karrali (`4.6` ruxsat, `4.65` rad etiladi).
- O'z-o'zini baholash taqiqlanadi (`rater_id != target_user_id`).

---

## 6. Admin Boshqaruvi (`/api/v1/admin`)

Barcha `/admin/*` endpointlar `role === 'admin'` va `is_blocked === 0` tekshiruvidan o'tadi.

| Metod | Endpoint | Tavsif |
| :--- | :--- | :--- |
| `GET` | `/admin/users` | Foydalanuvchilar ro'yxati (`?q=`, `?role=`, `?blocked=`) |
| `GET` | `/admin/users/find?query=ali_99` | ID (raqam bo'lsa) yoki login orqali aniq foydalanuvchini topish |
| `POST` | `/admin/users/{id}/privileges` | Foydalanuvchiga qo'shimcha imtiyoz berish |
| `DELETE` | `/admin/users/{id}/privileges/{key}` | Imtiyozni olib tashlash |
| `PATCH` | `/admin/users/{id}/block` | Foydalanuvchini bloklash yoki blokdan chiqarish |
| `PATCH` | `/admin/users/{id}/extra-data` | Foydalanuvchiga qo'shimcha ma'lumotlar (`extra_data`) yozish |
| `GET` | `/admin/features` | Barcha funksiyalar/atributlar ro'yxati |
| `POST` | `/admin/features` | Yangi funksiya qo'shish (masalan: `sauna`, `airport_transfer`) |
| `PATCH` | `/admin/features/{id}` | Funksiyani tahrirlash/nofaol qilish |

### `POST /api/v1/admin/users/{id}/privileges`
**Request:**
```json
{
  "privilege_key": "can_list_property",
  "note": "Tasdiqlangan ijarachi",
  "expires_at": null
}
```

### `PATCH /api/v1/admin/users/{id}/block`
**Request:**
```json
{
  "is_blocked": true,
  "block_reason": "Qoidalarni buzganligi sababli"
}
```
