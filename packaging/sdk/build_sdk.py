#!/usr/bin/env python3
"""Run an OpenWrt SDK's real package-pack.mk with native host tools."""
import argparse
import io
import os
from pathlib import Path
import re
import shutil
import subprocess
import struct
import sys
import tarfile
import tempfile

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
import build


def sdk_arch(sdk, kind):
    # Read the immutable target defaults shipped in the official SDK.
    config = (sdk / 'Config-build.in').read_text()
    is_apk = bool(re.search(r'^config USE_APK\s+bool\s+default y', config, re.M))
    build.require(is_apk == (kind == 'apk'), 'SDK package format mismatch')
    def setting(key):
        match = re.search(r'^config ' + key + r'\s+string\s+default "([^"]+)"', config, re.M)
        build.require(match, 'Missing SDK setting ' + key)
        return match[1]
    arch = setting('TARGET_ARCH_PACKAGES')
    board = setting('TARGET_BOARD') + '/' + setting('TARGET_SUBTARGET')
    build.require(arch in build.TARGETS, 'Unsupported SDK target ' + arch)
    print('SDK', sdk.name, board, arch, 'package-pack.mk SHA256',
          build.digest(sdk / 'include/package-pack.mk'), flush=True)
    return arch


def check_static(binary):
    # The SDK's gen-dependencies.sh expects Linux target readelf. Check the
    # actual program headers here so a dynamic binary cannot silently pass.
    with binary.open('rb') as stream:
        header = stream.read(64)
        endian = '<' if header[5] == 1 else '>'
        is64 = header[4] == 2
        pos, = struct.unpack_from(endian + ('Q' if is64 else 'I'), header, 32 if is64 else 28)
        size, count = struct.unpack_from(endian+'HH', header, 54 if is64 else 42)
        build.require(0 < count <= 256 and size >= 32, 'Invalid ELF program headers')
        for idx in range(count):
            stream.seek(pos + idx * size)
            tag, = struct.unpack(endian+'I', stream.read(4))
            build.require(tag not in (2, 3), 'Dynamic dependencies require a full SDK build')


def payload(arch, tree, binaries):
    cpu = build.TARGETS[arch]
    if binaries:
        binary = binaries.resolve() / ('linux-' + cpu) / 'adshield'
    else:
        binary = tree.parent / 'adshield'
        build.build_go(cpu, binary)
    build.check_go(binary, cpu)
    check_static(binary)
    build.openwrt_tree(tree, binary)


def verify_ipk(pkg, arch):
    with tarfile.open(pkg, 'r:gz') as outer:
        for name in ['data', 'control']:
            with tarfile.open(fileobj=io.BytesIO(outer.extractfile('./'+name+'.tar.gz').read()),
                              mode='r:gz') as inside:
                build.require(all(f.uid == f.gid == 0 for f in inside), 'IPK owners')
                if name != 'control':
                    continue
                control = inside.extractfile('./control').read().decode().splitlines()
                build.require(('Architecture: '+arch) in control, 'IPK architecture')
                build.require(('Version: '+build.VER) in control, 'IPK version')
                build.require(inside.extractfile('./postinst-pkg').read().strip() ==
                              (HERE.parent/'openwrt/postinst').read_bytes().strip(), 'postinst')
                build.require('./prerm-pkg' not in inside.getnames() and
                              b'default_prerm' in inside.extractfile('./prerm').read(), 'prerm')


def verify_apk(pkg, arch):
    build.run('apk', 'verify', '--allow-untrusted', pkg)
    dump = build.run('apk', 'adbdump', pkg)
    build.require(('version: '+build.VER) in [s.strip() for s in dump.splitlines()], 'APK version')
    build.require('arch: '+arch in dump and 'xattrs:' not in dump and
                  all(h+':' in dump for h in ['post-install', 'post-upgrade', 'pre-deinstall']),
                  'APK metadata')
    build.require(set(re.findall(r'^\s+(?:user|group):\s*(.+)$', dump, re.M)) == {'root'},
                  'Use fakeroot to generate root-owned APK entries')


def standalone(args, sdk, kind):
    arch = sdk_arch(sdk, kind)
    with tempfile.TemporaryDirectory(prefix='adshield-sdk-') as prefix:
        work = Path(prefix).resolve()
        for p in (work, HERE, sdk):
            build.require(re.fullmatch(r'[A-Za-z0-9_./@+:-]+', str(p)), 'Unsafe path for GNU make')
        tree = work / 'tree'
        payload(arch, tree, args.binaries)
        host = work / 'host/bin'
        host.mkdir(parents=True)
        (work / 'built').touch()
        (host / 'bash').symlink_to(shutil.which('bash'))
        if kind == 'apk':
            # Keep macOS Finder metadata and other local xattrs out of the router.
            build.require(shutil.which('apk'), 'apk-tools 3 required')
            build.write(host/'apk', '#!/bin/sh\n'
                        'if [ -n "$APK_SIGN_KEY" ]; then set -- "$@" --sign-key "$APK_SIGN_KEY"; fi\n'
                        'exec "$SDK_APK" "$@" --xattrs=no\n', 0o755)
        elif sys.platform == 'darwin':
            # The SDK's ipkg-build calls GNU date --date=@<epoch>, zcat and GNU tar.
            build.write(host/'date', '#!/bin/sh\nexec /bin/date -u -r "${1#--date=@}" "+%Y-%m-%d %H:%M:%S UTC"\n', 0o755)
            build.write(host/'zcat', '#!/bin/sh\nexec gzip -dc\n', 0o755)
        env = dict(os.environ, SDK_APK=shutil.which('apk') or '', LC_ALL='C', TZ='UTC', COPYFILE_DISABLE='1',
                   PATH=str(host)+os.pathsep+os.environ['PATH'],
                   TAR_OPTIONS='--owner=0 --group=0', SOURCE_DATE_EPOCH=str(build.EPOCH))
        subprocess.run(['make', '-s', '-f', HERE/'host.mk', 'package',
                        'SDK='+str(sdk), 'WORK='+str(work), 'HOOKS='+str(HERE.parent/'openwrt'),
                        'PKGARCH='+arch, 'VERSION='+build.VER, 'CONFIG_USE_APK='+('y' if kind=='apk' else '')],
                       check=True, env=env, cwd=work)
        pkg, = (work / 'pkgs').glob('adshield*.'+kind)
        if kind == 'apk':
            hooks = work/('build/apk-'+arch)/'adshield'
            for hook in ['post-install', 'post-upgrade']:
                body = (hooks/hook).read_text()
                build.require(body.endswith((HERE.parent/'openwrt/postinst').read_text().split('\n',1)[1]), hook)
            build.require((hooks/'pre-deinstall').read_text().strip().endswith('default_prerm'),
                          'Redundant pre-deinstall hook')
            verify_apk(pkg, arch)
        else:
            verify_ipk(pkg, arch)
        if args.test_install:
            build.install_test(work, tree, arch, pkg)
        out = args.out/'openwrt'/arch/pkg.name
        build.write(out, pkg.read_bytes())
        print(build.digest(out), out, flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--ipk-sdk', type=Path, nargs='+', default=[])
    parser.add_argument('--apk-sdk', type=Path, nargs='+', default=[])
    parser.add_argument('--binaries', type=Path)
    parser.add_argument('--out', type=Path, default=build.ROOT/'dist')
    parser.add_argument('--test-install', action='store_true')
    parser.add_argument('--stage', nargs=2, metavar=('ARCH', 'TREE'), help='For a full Linux SDK build')
    args = parser.parse_args()
    if args.stage:
        payload(args.stage[0], Path(args.stage[1]), args.binaries)
        return
    if not args.ipk_sdk and not args.apk_sdk:
        parser.error('Provide at least one extracted SDK')
    for kind, sdks in [('ipk',args.ipk_sdk), ('apk',args.apk_sdk)]:
        for sdk in sdks:
            standalone(args, sdk.resolve(), kind)


if __name__ == '__main__':
    main()
