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
