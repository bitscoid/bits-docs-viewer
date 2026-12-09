# 📚 bits-docs-viewer

> Viewer dokumen markdown per-folder untuk koleksi **BITS**.
> Satu binary statis, **stdlib Go saja** — tanpa dependensi pihak ketiga.

[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-linux-lightgrey)](#-requirements)

---

## 🧭 Ringkasan

`bits-docs-viewer` menyajikan koleksi dokumen markdown per folder lewat HTTP.
Beranda berupa dashboard statistik, tiap folder punya halaman daftar dokumen
dengan pencarian dan pagination, serta halaman baca dengan renderer markdown
bawaan dan daftar isi otomatis. Satu binary Go statis tanpa dependensi,
siap dijalankan sebagai service systemd di port `2222`.

## ✨ Fitur

| | Fitur |
|---|---|
| 📊 | **Dashboard statistik** — hero dengan split bar distribusi dokumen (top-3 folder + segmen abu "Lainnya"), 4 kartu KPI (total dokumen, total ukuran, total folder, terakhir diperbarui), dan grid kartu folder yang klik-ke-folder. |
| 📁 | **Per-folder** — setiap subfolder `DOCS_DIR` jadi koleksi sendiri; scanning rekursif file `.md`. |
| 🔎 | **Pencarian per folder** — filter dokumen via `?q=` (judul atau slug, case-insensitive). |
| 📄 | **Pagination** — 4 dokumen per halaman (daftar folder di beranda dan daftar dokumen per folder sama-sama dipaginasi). |
| 🖋️ | **Renderer markdown bawaan** — heading ATX & setext, tabel GFM, list bersarang, fenced code (termasuk fenced ter-indent di dalam list), blockquote, dan inline (code/bold/italic/strikethrough/link). HTML mentah selalu di-escape. |
| 🧭 | **Daftar isi otomatis** — dibangun dari heading dokumen. |
| 📥 | **Markdown mentah** — `/raw/<folder>/<doc>` untuk sumber `.md`. |
| 📊 | **Health check** — `/healthz` JSON; `503` bila tak ada dokumen. |
| ⚡ | **Cache indeks TTL** — snapshot indeks di-cache in-memory dan di-refresh per `CACHE_TTL`; di-warm saat start. |
| 🔒 | **Security headers** — CSP, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`; allowlist `.md` + guard `filepath.Rel` anti path traversal. |
| 🎨 | **Responsif** — dark theme, mobile-first, nyaman di semua perangkat; HTML otomatis di-gzip bila client mendukung. |

## 🏗️ Arsitektur

```
 HTTP request ─► recoverPanic → securityHeaders → logRequests(gzip)
                 → ServeMux
                 ├── /                      dashboard stats + kartu folder
                 ├── /f/{folder}            daftar dokumen + pencarian
                 ├── /f/{folder}/{doc}      markdown ter-render + TOC
                 ├── /raw/{folder}/{doc}    markdown mentah
                 └── /healthz               status JSON
                         │
                 docs.Cache (TTL, immutable snapshot)
                         │
                 docs.NewIndex — walk DOCS_DIR, allowlist .md
```

## ⚙️ Konfigurasi (env)

| Var | Default | Keterangan |
|---|---|---|
| `BIND` | `0.0.0.0` | Alamat bind (harus IP valid). |
| `PORT` | `2222` | Port HTTP (1–65535). |
| `DOCS_DIR` | `/root/Docs` | Root koleksi folder dokumen. |
| `CACHE_TTL` | `5s` | Interval refresh indeks (durasi positif). |

## 🚀 Quick start

```bash
# rilis bernomor dari tree bersih + pindah releases/current + restart
make release && sudo make restart

# pasang/segarkan unit systemd (ExecStart -> releases/current)
sudo make install-unit
```

Tanpa systemd:

```bash
make build
DOCS_DIR=/root/Docs PORT=2222 ./.build/bits-docs-viewer
# buka http://<host>:2222
```

## 🧪 Testing

```bash
go test ./...
```

Unit test renderer markdown: heading ATX/setext, tabel, list bersarang,
fenced code (termasuk ter-indent di dalam list), blockquote, escape HTML,
heading TOC, dan input bermusuhan (fence tak tutup, tabel cacat).

## 🛠️ Deployment

Unit systemd: `deploy/bits-docs-viewer.service` (user `bits-srv`, hardening
`ProtectSystem=strict`, `ProtectHome=read-only`, allowlist keluarga AF).
`ExecStart` menunjuk path stabil `bits-docs-viewer` (symlink ke
`releases/current/bits-docs-viewer`), jadi rilis dan rollback hanya memindahkan
symlink — unit systemd tidak perlu diubah:

```bash
make release                     # build dari tree bersih -> releases/<commit>/
sudo make install-unit           # pasang/segarkan unit
sudo make restart
sudo make rollback R=<commit>    # rollback satu perintah
```

Prosedur lengkap, provenance, dan hash binary aktif: [`deploy/README.md`](deploy/README.md).

### Firewall (nftables)

Port `2222` wajib diizinkan di chain `input`:

```bash
nft add rule inet filter input tcp dport 2222 accept comment "bits-docs-viewer"
```

## 📁 Struktur proyek

```
cmd/bits-docs-viewer/   main: wiring + graceful shutdown
internal/config/        env config + validasi
internal/docs/          indeks folder + renderer markdown
internal/web/           HTTP routes, middleware, templates (embedded)
deploy/                 systemd unit
```

## 🤝 Kontribusi & dukungan

- [CONTRIBUTING.md](CONTRIBUTING.md) — cara berkontribusi.
- [SECURITY.md](SECURITY.md) — melaporkan kerentanan.
- [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) — kode etik komunitas.

## 📄 Lisensi

[MIT](LICENSE) — © 2026 Banten IT Solutions (BITS).
