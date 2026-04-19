# Blok Frontend - Bileşen ve Sayfa Kılavuzu

## 📄 Sayfa Bileşenleri (Pages)

### HomePage.jsx
**Konum**: `src/pages/HomePage.jsx`

**Amaç**: Sosyal medya ana beslemesi

**Özellikler**:
- Video yükleme düğmesi
- Fotoğraf yükleme düğmesi
- Tüm media'nın birleşik listesi
- MediaCard bileşenleri ile gösterim
- Yükleme durumu yönetimi

**Kullanılan Stores**:
- `useContentStore` - Tüm media verisi
- `useAuthStore` - Kullanıcı kontrolü

**Dosyalar**:
- UploadModal (modal içinde)
- MediaCard (her öğe için)

---

### LoginPage.jsx
**Konum**: `src/pages/LoginPage.jsx`

**Amaç**: Kullanıcı giriş formu

**Özellikler**:
- Kullanıcı adı/şifre giriş alanları
- Form validasyonu
- Hata mesajları
- Kayıt linki
- Yükleme durumu göstergesi

**Kullanılan Stores**:
- `useAuthStore` - Login işlemi

**Yönlendirme**:
- Başarılı giriş → HomePage (`/`)
- Hesap yok → Register sayfası (`/register`)

---

### RegisterPage.jsx
**Konum**: `src/pages/RegisterPage.jsx`

**Amaç**: Yeni kullanıcı kaydı formu

**Özellikler**:
- Kullanıcı adı alanı
- Email alanı
- Şifre alanı
- Şifre onaylama alanı
- Input validasyonu
- Password matching kontrolü

**Kullanılan Stores**:
- `useAuthStore` - Register işlemi

**Yönlendirme**:
- Başarılı kayıt → Login sayfası (`/login`)
- Hesabı var → Login sayfası

---

### ProfilePage.jsx
**Konum**: `src/pages/ProfilePage.jsx`

**Amaç**: Kullanıcı profili yönetimi

**Özellikler**:
- Profil bilgilerini görüntüleme
- Profil düzenleme modu
- Profil fotoğrafı göster
- Username ve email düzenleme
- Profil kaydet
- Hesap silme

**Kullanılan Stores**:
- `useAuthStore` - Profil operasyonları

**Yönlendirme**:
- Korumalı rota (ProtectedRoute)
- Hesap silme → Login sayfası

---

## 🧩 Bileşenler (Components)

### Navbar.jsx
**Konum**: `src/components/Navbar.jsx`

**Amaç**: Üst navigasyon çubuğu

**Özellikler**:
- Blok logosu ve başlık
- Giriş sırasında gösterilen linkler (Home, Profile)
- Giriş yapılan kullanıcı adı görüntüsü
- Profil fotoğrafı mini göstergesi
- Logout düğmesi
- Giriş yapılmamışsa Login/Register linkler

**Props**: Hiçbiri (Header'dan Header'a erişir)

**Conditional Rendering**:
- Token varsa → Navigasyon menüsü
- Token yoksa → Auth linkler

---

### MediaCard.jsx
**Konum**: `src/components/MediaCard.jsx`

**Amaç**: Video veya fotoğraf kartı gösterimi

**Props**:
```jsx
{
  item: {           // Media nesnesi
    video_id/photo_id,
    title,
    description,
    video_url/photo_url,
    created_at,
    username
  },
  type: 'video' | 'photo'   // Media tipi
}
```

**Özellikler**:
- Media preview'i (video player veya görüntü)
- Başlık ve açıklama
- Oluşturma tarihi
- Oluşturan kullanıcı adı
- Like buton (kalp ikonu)
- Like sayısı
- Comment buton
- CommentSection bileşeni (açılabilir)
- Like/unlike işlevselliği

**Kullanılan Stores**:
- `useContentStore` - Like işlemleri
- `useAuthStore` - Kullanıcı kontrolü

---

### CommentSection.jsx
**Konum**: `src/components/CommentSection.jsx`

**Amaç**: Yorum gösterimi ve ekleme

**Props**:
```jsx
{
  mediaId: string,            // Video veya Fotoğraf ID
  type: 'video' | 'photo'    // Media tipi
}
```

**Özellikler**:
- Yorum input formu
- Yorum gönderme düğmesi
- Mevcut yorumlar listesi (maksimum 64px yükseklik)
- Yorum sahibi adı
- Yorum tarihi
- Yorum içeriği
- Loading durumu

**Kullanılan Stores**:
- `useContentStore` - Yorum işlemleri

---

### UploadModal.jsx
**Konum**: `src/components/UploadModal.jsx`

**Amaç**: Video/Fotoğraf yükleme modalı

**Props**:
```jsx
{
  type: 'video' | 'photo',    // Yükleme tipi
  onClose: () => void,        // Modal kapatma callback
  onSuccess: () => void       // Başarılı yükleme callback
}
```

**Özellikler**:
- Başlık input alanı
- Açıklama textarea
- Dosya seçim pencereleri (drag & drop)
- Dosya tipi validasyonu
- Hata mesajları
- Upload düğmesi
- Cancel düğmesi
- Loading durumu

**Kullanılan Stores**:
- `useContentStore` - Media oluşturma

**Validasyon**:
- Başlık gerekli (required)
- Dosya gerekli (required)
- Video dosya tipi kontrolü
- Fotoğraf dosya tipi kontrolü

---

### ProtectedRoute.jsx
**Konum**: `src/components/ProtectedRoute.jsx`

**Amaç**: Korumalı rotaları sarmalama

**Props**:
```jsx
{
  children: React.ReactNode   // Gösterilecek bileşen
}
```

**Özellikler**:
- Token kontrolü
- Profil bilgilerini otomatik yükleme
- Loading göstergesi
- Giriş yapılmamışsa /login'e yönlendirme
- User verisi yoksa profil yükleme

**Kullanılan Stores**:
- `useAuthStore` - Token ve profil kontrolü

---

## 🔄 Veri Akışı

### Yükleme Akışı
```
HomePage
  ↓
UploadModal (açılır)
  ↓
Form doldur (title, description, file)
  ↓
Upload düğmesine tıkla
  ↓
useContentStore.createVideo()
  ↓
API isteği (multipart/form-data)
  ↓
Backend işlemi
  ↓
onSuccess() callback
  ↓
HomePage modal kapatır ve feed yenilenir
```

### Beğenme Akışı
```
MediaCard
  ↓
Likebütüne tıkla
  ↓
Eğer beğenmişse: useContentStore.deleteLike()
Eğer beğenmemişse: useContentStore.createLike()
  ↓
API isteği
  ↓
Local state güncellenir
  ↓
UI yenilenir (kalp simgesi renk değişir)
```

### Yorum Akışı
```
MediaCard
  ↓
Comment düğmesine tıkla
  ↓
CommentSection görünür
  ↓
Yorum yaz ve gönder
  ↓
useContentStore.createComment()
  ↓
API isteği
  ↓
Yorum listesi güncellenir
  ↓
Yeni yorum gösterilir
```

---

## 🎯 Durum Yönetimi

### authStore Durumu
```javascript
{
  user: {
    id,
    username,
    email,
    user_photo,
    created_at,
    updated_at
  } | null,
  token: string | null,
  isLoading: boolean,
  error: string | null
}
```

### contentStore Durumu
```javascript
{
  videos: [],
  videosLoading: boolean,
  photos: [],
  photosLoading: boolean,
  comments: [],
  commentsLoading: boolean,
  likes: [],
  allMedia: [],
  allMediaLoading: boolean
}
```

---

## 🎨 Stil Sistem

### Tailwind Classes Kullanılan
```jsx
// Renkler
bg-blue-500, bg-red-500, bg-purple-600
text-gray-700, text-white

// Layout
flex, grid, gap-4
px-4, py-2

// Responsive
grid-cols-1, md:grid-cols-2, lg:grid-cols-3

// State'ler
hover:bg-blue-600, disabled:opacity-50
focus:outline-none, focus:ring-2

// Kart ve Container'lar
rounded-lg, shadow-md, shadow-lg
border, border-gray-300
```

### Custom Utilities (index.css)
```css
.spinner           /* Yükleme göstergesi */
.btn-primary       /* Mavi buton */
.btn-secondary     /* Gri buton */
.input-field       /* İnput stili */
.card              /* Kart stili */
```

---

## 🔀 Routing Yapısı

```
App.jsx
│
├── Navbar (her sayfa üstünde)
│
└── Routes
    ├── /login           → LoginPage (herkese açık)
    ├── /register        → RegisterPage (herkese açık)
    ├── /                → ProtectedRoute(HomePage)
    ├── /profile         → ProtectedRoute(ProfilePage)
    └── *                → Redir to /
```

---

## 📝 Form Validasyonları

### Login Formu
- ✓ Username gerekli
- ✓ Password gerekli
- ✓ Minimum hata mesajı

### Register Formu
- ✓ Username gerekli ve benzersiz
- ✓ Email gerekli ve geçerli
- ✓ Password minimum 6 karakter
- ✓ Şifreler eşleşmeli
- ✓ Gerçek zamanlı validasyon

### Profile Formu
- ✓ Username düzenlenebilir
- ✓ Email düzenlenebilir
- ✓ Photo URL opsiyonel

### Upload Formu
- ✓ Başlık gerekli
- ✓ Dosya gerekli
- ✓ Video/Fotoğraf tipi kontrolü
- ✓ Dosya boyutu kontrolü

---

## ⚡ Performance İpuçları

1. **Lazy Loading**: React Router'da sayfa lazy loading yapılabilir
2. **Image Optimization**: WebP formatı destekle
3. **Code Splitting**: Vite otomatik code splitting yapar
4. **Memoization**: MediaCard'lar React.memo ile sarılabilir

---

## 🧪 Testing Noktaları

### Unit Tests
- Yorum validasyonu
- Tarih formatlaması
- Email validasyonu

### Integration Tests
- Giriş akışı
- Profil güncelleme
- Video/fotoğraf yükleme
- Beğenme/Unlike işlemi

### E2E Tests
- Tam kayıt → Giriş → Homepage → Profil akışı
- Video yükleme → Beğenme → Yorum yapma

---

**Tüm Bileşenler ve Sayfalar Dokümante! 📚**
