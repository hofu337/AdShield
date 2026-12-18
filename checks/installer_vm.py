#!/usr/bin/env python3
"""Exercise the SSH installer in a disposable OpenWrt VM with no network card.

VM_IMAGES, QEMU_X86 and QEMU_ARM follow isolated_vm.py. The guest replays
GitHub HTTPS downloads from the supplied snapshots, never from a live network.
The service, package manager, root filesystem, LuCI and DNS are real.
"""
import argparse
import gzip
import io
import json
import os
from pathlib import Path
import re
import select
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time

from isolated_vm import HERE, package, sha, verify


# Only served inside a freshly booted guest. Log the exact requested URLs.
FETCH = r'''#!/bin/sh
set -eu
out=
url=
while [ "$#" -gt 0 ]; do
    case "$1" in
        -O|-o) shift; out=$1 ;;
        https://*) url=$1 ;;
        http://127.0.0.1:*|http://127.0.0.1/*) url=$1 ;;
    esac
    shift
done
test -n "$out"
echo "$url" >> /tmp/fetched
case "$url" in
    https://api.github.com/repos/hofu337/AdShield/releases\?per_page=100)
        src=releases.json ;;
    https://api.github.com/repos/hofu337/AdShield/releases/assets/*)
        id=${url##*/}
        case "$id" in ''|*[!0-9]*) exit 90 ;; esac
        src=$(jsonfilter -i /tmp/releases.json -e "@[0].assets[@.id=$id].name") ;;
    https://github.com/hofu337/AdShield/releases/download/v0.1.0-r3/*)
        src=${url##*/} ;;
    http://127.0.0.1:*|http://127.0.0.1/*) exec /usr/bin/wget -q -O "$out" "$url" ;;
    *) echo "Unexpected URL $url" >&2; exit 88 ;;
esac
case "$src" in
    SHA256SUMS|releases.json|*.ipk|*.apk) cp "/tmp/$src" "$out" ;;
    *) exit 89 ;;
esac
case "$src" in
    *.apk|*.ipk)
        if test -f /tmp/tamper; then
            printf X | dd of="$out" conv=notrunc bs=1 count=1 2>/dev/null
            touch /tmp/tampered
        fi
        ;;
esac
'''

# Inject a single nonzero exit AFTER the real package manager has succeeded.
MANAGER = r'''#!/bin/sh
set -eu
case " $* " in
    *" install "*|*" add "*)
        touch /tmp/manager-called
        if test -f /tmp/inject; then
            "$REAL_MANAGER" "$@"
            mv /tmp/inject /tmp/injected
            exit 73
        fi
        ;;
esac
exec "$REAL_MANAGER" "$@"
'''

GUEST = r'''#!/bin/sh
set -eu
test "$PWD" = /tmp && test -b /dev/vdb && test "$(ls /sys/class/net)" = lo || exit 97
cat /etc/openwrt_release
menu=/usr/share/luci/menu.d/luci-app-adshield.json
view=/www/luci-static/resources/view/adshield.js
manager=$1
fetch=$2
pkg=$3
REAL_MANAGER=$(command -v "$manager")
export REAL_MANAGER
mkdir /tmp/replay
cp /tmp/fetch /tmp/replay/"$fetch"
cp /tmp/manager /tmp/replay/"$manager"
chmod 755 /tmp/replay/*
run() { PATH=/tmp/replay:$PATH sh /tmp/install.sh "$@"; }
version() {
    if test "$manager" = apk; then
        apk --no-network list --installed adshield 2>/dev/null | grep -F "adshield-$1 "
    else
        opkg status adshield | grep -Fx "Version: $1"
    fi
}
absent() {
    test ! -e /usr/sbin/adshield
    test ! -e /etc/init.d/adshield
    test ! -e "$view" && test ! -e "$menu" || exit 12
    if pidof adshield; then exit 13; fi
    if test "$manager" = apk; then
        if apk --no-network info -e adshield 2>/dev/null; then exit 14; fi
    elif opkg status adshield | grep -q ' installed$'; then exit 15; fi
}
localhost_answer() {
    echo "Query localhost via $1"
    nslookup localhost "$1" >reply 2>&1 || { cat reply; return 1; }
    cat reply
    # Do not count the resolver's own address as an answer.
    awk '/^Name:/ {answer=1} answer && /^Address/ && /[[:space:]]127[.]0[.]0[.]1([[:space:]]|$)/ {ok=1} END {exit !ok}' reply
}
service_ok() {
    /etc/init.d/adshield enabled
    /etc/init.d/adshield status
    i=0
    until wget -q -O landing http://127.0.0.1:8088/ && grep -qi html landing; do
        i=$((i+1)); test "$i" -lt 18 || exit 16; sleep 1
    done
    netstat -lunt | grep -F '127.0.0.1:5354'
    localhost_answer 127.0.0.1:5354
}
luci_ok() {
    test -s "$view"
    test "$(jsonfilter -i "$menu" -e '@["admin/services/adshield"].action.path')" = adshield
    wget -q -O page.js http://127.0.0.1/luci-static/resources/view/adshield.js
    cmp "$view" page.js
    ubus call rc list '{"name":"adshield"}' || echo 'rc.list unavailable'
    echo 'PASS LuCI menu and served JavaScript'
}
resolver_pid() {
    # pidof also sees transient dnsmasq processes during OpenWrt startup.
    ubus call service list '{"name":"dnsmasq"}' 2>/dev/null |
        jsonfilter -q -e '@.dnsmasq.instances.*.pid' 2>/dev/null
}
wait_for_resolver() {
    tries=0
    while test "$tries" -lt 30; do
        resolver=$(resolver_pid || :)
        if test -n "$resolver" && localhost_answer 127.0.0.1; then
            sleep 2
            if test "$resolver" = "$(resolver_pid || :)"; then
                echo "Stock resolver ready, procd PID=$resolver"
                return 0
            fi
        fi
        tries=$((tries+1))
        sleep 1
    done
    logread -e dnsmasq
    exit 22
}
unmodified() {
    sha256sum -c config.sha
    current_resolver=$(resolver_pid || :)
    echo "dnsmasq PID before=$resolver after=$current_resolver"
    test "$current_resolver" = "$resolver" || { logread -e dnsmasq; exit 21; }
    localhost_answer 127.0.0.1
}
digest_state() {
    sha256sum /etc/adshield/admin.json /etc/adshield/secret.key > state.sha
}
fail_install() {
    touch inject
    if run "$@"; then echo 'Accepted manager failure' >&2; exit 19; fi
    test -f injected
    echo 'Real package manager completed before injected error'
}
# Establish that the stock resolver is already answering before installation.
wait_for_resolver
sha256sum /etc/config/network /etc/config/dhcp /etc/config/firewall /etc/config/luci /etc/config/uhttpd >config.sha
absent
run check
absent
touch tamper
if run install; then echo 'Accepted corrupted package' >&2; exit 20; fi
test -f tampered
test ! -f manager-called
rm tamper
absent
echo 'PASS corrupted package rejected before package manager'
if test "$#" = 5; then
    old=$4
    digest=$5
    echo "$digest  $old" | sha256sum -c -
    if test "$manager" = apk; then
        apk --no-network add --allow-untrusted "./$old"
    else
        opkg install "./$old"
    fi
    sleep 5
    version 0.1.0-r2
    service_ok
    digest_state
    fail_install update --rollback-package "/tmp/$old" "$digest"
    version 0.1.0-r2
    service_ok
    sha256sum -c state.sha
    unmodified
    echo 'PASS restored previous version and data'
    run update --rollback-package "/tmp/$old" "$digest"
    sha256sum -c state.sha
else
    fail_install install
    absent
    unmodified
    echo 'PASS rolled back failed fresh install'
    run
fi
version 0.1.0-r3
if test "$fetch" = wget; then
    id=$(jsonfilter -i /tmp/releases.json -e "@[0].assets[@.name='$pkg'].id")
    grep -Fxq "https://api.github.com/repos/hofu337/AdShield/releases/assets/$id" fetched
else
    grep -Fxq "https://github.com/hofu337/AdShield/releases/download/v0.1.0-r3/$pkg" fetched
fi
service_ok
luci_ok
unmodified
digest_state
echo 'PASS install, service, DNS and console'
run update
version 0.1.0-r3
service_ok
luci_ok
sha256sum -c state.sha
echo 'PASS same-version update preserves configuration'
run uninstall
absent
sha256sum -c state.sha
unmodified
echo 'PASS uninstalled and retained configuration'
'''


def exercise(proc, argv):
    def wait(pattern, seconds):
        deadline = time.monotonic() + seconds
        data = b''
        while time.monotonic() < deadline:
            if not select.select([proc.stdout], [], [], 1)[0]:
                continue
            chunk = os.read(proc.stdout.fileno(), 16384)
            if not chunk:
                raise RuntimeError("guest halted before completion")
            sys.stdout.buffer.write(chunk.replace(b'\r', b''))
            sys.stdout.buffer.flush()
            data = (data + chunk)[-32768:]
            match = re.search(pattern, data)
            if match:
                return match
        raise TimeoutError(pattern)

    def send(cmd):
        proc.stdin.write((cmd + '\r').encode())
        proc.stdin.flush()

    wait(rb'activate this console', 90)
    time.sleep(4)
    send('')
    wait(rb'root@[^#]*#', 50)
    send('sleep 6; cd /tmp && tar xf /dev/vdb && sh guest ' + ' '.join(argv) + '; echo FINISHED-$?-END')
    result = wait(rb'FINISHED-(\d+)-END', 300)
    if result[1] != b'0':
        raise RuntimeError('installer guest failed with code ' + result[1].decode())


def payload(archive, args):
    root = args.release
    suffix = '.apk' if args.version.startswith('25.') else '.ipk'
    arch = 'aarch64_generic' if args.arch == 'arm64' else 'x86_64'
    name = f'adshield-{arch}-0.1.0-r3.apk' if suffix == '.apk' else f'adshield_0.1.0-r3_{arch}.ipk'
    current = root/name
    verify(current, root, root/'SHA256SUMS')
    if sha(root/'SHA256SUMS') != sha(HERE.parent/'SHA256SUMS'):
        raise ValueError('Release checksums differ from committed r3 file')
    metadata = json.loads(args.api.read_text())
    if len(metadata) != 1 or metadata[0]['tag_name'] != 'v0.1.0-r3':
        raise ValueError('Expected an r3-only release API fixture')
    for item in (root/'SHA256SUMS', current):
        assets = [a for a in metadata[0]['assets'] if a['name'] == item.name]
        if len(assets) != 1 or assets[0]['digest'] != 'sha256:' + sha(item):
            raise ValueError('GitHub SHA-256 mismatch: ' + item.name)
    argv = ['apk' if suffix == '.apk' else 'opkg', args.fetch, current.name]
    script = HERE.parent/'install.sh'
    print('Installer', sha(script), 'package', name, sha(current), 'replay', args.fetch, flush=True)
    with tarfile.open(archive, 'w', format=tarfile.GNU_FORMAT) as tar:
        for src, dst in ((script, 'install.sh'), (args.api, 'releases.json'),
                         (current, name), (root/'SHA256SUMS', 'SHA256SUMS')):
            tar.add(src, arcname=dst, recursive=False)
        if args.upgrade_from:
            old = package(args.upgrade_from, args.version, args.arch, False)
            if '0.1.0-r2' not in old.name:
                raise ValueError('Upgrade fixture must be r2')
            tar.add(old, arcname=old.name, recursive=False)
            argv.extend((old.name, sha(old)))
        for filename, contents in [('guest', GUEST), ('fetch', FETCH), ('manager', MANAGER)]:
            content = contents.encode()
            entry = tarfile.TarInfo(filename)
            entry.size = len(content)
            tar.addfile(entry, io.BytesIO(content))
    return argv


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('version', choices=['22.03.7', '23.05.6', '24.10.5', '25.12.0'])
    parser.add_argument('arch', choices=['amd64', 'arm64'])
    parser.add_argument('release', type=Path, help='Flat r3 assets directory including SHA256SUMS')
    parser.add_argument('api', type=Path, help='GitHub releases?per_page=100 JSON, r3 only')
    parser.add_argument('--fetch', choices=['curl', 'wget'], default='wget')
    parser.add_argument('--upgrade-from', type=Path, help='r2 packages directory and SHA256SUMS')
    args = parser.parse_args()
    arm = args.arch == 'arm64'
    vm = Path(os.getenv('VM_IMAGES', HERE)).resolve()
    name = f"openwrt-{args.version}-{'armsr-armv8' if arm else 'x86-64'}-generic"
    kernel, image = vm/(name+'-kernel.bin'), vm/(name+'-ext4-rootfs.img.gz')
    for path in (kernel, image):
        verify(path, vm, HERE/'VM-SHA256SUMS')
    with tempfile.TemporaryDirectory(prefix='adshield-installer-') as temp:
        if ',' in temp:
            raise ValueError('Avoid commas in TMPDIR')
        disk, archive = Path(temp)/'disk', Path(temp)/'payload'
        argv = payload(archive, args)
        with gzip.open(image) as src, disk.open('wb') as dest:
            shutil.copyfileobj(src, dest)
        qemu = os.getenv('QEMU_ARM', 'qemu-system-aarch64') if arm else os.getenv('QEMU_X86', 'qemu-system-x86_64')
        cmd = [qemu, '-machine', 'virt,accel=tcg' if arm else 'pc,accel=tcg', '-cpu',
               'cortex-a72' if arm else 'max', '-m', '384', '-smp', '2', '-no-reboot',
               '-display', 'none', '-serial', 'stdio', '-monitor', 'none', '-nic', 'none',
               '-kernel', kernel.name, '-append', 'root=/dev/vda rootwait rw console=' + ('ttyAMA0' if arm else 'ttyS0'),
               '-drive', f'file={disk},if=virtio,format=raw',
               '-drive', f'file={archive},if=virtio,format=raw,readonly=on']
        proc = subprocess.Popen(cmd, cwd=vm, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        try:
            exercise(proc, argv)
        finally:
            if proc.poll() is None:
                proc.terminate()
            try:
                proc.wait(timeout=4)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()
    print('\nADSHIELD_INSTALLER_VM_OK', args.version, args.arch, args.fetch,
          'upgrade' if args.upgrade_from else 'fresh', flush=True)


if __name__ == '__main__':
    main()
