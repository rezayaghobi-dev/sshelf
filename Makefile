# Linux Mint / Ubuntu helpers. Build with the toolchain go.mod asks for.
GO      ?= go
BIN     ?= sshelf
PREFIX  ?= /usr/local
DESTDIR ?=
VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo 0.0.0)

.PHONY: all build install uninstall deb run clean

all: build

# Static-ish binary with no debug info, as shipped in the .deb and releases.
build:
	$(GO) build -trimpath -ldflags "-s -w" -o $(BIN) ./cmd/sshelf/

# Installs the binary plus the Cinnamon/MATE/Xfce menu entry and icon.
# Needs root for the default /usr/local prefix: sudo make install
install: build
	install -Dm755 $(BIN) $(DESTDIR)$(PREFIX)/bin/$(BIN)
	install -Dm644 packaging/sshelf.desktop $(DESTDIR)$(PREFIX)/share/applications/sshelf.desktop
	install -Dm644 packaging/sshelf.svg $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/sshelf.svg

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/$(BIN)
	rm -f $(DESTDIR)$(PREFIX)/share/applications/sshelf.desktop
	rm -f $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/sshelf.svg

# Builds dist/sshelf_<version>_amd64.deb for Mint / Ubuntu.
deb: build
	VERSION=$(VERSION) BIN_PATH=$(CURDIR)/$(BIN) ./packaging/deb.sh

run:
	$(GO) run ./cmd/sshelf/

clean:
	rm -f $(BIN)
	rm -rf dist
