# Loyiha Hujjatlari (Documentation)

Ushbu hujjatlar to'plami [`SPEC.md`](../SPEC.md) asosida **foydalanuvchi yaqin atrofida joylashgan ijara xonadonlar va hotellarni topish** veb-ilovasini ishlab chiqish uchun texnik qo'llanma va spetsifikatsiya hisoblanadi.

## Loyiha Maqsadi

Turistlar, shaharga yangi kelganlar va mahalliy foydalanuvchilar uchun interaktiv xarita hamda qidiruv orqali yaqin atrofdagi ijara xonadonlar va hotellarni tez topish, ularning ochiq ma'lumotlarini ko'rish hamda foydalanuvchi va ijarachilarni `0.1` dan `5.0` gacha (`0.1` qadam bilan) baholash imkonini beruvchi platforma yaratish.

## Texnologik Stek

| Qatlam | Texnologiya | Izoh |
| :--- | :--- | :--- |
| **Back End** | **Go** | REST API, biznes mantiq, media yuklash, autentifikatsiya |
| **Front End** | **Svelte + Tailwind CSS** | Tezkor SPA/SSR interfeys, interaktiv xarita UI |
| **Ma'lumotlar Bazasi** | **SQLite** | Yengil, faylga asoslangan relyatsion DB (`WAL` rejimi bilan) |
| **Dizayn Tizimi** | **Cyber** | To'q fon, neon aksentlar, HUD/grid elementlari |

## Hujjatlar Xaritasi

1. **[01-architecture.md](./01-architecture.md)** — Tizim arxitekturasi, loyiha papka tuzilishi, texnik qarorlar, xarita va media fayllar oqimi.
2. **[02-database-schema.md](./02-database-schema.md)** — SQLite jadvallari, ustunlar, bog'lanishlar, indekslar va geo-qidiruv formulasi.
3. **[03-api-spec.md](./03-api-spec.md)** — REST API endpointlari, so'rov/javob formatlari, autentifikatsiya va xato kodlari.
4. **[04-frontend-cyber-ui.md](./04-frontend-cyber-ui.md)** — Svelte sahifalari, komponentlar arxitekturasi, xarita UX va Cyber dizayn tizimi (Tailwind CSS).
5. **[05-roles-and-business-logic.md](./05-roles-and-business-logic.md)** — Rollar (`admin`, `user`), qo'shimcha imtiyozlar, bloklash, `0.1/5.0` baholash qoidalari va dinamik funksiyalar.
6. **[06-setup-and-roadmap.md](./06-setup-and-roadmap.md)** — Muhitni sozlash, ishga tushirish buyruqlari va bosqichma-bosqich amalga oshirish rejasi (Roadmap).

## `SPEC.md` Bo'yicha Asosiy Talablar Ro'yxati

- **Qidiruv va Xarita**: Yaqin atrofdagi ijara xonadonlar va hotellarni xarita yoki matn/filtr qidiruvi orqali topish.
- **Foydalanuvchini Topish**: Foydalanuvchini noyob `ID` yoki `login` orqali qidirish va ma'lumotlarini ko'rish.
- **Baholash Tizimi**: Foydalanuvchi va ijarachini `0.1` – `5.0` oralig'ida (`0.1` aniqlikda) baholash.
- **Admin Imkoniyatlari**:
  - Hududlarni belgilash va yangi hududlar qo'shish;
  - `ID` yoki `login` orqali foydalanuvchi ma'lumotlarini ko'rish;
  - Foydalanuvchiga qo'shimcha imtiyozlar berish yoki bloklash;
  - Yangi funksiya (xususiyat/atribut) va ma'lumotlar qo'shish;
  - Yangi ijara xonadoni yoki hotel ma'lumotlari va media fayllarini yuklash.
- **Foydalanuvchi Imkoniyatlari**:
  - Ro'yxatdan o'tish va tizimga kirish;
  - Xarita yoki qidiruv orqali yaqin hududdagi ijara xonadon / hotellarni va ularning ochiq ma'lumotlarini ko'rish.
