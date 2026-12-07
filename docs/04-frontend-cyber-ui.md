# 4. Frontend Arxitekturasi va Cyber Dizayn Tizimi

Frontend **Svelte** va **Tailwind CSS** yordamida quriladi. Dizayn yo'nalishi — **Cyber** (futuristik, to'q fonli, neon chiziqli, HUD uslubidagi tezkor interfeys).

---

## Sahifalar va Marshrutlar (Routes)

| Yo'l (Route) | Kimlar uchun | Asosiy vazifasi |
| :--- | :--- | :--- |
| `/` | Hamma | **Asosiy Xarita & Qidiruv**: Turistlar va yangi kelganlar uchun yaqin atrofdagi ijara xonadon/hotellar xaritasi, filtrlar (turi, radius, narx, hudud, qulayliklar), ro'yxat kartochkalari |
| `/property/:id` | Hamma | **Obyekt sahifasi**: Media galereya (rasm/video), narx, manzil, xaritadagi joylashuv, dinamik funksiyalar (`Wi-Fi`, ...), ijarachi profili va `0.1–5.0` reyting |
| `/users/lookup` | Auth | **Foydalanuvchi qidiruvi**: ID yoki `login` kiritib foydalanuvchi/ijarachi profilini topish va baholash |
| `/users/:id` | Auth | **Foydalanuvchi profili**: Ochiq ma'lumotlar, imtiyoz nishonlari (badges), olgan baholar (`0.1/5.0`), baho berish formasi |
| `/auth/login` | Mehmon | Kirish sahifasi |
| `/auth/register` | Mehmon | Ro'yxatdan o'tish sahifasi |
| `/admin` | Admin | **Cyber Command Center (Admin Panel)**: Hududlar boshqaruvi, foydalanuvchi qidirish/bloklash/imtiyoz berish, yangi funksiya qo'shish, yangi obyekt + media yuklash |

---

## Xarita UX (Turistlar va Shaharda Yangilar Uchun)

1. **Split-View Layout (Desktop)** / **Map-First Toggle (Mobile)**:
   - Chap/pastki qismda yaqin obyektlar ro'yxati (`masofa km`, `narx`, `0.1/5.0 reyting`, muqova rasmi).
   - O'ng/asosiy qismda to'liq interaktiv **Dark Cyber Map** (Leaflet/MapLibre + Dark tile layer).
2. **"Mening Joylashuvim" (Locate Me) tugmasi**:
   - Bosilganda brauzer geolokatsiyasini oladi, foydalanuvchi atrofida neon radar doirasini (`radius_km`: 1km, 3km, 5km, 10km) chizadi va eng yaqin xonadon/hotellarni darhol ko'rsatadi.
3. **Hudud Tezkor Tanlovi (Region Chips)**:
   - GPS ishlamasa yoki turist boshqa tumanni ko'rmoqchi bo'lsa, admin kiritgan hududlar (`Chilonzor`, `Samarqand Markaz`, ...) dan birini tanlashi bilan xarita o'sha hududga uchib boradi.
4. **Custom Cyber Pinlar**:
   - `hotel` uchun — Neon Cyan (`#00F0FF`) ikonkali pin.
   - `apartment` uchun — Neon Magenta/Purple (`#FF2A85` / `#A855F7`) ikonkali pin.
   - Pin bosilganda kichik HUD popup kartochka ochiladi.

---

## Cyber Dizayn Tizimi (Tailwind CSS)

### Rang Palitrasi

| Token | Hex | Qo'llanilishi |
| :--- | :--- | :--- |
| `--bg-void` | `#07090F` | Asosiy sahifa foni |
| `--bg-panel` | `#0E1320` | Kartochkalar, sidebar, modallar |
| `--bg-elevated` | `#161E31` | Inputlar, hover holatlari |
| `--cyber-cyan` | `#00F0FF` | Asosiy aksent, faol tugmalar, hotellar |
| `--cyber-magenta` | `#FF2A85` | Ijara xonadonlar, ogohlantirish/aksent |
| `--cyber-lime` | `#39FF14` | Faol holat, tasdiqlangan imtiyoz, muvaffaqiyat |
| `--cyber-amber` | `#FFB800` | `0.1/5.0` reyting yulduzi / qiymati |
| `--text-primary` | `#E6F1FF` | Asosiy matn |
| `--text-muted` | `#7A88A8` | Ikkinchi darajali matn |
| `--border-neon` | `rgba(0, 240, 255, 0.25)` | Kiber ramkalar |

### Tipografiya va Vizual Elementlar
- **Sarlavhalar / Raqamlar (Reyting, Narx, ID)**: `Orbitron` yoki `Rajdhani` / `JetBrains Mono` (Google Fonts).
- **Asosiy matn**: `Inter` yoki `Space Grotesk` (o'zbekcha kirill/lotin belgilarini to'liq qo'llab-quvvatlaydi).
- **Cyber Kartochkalar**:
  - `1px solid rgba(0, 240, 255, 0.25)` ramka.
  - Yengil `box-shadow: 0 0 18px rgba(0, 240, 255, 0.08)` neon nur.
  - Burchaklari kesilgan (`clip-path`) yoki kichik texnik `ID #0104` / `LAT: 41.31` belgili HUD headerlar.
- **Reyting Slayderi (`0.1` – `5.0`)**:
  - Oddiy 5 ta yulduzcha o'rniga, `0.1` aniqlikda tanlash imkonini beruvchi **Cyber Neon Slider** (`step="0.1"`, `min="0.1"`, `max="5.0"`) + tezkor tugmalar (`1.0`, `2.5`, `4.0`, `5.0`) va jonli raqamli displey (`4.7 / 5.0`).

### `tailwind.config.js` Namuna Sozlamasi

```js
export default {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  theme: {
    extend: {
      colors: {
        cyber: {
          void: '#07090F',
          panel: '#0E1320',
          elevated: '#161E31',
          cyan: '#00F0FF',
          magenta: '#FF2A85',
          lime: '#39FF14',
          amber: '#FFB800',
        }
      },
      fontFamily: {
        display: ['Rajdhani', 'sans-serif'],
        mono: ['JetBrains Mono', 'monospace'],
        sans: ['Inter', 'sans-serif'],
      },
      boxShadow: {
        'neon-cyan': '0 0 15px rgba(0, 240, 255, 0.35)',
        'neon-magenta': '0 0 15px rgba(255, 42, 133, 0.35)',
      }
    }
  }
}
```
