# Security Policy — bits-docs-viewer

## Melaporkan kerentanan

Laporkan lewat **GitHub issue atau PR** di repositori ini. Sertakan:

- Langkah reproduksi / proof-of-concept.
- Versi commit dan konfigurasi (`DOCS_DIR`, exposure jaringan).
- Dampak yang Anda nilai.

Kami ini proyek internal tim BITS; jendela respons best-effort. Kerentanan
aktif di produksi sebaiknya disampaikan juga ke admin infrastruktur agar
mitigasi sementara (blokir di firewall, dsb.) bisa dipasang lebih dulu.

## Model keamanan

Aplikasi ini melayani file markdown dari `DOCS_DIR` sebagai konten publik
read-only. Batasan yang dijaga:

1. **Allowlist `.md` only.** Hanya file ber-ekstensi `.md` (dan bukan
   dotfile) yang terindeks dan disajikan; `/raw` pun sama.
2. **Traversal-safe.** Path yang disajikan selalu turunan `filepath.Rel`
   dari folder yang sudah terindeks; tidak ada route yang menerima path
   mentah dari user untuk dibaca dari disk.
3. **Escape HTML.** Renderer markdown tidak pernah menuliskan HTML mentah
   dari isi dokumen — semuanya di-escape.
4. **Security headers** di semua respons: CSP ketat (`default-src 'none'`,
   `frame-ancestors 'none'`), `X-Frame-Options: DENY`,
   `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`.
5. **Hardening systemd.** Unit berjalan sebagai user non-root `bits-srv`
   dengan `ProtectSystem=strict`, `ProtectHome=read-only`,
   `PrivateTmp`, `PrivateDevices`, allowlist keluarga AF.
6. **Tanpa dependency.** Permukaan supply chain minimal: stdlib Go saja.

## Di luar cakupan

- Konten markdown di `DOCS_DIR` itu sendiri (siapa pun yang bisa menulis
  file di sana dipercaya; hanya `.md` terekspos, HTML di-escape).
- DoS volume (aplikasi tanpa rate-limit; batasi di level jaringan/LB bila
  diekspos publik).
