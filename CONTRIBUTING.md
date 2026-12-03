# Contributing — bits-docs-viewer

Terima kasih mau berkontribusi! Proyek ini internal tim **BITS (Banten IT
Solutions)**, tapi PR dan issue dari siapa saja diterima.

## Prinsip

- **stdlib Go saja.** Tidak menambah dependency pihak ketiga. Renderer,
  indeks, HTTP: semua dari stdlib. Usul dependency hanya kalau benar-benar
  tidak bisa dihindari — diskusikan dulu di issue.
- **Sederhana menang.** Diff terpendek yang bekerja. Tidak ada abstraksi
  yang tidak dipakai.
- **Dokumen ikut kode.** Perubahan perilaku (route, env, fitur) wajib
  memperbarui `README.md`.

## Alur kerja

1. Fork / buat branch dari `main`.
2. Satu PR = satu topik. Jangan campur refactor dengan fitur.
3. Commit message ringkas, imperatif: `fix: clamp page param`, bukan
   `beberapa perbaikan`.

## Checklist sebelum PR

- [ ] `gofmt -l .` bersih (tidak ada file ter-format ulang).
- [ ] `go vet ./...` tanpa temuan.
- [ ] `go test ./...` lulus — logic non-trivial (renderer, indeks) punya
      unit test.
- [ ] `make dev` dijalankan dan halaman terkait dicek di browser
      (`/`, `/f/{folder}`, `/f/{folder}/{doc}`, `/raw/...`, `/healthz`).
- [ ] Perilaku baru/usang terdokumentasi di `README.md`.
- [ ] Tidak menyentuh file yang tidak berhubungan.

## Gaya kode

- Ikuti konvensi standar Go (`gofmt`, `go vet`, nama error `err`, dsb.).
- Komentar hanya untuk *kenapa*, bukan *apa*.
- Template HTML: satu `{{define "..."}}` per halaman, style halaman di
  `<style>` template masing-masing.

## Laporan bug

Buka GitHub issue dengan: langkah reproduksi, hasil yang diharapkan vs
aktual, versi commit, dan cuplikan log (`slog`) bila ada.

## Lisensi

Dengan berkontribusi Anda setuju kontribusi dilisensikan di bawah
[LICENSE](LICENSE) (MIT).
