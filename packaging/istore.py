"""Produce architecture-specific iStore self-extracting installers with Makeself 2.5.0."""
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile

import build


SOURCE = "https://codeload.github.com/megastep/makeself/tar.gz/refs/tags/release-2.5.0"
SOURCE_SHA256 = "705d0376db9109a8ef1d4f3876c9997ee6bed454a23619e1dbc03d25033e46ea"


def prepare_tools(base):
    archive = Path(os.getenv("MAKESELF_ARCHIVE", "makeself-release-2.5.0.tar.gz"))
    build.require(archive.is_file() and build.digest(archive) == SOURCE_SHA256,
                  f"Set MAKESELF_ARCHIVE to the verified download of {SOURCE}")
    with tarfile.open(archive, "r:gz") as source:
        for name in ("makeself.sh", "makeself-header.sh", "COPYING"):
            raw = source.extractfile("makeself-release-2.5.0/" + name).read()
            build.write(base / "bundle/makeself" / name, raw)
            if name != "COPYING":
                build.write(base / name, raw)
    # Prevent environment variables or custom extraction switches from overriding
    # the default verification at the iStore entry point. Preserve --check for QA.
    header = base / "makeself-header.sh"
    text = header.read_text()
    build.require(text.count("#!/bin/sh\n") == 1, "Unexpected Makeself header")
    header.write_text(text.replace("#!/bin/sh\n", r"""#!/bin/sh
unset SETUP_NOCHECK GUESS_MD5_PATH
if [ "\$#" -ne 0 ] && ! { [ "\$#" -eq 1 ] && [ "\$1" = --check ]; }; then
    echo '仅允许直接安装或 --check 校验。' >&2
    exit 2
fi
command -v sha256sum >/dev/null || command -v shasum >/dev/null || exit 2
"""))
    # Makeself looks for gtar or bsdtar before tar. Require GNU tar's reproducible metadata.
    tar = shutil.which("gtar") or shutil.which("tar")
    build.require(tar and "GNU tar" in build.run(tar, "--version"), "GNU tar required")
    (base / "gtar").symlink_to(Path(tar).resolve())


def launcher(arch, ipk, apk):
    """Use the same gates, state snapshot, service, LuCI and rollback as SSH."""
    source = (build.ROOT / "install.sh").read_text()
    body, sep, _ = source.partition("\nmain() {")
    build.require(sep and "apply() {" in body, "Installer entry point changed")
    # stage_previous() only needs pins older than this bundle. Embedding our
    # own Release digest would require hashing an archive containing its hash.
    version = build.VER
    build.require(re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+-r[0-9]+", version), "Invalid version")
    pin = r'    if \[ "\$ver" = ' + re.escape(version) + r' \]; then\n        verify_sha "\$WORK/sums" [0-9a-f]{64}\n    fi\n'
    body = re.sub(pin, "", body)
    build.require(f'"$ver" = {version} ' not in body, "Unexpected release pin format")
    return body + f"""
ACTION=install
say '广告卫士 AdShield · iStore 本地安装'
prepare
NEW='{version}'
[ "$ARCH" = '{arch}' ] || die '本地安装包架构与设备不一致。'
if [ -n "$OLD" ] && [ "$(version_key "$OLD")" \\> "$(version_key "$NEW")" ]; then
    die '已安装更高版本，拒绝降级。'
fi
NAME=$(pkg_name "$NEW")
case "$PM:$NAME" in
    'opkg:{ipk.name}') sum={build.digest(ipk)} ;;
    'apk:{apk.name}') sum={build.digest(apk)} ;;
    *) die '未找到对应的本地包。' ;;
esac
[ -f "$NAME" ] && [ ! -L "$NAME" ] || die '本地包缺失或类型错误。'
cp "$NAME" "$WORK/$NAME"
verify_sha "$WORK/$NAME" "$sum"
if [ "$PM" = apk ]; then
    apk_release_key "$WORK/keys" && apk --no-network --keys-dir "$WORK/keys" verify "$WORK/$NAME" ||
        die '本地 APK 签名校验失败。'
fi
say "已核验本地软件包 $NAME"
apply
"""


def bundles(dest):
    """Wrap only the already verified, published package bytes."""
    results = []
    with tempfile.TemporaryDirectory(prefix="adshield-istore-") as tmp:
        base = Path(tmp)
        prepare_tools(base)
        env = dict(os.environ, TMPDIR=str(base), LC_ALL="C", TZ="UTC",
                   PATH=str(base) + os.pathsep + os.environ["PATH"])
        for arch in build.TARGETS:
            name = f"adshield-istore-{build.VER}-{arch}.run"
            ipk = dest / f"adshield_{build.VER}_{arch}.ipk"
            apk = dest / f"adshield-{arch}-{build.VER}.apk"
            for pkg in (ipk, apk):
                build.write(base / "bundle" / pkg.name, pkg.read_bytes())
            entry = base / "bundle/install.sh"
            build.write(entry, launcher(arch, ipk, apk), 0o755)
            build.run("sh", "-n", entry)
            subprocess.run(["sh", "./makeself.sh", "--quiet", "--nocomp", "--nox11",
                            "--noprogress", "--nowait", "--sha256", "--nomd5",
                            "--packaging-date", str(build.EPOCH), "--tar-extra",
                            f"--owner=0 --group=0 --numeric-owner --mtime=@{build.EPOCH}",
                            "bundle", name, f"AdShield {build.VER} {arch}", "./install.sh"],
                           cwd=base, env=env, check=True)
            for pkg in (ipk, apk):
                (base / "bundle" / pkg.name).unlink()
            build.run("sh", base / name, "--check")
            shutil.move(str(base / name), dest / name)
            results.append(dest / name)
    return results
