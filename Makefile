BINARY  := purrfetch
PREFIX  ?= /usr/local
LDFLAGS := -s -w

.PHONY: build install uninstall clean vet fmt windows-setup

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

install: build
	install -Dm755 $(BINARY) $(DESTDIR)$(PREFIX)/bin/$(BINARY)

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/$(BINARY)

vet:
	go vet ./...

fmt:
	gofmt -l -w .

windows-setup:
	./scripts/build-windows.sh

clean:
	rm -f $(BINARY)
