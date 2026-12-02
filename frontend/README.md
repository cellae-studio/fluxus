# fluxus frontend

SvelteKit 3, Svelte 5, TypeScript ve Tailwind CSS 4 arayüzü.

Masaüstü uygulamasını proje kökünden `wails3 dev` ile çalıştırın.
Go servislerine erişim Wails WebView gerektirir.

Bu dizindeki komutlar:

```sh
npm install
npm run check
npm run build
```

`npm run dev` yalnızca frontend sunucusunu başlatır; Go backend'i çalıştırmaz.
Statik çıktı `dist/` altına yazılır ve Wails tarafından gömülür.

Bileşenler `src/lib/components/`, Go servislerine erişim
`src/lib/services/`, sayfalar `src/routes/` altında tutulur.
`bindings/` Wails tarafından üretilir; elle değiştirmeyin.

Kurulum, SQLite ve paketleme ayrıntıları için [proje README'sine](../README.md) bakın.
