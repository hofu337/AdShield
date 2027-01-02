#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")"
version=${1:-4.0.1}
[ "$#" -le 1 ] && [ "$version" = "$(sed -n 's/^const version = "\([0-9.]*\)"$/\1/p' main.go)" ] ||
    { echo '版本必须与程序一致' >&2; exit 1; }
out="release-$version"
stage=$(mktemp -d "./.adshield-build.XXXXXX")
trap 'rm -rf "$stage"' EXIT
trap 'exit 1' HUP INT TERM
echo '构建 Linux ARM64 独立程序与安装包'
python3 -B build.py "$stage"
verify() {
    if command -v shasum >/dev/null 2>&1; then shasum -a 256 -c SHA256SUMS
    else sha256sum -c SHA256SUMS; fi
}
(cd "$stage" && verify)
[ ! -L "$out" ] || exit 1
mkdir -p "$out"
# Publish only known outputs. Never glob or remove other release directories.
set -- "adshield-$version-linux-arm64" "adshield-$version-source.tar.gz" "adshield-$version-linux-arm64.tar.gz" "AdShield-$version-linux-arm64.run" SHA256SUMS
for f do
    [ ! -L "$out/$f" ] && { [ ! -e "$out/$f" ] || [ -f "$out/$f" ]; } || exit 1
done
for f do mv -f "$stage/$f" "$out/$f"; done
(cd "$out" && verify)
echo "完成，产物位于 $out/"
