"""Flatten verified SDK output into the public Release names used by install.sh."""
import argparse
from pathlib import Path
import shutil
import tempfile
import zipfile
import build
import istore
from release import inventory


def archive(dest, files):
    with zipfile.ZipFile(dest, "w") as out:
        for name, src in sorted(files):
            info = zipfile.ZipInfo(name)
            info.external_attr = (0o100755 if src.stat().st_mode & 0o111 else 0o100644) << 16
            out.writestr(info, src.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
    with zipfile.ZipFile(dest) as check:
        build.require(check.testzip() is None, "Invalid ZIP")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("packages", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    folder, dest = args.packages.resolve(), args.output.resolve()
    build.require(inventory(folder) == (folder / "SHA256SUMS").read_text(), "Package checksum mismatch")
    build.require(folder != dest and folder not in dest.parents, "Select a separate directory")
    dest.mkdir(parents=True, exist_ok=True)
    build.require(not any(dest.iterdir()), "Release output must be empty")
    tree = list(build.tree_files(folder))
    # Never promote unsigned development packages to the public release.
    key = build.ROOT / "packaging/openwrt/adshield-r4.pem"
    for script in (build.ROOT / "install.sh", folder / "openwrt/manage.sh"):
        build.require(key.read_text() in script.read_text(), f"Release key mismatch in {script.name}")
    with tempfile.TemporaryDirectory(prefix="adshield-pub-") as keys:
        shutil.copyfile(key, Path(keys) / key.name)
        for src in tree:
            if src.suffix == ".apk":
                build.run("apk", "--no-network", "--keys-dir", keys, "verify", src)
    for src in tree:
        if src.name == "SHA256SUMS":
            continue
        name = src.name
        if name.endswith(".apk"):
            name = f"adshield-{src.parent.name}-{build.VER}.apk"
        shutil.copy2(src, dest / name)
    installers = istore.bundles(dest)
    members = [("packages/" + src.relative_to(folder).as_posix(), src) for src in tree]
    members.extend(("istore/" + src.name, src) for src in installers)
    archive(dest / f"AdShield-{build.VER}-packages.zip", members)
    ext = build.ROOT / "extension"
    members = [(n, ext / n) for n in ("content.js", "manifest.json", "options.html",
                                     "options.js", "policy.mjs", "worker.js")]
    members += [("LICENSE", build.ROOT / "LICENSE"), ("README.md", build.ROOT / "docs/browser.md")]
    archive(dest / f"AdShield-{build.VER}-browser-extension.zip", members)
    build.write(dest / "SHA256SUMS", build.manifest(dest, list(dest.iterdir())))


if __name__ == "__main__":
    main()
