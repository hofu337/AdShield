"""Compare known test names on an isolated DNS listener with a clean upstream."""
import argparse
import ipaddress
import re
import subprocess
import sys
import time


def query(server, port, name, kind, tcp):
    args = ['dig', '@'+str(server), '-p', str(port), name+'.', kind,
            '+tries=1', '+time=2', '+noall', '+comments', '+answer', '+nosearch',
            '+tcp' if tcp else '+notcp', '+ignore']
    start = time.monotonic()
    out = subprocess.run(args, capture_output=True, text=True, timeout=5, check=True)
    match = re.search(r'status: (\w+)', out.stdout)
    if not match or re.search(r'flags: [^;]*\btc\b', out.stdout):
        raise ValueError('missing status or truncated reply')
    records = [line.split() for line in out.stdout.splitlines() if line and not line.startswith(';')]
    addresses = {ipaddress.ip_address(row[4]) for row in records if len(row)>=5 and row[3]==kind}
    return match[1], addresses, round((time.monotonic()-start)*1000, 2)


def check(baseline, actual, action):
    status, ips, _ = baseline
    if status != 'NOERROR' or not ips or any(ip.is_unspecified for ip in ips):
        return 'INCONCLUSIVE'
    code, got, _ = actual
    if action == 'allow':
        ok = code == 'NOERROR' and got == ips
    elif action == 'nxdomain':
        ok = code == 'NXDOMAIN' and not got
    elif action == 'nodata':
        ok = code == 'NOERROR' and not got
    else:
        ok = code == 'NOERROR' and bool(got) and all(ip.is_unspecified for ip in got)
    return 'PASS' if ok else 'FAIL'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ['reference', 'target']:
        parser.add_argument('--'+key, type=ipaddress.ip_address, required=True)
        parser.add_argument('--'+key+'-port', type=int, default=53)
    parser.add_argument('--zone', required=True)
    parser.add_argument('--block', choices=['nxdomain','nodata','zero'], required=True)
    args = parser.parse_args()
    if (args.reference,args.reference_port)==(args.target,args.target_port):
        parser.error('reference and target must differ')
    if not all(1 <= p <= 65535 for p in (args.reference_port,args.target_port)):
        parser.error('invalid port')
    zone = args.zone.rstrip('.').lower()
    if len(zone)>220 or '.' not in zone or not all(re.fullmatch(
            r'[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?', label) for label in zone.split('.')):
        parser.error('invalid test zone')
    failed = 0
    for prefix, action in [('exact',args.block),('child.exact','allow'),('tree',args.block),
                           ('child.tree',args.block),('safe.tree','allow'),('both','allow'),
                           ('other','allow')]:
        name = prefix+'.'+zone
        for kind in ('A','AAAA'):
            for tcp in (False, True):
                print(name,kind,'TCP' if tcp else 'UDP',action,end=' ')
                try:
                    ref = query(args.reference,args.reference_port,name,kind,tcp)
                    got = query(args.target,args.target_port,name,kind,tcp)
                    result = check(ref,got,action)
                    print(result,got[0],got[2],'ms')
                    failed += result != 'PASS'
                except (OSError,ValueError,subprocess.SubprocessError) as exc:
                    print('ERROR',type(exc).__name__)
                    failed += 1
    print('non-passing:',failed,'/ 28')
    return int(bool(failed))


if __name__ == '__main__':
    sys.exit(main())
