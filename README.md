# PC Closer

Windows, Linux ve macOS için modern kapatma, yeniden başlatma ve uyku zamanlayıcısı.

## Teknoloji

- Tauri 2 ve Rust sistem katmanı
- React 19 ve TypeScript arayüzü
- Vite üretim derlemesi
- Çevrimdışı Manrope ve DM Sans fontları

## Özellikler

- Saat, dakika ve saniye üzerinden geri sayım
- Belirli bir sistem saatinde zamanlama
- Kapatma, yeniden başlatma ve uyku eylemleri
- Son 10 saniyede belirgin güvenlik uyarısı
- Sistem tepsisine gizlenme
- Her zaman üstte kompakt widget modu
- Özel, çerçevesiz ve modern masaüstü arayüzü

## Geliştirme

```bash
npm install
npm run tauri dev
```

Yalnızca arayüzü tarayıcıda incelemek için:

```bash
npm run dev
```

Üretim arayüz derlemesi:

```bash
npm run build
```

Platforma özel uygulama paketleri ilgili işletim sisteminde üretilir:

```bash
npm run tauri build
```

Linux geliştirme ortamında Tauri'nin WebKitGTK ve sistem tepsisi geliştirme
paketlerinin kurulu olması gerekir.

Ubuntu/Debian üzerinde bir kez çalıştırın:

```bash
sudo apt update
sudo apt install libwebkit2gtk-4.1-dev build-essential curl wget file \
  libxdo-dev libssl-dev libayatana-appindicator3-dev librsvg2-dev patchelf
```

Ardından uygulamayı paketleyin:

```bash
npm run tauri build
```

## Sistem işlemleri

- Windows: `shutdown` ve Power Profile API köprüsü
- Linux: `systemctl poweroff`, `reboot`, `suspend`
- macOS: System Events üzerinden yerel güç işlemleri

Rust katmanı yalnızca üç sabit eylemi kabul eder; arayüzden serbest biçimli komut
çalıştırılamaz.
