.PHONY: build build-linux build-windows build-all run test lint clean fetch-opentui check-runtime flatpak

GO := go
OPENTUI_VERSION := v0.9.19
BIN_LINUX := bin/cmdit-linux-amd64
BIN_WIN := bin/cmdit-windows-amd64.exe
BIN_MAC := bin/cmdit-darwin-amd64
BIN_MAC_ARM := bin/cmdit-darwin-arm64

build:
	@mkdir -p bin
	$(GO) build -ldflags="-s -w" -o bin/cmdit ./cmd/cmdit

build-linux:
	@mkdir -p bin
	GOOS=linux GOARCH=amd64 $(GO) build -ldflags="-s -w" -o $(BIN_LINUX) ./cmd/cmdit

build-windows:
	@mkdir -p bin
	GOOS=windows GOARCH=amd64 $(GO) build -ldflags="-s -w" -o $(BIN_WIN) ./cmd/cmdit

build-all: build-linux build-windows
	GOOS=darwin GOARCH=amd64 $(GO) build -ldflags="-s -w" -o $(BIN_MAC) ./cmd/cmdit
	GOOS=darwin GOARCH=arm64 $(GO) build -ldflags="-s -w" -o $(BIN_MAC_ARM) ./cmd/cmdit

fetch-opentui:
	OPENTUI_VERSION=$(OPENTUI_VERSION) bash scripts/fetch-opentui.sh .opentui-cache

check-runtime: build
	./bin/cmdit --check-runtime

run: build
	./bin/cmdit

test:
	$(GO) test -count=1 ./...

lint:
	$(GO) vet ./...

clean:
	rm -rf bin/

flatpak:
	bash flatpak/build.sh
