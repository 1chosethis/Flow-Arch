pkgname=flow-desktop
pkgver=1.0.0
pkgrel=1
pkgdesc="Flow desktop panel for Happ, TG WS Proxy and Zapret"
arch=('x86_64')
license=('LicenseRef-Flow')
depends=('glibc' 'python' 'python-gobject' 'gtk3' 'webkit2gtk-4.1' 'gtk-layer-shell' 'xdg-utils' 'systemd')
optdepends=('waybar: optional panel button')
makedepends=('go')
options=('!strip' '!debug')
build() {
    cd "$startdir"
    CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$srcdir/flow" .
}
check() {
    cd "$startdir"
    go test ./...
    python -m unittest test_waybar
}
package() {
    install -Dm755 "$srcdir/flow" "$pkgdir/usr/bin/flow"
    install -Dm644 "$startdir/flow.desktop" "$pkgdir/usr/share/applications/flow.desktop"
    install -Dm644 "$startdir/flow.png" "$pkgdir/usr/share/icons/hicolor/256x256/apps/flow.png"
    install -Dm644 "$startdir/THIRD_PARTY.txt" "$pkgdir/usr/share/licenses/$pkgname/THIRD_PARTY.txt"
    install -Dm644 "$startdir/README.md" "$pkgdir/usr/share/doc/$pkgname/README.md"
}
