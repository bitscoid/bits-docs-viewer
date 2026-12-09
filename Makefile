BIN   := bits-docs-viewer
DIR   := /root/Apps/$(BIN)

.PHONY: build test vet fmt check release rollback restart status install-unit uninstall

# Build lokal untuk pengujian — TIDAK menyentuh rilis yang sedang dilayani.
build:
	mkdir -p .build
	CGO_ENABLED=0 go build -trimpath -o .build/$(BIN) ./cmd/$(BIN)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l .

check: vet test

# Rilis bernomor: menolak build kalau tree kotor, menyimpan releases/<commit>/
# + VERSION, lalu memindah releases/current ke rilis itu.
release:
	./deploy/release.sh

# Rollback satu perintah: make rollback R=<commit-pendek>
rollback:
	./deploy/rollback.sh "$(R)"

# Pasang/segarkan unit systemd dari repo (ExecStart -> releases/current).
install-unit:
	install -m 0644 deploy/$(BIN).service /etc/systemd/system/$(BIN).service
	systemctl daemon-reload
	systemctl enable $(BIN)

restart:
	systemctl restart $(BIN)

status:
	systemctl status --no-pager $(BIN) || true
	@echo "--- rilis aktif ---"
	@cat $(DIR)/releases/current/VERSION 2>/dev/null || \
		echo "belum ada releases/current (jalankan 'make release')"

uninstall:
	systemctl disable --now $(BIN) || true
	rm -f /etc/systemd/system/$(BIN).service
	systemctl daemon-reload
