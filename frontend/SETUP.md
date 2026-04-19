# Blok Frontend - Setup Guide

Adım adım frontend kurulum ve çalıştırması.

## 📋 Gereksinimler

- Node.js 16 veya daha yüksek
- npm veya yarn paket yöneticisi
- Blok backend API çalışır durumda (http://localhost:8080)

---

## 🚀 Kurulum Adımları

### 1. Frontend Projesine Git
```bash
cd /home/ezbernebere/Desktop/Blok/frontend
```

### 2. Bağımlılıkları Yükle

**Eğer npm'de sorun varsa:**

Eğer internet erişimi sorunları yaşıyorsanız, aşağıdaki alternatif npm registry'sini kullanabilirsiniz:

```bash
# Çin registry'sini kullan
npm install --registry https://registry.npmmirror.com

# Veya eğer paket listesini önbelleğe almışsa
npm install --offline

# Veya önce paketleri açıkça listele
npm list
```

**Normal kurulum:**
```bash
npm install
```

### 3. Ortam Yapılandırması

```bash
# .env dosyasını örnek dosyadan oluştur
cp .env.example .env
```

`.env` dosyasını açarak backend API URL'sini kontrol edin:
```env
REACT_APP_API_URL=http://localhost:8080
```

### 4. Geliştirme Sunucusunu Başlat

```bash
npm run dev
```

Terminal çıktısı göreceksiniz:
```
> blok-frontend@1.0.0 dev
> vite

  ➜  Local:   http://localhost:3000/
  ➜  press h to show help
```

### 5. Tarayıcıda Açın

Aşağıdaki URL'yi tarayıcınızda açın:
```
http://localhost:3000
```

---

## ✅ Kullanılabilir Komutlar

```bash
# Geliştirme sunucusu başlat (hot reload ile)
npm run dev

# Üretim için derle
npm run build

# Derlenmiş sürümü önizle
npm run preview

# Linting kontrol et
npm run lint
```

---

## 🔍 Test Etme

### 1. Kayıt Sayfası
- `http://localhost:3000/register` adresine git
- Yeni kullanıcı bilgilerini gir:
  - Username: `testuser`
  - Email: `test@example.com`
  - Password: `password123`

### 2. Giriş Sayfası
- `http://localhost:3000/login` adresine git
- Yukarıdaki bilgilerle giriş yap

### 3. Ana Sayfa
- Video/Fotoğraf yükleme butonlarını test et
- Feed'de içerikleri gör

### 4. Profil Sayfası
- `http://localhost:3000/profile` adresine git
- Profil bilgilerini düzenle

---

## 🐛 Sorun Giderme

### Problem: API Bağlantı Hatası
```
Error: Cannot connect to API
```

**Çözüm:**
1. Backend'in çalışıp çalışmadığını kontrol et:
   ```bash
   curl http://localhost:8080/health
   ```
2. `.env` dosyasında API URL'sini kontrol et
3. Tarayıcı konsolunda (F12) hata mesajını oku

### Problem: npm install Başarısız Oldu
```
npm ERR! code ECONNREFUSED
```

**Çözüm:**
```bash
# npm cache temizle
npm cache clean --force

# Global timeout'u artır
npm config set fetch-timeout 600000

# Tekrar dene
npm install
```

### Problem: Port 3000 Zaten Kullanımda
```
Error: listen EADDRINUSE :::3000
```

**Çözüm:**
```bash
# Port 3000'i kullanan işlemi bul ve kapat
lsof -i :3000
kill -9 <PID>

# Veya farklı port kullan
npm run dev -- --port 3001
```

### Problem: Styling Görünmüyor
**Çözüm:**
```bash
# Node modules'ü yeniden yükle
rm -rf node_modules package-lock.json
npm install
```

### Problem: Giriş Yapılamıyor
**Çözüm:**
1. Backend'in user endpoint'ini kontrol et
2. Hatalı kullanıcı adı/şifre olmadığını kontrol et
3. Tarayıcı konsolunun Network tabında API yanıtını kontrol et (F12)

---

## 📂 Proje Yapısı

```
frontend/
├── src/
│   ├── api/          # API istemcisi
│   ├── components/   # React bileşenleri
│   ├── pages/        # Sayfa bileşenleri
│   ├── stores/       # Zustand durum yönetimi
│   ├── hooks/        # Custom React hooks
│   ├── utils/        # Yardımcı fonksiyonlar
│   ├── App.jsx       # Ana uygulama
│   ├── main.jsx      # Giriş noktası
│   └── index.css     # Global stiller
├── public/           # Statik dosyalar
├── package.json      # Bağımlılıklar
├── vite.config.js    # Vite konfigürasyonu
├── tailwind.config.js # Tailwind ayarları
└── .env              # Ortam değişkenleri
```

---

## 🎨 Özellikler

✅ Kullanıcı Kayıt ve Giriş
✅ Video Yükleme
✅ Fotoğraf Yükleme
✅ Video/Fotoğraf Listesi
✅ Beğenme Sistemi
✅ Yorum Sistemi
✅ Kullanıcı Profili
✅ Responsive Tasarım

---

## 📚 Teknolojiler

- **React 18** - UI kütüphanesi
- **Vite** - Hızlı build tool
- **Tailwind CSS** - Stil yönetimi
- **Zustand** - Durum yönetimi
- **Axios** - HTTP istemcisi
- **React Router** - Yönlendirme

---

## 🌐 Production Dağıtımı

### 1. Production Build Oluştur
```bash
npm run build
```

Bu komut `dist/` klasörü içinde optimize edilmiş dosyalar oluşturur.

### 2. Sunucuya Yükle

**Vercel (En Kolay):**
```bash
npm install -g vercel
vercel
```

**Netlify:**
```bash
npm install -g netlify-cli
netlify deploy --prod --dir=dist
```

**Manuel Sunucu:**
1. `dist/` klasörünü sunucuya yükle
2. Web sunucusunu SPA modunda yapılandır

---

## 💡 İpuçları

1. **Hot Module Replacement (HMR):** Dosyaları kaydettiğinizde sayfa otomatik yenilenir
2. **React DevTools:** Chrome extension'ı indir ve yükle
3. **Network Tab:** API çağrılarını (F12 → Network) izle
4. **Console Hatası:** Loglama için console.log() ve console.error() kullan

---

## 📞 Yardım

Sorular veya sorunlar için:
1. Tarayıcı konsolunu kontrol et (F12)
2. Network tabından API yanıtlarını incele
3. Backend loglarını kontrol et
4. Proje dokümantasyonunu oku

---

**Başarılı kurulumlar! 🚀**
