#!/usr/bin/env bash
# deploy/release.sh — bangun rilis bernomor dari working tree BERSIH.
#
#   ./deploy/release.sh
#
# Efek: releases/<commit-pendek>/<binary> + releases/<commit-pendek>/VERSION,
# lalu releases/current diarahkan ke rilis itu. Service yang ExecStart-nya
# menunjuk releases/current/<binary> baru memakai binary baru setelah restart.
#
# Script MENOLAK build kalau:
#   - `git status --porcelain` tidak kosong (tree kotor / ada file untracked), atau
#   - binary hasil build tidak menstempel vcs.modified=false / vcs.revision != HEAD.
set -euo pipefail

APP="bits-docs-viewer"
PKG="./cmd/bits-docs-viewer"
KEEP="${KEEP:-3}" # jumlah rilis bernomor yang disimpan

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

dirty="$(git status --porcelain -uall)"
if [ -n "$dirty" ]; then
	printf 'TOLAK BUILD: working tree kotor. Commit dulu, lalu ulangi:\n%s\n' "$dirty" >&2
	exit 1
fi

commit="$(git rev-parse HEAD)"
short="$(git rev-parse --short=7 HEAD)"
out="releases/$short"
mkdir -p "$out"

echo "==> build $APP dari commit $short (tree bersih)"
CGO_ENABLED=0 go build -trimpath \
	-ldflags "-s -w -X main.buildVersion=$short" \
	-o "$out/$APP" "$PKG"
chmod 0755 "$out/$APP"

sha="$(sha256sum "$out/$APP" | awk '{print $1}')"
built="$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
prov="$(go version -m "$out/$APP")"

if ! grep -q "vcs.revision=$commit" <<<"$prov"; then
	printf 'TOLAK RILIS: vcs.revision bukan %s:\n%s\n' "$commit" "$prov" >&2
	exit 1
fi
if ! grep -q 'vcs.modified=false' <<<"$prov"; then
	printf 'TOLAK RILIS: provenance kotor (vcs.modified bukan false):\n%s\n' "$prov" >&2
	exit 1
fi

cat >"$out/VERSION" <<EOF
app: $APP
commit: $commit
commit_short: $short
build_time_utc: $built
go: $(go env GOVERSION)
builder: $(id -un)@$(hostname -s)
source_tree: clean ($(git status --porcelain -uall | wc -l) perubahan)
sha256: $sha
EOF
chmod 0644 "$out/VERSION"

ln -sfn "$short" releases/.current.new
mv -Tf releases/.current.new releases/current

# Penunjuk stabil yang dieksekusi unit systemd:
#   /root/Apps/$APP/$APP -> releases/current/$APP
# ExecStart di unit tidak perlu diubah saat rilis/rollback.
if [ -e "$APP" ] && [ ! -L "$APP" ]; then
	printf 'TOLAK: %s ada sebagai file biasa (binary lama). Pindahkan ke releases/archive-* dulu.\n' "$APP" >&2
	exit 1
fi
ln -sfn "releases/current/$APP" "$APP"

# Retensi: sisakan $KEEP rilis bernomor terbaru. Symlink `current` dan direktori
# arsip non-hash (mis. archive-*) tidak pernah dihapus.
mapfile -t rels < <(find releases -mindepth 1 -maxdepth 1 -type d \
	-regextype posix-extended -regex '.*/[0-9a-f]{7,40}' -printf '%T@ %f\n' |
	sort -rn | awk '{print $2}')
for old in "${rels[@]:$KEEP}"; do
	echo "==> retensi: hapus rilis lama $old"
	rm -rf "releases/$old"
done

echo "rilis aktif : releases/current -> $short"
echo "sha256      : $sha"
echo "provenance  : $(grep -E 'vcs\.(revision|modified)' <<<"$prov" | tr -s ' \t' ' ' | paste -sd' ')"
echo "catatan     : jalankan 'systemctl restart $APP' agar service memakai rilis ini"
