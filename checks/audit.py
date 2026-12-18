#!/usr/bin/env python3
"""Correlate r3 VM logs with exact released packages. Emit raw samples as CSV."""
import argparse
import csv
import hashlib
from pathlib import Path
import re
import subprocess
import sys


def require(condition, text):
    if not condition:
        raise ValueError(text)


def match(log, pattern):
    m = re.search(pattern, log, re.M)
    require(m, f'Missing marker {pattern}')
    return m.groups()


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument('release', type=Path)
    cli.add_argument('reports', type=Path)
    a = cli.parse_args()
    script = Path(__file__).resolve().parents[1]/'packaging/release.py'
    subprocess.run([sys.executable, '-B', script, '--out', a.release, '--verify'],
                   stdout=sys.stderr, check=True)
    build = (a.reports/'build.log').read_text()
    for f in sorted((a.release/'openwrt').glob('*/*.?pk')):
        require(hashlib.sha256(f.read_bytes()).hexdigest() in build, f'Build hash missing for {f}')
        require(f'{f.parent.name}/{f.name}: offline install, bytes, mode, removal and state retention OK'
                in build, f'Offline test missing for {f}')

    def check_file(path, subdir):
        log = path.read_text(errors='replace')
        name, digest = match(log, r'^PACKAGE (adshield[-\w.]+) ([0-9a-f]{64})$')
        f = a.release/subdir/name
        require(hashlib.sha256(f.read_bytes()).hexdigest() == digest, f'VM package differs: {f}')
        for cfg in ('network', 'dhcp', 'firewall'):
            require(f'/etc/config/{cfg}: OK' in log, f'Configuration check missing: {path}')
        return log

    rows = []
    for version in ('22.03.7', '23.05.6', '24.10.5', '25.12.0'):
        recent = version in ('24.10.5','25.12.0')
        for arch in (['amd64', 'arm64'] if recent else ['amd64']):
            cpu = 'x86_64' if arch == 'amd64' else 'aarch64_generic'
            for kind in (['install', 'upgrade'] if recent else ['install']):
                path = a.reports/kind/f'{version}-{arch}.log'
                log = check_file(path, 'openwrt/'+cpu)
                require(log.strip().endswith(f'ADSHIELD_VM_OK {version} {arch}'), f'Incomplete test: {path}')
                for marker in ('ADSHIELD_GUEST_OK', 'PASS dnsmasq 53 + filter 5354',
                               'PASS authentication and CSRF', 'PASS DNS diagnostics',
                               'PASS offline pinned feed awa unique 977',
                               'PASS offline pinned feed hagezi unique 91493',
                               'PASS unified blacklist CN + international + overlap', 'sinkhole + automatic blacklist', 'unknown not auto-allowed',
                               'whitelist priority', 'live settings and policy rollback',
                               'PASS occupied DNS port rejected', '/etc/adshield/secret.key: OK',
                               '/etc/adshield/admin.json: OK'):
                    require(marker in log, f'{path}: missing {marker}')
                require(not re.search(r'^(FAIL |SKIP |RESULT-[1-9])', log, re.M), f'Test incomplete: {path}')
                if kind == 'upgrade':
                    require('UPGRADE FROM' in log and '0.1.0-r2' in log, f'Wrong previous: {path}')
                rss = [match(log, '^PROCESS ' + phase + r': (\d+) kB$')[0]
                       for phase in ['start VmRSS', 'loaded VmRSS', 'rollback VmHWM']]
                samples = [match(log, r'^SERIAL UDP A ' + re.escape(name) +
                                 r' n=100 p50_us=(\d+) p95_us=(\d+) ')
                           for name in ('exact.guest.test', 'child.exact.guest.test')]
                rows.append([kind, version, arch, *rss, *samples[0], *samples[1]])
    for arch in ('amd64', 'arm64'):
        log = check_file(a.reports/'external'/f'{arch}.log', 'ikuai')
        require(log.strip().endswith('ADSHIELD_EXTERNAL_BINARY_OK ' + arch), f'External {arch} incomplete')
        require(log.count('PASS authenticated and validated mode=external') == 2 and
                'PASS manual relaunch and rule persistence' in log, f'External {arch} restart')
    print('Verified six installations, four upgrades and both external binary logs.', file=sys.stderr)
    writer = csv.writer(sys.stdout, lineterminator='\n')
    writer.writerow(['test','openwrt','arch','start_rss_kib','loaded_rss_kib','rollback_hwm_kib',
                     'block_p50_us','block_p95_us','forward_p50_us','forward_p95_us'])
    writer.writerows(rows)


if __name__ == '__main__':
    main()
