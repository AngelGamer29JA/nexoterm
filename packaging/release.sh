#!/bin/sh
set -eu

cd "$(dirname "$0")/.."
GO=${GO:-go}
GPG_HOME=${GPG_HOME:-${XDG_DATA_HOME:-$HOME/.local/share}/nexoterm/signing}
: "${SIGNER:?Indica la huella de la clave OpenPGP en SIGNER}"

project=$(pwd)
export CGO_ENABLED=0 LC_ALL=C
mkdir -p dist
stage=$(mktemp -d "$project/.release.XXXXXXXX")
trap 'rm -rf "$stage"' EXIT
"$GO" build -buildvcs=false -trimpath -ldflags="-s -w" -o "$stage/nexoterm" .
version=$("$stage/nexoterm" --version | cut -d' ' -f2)
arch=$(dpkg --print-architecture)
deb="nexoterm_${version}_$arch.deb"
pkg="$stage/package"

mkdir -p "$pkg/DEBIAN" "$pkg/usr/bin" "$pkg/usr/share/applications" "$pkg/usr/share/doc/nexoterm"
install -m 0755 "$stage/nexoterm" "$pkg/usr/bin/nexoterm"
install -m 0644 packaging/nexoterm.desktop "$pkg/usr/share/applications/"
install -Dm 0644 packaging/nexoterm.png "$pkg/usr/share/icons/hicolor/128x128/apps/nexoterm.png"
install -m 0644 README.md "$pkg/usr/share/doc/nexoterm/"
install -Dm 0644 ui/README.md "$pkg/usr/share/doc/nexoterm/ui/README.md"
install -m 0644 LICENSE "$stage/LICENSE"
install -m 0644 ui/fonts/OFL-Geist.txt "$stage/OFL-Geist.txt"
install -Dm 0644 "$stage/OFL-Geist.txt" "$pkg/usr/share/doc/nexoterm/ui/fonts/OFL-Geist.txt"
cp LICENSE "$pkg/usr/share/doc/nexoterm/copyright"

# Licenses for the Go runtime and linked modules. Geist has its own OFL notice.
go_root=$("$GO" env GOROOT)
{ printf 'Go standard library and runtime\n\n'; cat "$go_root/LICENSE"; } > "$stage/THIRD-PARTY.txt"
"$GO" list -buildvcs=false -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' . \
    | sed '/^$/d' | sort -u > "$stage/modules"
while read -r module module_version dir; do
    printf '\n\n--- %s %s ---\n' "$module" "$module_version" >> "$stage/THIRD-PARTY.txt"
    for notice in "$dir"/LICENSE* "$dir"/COPYING* "$dir"/NOTICE*; do
        if [ -f "$notice" ]; then
            printf '\n' >> "$stage/THIRD-PARTY.txt"
            cat "$notice" >> "$stage/THIRD-PARTY.txt"
        fi
    done
done < "$stage/modules"
install -m 0644 "$stage/THIRD-PARTY.txt" "$pkg/usr/share/doc/nexoterm/"

cat > "$pkg/DEBIAN/control" <<CONTROL
Package: nexoterm
Version: $version
Architecture: $arch
Maintainer: NexoTerm contributors <nexoterm@localhost>
Section: utils
Priority: optional
Depends: openssh-client, libvulkan1, libx11-6, libxkbcommon0
Recommends: mesa-vulkan-drivers, zenity, xauth
Suggests: freerdp3-x11 | freerdp2-x11, picocom
Description: Tabbed GoGPU terminal, SSH and SFTP client
 NexoTerm provides local pseudoterminals and interactive OpenSSH sessions
 with split panes, SFTP transfers, saved profiles, macros and SSH tunnels.
CONTROL

dpkg-deb --root-owner-group --build "$pkg" "$stage/$deb"
(
    cd "$stage"
    sha256sum nexoterm "$deb" LICENSE OFL-Geist.txt THIRD-PARTY.txt > SHA256SUMS
    for asset in nexoterm "$deb" SHA256SUMS; do
        gpg --homedir "$GPG_HOME" --batch --local-user "$SIGNER" --armor --detach-sign "$asset"
    done
    gpg --homedir "$GPG_HOME" --batch --export "$SIGNER" > nexoterm-signing-key.gpg
    gpg --homedir "$GPG_HOME" --batch --with-colons --list-keys "$SIGNER" \
        | awk -F: '$1=="fpr" {print $10; exit}' > SIGNING-FINGERPRINT
    sha256sum -c SHA256SUMS
    for asset in nexoterm "$deb" SHA256SUMS; do
        gpgv --keyring "$stage/nexoterm-signing-key.gpg" "$asset.asc" "$asset"
    done
    for asset in nexoterm "$deb" SHA256SUMS LICENSE OFL-Geist.txt THIRD-PARTY.txt \
        nexoterm.asc "$deb.asc" SHA256SUMS.asc nexoterm-signing-key.gpg SIGNING-FINGERPRINT; do
        mv "$asset" "$project/dist/$asset"
    done
)
