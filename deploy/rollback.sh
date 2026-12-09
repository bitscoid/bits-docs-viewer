#!/usr/bin/env bash
# deploy/rollback.sh <commit-pendek> — rollback satu perintah.
#
#   ./deploy/rollback.sh 0c039a6      # atau: make rollback R=0c039a6
#
# Efek: releases/current -> releases/<commit-pendek>, restart service, lalu
# verifikasi /healthz. Rilis lama tidak dihapus, jadi rollback bisa diulang.
set -euo pipefail

APP="bits-docs-viewer"
HEALTH_URL="http://127.0.0.1:2222/healthz"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

target="${1:-}"
if [ -z "$target" ]; then
	printf 'pakai: %s <commit-pendek>\nrilis tersedia:\n' "$0" >&2
	find releases -mindepth 1 -maxdepth 1 -type d \
		-regextype posix-extended -regex '.*/[0-9a-f]{7,40}' -printf '  %f\n' | sort >&2
	exit 2
fi

if [ ! -x "releases/$target/$APP" ]; then
	printf 'TOLAK: releases/%s/%s tidak ada atau tidak executable\n' "$target" "$APP" >&2
	exit 1
fi

echo "==> rollback: releases/current -> $target"
ln -sfn "$target" releases/.current.new
mv -Tf releases/.current.new releases/current
# Pastikan penunjuk stabil yang dieksekusi unit systemd ada.
[ -L "$APP" ] || ln -sfn "releases/current/$APP" "$APP"
echo "==> ExecStart menjalankan: $(readlink -f "$APP")"

echo "==> restart $APP"
systemctl restart "$APP"

for _ in $(seq 1 20); do
	if body="$(curl -fsS --max-time 30 "$HEALTH_URL")"; then
		echo "healthz OK: $body"
		echo "--- rilis aktif ---"
		cat "releases/$target/VERSION"
		exit 0
	fi
	sleep 1
done

printf 'GAGAL: %s tidak menjawab setelah rollback ke %s\n' "$HEALTH_URL" "$target" >&2
exit 1
