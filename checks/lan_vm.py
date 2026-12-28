"""Two disposable OpenWrt guests, linked by a private socket pair only.

Run from the repo with VM_IMAGES pointing to the verified kernel and rootfs
directory. The router uses the actual IPK or signed APK. No host interface,
forwarded port, Internet access, production credentials or router is used.
"""
import gzip
import hashlib
import os
from pathlib import Path
import re
import select
import shutil
import socket
import subprocess
import sys
import tarfile
import tempfile
import time


ROOT = Path(__file__).resolve().parents[1]
IMAGES = Path(os.environ['VM_IMAGES']).resolve()


class Guest:
    def __init__(self, tmp, fd, ident, release, arm=False):
        target = 'armsr-armv8' if arm else 'x86-64'
        image = 'openwrt-' + release + '-' + target + '-generic'
        drive = tmp / (ident + '.img')
        with gzip.open(IMAGES / (image + '-ext4-rootfs.img.gz')) as src, drive.open('wb') as dst:
            shutil.copyfileobj(src, dst)
        args = [os.environ.get('QEMU_ARM', 'qemu-system-aarch64'), '-machine', 'virt,accel=tcg',
                '-cpu', 'cortex-a72'] if arm else [
            os.environ.get('QEMU_X86', 'qemu-system-x86_64'), '-machine', 'pc,accel=tcg', '-cpu', 'max']
        args += ['-m', '384', '-smp', '2', '-no-reboot', '-display', 'none', '-serial', 'stdio',
                 '-monitor', 'none', '-netdev', f'socket,id=lab,fd={fd.fileno()}',
                 '-device', 'virtio-net-pci,netdev=lab,mac=52:54:00:33:44:' + ident,
                 '-kernel', image + '-kernel.bin',
                 '-append', 'root=/dev/vda rootwait rw console=' + ('ttyAMA0' if arm else 'ttyS0'),
                 '-drive', f'file={drive},if=virtio,format=raw',
                 '-drive', f'file={tmp}/data,if=virtio,format=raw,readonly=on']
        self.proc = subprocess.Popen(args, cwd=IMAGES, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                     stderr=subprocess.STDOUT, pass_fds=(fd.fileno(),))

    def wait(self, regex):
        deadline = time.monotonic() + 160
        output = b''
        while time.monotonic() < deadline:
            if not select.select([self.proc.stdout], [], [], 1)[0]:
                continue
            raw = os.read(self.proc.stdout.fileno(), 16384)
            if not raw:
                raise RuntimeError('guest terminated')
            sys.stdout.buffer.write(raw.replace(b'\r', b''))
            sys.stdout.buffer.flush()
            output = (output + raw)[-65536:]
            match = re.search(regex, output)
            if match:
                return match
        raise TimeoutError(regex)

    def send(self, cmd):
        self.proc.stdin.write((cmd + '\r').encode())
        self.proc.stdin.flush()

    def boot(self):
        self.wait(b'activate this console')
        time.sleep(2)
        self.send('')
        self.wait(rb'root@[^#]*#')

    def run(self, cmd):
        self.send(cmd + '; echo FIN-$?-DONE')
        if self.wait(rb'FIN-(\d+)-DONE')[1] != b'0':
            raise RuntimeError(cmd)

    def close(self):
        self.proc.terminate()
        try:
            self.proc.wait(5)
        except subprocess.TimeoutExpired:
            self.proc.kill()
            self.proc.wait()


def core_link(router, client):
    client.run('/tmp/probe coreBefore')
    router.run('adshield -dns-check && adshield -dns-apply && adshield -dns-check && '
               'cmp /etc/config/dhcp /var/run/adshield-link/dhcp.before')
    client.run('/tmp/probe coreActive')
    router.run('cp /etc/adshield/block.txt saved && : >/etc/adshield/block.txt && '
               '/etc/init.d/adshield reload_rules && sleep 1 && logread | grep -F "保留上次规则"')
    client.run('/tmp/probe coreRetained')
    router.run('cat saved >/etc/adshield/block.txt && /etc/init.d/adshield reload_rules && '
               '/etc/init.d/adshield stats && sleep 1 && logread | grep -F "DNS {" && '
               'sh install.sh rollback && test ! -f /var/run/adshield-link/session && sha256sum -c config.sha')
    client.run('/tmp/probe coreRestored')
    if '--loss' in sys.argv:
        router.run('echo nameserver fd42:5::22 >/tmp/resolv.conf.d/resolv.conf.auto && sleep 3 && adshield -dns-apply')
        client.run('/tmp/probe coreIPv6')
        router.run('echo nameserver 192.168.1.22 >/tmp/resolv.conf.d/resolv.conf.auto && sleep 18 && '
                   'test ! -f /var/run/adshield-link/upstream && sha256sum -c config.sha')
    client.run('ip addr add 192.168.1.23/24 dev br-lan')
    router.run('/etc/init.d/adshield connect 192.168.1.22')
    client.run('/tmp/probe coreTrial')
    router.run('sh install.sh rollback && sleep 9 && ! nft list table ip adshield_trial 2>/dev/null && '
               'sh install.sh uninstall --core && test ! -e /usr/sbin/adshield && '
               'cmp saved /etc/adshield/block.txt && sha256sum -c config.sha')
    print('PASS local DNS core, direct source, rollback and removal')


def dns_link(router, client):
    # This second guest is both a LAN client and an isolated authoritative
    # test fixture. No query is sent to a public DNS server.
    client.run('ip -6 addr add fd42:5::22/64 dev br-lan && sleep 2 && '
               '/etc/init.d/dnsmasq stop && sleep 2 && ! pidof dnsmasq && '
               'dnsmasq -C /dev/null -R -h --bind-interfaces --listen-address=192.168.1.22,fd42:5::22 '
               '--address=/example.org/93.184.216.34 --address=/example.org/2606:2800:220:1::1 '
               '--address=/example.com/93.184.216.34 --address=/example.com/2606:2800:220:1::1 --local-ttl=30')
    router.run('ip -6 addr add fd42:5::1/64 dev br-lan && '
               'echo nameserver 192.168.1.22 >/tmp/resolv.conf.d/resolv.conf.auto && '
               '/etc/init.d/dnsmasq restart && sleep 6 && nslookup example.com 192.168.1.22')
    if '--core' in sys.argv:
        return core_link(router, client)
    client.run('/tmp/probe linkBefore')
    router.run("uci add_list dhcp.@dnsmasq[0].server=127.0.0.1#5453")
    client.run('/tmp/probe linkProxy')
    router.run('uci revert dhcp')
    client.run('/tmp/probe linkApply')
    router.run('cat /tmp/dnsmasq.*/90-adshield.conf && cmp /etc/config/dhcp /var/run/adshield-link/dhcp.before && sha256sum -c config.sha')
    client.run('/tmp/probe linkUndo')
    router.run('test ! -f /var/run/adshield-link/upstream && sha256sum -c config.sha')
    if '--loss' in sys.argv:
        router.run('echo nameserver fd42:5::22 >/tmp/resolv.conf.d/resolv.conf.auto && sleep 3')
        client.run('/tmp/probe linkApply')
        router.run('echo nameserver 192.168.1.22 >/tmp/resolv.conf.d/resolv.conf.auto && sleep 15')
        router.run('test ! -f /var/run/adshield-link/upstream && sha256sum -c config.sha && nslookup example.com 127.0.0.1')
        print('PASS upstream change triggered recovery')
    print('PASS isolated dnsmasq pair')


def exercise(tmp, package):
    digest = hashlib.sha256(package.read_bytes()).hexdigest()
    core = '--core' in sys.argv
    root = package.parents[2] if core else ROOT
    entry = str(package.relative_to(root)) if core else package.name
    if digest + '  ' + entry not in (root / 'SHA256SUMS').read_text().splitlines():
        raise ValueError('package checksum mismatch')
    if core and not re.fullmatch(r'adshield-core[-_][a-zA-Z0-9_.-]+', package.name):
        raise ValueError('expected a core package')
    apk = package.suffix == '.apk'
    arm = 'aarch64_generic' in package.name
    if not (arm or 'x86_64' in package.name) or package.suffix not in ('.ipk', '.apk'):
        raise ValueError('use the x86_64 or aarch64_generic IPK or APK')
    print('Testing', package.name, digest, flush=True)
    subprocess.run(['go', 'build', '-trimpath', '-o', tmp / 'probe', './checks/lanclient'],
                   cwd=ROOT, env=dict(os.environ, GOOS='linux', GOARCH='amd64', CGO_ENABLED='0'), check=True)
    with tarfile.open(tmp / 'data', 'w', format=tarfile.GNU_FORMAT) as tar:
        tar.add(tmp / 'probe', 'probe')
        tar.add(package, package.name if core else 'current' + package.suffix)
        if core:
            tar.add(ROOT / 'install.sh', 'install.sh')
        tar.add(ROOT / 'packaging/openwrt/adshield-r4.pem', 'keys/adshield-r4.pem')
    machines = []
    a, b = socket.socketpair()
    with a, b:
        try:
            router = Guest(tmp, a, '11', '25.12.0' if apk else '24.10.5', arm)
            machines.append(router)
            client = Guest(tmp, b, '22', '24.10.5')
            machines.append(client)
            router.boot()
            client.boot()
            client.run('sleep 24; cd /tmp && tar xf /dev/vdb && /etc/init.d/dnsmasq stop && sleep 3')
            def address(ip):
                client.run('ip -4 addr flush dev br-lan && ip addr add 192.168.1.' + ip +
                           '/24 dev br-lan && ip route add default via 192.168.1.1')
            address('22')
            router.run('cd /tmp && tar xf /dev/vdb && sha256sum /etc/config/network /etc/config/dhcp '
                       '/etc/config/firewall > config.sha')
            if core:
                opts = ' --core ./' + package.name + ' '
                router.run('! sh install.sh install' + opts + '0' * 64 + ' && test ! -e /usr/sbin/adshield')
                router.run('sh install.sh check' + opts + digest + ' && test ! -e /usr/sbin/adshield')
                router.run('sh install.sh install' + opts + digest + ' && ! sh install.sh uninstall && '
                           'test ! -e /etc/adshield/admin.json && ! netstat -lntu | grep :8088')
                return dns_link(router, client)
            router.run('apk --no-network --keys-dir /tmp/keys add ./current.apk' if apk else
                       'opkg install ./current.ipk')
            if '--dns-link' in sys.argv:
                return dns_link(router, client)
            router.run('echo "192.168.1.55 ads.lan" >> /etc/hosts; kill -HUP $(pidof dnsmasq); '
                       'sleep 6; nslookup ads.lan 127.0.0.1')
            client.run('/tmp/probe before')
            router.run('! /etc/init.d/adshield connect 192.168.1.1')
            router.run('! /etc/init.d/adshield connect 192.168.2.22')
            router.run('/etc/init.d/adshield connect 192.168.1.22 || { logread -e adshield; false; }')
            address('23')
            client.run('/tmp/probe excluded')
            address('22')
            client.run('/tmp/probe connected')
            if '--upstream-loss' in sys.argv[2:]:
                # Simulate a stopped upstream only on the first disposable guest.
                router.run('/etc/init.d/dnsmasq stop && sleep 14')
                router.run('! nft list table ip adshield_trial 2>/dev/null')
                router.run('/etc/init.d/dnsmasq start && sleep 15 && nft list table ip adshield_trial')
                print('PASS upstream loss and return', flush=True)
            router.run('nft list table ip adshield_trial && /etc/init.d/adshield disconnect')
            router.run('sleep 9; ! nft list table ip adshield_trial 2>/dev/null')
            client.run('/tmp/probe after')
            router.run('sha256sum -c config.sha')
            print('PASS isolated LAN pair')
        finally:
            for machine in machines:
                machine.close()


if __name__ == '__main__':
    with tempfile.TemporaryDirectory() as folder:
        exercise(Path(folder), Path(sys.argv[1]).resolve())
