"""Build the one supported distribution as a self-extracting shell archive."""
import gzip
import hashlib
import io
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile


def sha(data):
    return hashlib.sha256(data).hexdigest()


os.chdir(Path(__file__).resolve().parent)
version = re.search(r'^const version = "(\d+\.\d+\.\d+)"$', Path("main.go").read_text(), re.M)[1]
name = f"AdShield-{version}-linux-arm64.run"
with tempfile.TemporaryDirectory() as tmp:
    binary = Path(tmp) / "adshield"
    env = dict(os.environ, GOOS="linux", GOARCH="arm64", GOARM64="v8.0", CGO_ENABLED="0",
               GOFLAGS="", GOWORK="off")
    subprocess.run(["go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
                    "-ldflags=-s -w -buildid=", "-o", str(binary), "."], env=env, check=True)
    data = binary.read_bytes()
    if data[:6] != b"\x7fELF\x02\x01" or data[18:20] != b"\xb7\x00":
        raise SystemExit("构建结果不是 ARM64 ELF 文件")

files = {"adshield": data, "adshield.init": Path("packaging/openwrt/adshield.init").read_bytes()}
for path in ["install.sh", "adshield.conf", "allow.txt", "block.txt", "LICENSE"]:
    files[path] = Path(path).read_bytes()
if f"'AdShield {version}'".encode() not in files["install.sh"]:
    raise SystemExit("安装脚本与程序版本不一致")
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
out = Path("dist")
out.mkdir(exist_ok=True)
(out / name).write_bytes(header + payload)
(out / "SHA256SUMS").write_text(f"{sha(header + payload)}  {name}\n")
print((out / "SHA256SUMS").read_text(), end="")
