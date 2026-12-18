#!/usr/bin/env python3
"""Run trusted OpenWrt x86_64 images in an isolated, disposable QEMU guest."""
import argparse
import gzip
import hashlib
from pathlib import Path
import os
import re
import selectors
import shutil
import subprocess
import tempfile
import time

def must(condition, message):
    if not condition:
        raise RuntimeError(message)

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--qemu', default='qemu-system-x86_64')
    p.add_argument('--kernel', required=True, type=Path)
    p.add_argument('--rootfs', required=True, type=Path, help='generic-ext4-rootfs.img.gz')
    p.add_argument('package', type=Path)
    args = p.parse_args()
    pkg = args.package
    must(pkg.suffix in ('.ipk','.apk'), 'Expected an IPK or APK archive')
    must(re.fullmatch(r'adshield[-a-zA-Z0-9_.]+',pkg.name), 'Unexpected package name')
    size = pkg.stat().st_size
    sha = hashlib.sha256(pkg.read_bytes()).hexdigest()
    print('Package',pkg.name,'SHA256',sha,flush=True)
    with tempfile.TemporaryDirectory(prefix='adshield-guest-') as d:
        root, data = Path(d)/'root.img', Path(d)/'pkg.img'
        with gzip.open(args.rootfs,'rb') as source, root.open('wb') as out:
            shutil.copyfileobj(source,out)
        with pkg.open('rb') as source, data.open('wb') as out:
            shutil.copyfileobj(source,out)
            out.write(bytes(-size % 512))
        proc = subprocess.Popen([args.qemu, '-machine', 'pc,accel=tcg', '-cpu','max','-m','384',
            '-smp','2','-no-reboot','-display','none','-serial','stdio','-monitor','none',
            '-nic','none','-kernel',str(args.kernel.resolve()),'-append',
            'root=/dev/vda rootwait rw console=ttyS0',
            '-drive',f'file={root},if=virtio,format=raw',
            '-drive',f'file={data},if=virtio,format=raw,readonly=on'],
            stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        with selectors.DefaultSelector() as sel:
            sel.register(proc.stdout, selectors.EVENT_READ)
            def send(s):
                for c in (s+'\r').encode():
                    proc.stdin.write(bytes([c]))
                    proc.stdin.flush()
                    time.sleep(.003)
            def expect(needle,timeout=65):
                start = time.monotonic()
                buf = b''
                while time.monotonic()-start < timeout:
                    if not sel.select(timeout=1): continue
                    chunk = os.read(proc.stdout.fileno(),8192)
                    if not chunk: break
                    buf += chunk
                    if re.search(needle, buf):
                        return buf.decode(errors='replace').replace('\r','')
                raise RuntimeError('Serial timeout or unexpected exit\n'+buf[-1000:].decode(errors='replace'))
            def check(script):
                send(script + "; echo TEST-$?-DONE")
                result = expect(b'TEST-[0-9]+-DONE',timeout=40)
                print(result.strip(),flush=True)
                must('TEST-0-DONE' in result, 'Guest check failed')
            try:
                expect(b'activate this console')
                send('')
                print(expect(b':~# ').strip(),flush=True)
                time.sleep(3)
                check('sleep 3; cat /etc/openwrt_release')
                check('sha256sum /etc/config/network /etc/config/dhcp /etc/config/firewall > /tmp/net.sha')
                check(f'head -c {size} /dev/vdb > /tmp/{pkg.name} && cd /tmp')
                check(f"echo '{sha}  {pkg.name}' | sha256sum -c -")
                command = 'opkg install' if pkg.suffix == '.ipk' else 'apk --no-network add --allow-untrusted'
                check(f'{command} ./{pkg.name}')
                check('sleep 4; /etc/init.d/adshield enabled && /etc/init.d/adshield status && adshield -version')
                check('grep ^adshield: /etc/passwd && ls -ld /etc/adshield && sha256sum -c /tmp/net.sha')
                check('wget -qO /tmp/landing http://127.0.0.1:8088/ && grep -qi html /tmp/landing')
                check('nslookup localhost 127.0.0.1:5354 > /tmp/reply && cat /tmp/reply && grep -q 127.0.0.1 /tmp/reply')
                check('sha256sum /etc/adshield/admin.json /etc/adshield/secret.key > /tmp/state.sha')
                check('/etc/init.d/adshield restart && sleep 3 && /etc/init.d/adshield status && sha256sum -c /tmp/state.sha')
                check('sh /usr/share/adshield/manage.sh remove')
                check('test ! -e /usr/sbin/adshield && test ! -e /etc/init.d/adshield && sha256sum -c /tmp/net.sha && sha256sum -c /tmp/state.sha')
                check('nslookup localhost 127.0.0.1')
                send('poweroff')
                must(proc.wait(timeout=25)==0, 'Unclean guest shutdown')
            finally:
                if proc.poll() is None:
                    proc.terminate()
                    try: proc.wait(timeout=5)
                    except subprocess.TimeoutExpired:
                        proc.kill()
                        proc.wait()
    print('Isolated OpenWrt install/restart/remove checks passed')

if __name__ == '__main__':
    main()
