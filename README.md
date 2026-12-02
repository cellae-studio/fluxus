# fluxus

Wails 3.0.0, SvelteKit 3, Svelte 5, TypeScript ve Tailwind CSS 4 ile oluşturulmuş masaüstü uygulaması.
Resmî Svelte başlangıç şablonundaki Go selamlama servisini ve zaman olayını içerir.

## Geliştirme

Go 1.26+, Node.js 22.17+ (Node.js 26 önerilir), npm ve Wails 3 CLI gerekir.

```sh
cd fluxus
wails3 dev
```

İlk çalıştırmada bağımlılıklar indirilir ve TypeScript bağlamaları
`frontend/bindings/` altında üretilir. İnternet erişimi gerekir.

## SvelteKit ve Tailwind

SvelteKit, Wails WebView içinde istemci tarafında çalışır (`ssr = false`).
Statik adaptör `frontend/dist/index.html` girişini ve uygulama dosyalarını üretir;
Wails bunları Go uygulamasına gömer. Backend işlemleri Go servisleri üzerinden yapılır.
SvelteKit sunucu uç noktaları ve sunucu form eylemleri bu masaüstü yapısında kullanılmaz.

Tailwind sınıfları `.svelte` dosyalarında doğrudan kullanılabilir:

```svelte
<h1 class="text-3xl font-bold">fluxus</h1>
```

Global CSS ve Tailwind eklentileri `frontend/src/app.css` içinde tanımlanır.

## SQLite

`github.com/mattn/go-sqlite3` sürücüsü `database/sql` üzerinden kullanılır.
`DatabaseService`, Wails açılışında bağlantıyı doğrular ve kapanışta kapatır.
Veritabanı `os.UserConfigDir()/fluxus/fluxus.db` altında tutulur:

- macOS: `~/Library/Application Support/fluxus/fluxus.db`
- Windows: `%AppData%/fluxus/fluxus.db`
- Linux: `$XDG_CONFIG_HOME/fluxus/fluxus.db` (varsayılan `~/.config/fluxus/fluxus.db`)

WAL modu, foreign key kontrolü ve 5 saniyelik kilit bekleme süresi açıktır.
Bağlantı havuzu tek bağlantıyla çalışır. Uygulamaya özel tablolar ve sorgular
`internal/services/database.go` içinde eklenebilir; başlangıçta uygulama tablosu oluşturulmaz.

Svelte tarafında, Wails içinden bağlantı bilgilerini okumak için:

```ts
import { DatabaseService } from '#lib/services/backend.js';

const { path, version } = await DatabaseService.Info();
```

Bu çağrı Wails WebView içinde çalışır. Düz tarayıcı önizlemesi Go servisine erişemez.

Sürücü **CGO_ENABLED=1** ve C derleyicisi gerektirir. macOS'ta Xcode Command Line
Tools kullanılır. Windows derlemesinde de CGO varsayılan olarak açıktır;
macOS/Linux üzerinden Windows'a çapraz derleme Wails Docker aracını gerektirir.
Docker sunucu derlemesi için CGO uyumlu imajlar kullanılmalıdır:

```sh
wails3 task build:docker CGO_ENABLED=1 GO_IMAGE=golang:bookworm RUNTIME_IMAGE=gcr.io/distroless/base-debian12
```

Veritabanı testleri geçici dizinlerde çalışır; gerçek uygulama dosyasını değiştirmez:

```sh
CGO_ENABLED=1 go test ./...
```

[Sürücü belgeleri](https://github.com/mattn/go-sqlite3)

## Derleme

```sh
wails3 build
```

Çıktı: `bin/fluxus` (Windows'ta `bin/fluxus.exe`). macOS `.app` paketi için:

```sh
wails3 package
```

Çıktı: `bin/fluxus.app`.

Bağlamalar üretildikten sonra frontend tip kontrolü:

```sh
cd frontend
npm run check
```

## Dosya yapısı

```text
fluxus/
├── main.go                     # Giriş noktası ve gömülü frontend dosyaları
├── internal/
│   ├── desktop/app.go           # Wails kurulumu, pencere ve uygulama olayları
│   └── services/
│       ├── database.go         # SQLite bağlantısı ve yaşam döngüsü
│       ├── database_test.go    # SQLite kalıcılık ve hata senaryoları
│       └── greet.go            # Örnek Go servisi
├── frontend/
│   ├── bindings/               # Wails tarafından üretilen TypeScript kodu
│   ├── src/
│   │   ├── app.html            # HTML kabuğu
│   │   ├── app.css             # Global CSS ve Tailwind
│   │   ├── lib/
│   │   │   ├── assets/         # Bileşenlerle içe aktarılan görseller
│   │   │   ├── components/     # Svelte arayüz bileşenleri
│   │   │   └── services/       # Go servislerine erişim
│   │   └── routes/             # SvelteKit sayfaları ve ortak düzen
│   ├── static/                 # Doğrudan URL ile sunulan dosyalar
│   └── vite.config.ts          # SvelteKit, Tailwind ve Wails eklentileri
├── build/                      # Platform yapılandırmaları, ikonlar ve paketleme
├── Taskfile.yml                # Geliştirme, derleme ve paketleme görevleri
├── go.mod
└── go.sum
```

`frontend/bindings/` elle düzenlenmez. Go servislerini taşıdıktan veya
metotlarını değiştirdikten sonra `wails3 build` ya da `wails3 dev` ile yeniden
üretilir. UI bileşenleri bunlara `#lib/services/backend.js` üzerinden erişir.

`frontend/dist/`, `frontend/.svelte-kit/`, `frontend/node_modules/` ve `bin/`
üretilen dosyalardır; Git'e eklenmez. Platformlara ait `build/` dosyaları kaynak
olarak tutulur.

[Wails başlangıç kılavuzu](https://wails.io/quick-start/first-app/)

## GitHub Actions ve sürümler

[Build and Release](https://github.com/cellae-studio/fluxus/actions/workflows/build.yml)
`main` push'larında, PR'larda ve elle tetiklendiğinde dört hedefi derler:

- macOS Apple Silicon (`darwin-arm64`) ve Intel (`darwin-amd64`): `.app` içeren ZIP.
- Windows x64 (`windows-amd64`): taşınabilir `.exe` ZIP.
- Linux x64 (`linux-amd64`): çalıştırılabilir dosya içeren `.tar.gz`.

Her hedef CGO ile Wails üretim derlemesini, Go testlerini, `go vet` ve frontend
tip kontrolünü çalıştırır. Çıktılar Actions artifact olarak 14 gün saklanır.
Linux sürümü GTK4 ve WebKitGTK 6.0 gerektirir (Ubuntu 24.04+).
macOS paketleri ad hoc imzalıdır; Apple Developer imzası/notarization içermez.

Sürümün kaynağı `build/config.yml` dosyasıdır. Yeni sürüm için:

```sh
node scripts/version.mjs set 0.2.0
node scripts/version.mjs check v0.2.0
node --test scripts/version.test.mjs
git add build frontend/package.json frontend/package-lock.json
git commit -m "chore: release v0.2.0"
git tag -a v0.2.0 -m "Fluxus v0.2.0"
git push origin main v0.2.0
```

Sürüm aracı frontend paketini, lockfile'ı ve platform sürüm bilgilerini birlikte
günceller. Kararlı `X.Y.Z` sürümleri desteklenir; etiket `vX.Y.Z` biçimindedir.
Etiket ile metadata uyuşmazsa workflow derlemeye başlamadan durur.

Etiket push'u tüm hedefleri başarıyla derledikten sonra dört arşivi ve
`SHA256SUMS` dosyasını bir taslak release'e yükler, ardından release'i yayımlar.
İmzalama sırrı gerekmez; release işi yalnızca GitHub'ın `GITHUB_TOKEN` yetkisini
kullanır. Yayımlanmış release yeniden çalıştırıldığında değiştirilmez.

## Logo ve uygulama ikonları

Logo kaynakları `build/fluxus.png` ve `build/fluxus.svg` dosyalarıdır.
PNG masaüstü uygulama ikonlarını, SVG arayüz logosunu ve favicon'u sağlar.
Frontend geliştirme/derleme komutları kaynakları otomatik eşitler.

```sh
node scripts/sync-branding.mjs
wails3 task common:generate:icons
```

`build/appicon.png`, `build/ios/icon.png` ve
`frontend/src/lib/assets/fluxus.svg` eşitlenen kopyalardır. Logo güncellemelerini
`build/fluxus.*` kaynaklarında yapın. macOS `.icns` ve Windows `.ico` dosyaları
Wails tarafından üretilir.

### Masaüstü menüleri

Uygulama menüsü macOS menü çubuğunda, Windows ve Linux pencere menüsünde görünür.
Standart düzenleme, pencere, yakınlaştırma ve tam ekran işlemleri yerel Wails menü rollerini kullanır.

| İşlem | macOS | Windows / Linux |
| --- | --- | --- |
| Kaynak ekle | ⌘N | Ctrl+N |
| Seçili kaynağı yenile (tüm haberlerde tüm kaynaklar) | ⌘R | Ctrl+R |
| Tüm kaynakları yenile | ⌘⇧R | Ctrl+Shift+R |
| Tüm haberler | ⌘1 | Ctrl+1 |
| Haber listesine dön | Alt+← | Alt+← |

Haber ve kaynak satırlarında ayrıca sağ tık menüleri bulunur.

### Hazır kaynaklar ve GitHub

**Kaynak ekle → Hazır kaynaklar** bölümünden Hacker News, Go Blog, GitHub Blog
ve Wails/Svelte/Vite yayınlarını ekleyebilirsiniz. Kaynaklar seçildiğinde indirilir;
uygulama açılışında kendiliğinden abonelik oluşturulmaz.

**Adres / GitHub** alanı RSS/Atom URL'lerinin yanında `wailsapp/wails` veya
`https://github.com/wailsapp/wails` gibi herkese açık depo adreslerini kabul eder.
Go servisi bunları `https://github.com/wailsapp/wails/releases.atom` adresine çevirir.
Doğrudan commits/tags Atom adresleri de eklenebilir. GitHub hesabı bağlama ve özel
depo erişimi bu sürümde bulunmaz. Güncellemeler Yenile komutuyla alınır.

### Kaynak kategorileri

Kaynak eklerken kategori adı yazabilir veya mevcut kategorilerden seçebilirsiniz.
**Kaynakları kategorize et** düğmesi kayıtlı bir kaynağın kategorisini değiştirir;
boş kategori kaynağı **Kategorisiz** grubuna taşır. Kategori filtresi okuma masası
ve kütüphanedeki haberleri süzer. Mevcut veritabanlarına kategori alanı açılışta
eklenir; kaynak yenilemek kategori atamasını değiştirmez.

### Okuma ve kütüphane

- Bir haberi açmak okundu işaretler. Haberdeki düğmelerle okunmadı işaretleyebilir
  veya **Sonra oku** listesine kaydedebilirsiniz. **Göster** filtresi bu listeleri açar.
- Yenileme aralığı elle, 5, 15, 30 veya 60 dakika olarak seçilir. Otomatik yenileme
  uygulama açıkken çalışır. Kaynakların son kontrol zamanı ve hatası kütüphanede görünür.
- Kütüphane araması başlık, özet ve indirilen metinde çalışır; sonuçlar 100'er kayıt
  halinde yüklenir. Masaüstü build görevleri ve CI `sqlite_fts5` etiketiyle derlenir.
  Doğrudan Go komutlarında `go test -tags sqlite_fts5 ./...` ve
  `go build -tags sqlite_fts5` kullanın. FTS5 içeren veritabanı etiketsiz derlemeyle açılmaz.
- **Tam metni indir**, web sayfasındaki makale paragraflarını metin olarak çıkarır ve
  cihazda saklar. Uzak HTML veya JavaScript çalıştırılmaz. JavaScript gerektiren,
  erişim kısıtlı veya makale yapısı bulunmayan sayfalarda kaynak bağlantısını kullanın.
  Yazı boyutu ve okuma genişliği ayarları cihazda saklanır.

### Abonelik yönetimi

**Kaynak düzenle**, görünen adı ve kategoriyi değiştirir. Adı boş bırakmak beslemenin
kendi adını kullanır. **Kaynak yönetimi**, seçili kaynakları kategoriye taşır veya
haberleriyle birlikte siler; silme ayrı bir onay gerektirir.

OPML içe/dışa aktarma kaynak adreslerini, adlarını ve kategorilerini taşır; haberleri,
okundu bilgisini veya kaydedilmiş makaleleri taşımaz. Dışa aktarmada yerel dosya
kaydetme penceresi açılır. İçe aktarmada mevcut kaynaklar atlanır, hatalar kaynak
bazında gösterilir. Durdurma isteği, o anki indirme tamamlandıktan sonra uygulanır.
Dosya sınırı 1 MB, aktarım başına kaynak sınırı 500'dür.

GitHub depo eklerken **Sürümler**, **Commitler** veya **Etiketler** seçilebilir.
Commit takibinde dal adını (örneğin `main` veya `master`) girin. Özel depo erişimi
ve GitHub hesabındaki yıldızlı depoların topluca alınması bu sürümde yoktur.
