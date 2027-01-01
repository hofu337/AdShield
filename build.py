"""Build the one supported distribution as a self-extracting shell archive."""
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile
import sys


def sha(data):
    return hashlib.sha256(data).hexdigest()


os.chdir(Path(__file__).resolve().parent)
version = re.search(r'^const version = "(\d+\.\d+\.\d+)"$', Path("main.go").read_text(), re.M)[1]
name = f"AdShield-{version}-linux-arm64.run"
with tempfile.TemporaryDirectory() as tmp:
    binary = Path(tmp) / "adshield"
    env = dict(os.environ, GOOS="linux", GOARCH="arm64", GOARM64="v8.0", CGO_ENABLED="0",
               GOFLAGS="", GOWORK="off")
    subprocess.run(["go", "build", "-mod=vendor" if Path("vendor/modules.txt").exists() else "-mod=readonly", "-trimpath", "-buildvcs=false",
                    "-ldflags=-s -w -buildid=", "-o", str(binary), "."], env=env, check=True)
    data = binary.read_bytes()
    if data[:6] != b"\x7fELF\x02\x01" or data[18:20] != b"\xb7\x00":
        raise SystemExit("构建结果不是 ARM64 ELF 文件")

files = {"adshield": data, "adshield.init": Path("packaging/openwrt/adshield.init").read_bytes()}
for path in ["install.sh", "adshield.conf", "allow.txt", "block.txt", "LICENSE"]:
    files[path] = Path(path).read_bytes()
if f"'AdShield {version}'".encode() not in files["install.sh"]:
    raise SystemExit("安装脚本与程序版本不一致")
files["update/adshield-cron-update.sh"] = Path("update/adshield-cron-update.sh").read_bytes()
for path in sorted(Path("licenses").glob("*.txt")):
    files[path.as_posix()] = path.read_bytes()
files["SHA256SUMS"] = "".join(f"{sha(v)}  {k}\n" for k, v in files.items()).encode()

buf = io.BytesIO()
with tarfile.open(fileobj=buf, mode="w", format=tarfile.GNU_FORMAT) as archive:
    for path, content in files.items():
        info = tarfile.TarInfo(path)
        info.size = len(content)
        info.mode = 0o600
        archive.addfile(info, io.BytesIO(content))
payload = gzip.compress(buf.getvalue(), mtime=0)
header = f'''#!/bin/sh
set -eu
umask 077
PATH=/usr/sbin:/usr/bin:/sbin:/bin
export PATH
work=$(mktemp -d /tmp/adshield-pkg.XXXXXX)
trap 'rm -rf "$work"' EXIT
trap 'exit 1' HUP INT TERM
tail -c {len(payload)} "$0" > "$work/files.tar.gz"
echo "{sha(payload)}  $work/files.tar.gz" | sha256sum -c - || exit 1
tar -xzf "$work/files.tar.gz" -C "$work"
sh "$work/install.sh" "$@"
exit 0
'''.encode()
out = Path(sys.argv[1]) if len(sys.argv) == 2 else Path("dist")
out.mkdir(exist_ok=True)
archive_name = f"adshield-{version}-linux-arm64.tar.gz"
standalone = io.BytesIO()
with tarfile.open(fileobj=standalone, mode="w", format=tarfile.GNU_FORMAT) as tar:
    for path, content in files.items():
        if path in {"adshield.init", "install.sh", "SHA256SUMS"}:
            continue
        if path in {"adshield.conf", "allow.txt", "block.txt"}:
            path = "config/" + path
        info = tarfile.TarInfo(path)
        info.size = len(content)
        info.mode = 0o755 if path == "adshield" else 0o644
        tar.addfile(info, io.BytesIO(content))
packages = {archive_name: gzip.compress(standalone.getvalue(), mtime=0), name: header + payload}

# Supply corresponding sources from the tracked project paths and exact modules.
try:
    source_paths = subprocess.check_output(["git", "ls-files", "-z"]).decode().split("\0")
except subprocess.CalledProcessError:
    source_paths = json.loads(Path("SOURCE_FILES.json").read_text())
source_paths = sorted(p for p in source_paths if p and not Path(p).is_absolute() and ".." not in Path(p).parts and Path(p).is_file() and not Path(p).is_symlink())
source = io.BytesIO()
with tempfile.TemporaryDirectory() as vendor_dir:
    vendor = Path(vendor_dir) / "vendor"
    if Path("vendor/modules.txt").exists():
        vendor = Path("vendor")
    else:
        subprocess.run(["go", "mod", "vendor", "-o", str(vendor)], check=True)
    with tarfile.open(fileobj=source, mode="w", format=tarfile.GNU_FORMAT) as tar:
        for path in source_paths:
            content = Path(path).read_bytes()
            info = tarfile.TarInfo(path)
            info.size, info.mode = len(content), 0o644
            tar.addfile(info, io.BytesIO(content))
        manifest = json.dumps(source_paths).encode()
        info = tarfile.TarInfo("SOURCE_FILES.json")
        info.size, info.mode = len(manifest), 0o644
        tar.addfile(info, io.BytesIO(manifest))
        for path in sorted(vendor.rglob("*")):
            if path.is_file() and not path.is_symlink():
                content = path.read_bytes()
                info = tarfile.TarInfo("vendor/" + path.relative_to(vendor).as_posix())
                info.size, info.mode = len(content), 0o644
                tar.addfile(info, io.BytesIO(content))
packages[f"adshield-{version}-source.tar.gz"] = gzip.compress(source.getvalue(), mtime=0)
packages[f"adshield-{version}-linux-arm64"] = data
for path, contents in packages.items():
    (out / path).write_bytes(contents)
(out / "SHA256SUMS").write_text("".join(f"{sha(v)}  {k}\n" for k, v in packages.items()))
