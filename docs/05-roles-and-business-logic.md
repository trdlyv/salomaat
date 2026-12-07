# 5. Rollar, Ruxsatlar va Biznes Mantiq

Ushbu hujjat `SPEC.md` dagi rollar, baholash tizimi va ma'lumotlarni boshqarish qoidalarini aniqlashtiradi.

---

## 1. Rollar va Imtiyozlar Matritsasi

Tizimda 2 ta asosiy rol mavjud: **`admin`** va **`user`**. Bundan tashqari, `admin` oddiy foydalanuvchilarga qo'shimcha **`privileges`** (imtiyozlar) bera oladi.

| Imkoniyat | Mehmon (Auth yo'q) | Foydalanuvchi (`user`) | Imtiyozli User (masalan `can_list_property`) | Admin (`admin`) |
| :--- | :---: | :---: | :---: | :---: |
| Ro'yxatdan o'tish / Kirish | Ha | Ha | Ha | Ha |
| Xarita va qidiruvdan foydalanish | Ha | Ha | Ha | Ha |
| Obyekt ochiq ma'lumotlari va media ko'rish | Ha | Ha | Ha | Ha |
| Foydalanuvchini ID / login orqali topish | Yo'q | Ha (ochiq profil) | Ha (ochiq profil) | Ha (to'liq ma'lumot) |
| Foydalanuvchi va ijarachini `0.1/5` baholash | Yo'q | Ha | Ha | Ha |
| O'z e'lonini (xonadon/hotel) yuklash | Yo'q | Yo'q | Ha (faqat o'ziniki) | Ha (istalgan) |
| Hudud belgilash va yangisini qo'shish | Yo'q | Yo'q | Yo'q | Ha |
| Foydalanuvchiga imtiyoz berish / bloklash | Yo'q | Yo'q | Yo'q | Ha |
| Yangi funksiya (`features`) va `extra_data` qo'shish | Yo'q | Yo'q | Yo'q | Ha |

### Qo'shimcha Imtiyoz Turlari (`user_privileges.privilege_key`)
Admin quyidagi standart yoki yangi imtiyozlarni tayinlashi mumkin:
- `can_list_property` — foydalanuvchi o'z ijara xonadoni yoki hotelini qo'shishi va media yuklashi mumkin (ijarachi roli).
- `verified_host` — profili va obyektlari yonida "Tasdiqlangan" Cyber nishoni chiqadi.
- `vip_support` — qo'shimcha imtiyoz/ustuvorlik belgisi.
- Admin istalgan yangi `privilege_key` matnini ham yarata oladi.

---

## 2. Bloklash Mexanizmi

- Admin `is_blocked = true` qilgan foydalanuvchining:
  - Mavjud JWT tokenlari `AuthMiddleware` da DB dagi `is_blocked` tekshiruvi orqali darhol rad etiladi (`403 Forbidden`).
  - Yangi login qilishga urinishlari rad etiladi va `block_reason` ko'rsatiladi.
  - Bloklangan ijarachining obyektlari avtomatik ravishda xarita qidiruvidan yashirilishi mumkin (sozlanadigan qoida).

---

## 3. Foydalanuvchi va Ijarachini `0.1 / 5.0` Baholash Qoidalari

`SPEC.md` talabiga ko'ra baholash tizimi `0.1` dan `5.0` gacha aniqlikda ishlaydi.

1. **Ruxsat etilgan qiymatlar**: `0.1, 0.2, 0.3, ..., 4.9, 5.0`.
   - `0.0` yoki `5.1` kabi qiymatlar qabul qilinmaydi.
   - `0.1` ga karrali bo'lmagan qiymatlar (masalan `3.75`) rad etiladi.
2. **Kim kimni baholaydi**:
   - Tizimga kirgan (`is_blocked = 0`) har qanday foydalanuvchi boshqa **foydalanuvchini** (`target_type = 'user'`), **ijarachini** (`target_type = 'landlord'`) yoki **obyektni** (`target_type = 'property'`) baholashi mumkin.
   - Foydalanuvchi o'zini-o'zi baholay olmaydi.
3. **Qayta baholash**:
   - Bir foydalanuvchi aynan bir ijarachi yoki foydalanuvchiga faqat 1 ta faol baho qoldiradi; agar qayta baholasa, avvalgi bahosi yangilanadi (`UPSERT`).
4. **O'rtacha reytingni hisoblash**:
   - Har bir bahodan so'ng `rating_avg` qiymati `0.1` aniqlikda yaxlitlab saqlanadi (masalan `4.3`).
   - Agar hali birorta baho berilmagan bo'lsa, `rating_avg = 0.0`, `rating_count = 0` bo'ladi (UI da `"Baholanmagan"` deb ko'rsatiladi).

---

## 4. Media Fayllarni Yuklash Qoidalari

- **Ruxsat etilgan formatlar**:
  - Rasmlar: `.jpg`, `.jpeg`, `.png`, `.webp` (maksimal `10 MB` / fayl).
  - Videolar: `.mp4`, `.webm` (maksimal `50 MB` / fayl).
- **Xavfsizlik**:
  - Fayl kengaytmasi bilan birga haqiqiy MIME-turi (`http.DetectContentType` orqali magic bytes) tekshiriladi.
  - Fayl nomi foydalanuvchi yuborgan asl nom bilan saqlanmaydi — xavfsizlik uchun UUID ga o'zgartiriladi.
- **Limit**: Har bir obyekt uchun tavsiya etilgan limit — maksimum `15` ta rasm va `2` ta video.

---

## 5. ID yoki Login Orqali Topish Qoidasi

- Qidiruv kiritilgan matn faqat raqamlardan iborat bo'lsa (masalan `42`), tizim birinchi navbatda `users.id = 42` bo'yicha qidiradi (agar topilmasa `login = '42'` bo'yicha ham tekshirishi mumkin).
- Matnli kiritish bo'lsa (masalan `kamron_dev`), `LOWER(users.login) = LOWER(?)` orqali aniq topadi; admin panelida esa qisman moslik (`LIKE '%query%'`) ro'yxati ham ko'rsatiladi.
