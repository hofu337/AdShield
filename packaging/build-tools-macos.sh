#!/bin/sh
# Optional bootstrap for a fresh Apple Silicon macOS build directory.
# No sudo, no changes to a system installation. Do not redistribute built host tools.
set -eu
[ "$(uname -sm)" = 'Darwin arm64' ] || exit 2
[ "$#" = 1 ] || { echo 'Usage: sh build-tools-macos.sh NEW_DIRECTORY'; exit 2; }
mkdir "$1"
cd "$1"
base=$PWD
case "$base" in *' '*) echo 'Choose a build directory without spaces.' >&2; exit 1 ;; esac
fetch() {
    archive=$1.tar.gz
    if [ -n "${ARCHIVE_CACHE:-}" ]; then
        cp "$ARCHIVE_CACHE/$archive" .
    else
        curl -fsSL --proto '=https' --proto-redir '=https' "https://codeload.github.com/$2" -o "$archive"
    fi
    printf '%s  %s\n' "$3" "$archive" | shasum -a 256 -c -
    tar -xzf "$archive"
}
fetch apk alpinelinux/apk-tools/tar.gz/refs/tags/v3.0.5 8795712ce02457d29c0beb18f82851b408d1d47f98a0cbbbd33ab5ea496f665d
fetch openssl openssl/openssl/tar.gz/refs/tags/openssl-3.5.4 758b69feed5787dc12d34b0eb29b60d3c9d73d5a64760c62d93a6d26b344d65d
fetch ubox openwrt/libubox/tar.gz/49056d178f42da98048a5d4c23f83a6f6bc6dd80 59a14f80ce5e836b6555d7cfbffead26699531b3e7f7a16f79b09f2abb5cca75
fetch opkg openwrt/opkg-lede/tar.gz/38eccbb1fd694d4798ac1baf88f9ba83d1eac616 385090d679c1919dc646eb79aad43fa7fd5c03ebe0024da7b9aa51aa9bd89fa9
if [ -z "${BUILD_TOOLS_PREINSTALLED:-}" ]; then
    python3 -m pip install --disable-pip-version-check --no-cache-dir --target="$base/tools" \
        'meson==1.11.2' 'ninja==1.13.2' 'cmake==3.31.10'
    export PYTHONPATH="$base/tools"
    export PATH="$base/tools/bin:$base/tools/cmake/data/bin:$PATH"
fi
(
    cd openssl-openssl-3.5.4
    ./Configure darwin64-arm64-cc no-shared no-tests no-docs no-apps --prefix="$PWD/inst"
    make -j4 build_generated libcrypto.a
)
(
    cd apk-tools-3.0.5
    # Restrict this host-side tool to packing root-owned router payloads.
    sed -i '' 's/apk_id_cache_resolve_user(idc, fi.uid)/APK_BLOB_STRLIT("root")/g;s/apk_id_cache_resolve_group(idc, fi.gid)/APK_BLOB_STRLIT("root")/g' src/app_mkpkg.c
    sed -i '' "s/crypto_dep = dependency('openssl')/crypto_dep = meson.get_compiler('c').find_library('crypto')/;s/zlib_dep = dependency('zlib')/zlib_dep = meson.get_compiler('c').find_library('z')/" meson.build
    export CFLAGS="-I$base/openssl-openssl-3.5.4/include"
    export LDFLAGS="-L$base/openssl-openssl-3.5.4"
    export VERSION=3.0.5
    meson setup build -Ddocs=disabled -Dhelp=disabled -Dlua=disabled -Dpython=disabled -Dtests=disabled -Dzstd=disabled -Durl_backend=wget -Ddefault_library=static
    ninja -C build
)
ln -s libubox-49056d178f42da98048a5d4c23f83a6f6bc6dd80 libubox
clang -O2 -std=gnu99 -c libubox/md5.c libubox/blob.c libubox/utils.c
ar rcs libubox.a md5.o blob.o utils.o
CFLAGS="-I$base" cmake -S opkg-lede-38eccbb1fd694d4798ac1baf88f9ba83d1eac616 -B opkg-build \
    -DVERSION=38eccbb -DBUILD_TESTS=OFF -DENABLE_USIGN=OFF -Dubox="$base/libubox.a"
cmake --build opkg-build -j 4
mkdir bin
cp apk-tools-3.0.5/build/src/apk bin/
cp opkg-build/src/opkg-cl bin/opkg
bin/apk --version
bin/opkg --version
echo "Ready for packaging only. Prepend $base/bin to PATH for one build command."
