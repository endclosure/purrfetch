pkgname=purrfetch
pkgver=1.6.1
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
}
