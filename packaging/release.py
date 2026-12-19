#!/usr/bin/env python3
"""Release packager for the pinned OpenWrt SDK matrix and external DNS systems."""
import argparse
from pathlib import Path
import subprocess
import sys
import tempfile
import build

HERE = Path(__file__).resolve().parent
SDK = HERE / 'sdk'


def inventory(folder):
    items = set()
    for arch in build.TARGETS:
        for file in (f'adshield_{build.VER}_{arch}.ipk', f'adshield-{build.VER}.apk'):
            items.add(folder / 'openwrt' / arch / file)
    for arch in build.EXTERNAL:
        items.add(folder / 'ikuai' / f'adshield-ikuai-external-{build.VER}-{arch}.tar.gz')
    items.add(folder / 'openwrt' / 'manage.sh')
    found = set(build.tree_files(folder)) - {folder / 'SHA256SUMS'}
    build.require(found == items, f'Missing or unexpected files: {items ^ found}')
    build.require(all(f.is_file() and not f.is_symlink() and f.stat().st_size for f in items),
                  'Invalid payload')
    return build.manifest(folder, items)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--sdk-root', type=Path, help='Extracted SDKs, directory names from targets.tsv')
    p.add_argument('--out', type=Path, required=True)
    modes = p.add_mutually_exclusive_group()
    modes.add_argument('--seal', action='store_true', help='Hash a complete release already built')
    modes.add_argument('--verify', action='store_true', help='Verify an existing release')
    a = p.parse_args()
    dest = a.out.resolve()
    checksums = dest / 'SHA256SUMS'
    if a.verify:
        build.require(inventory(dest) == checksums.read_text(), 'Release checksum mismatch')
        print('Verified all 18 OpenWrt packages, 2 external packages and manage.sh')
        return
    if not a.seal:
        if a.sdk_root is None:
            p.error('Provide --sdk-root')
        if dest.exists() and any(dest.iterdir()):
            p.error('Select an empty output directory')
        sdks = {'ipk': [], 'apk': []}
        for line in (SDK / 'targets.tsv').read_text().splitlines():
            name, version, board, arch, fn = line.split('\t')
            path = a.sdk_root.resolve() / name
            build.require((path / 'Config-build.in').exists(), f'Extract {fn} to {path}')
            sdks['apk' if version.startswith('25.') else 'ipk'].append(path)
        dest.mkdir(parents=True, exist_ok=True)
        with tempfile.TemporaryDirectory(prefix='adshield-release-') as td:
            for cpu in sorted(set(build.TARGETS.values())):
                build.build_go(cpu, Path(td) / ('linux-' + cpu) / 'adshield')
            common = ['--binaries', td, '--out', dest]
            subprocess.run([sys.executable, '-B', HERE/'build.py', *common, '--formats', 'external'], check=True)
            subprocess.run([sys.executable, '-B', SDK/'build_sdk.py', *common,
                            '--ipk-sdk', *sdks['ipk'], '--apk-sdk', *sdks['apk'], '--test-install'], check=True)
            build.write(dest/'openwrt/manage.sh', (HERE/'openwrt/manage.sh').read_bytes(), 0o755)
    build.write(checksums, inventory(dest))
    print('Created', checksums)


if __name__ == '__main__':
    main()
