#!/usr/bin/env python3
"""Build static Go binaries, pack native router archives and check offline installs."""
import argparse
import concurrent.futures as futures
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

SRC = Path(__file__).resolve().parent
ROOT = SRC.parent
VER = '0.1.0-r8'
EPOCH = int(os.environ.get('SOURCE_DATE_EPOCH', '1797379200'))
# OpenWrt arch string -> GOARCH. Never set "all" for machine code.
TARGETS = {
    'x86_64': 'amd64',
    'aarch64_generic': 'arm64',
    'aarch64_cortex-a53': 'arm64',
    'aarch64_cortex-a72': 'arm64',
    'aarch64_cortex-a76': 'arm64',
    'arm_cortex-a7_neon-vfpv4': 'arm',
    'arm_cortex-a15_neon-vfpv4': 'arm',
    'mipsel_24kc': 'mipsle',
    'mips_24kc': 'mips',
}
EXTERNAL = {'x86_64': 'amd64', 'aarch64': 'arm64'}
ELF = {'arm64': (2, 1, 183), 'amd64': (2, 1, 62), 'arm': (1, 1, 40),
       'mips': (1, 2, 8), 'mipsle': (1, 1, 8)}


def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def run(*args, **kwargs):
    return subprocess.run(list(args), check=True, cwd=ROOT, stdout=subprocess.PIPE,
                          text=True, **kwargs).stdout


def build_go(arch, out):
    env = dict(os.environ, GOOS='linux', GOARCH=arch, GOARM='7', GOMIPS='softfloat',
               GOAMD64='v1', GOARM64='v8.0', CGO_ENABLED='0')
    out.parent.mkdir(parents=True, exist_ok=True)
    run('go', 'build', '-trimpath', '-buildvcs=false', '-ldflags=-s -w -buildid=',
        '-o', out, '.', env=env)


def check_go(path, arch):
    with path.open('rb') as handle:
        h = handle.read(64)
    require(h[:4] == b'\x7fELF' and len(h) == 64, f'Expected ELF binary: {path}')
    require((h[4], h[5], int.from_bytes(h[18:20], 'little' if h[5]==1 else 'big'))
            == ELF[arch], f'Wrong ELF architecture: {path}')
    info = run('go', 'version', '-m', path)
    for expected in ['CGO_ENABLED=0', 'GOOS=linux', 'GOARCH='+arch]:
        require(expected in info, f'{path}: missing {expected}')
    if arch.startswith('mips'):
        require('GOMIPS=softfloat' in info, 'MIPS requires softfloat build')
    if arch == 'arm':
        require('GOARM=7' in info, 'Expected ARMv7')
    print(f'ELF checked: {arch} {digest(path)}', flush=True)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def manifest(base, files):
    return ''.join(f'{digest(p)}  {p.relative_to(base).as_posix()}\n' for p in sorted(files))


def tree_files(path):
    return sorted(p for p in path.rglob('*') if p.is_file())


def write(path, data, mode=0o644):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(data if isinstance(data, bytes) else data.encode('utf8'))
    path.chmod(mode)


def notices(target):
    for src in tree_files(ROOT/'licenses'):
        require(not src.is_symlink(), f'Linked license not allowed: {src}')
        write(target/src.relative_to(ROOT/'licenses'), src.read_bytes())
    if (ROOT/'LICENSE').is_file():
        write(target/'AdShield-LICENSE', (ROOT/'LICENSE').read_bytes())
    require(bool(tree_files(target)), 'No license files found')


def tar(root, prefix='.'):
    raw = io.BytesIO()
    def fix(meta):
        meta.uid = meta.gid = 0
        meta.uname = meta.gname = 'root'
        meta.mtime = EPOCH
        if meta.isdir():
            meta.mode = 0o755
        return meta
    with gzip.GzipFile(fileobj=raw, mode='wb', mtime=0, compresslevel=6) as gz:
        with tarfile.open(fileobj=gz, mode='w', format=tarfile.GNU_FORMAT) as archive:
            for p in sorted(root.iterdir()):
                archive.add(str(p), arcname=prefix+'/'+p.name, filter=fix)
    return raw.getvalue()


def openwrt_tree(root, binary):
    write(root/'usr/sbin/adshield', binary.read_bytes(), 0o755)
    write(root/'etc/init.d/adshield', (SRC/'openwrt/adshield.init').read_bytes(), 0o755)
    write(root/'usr/share/adshield/manage.sh', (SRC/'openwrt/manage.sh').read_bytes(), 0o755)
    write(root/'usr/share/adshield/lan.sh', (SRC/'openwrt/lan.sh').read_bytes(), 0o755)
    notices(root/'usr/share/adshield/licenses')
    # Root ACL and parent directories must not be private on the target.
    for p in [*root.rglob('*'), root]:
        if p.is_dir():
            p.chmod(0o755)
        os.utime(p, (EPOCH, EPOCH))


def make_ipk(t, tree, arch, out):
    control, outer = t/'control', t/'outer'
    content = f'''Package: adshield
Version: {VER}
Architecture: {arch}
Maintainer: AdShield contributors
Section: net
Priority: optional
License: MIT
Installed-Size: {sum(p.stat().st_size for p in tree_files(tree))}
Description: AdShield DNS policy service with a local web console
'''
    write(control/'control', content)
    for name in ['postinst', 'prerm']:
        write(control/name, (SRC/'openwrt'/name).read_bytes(), 0o755)
    write(outer/'debian-binary', '2.0\n')
    write(outer/'control.tar.gz', tar(control))
    write(outer/'data.tar.gz', tar(tree))
    # opkg-lede uses gzip+tar as the outer envelope.
    write(out, tar(outer))
    with tarfile.open(out, 'r:gz') as archive:
        require(archive.extractfile('./debian-binary').read() == b'2.0\n', 'IPK header')
        for name, root in [('control.tar.gz', control), ('data.tar.gz', tree)]:
            with tarfile.open(fileobj=archive.extractfile('./'+name), mode='r:gz') as x:
                for p in tree_files(root):
                    f = x.getmember('./'+str(p.relative_to(root)))
                    require(f.uid == f.gid == 0 and x.extractfile(f).read() == p.read_bytes(),
                            f'Invalid IPK entry {p}')


def make_apk(t, tree, arch, out):
    args = ['apk', 'mkpkg', '--xattrs=no', '--files', tree, '--output', out]
    for field in ['name:adshield','version:'+VER,'arch:'+arch,'license:MIT',
                  'origin:adshield','maintainer:AdShield contributors',
                  'description:AdShield DNS policy service with a local web console']:
        args.extend(['--info', field])
    post = SRC/'openwrt/postinst'
    upgrade = t/'post-upgrade'
    write(upgrade, post.read_text().replace('#!/bin/sh', '#!/bin/sh\nexport PKG_UPGRADE=1'), 0o755)
    for hook, which in [('post-install', post), ('post-upgrade', upgrade),
                        ('pre-deinstall', SRC/'openwrt/prerm')]:
        args.extend(['--script', f'{hook}:{which}'])
    if os.environ.get('APK_SIGN_KEY'):
        args.extend(['--sign-key', os.environ['APK_SIGN_KEY']])
    run(*args)
    run('apk', 'verify', '--allow-untrusted', out)
    dump = run('apk', 'adbdump', out)
    require('arch: '+arch in dump and 'xattrs:' not in dump and 'post-install:' in dump
            and 'pre-deinstall:' in dump and 'post-upgrade:' in dump, 'Bad APK metadata')
    owners = re.findall(r'^\s+(?:user|group):\s*(.+)$', dump, re.M)
    require(owners and set(owners) == {'root'}, 'Build with fakeroot for root-owned APK files')


def install_test(t, tree, arch, out):
    root = t/'offline'
    root.mkdir()
    if out.suffix == '.apk':
        cmd = ['apk', '--root', root, '--arch', arch, '--no-network', '--allow-untrusted',
               '--no-scripts']
        if os.geteuid() != 0:
            cmd.append('--usermode')
        run(*cmd, '--initdb', 'add', out)
        remove = [x for x in cmd if x != "--usermode"] + ["del", "adshield"]
    else:
        for directory in ['var/lock', 'usr/lib/opkg/info', 'tmp', 'etc/opkg']:
            (root/directory).mkdir(parents=True, exist_ok=True)
        cfg = root/'etc/opkg.conf'
        write(cfg, f'dest root /\narch all 1\narch {arch} 100\n')
        cmd = [os.environ.get('OPKG', 'opkg'), '-f', cfg, '-o', root, '-t', root/'tmp']
        run(*cmd, 'install', out)
        remove = [*cmd, 'remove', 'adshield']
    for p in tree_files(tree):
        installed = root/p.relative_to(tree)
        require(installed.read_bytes() == p.read_bytes(), f'Mismatch: {installed}')
        require((installed.stat().st_mode & 0o111) == (p.stat().st_mode & 0o111),
                f'Executable bit mismatch: {p}')
    marker = root/'etc/adshield/preserve'
    write(marker, 'keep')
    run(*remove)
    require(marker.read_text() == 'keep', 'Removal modified app data')
    require(not any((root/p.relative_to(tree)).exists() for p in tree_files(tree)),
            'Incomplete removal')
    print(f'{arch}/{out.name}: offline install, bytes, mode, removal and state retention OK', flush=True)


def package(t, fmt, arch, binary, outdir, test_install):
    name = f'adshield_{VER}_{arch}.ipk' if fmt == 'ipk' else f'adshield-{VER}.apk'
    dest = outdir/'openwrt'/arch/name
    dest.parent.mkdir(parents=True, exist_ok=True)
    temp = t/(arch+'-'+fmt)
    tree = temp/'tree'
    openwrt_tree(tree, binary)
    if fmt == 'ipk':
        make_ipk(temp, tree, arch, dest)
    else:
        make_apk(temp, tree, arch, dest)
    if test_install:
        install_test(temp, tree, arch, dest)
    return dest


def external(t, machine, binary, outdir):
    prefix = f'adshield-ikuai-external-{VER}-{machine}'
    tree = t/prefix
    write(tree/'adshield', binary.read_bytes(), 0o755)
    write(tree/'MACHINE', machine+'\n')
    write(tree/'install.sh', (SRC/'ikuai/install.sh').read_bytes(), 0o755)
    write(tree/'adshield.service', (SRC/'ikuai/adshield.service').read_bytes())
    notices(tree/'licenses')
    write(tree/'FILES.sha256', manifest(tree, tree_files(tree)))
    dest = outdir/'ikuai'/(prefix+'.tar.gz')
    write(dest, tar(tree, prefix))
    with tarfile.open(dest, 'r:gz') as archive:
        for p in tree_files(tree):
            require(archive.extractfile(str(p.relative_to(t))).read() == p.read_bytes(),
                    f'Bad external package: {p}')
    print(f'{dest.name}: payload checked, no systemd installation', flush=True)
    return dest


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binaries', type=Path, help='Reuse linux-GOARCH/adshield in this directory')
    parser.add_argument('--out', type=Path, default=ROOT/'dist')
    parser.add_argument('--formats', nargs='+', choices=['apk','ipk','external'],
                        default=['apk','ipk','external'])
    parser.add_argument('--arches', nargs='+', choices=sorted(ELF), default=sorted(ELF))
    parser.add_argument('--test-install', action='store_true', help='Run offline package-manager tests')
    parser.add_argument('--jobs', type=int, default=3)
    args = parser.parse_args()
    out = args.out.resolve()
    out.mkdir(parents=True, exist_ok=True)
    for p in [*(SRC/'openwrt').glob('*'), SRC/'ikuai/install.sh']:
        if p.is_file():
            run('sh', '-n', p)
    with tempfile.TemporaryDirectory(prefix='adshield-') as temp:
        t = Path(temp)
        bins = {}
        for cpu in sorted(set(args.arches)):
            binary = (args.binaries or t).resolve()/('linux-'+cpu)/'adshield'
            if not args.binaries:
                build_go(cpu, binary)
            check_go(binary, cpu)
            bins[cpu] = binary
        files = []
        with futures.ThreadPoolExecutor(max_workers=args.jobs) as pool:
            tasks = []
            for fmt in set(args.formats):
                if fmt == 'external':
                    for machine, cpu in EXTERNAL.items():
                        if cpu in bins:
                            tasks.append(pool.submit(external, t, machine, bins[cpu], out))
                else:
                    for arch, cpu in TARGETS.items():
                        if cpu in bins:
                            tasks.append(pool.submit(package, t, fmt, arch, bins[cpu],
                                                     out, args.test_install))
            files.extend(job.result() for job in tasks)
        if {'ipk','apk'}.intersection(args.formats):
            p = out/'openwrt/manage.sh'
            write(p, (SRC/'openwrt/manage.sh').read_bytes(), 0o755)
            files.append(p)
        require(files, 'No requested packages apply to this CPU')
        write(out/'SHA256SUMS', manifest(out, files))
        print(f'Wrote {len(files)} files and SHA256SUMS in {out}', flush=True)


if __name__ == '__main__':
    main()
