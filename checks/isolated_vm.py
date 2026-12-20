#!/usr/bin/env python3
"""Run a release or external-mode smoke test on a disposable NIC-less QEMU guest."""
import argparse
import gzip
import hashlib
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

HERE = Path(__file__).resolve().parent


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def verify(path, root, manifest):
    line = sha(path) + '  ' + path.relative_to(root).as_posix()
    if path.is_symlink() or line not in manifest.read_text().splitlines():
        raise ValueError(f'missing or mismatched checksum for {path}')


ROUTER_ARCH = {'amd64': 'x86_64', 'arm64': 'aarch64_generic', 'armv7': 'arm_cortex-a15_neon-vfpv4',
               'mips': 'mips_24kc', 'mipsle': 'mipsel_24kc'}


def package(root, version, arch, external):
    if external:
        pattern = 'ikuai/*-' + ('aarch64' if arch == 'arm64' else 'x86_64') + '.tar.gz'
    else:
        cpu = ROUTER_ARCH[arch]
        pattern = 'openwrt/' + cpu + ('/*.apk' if version == 'SNAPSHOT' or version.startswith('25.') else '/*.ipk')
    files = list(root.glob(pattern))
    if len(files) != 1 or not re.fullmatch('adshield[-a-zA-Z0-9_.]+', files[0].name):
        raise ValueError('expected exactly one valid package for ' + pattern)
    verify(files[0], root, root / 'SHA256SUMS')
    return files[0]


def exercise(proc, args, pkg, old, binary_hash):
    def send(command):
        proc.stdin.write((command + '\r').encode())
        proc.stdin.flush()

    def wait(expression, seconds=90):
        end = time.monotonic() + seconds
        data = b''
        while time.monotonic() < end:
            if not select.select([proc.stdout], [], [], 1)[0]:
                continue
            buf = os.read(proc.stdout.fileno(), 8192)
            if not buf:
                raise RuntimeError('guest stopped')
            data += buf
            sys.stdout.buffer.write(buf.replace(b'\r', b''))
            sys.stdout.buffer.flush()
            match = re.search(expression, data)
            if match:
                return match
        raise TimeoutError(str(expression))

    def check(command, seconds=90):
        send(command + '; echo RESULT-$?-END')
        if wait(rb'RESULT-(\d+)-END', seconds)[1] != b'0':
            raise RuntimeError(command)

    wait(rb'Please press Enter|activate this console', 60)
    time.sleep(4)
    send('')
    wait(rb'root@[^#]*#', 50)
    check('sleep 5; cd /tmp && cat /etc/openwrt_release && tar xf /dev/vdb && chmod +x guest')
    check('sha256sum /etc/config/network /etc/config/dhcp /etc/config/firewall >net.sha')
    if args.external:
        check(f"echo '{binary_hash}  adshield' | sha256sum -c - && chmod +x adshield && ./adshield -version")
        check('/tmp/guest --disposable-only', 150)
        check('sha256sum -c net.sha && nslookup localhost 127.0.0.1')
        print('\nADSHIELD_EXTERNAL_BINARY_OK', args.arch, flush=True)
        return
    if old:
        check(f'sh manage.sh install ./{old.name} {sha(old)}')
        check('sleep 6; /etc/init.d/adshield status && sha256sum /etc/adshield/admin.json /etc/adshield/secret.key > upgrade.sha')
        check(f'sh manage.sh upgrade ./{pkg.name} {sha(pkg)}')
        check('sleep 5; sha256sum -c upgrade.sha && test -s "$(ls /tmp/adshield-backup.*|head -n1)"')
    else:
        check(f'sh manage.sh install ./{pkg.name} {sha(pkg)}')
    query = 'apk --no-network list --installed adshield' if pkg.suffix == '.apk' else 'opkg status adshield'
    check(query + ' | grep -F 0.1.0-r5')
    check('sleep 6; /etc/init.d/adshield enabled && /etc/init.d/adshield status && adshield -version')
    check('id adshield && grep -E "^(Uid|VmRSS|VmHWM)" /proc/$(pidof adshield)/status && sha256sum -c net.sha')
    check('wget -qO /tmp/landing http://127.0.0.1:8088/ && grep -qi html /tmp/landing')
    check('/tmp/guest -confirm-isolated', 150)
    check('sha256sum /etc/adshield/admin.json /etc/adshield/secret.key >state.sha')
    check('/etc/init.d/adshield restart && sleep 4 && /etc/init.d/adshield status && sha256sum -c state.sha')
    check('sh manage.sh remove')
    check('test ! -e /usr/sbin/adshield && test ! -e /etc/init.d/adshield && sha256sum -c net.sha && sha256sum -c state.sha && nslookup localhost 127.0.0.1')
    print('\nADSHIELD_VM_OK', args.version, args.arch, flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('version')
    parser.add_argument('arch', choices=['amd64', 'arm64'])
    parser.add_argument('release', type=Path)
    parser.add_argument('previous', type=Path, nargs='?')
    parser.add_argument('--external', action='store_true', help='test the companion ELF only')
    parser.add_argument('--fixtures', type=Path, help='directory with both approved offline rule snapshots')
    args = parser.parse_args()
    if not re.fullmatch(r'[0-9]+[.][0-9]+[.][0-9]+', args.version):
        parser.error('invalid version')
    if args.external and (args.previous or args.fixtures):
        parser.error('external tests do not use OpenWrt installation options')
    arm = args.arch == 'arm64'
    vm = Path(os.getenv('VM_IMAGES', HERE)).resolve()
    name = 'openwrt-' + args.version + '-' + ('armsr-armv8' if arm else 'x86-64') + '-generic'
    kernel = vm / (name + '-kernel.bin')
    image = vm / (name + '-ext4-rootfs.img.gz')
    for path in (kernel, image):
        verify(path, vm, HERE / 'VM-SHA256SUMS')
    pkg = package(args.release, args.version, args.arch, args.external)
    old = None
    if args.previous:
        old = package(args.previous, args.version, args.arch, False)
        if old.name == pkg.name:
            parser.error('previous package must have a different version')
        print('UPGRADE FROM', old.name, sha(old), flush=True)
    print('PACKAGE', pkg.name, sha(pkg), flush=True)
    print('QEMU TCG 384MiB 2 vCPU no NIC |', args.version, args.arch, flush=True)
    with tempfile.TemporaryDirectory(prefix='adshield-vm-') as temp:
        folder = Path(temp).resolve()
        if ',' in str(folder):
            raise ValueError('Avoid commas in TMPDIR')
        disk, payload, guest = folder/'disk', folder/'payload', folder/'guest'
        test = './checks/external' if args.external else './checks/guest'
        subprocess.run(['go', 'build', '-trimpath', '-o', guest, test], cwd=HERE.parent,
                       env=dict(os.environ, CGO_ENABLED='0', GOOS='linux', GOARCH=args.arch), check=True)
        with gzip.open(image) as src, disk.open('wb') as dst:
            shutil.copyfileobj(src, dst)
        binary_hash = None
        with tarfile.open(payload, 'w', format=tarfile.GNU_FORMAT) as tar:
            tar.add(guest, arcname='guest')
            if args.external:
                binary = folder/'adshield'
                with tarfile.open(pkg) as src:
                    binary.write_bytes(src.extractfile(pkg.name[:-7] + '/adshield').read())
                binary_hash = sha(binary)
                print('ELF', binary_hash, flush=True)
                tar.add(binary, arcname='adshield')
            else:
                manage = args.release/'openwrt/manage.sh'
                verify(manage, args.release, args.release/'SHA256SUMS')
                tar.add(manage, arcname='manage.sh')
                for path in filter(None, [old, pkg]):
                    tar.add(path, arcname=path.name)
                if args.fixtures:
                    for fixture in ('awa.txt', 'hgz.txt'):
                        path = args.fixtures/fixture
                        verify(path, args.fixtures, HERE/'RULE-SHA256SUMS')
                        tar.add(path, arcname=fixture)
        qemu = os.getenv('QEMU_ARM', 'qemu-system-aarch64') if arm else os.getenv('QEMU_X86', 'qemu-system-x86_64')
        cmd = [qemu, '-machine', 'virt,accel=tcg' if arm else 'pc,accel=tcg', '-cpu',
               'cortex-a72' if arm else 'max', '-m', '384', '-smp', '2', '-no-reboot',
               '-display', 'none', '-serial', 'stdio', '-monitor', 'none', '-nic', 'none',
               '-kernel', kernel.name, '-append', 'root=/dev/vda rootwait rw console=' + ('ttyAMA0' if arm else 'ttyS0'),
               '-drive', f'file={disk},if=virtio,format=raw',
               '-drive', f'file={payload},if=virtio,format=raw,readonly=on']
        proc = subprocess.Popen(cmd, cwd=vm, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        try:
            exercise(proc, args, pkg, old, binary_hash)
        finally:
            if proc.poll() is None:
                proc.terminate()
            try:
                proc.wait(timeout=4)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()


if __name__ == '__main__':
    main()
