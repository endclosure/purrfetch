pkgname=purrfetch
pkgver=1.9.1
pkgrel=1
pkgdesc='Fast neofetch/fastfetch-style system information tool with a cat'
arch=('x86_64' 'aarch64')
license=('MIT')
makedepends=('go')
options=('!debug')
source=()
sha256sums=()

prepare() {
  mkdir -p "$srcdir/$pkgname-$pkgver"
  cp -a "$startdir"/go.mod "$startdir"/*.go "$startdir"/README.md "$startdir"/NOTICE "$startdir"/LICENSE "$srcdir/$pkgname-$pkgver/"
  cp -a "$startdir"/man "$startdir"/completions "$srcdir/$pkgname-$pkgver/"
}

build() {
  cd "$srcdir/$pkgname-$pkgver"
  export CGO_ENABLED=0
  go build -trimpath -ldflags "-s -w" -o purrfetch .
}

package() {
  install -Dm755 "$srcdir/$pkgname-$pkgver/purrfetch" "$pkgdir/usr/bin/purrfetch"
  install -Dm644 "$srcdir/$pkgname-$pkgver/README.md" "$pkgdir/usr/share/doc/$pkgname/README.md"
  install -Dm644 "$srcdir/$pkgname-$pkgver/NOTICE" "$pkgdir/usr/share/licenses/$pkgname/NOTICE"
  install -Dm644 "$srcdir/$pkgname-$pkgver/LICENSE" "$pkgdir/usr/share/licenses/$pkgname/LICENSE"
  install -Dm644 "$srcdir/$pkgname-$pkgver/man/purrfetch.1" "$pkgdir/usr/share/man/man1/purrfetch.1"
  install -Dm644 "$srcdir/$pkgname-$pkgver/man/purrfetch-spin.1" "$pkgdir/usr/share/man/man1/purrfetch-spin.1"
  install -Dm644 "$srcdir/$pkgname-$pkgver/completions/purrfetch.bash" "$pkgdir/usr/share/bash-completion/completions/purrfetch"
  install -Dm644 "$srcdir/$pkgname-$pkgver/completions/_purrfetch" "$pkgdir/usr/share/zsh/site-functions/_purrfetch"
  install -Dm644 "$srcdir/$pkgname-$pkgver/completions/purrfetch.fish" "$pkgdir/usr/share/fish/vendor_completions.d/purrfetch.fish"
}
