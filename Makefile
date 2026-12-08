BINARY  := purrfetch
PREFIX  ?= /usr/local
LDFLAGS := -s -w
CGO_ENABLED ?= 0

.PHONY: build install uninstall clean vet fmt test bench windows-setup install-man install-completions

build:
	CGO_ENABLED=$(CGO_ENABLED) go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

install: build
	install -Dm755 $(BINARY) $(DESTDIR)$(PREFIX)/bin/$(BINARY)

install-man:
	install -Dm644 man/purrfetch.1 $(DESTDIR)$(PREFIX)/share/man/man1/purrfetch.1
	install -Dm644 man/purrfetch-spin.1 $(DESTDIR)$(PREFIX)/share/man/man1/purrfetch-spin.1

install-completions:
	install -Dm644 completions/purrfetch.bash $(DESTDIR)$(PREFIX)/share/bash-completion/completions/purrfetch
	install -Dm644 completions/_purrfetch $(DESTDIR)$(PREFIX)/share/zsh/site-functions/_purrfetch
	install -Dm644 completions/purrfetch.fish $(DESTDIR)$(PREFIX)/share/fish/vendor_completions.d/purrfetch.fish

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/$(BINARY)
	rm -f $(DESTDIR)$(PREFIX)/share/man/man1/purrfetch.1
	rm -f $(DESTDIR)$(PREFIX)/share/man/man1/purrfetch-spin.1
	rm -f $(DESTDIR)$(PREFIX)/share/bash-completion/completions/purrfetch
	rm -f $(DESTDIR)$(PREFIX)/share/zsh/site-functions/_purrfetch
	rm -f $(DESTDIR)$(PREFIX)/share/fish/vendor_completions.d/purrfetch.fish

vet:
	go vet ./...

fmt:
	gofmt -l -w .

test:
	go test ./...

bench:
	./scripts/bench.sh

windows-setup:
	./scripts/build-windows.sh

clean:
	rm -f $(BINARY)
