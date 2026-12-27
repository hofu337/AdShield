#!/usr/bin/env python3
"""Check iStore bundle contents and optionally exercise LuCI upload in a NIC-less iStoreOS VM."""
import argparse
import gzip
import hashlib
import io
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile

from installer_vm import exercise
from isolated_vm import HERE, sha, verify


IMAGE_SHA256 = 'da562d907bd3fbbece1a9dc54eccec74031f81a3ce7ee73ac588f8223bfda32f'

# Executed only from the immutable test payload in a fresh, isolated iStoreOS guest.
GUEST = r'''#!/bin/sh
set -eu
umask 077
test -b /dev/vdb && test ! -e /sys/class/net/eth0 || exit 1
grep -q 'iStoreOS 25.12.6 2026112721' /etc/openwrt_release
url=http://127.0.0.1/cgi-bin/luci/
resolver() { ubus call service list '{"name":"dnsmasq"}' | jsonfilter -e '@.dnsmasq.instances.*.pid'; }
for n in $(seq 1 90); do
    if curl -s --max-time 1 -o /dev/null "$url" && test -n "$(resolver)"; then break; fi
    sleep 1
done
sleep 10
cat /etc/openwrt_release
apk --no-network list --installed | grep '^luci-app-store-'
pid=$(resolver)
test -n "$pid"
sha256sum /etc/config/network /etc/config/dhcp /etc/config/firewall /etc/config/uhttpd > network.sha
sha256sum -c bundles.sha
sh "$1" --check
cp "$1" damaged.run
printf x >> damaged.run
if sh damaged.run --check; then exit 2; fi
rm damaged.run
if sh "$2" > mismatch.log 2>&1; then exit 3; fi
grep -F '本地安装包架构与设备不一致' mismatch.log
test ! -e /usr/sbin/adshield
echo 'PASS corrupt file and wrong ABI rejected'
# Use a one-time guest-only admin password. Never print cookies or CSRF values.
value=$(cat /proc/sys/kernel/random/uuid)
ubus call luci setPassword "{\"username\":\"root\",\"password\":\"$value\"}" >/dev/null
curl -sSf -o /dev/null -c session -d "luci_username=root&luci_password=$value" "$url"
unset value
curl -sSf -o csrf -b session "${url}admin/store/token"
token=$(jsonfilter -i csrf -e '@.token')
test -n "$token"
echo 'PASS LuCI login and CSRF token'
curl -sSf -b session -o response -w 'POST iStore upload HTTP %{http_code}\n' \
    -F "token=$token" -F "file=@$1" "${url}admin/store/upload"
test "$(jsonfilter -i response -e '@.code')" = 0
echo 'PASS upload accepted, waiting for installation'
for n in $(seq 1 90); do
    if test -s /usr/share/luci/menu.d/luci-app-adshield.json &&
       test ! -d /tmp/adshield-install.lock && /etc/init.d/adshield running >/dev/null 2>&1 &&
       grep -Fq "$1" /usr/share/istore/run-records/*.txt 2>/dev/null; then break; fi
    sleep 1
done
grep -Fq "$1" /usr/share/istore/run-records/*.txt
test -s /usr/share/luci/menu.d/luci-app-adshield.json
test -s /www/luci-static/resources/view/adshield.js
test "$(/usr/sbin/adshield -version)" = "AdShield $3"
/usr/sbin/adshield -version
/etc/init.d/adshield enabled
/etc/init.d/adshield running
curl -fsS http://127.0.0.1:8088/ | grep -qi html
nslookup localhost 127.0.0.1:5354 | awk '/^Name:/ {a=1} a && /^Address:/ && /127[.]0[.]0[.]1/{ok=1} END{exit !ok}'
test "$pid" = "$(resolver)"
sha256sum -c network.sha
echo 'PASS iStore record, installed version, LuCI, procd, console, DNS and unchanged resolver'
sha256sum /etc/adshield/admin.json /etc/adshield/secret.key > private.sha
sh install.sh uninstall
test ! -e /usr/sbin/adshield
test ! -e /usr/share/luci/menu.d/luci-app-adshield.json
test "$pid" = "$(resolver)"
sha256sum -c private.sha
sha256sum -c network.sha
echo 'PASS uninstall and state retention'
'''


def check_contents(root):
    manifest = HERE.parent / 'SHA256SUMS'
    if sha(root / 'SHA256SUMS') != sha(manifest):
        raise ValueError('Release does not match current source tree')
    expected = {line.split()[1] for line in manifest.read_text().splitlines() if line.endswith('.run')}
    files = sorted(root.glob('*.run'))
    if not files or {f.name for f in files} != expected:
        raise ValueError('Unexpected .run set')
    bundles = {}
    versions = set()
    for path in files:
        verify(path, root, manifest)
        match = re.fullmatch(r'adshield-istore-([0-9]+\.[0-9]+\.[0-9]+)-([a-z0-9_-]+)\.run', path.name)
        if not match:
            raise ValueError(path.name)
        version, arch = match.groups()
        versions.add(version)
        bundles[arch] = path
        raw = path.read_bytes()
        skip = int(re.search(rb'^skip="([0-9]+)"$', raw, re.M)[1])
        payload = raw.split(b'\n', skip)[-1]
        if hashlib.sha256(payload).hexdigest().encode() != re.search(rb'^SHA="([a-f0-9]{64})"$', raw, re.M)[1]:
            raise ValueError('Wrong Makeself digest')
        with tarfile.open(fileobj=io.BytesIO(payload), mode='r:') as tar:
            for pkg in (f'adshield_{version}_{arch}.ipk', f'adshield-{arch}-{version}.apk'):
                verify(root / pkg, root, manifest)
                if tar.extractfile('./' + pkg).read() != (root / pkg).read_bytes():
                    raise ValueError('Nested package differs from published file')
            for name in ('install.sh', 'makeself/COPYING', 'makeself/makeself.sh', 'makeself/makeself-header.sh'):
                if tar.getmember('./' + name).size < 1:
                    raise ValueError('Empty member: ' + name)
        print('PASS bundle', path.name, sha(path), flush=True)
    if len(versions) != 1:
        raise ValueError('Mixed versions')
    return versions.pop(), bundles


def upload(image, version, bundles):
    if sha(image) != IMAGE_SHA256:
        raise ValueError('Expected iStoreOS 25.12.6 x86_64 revision 2026112721')
    with tempfile.TemporaryDirectory(prefix='adshield-istore-') as temp:
        if ',' in temp:
            raise ValueError('Avoid commas in TMPDIR')
        disk, payload = Path(temp)/'disk', Path(temp)/'payload'
        with gzip.open(image) as src, disk.open('wb') as out:
            shutil.copyfileobj(src, out)
        files = [bundles['x86_64'], bundles['aarch64_generic']]
        with tarfile.open(payload, 'w', format=tarfile.GNU_FORMAT) as tar:
            for path in files:
                tar.add(path, path.name)
            tar.add(HERE.parent/'install.sh', 'install.sh')
            manifest = ''.join(sha(path) + '  ' + path.name + '\n' for path in files)
            for name, source in [('guest', GUEST), ('bundles.sha', manifest)]:
                info = tarfile.TarInfo(name)
                info.size = len(source.encode())
                tar.addfile(info, io.BytesIO(source.encode()))
        cmd = [os.getenv('QEMU_X86', 'qemu-system-x86_64'), '-machine', 'pc,accel=tcg',
               '-cpu', 'max', '-m', '1024', '-smp', '2', '-no-reboot', '-display', 'none',
               '-serial', 'stdio', '-monitor', 'none', '-nic', 'none',
               '-drive', f'file={disk},if=virtio,format=raw',
               '-drive', f'file={payload},if=virtio,format=raw,readonly=on']
        with subprocess.Popen(cmd, cwd=os.getenv('VM_IMAGES', HERE), stdin=subprocess.PIPE,
                              stdout=subprocess.PIPE, stderr=subprocess.STDOUT) as proc:
            try:
                exercise(proc, [f.name for f in files] + [version], 'vd')
            finally:
                proc.terminate()
                try:
                    proc.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    proc.kill()
        print('\nADSHIELD_ISTORE_VM_OK', version)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('release', type=Path, help='Flat release directory, including SHA256SUMS')
    parser.add_argument('--image', type=Path, help='Optional iStoreOS x86_64 combined.img.gz')
    args = parser.parse_args()
    ver, installers = check_contents(args.release)
    if args.image:
        upload(args.image, ver, installers)
