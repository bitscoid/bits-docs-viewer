# Deploy & rollback — bits-docs-viewer

Ringkas: service `bits-docs-viewer.service` (user `bits-srv`, port 2222) menjalankan
`/root/Apps/bits-docs-viewer/bits-docs-viewer`, yang merupakan **symlink** ke
`releases/current/bits-docs-viewer`; `releases/current` sendiri symlink ke satu
direktori rilis bernomor `releases/<commit-pendek>/`. Rilis = pindah symlink,
rollback = pindah symlink balik + restart — file unit di `/etc/systemd/system`
**tidak perlu diubah**.

```
ExecStart=/root/Apps/bits-docs-viewer/bits-docs-viewer
  -> /root/Apps/bits-docs-viewer/releases/current/bits-docs-viewer
  -> /root/Apps/bits-docs-viewer/releases/<commit>/bits-docs-viewer
```

## Bentuk direktori

```
/root/Apps/bits-docs-viewer/
  bits-docs-viewer -> releases/current/bits-docs-viewer   # penunjuk stabil ExecStart
  releases/
    0c039a6/                 # satu rilis = satu commit, dibangun dari tree bersih
      bits-docs-viewer       # binary (0755)
      VERSION                # commit, waktu build, builder, versi go, sha256
    current -> 0c039a6       # penunjuk stabil, diganti atomik (mv -T)
  deploy/
    release.sh               # build + rilis bernomor
    rollback.sh              # rollback satu perintah
    bits-docs-viewer.service # unit systemd (identik dengan yang terpasang)
```

`releases/` di-gitignore: isinya artefak mesin, bukan sumber. Retensi: **3 rilis
bernomor terbaru** (`KEEP=3`); direktori `archive-*` (mis. binary sebelum era
rilis bernomor) tidak pernah dihapus otomatis.

## Rilis baru

```bash
cd /root/Apps/bits-docs-viewer
make check                        # go vet ./... + go test ./...
git status --porcelain -uall      # WAJIB kosong
make release                      # -> releases/<commit>/ + VERSION + current
sudo make install-unit            # hanya kalau deploy/*.service berubah
sudo make restart                 # service mulai memakai rilis baru
curl -fsS http://127.0.0.1:2222/healthz
```

`deploy/release.sh` **menolak** build kalau:

- `git status --porcelain` tidak kosong (tree kotor / ada file untracked), atau
- binary hasil build tidak menstempel `vcs.revision=<HEAD>` dan `vcs.modified=false`.

Itulah pengaman provenance: binary yang dilayani selalu bisa dipetakan ke satu commit.

## Rollback satu perintah

```bash
cd /root/Apps/bits-docs-viewer
sudo make rollback R=<commit-pendek>       # mis. R=0c039a6
# atau langsung: sudo ./deploy/rollback.sh <commit-pendek>
```

Efek: `releases/current` diarahkan ke rilis itu → `systemctl restart bits-docs-viewer`
→ `/healthz` diverifikasi; kalau tidak menjawab, script keluar dengan status ≠ 0.
Daftar rilis yang tersedia: `ls releases/`.

## Verifikasi provenance & hash binary aktif

```bash
cat releases/current/VERSION                       # commit, waktu build, builder, sha256
sha256sum releases/current/bits-docs-viewer        # harus sama dengan isi VERSION
go version -m releases/current/bits-docs-viewer | grep -E 'vcs\.(revision|modified)'
#   build  vcs.revision=<commit>
#   build  vcs.modified=false
journalctl -u bits-docs-viewer -n 20 | grep 'server listening'   # memuat version=<commit>
```

## Rilis aktif saat README ini dibuat

| Item | Nilai |
|---|---|
| Builder | lihat `builder` di `releases/current/VERSION` |
| Rilis aktif | `releases/current` → lihat `cat releases/current/VERSION` |
| Hash binary | lihat `sha256` di `releases/current/VERSION` |

Commit dokumentasi yang dibuat **setelah** build tidak mengubah binary; provenance
binary selalu menunjuk commit pada saat build (tercatat di `VERSION`).
