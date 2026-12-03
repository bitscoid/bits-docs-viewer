BIN   := bits-docs-viewer
PREFIX:=/root/Apps/$(BIN)

.PHONY: build test vet install uninstall restart dev

build:
	mkdir -p .build
	go build -o .build/$(BIN) ./cmd/$(BIN)

test:
	go test ./...

vet:
	go vet ./...

install: build
	install -m 0755 .build/$(BIN) $(PREFIX)/$(BIN)
	install -m 0644 deploy/$(BIN).service /etc/systemd/system/$(BIN).service
	systemctl daemon-reload
	systemctl enable $(BIN)
	# enable --now tidak restart unit yang sudah aktif; restart selalu jalani binary baru
	systemctl restart $(BIN)

restart:
	systemctl restart $(BIN)

# build + copy + restart cepat untuk preview perubahan (tanpa re-install unit)
dev: build
	install -m 0755 .build/$(BIN) $(PREFIX)/$(BIN)
	systemctl restart $(BIN)

uninstall:
	systemctl disable --now $(BIN) || true
	rm -f /etc/systemd/system/$(BIN).service
	rm -f $(PREFIX)/$(BIN)
	systemctl daemon-reload