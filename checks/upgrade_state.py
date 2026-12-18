#!/usr/bin/env python3
"""Check that two host builds can share a disposable legacy state directory."""
import argparse
from contextlib import contextmanager
import http.cookiejar
import json
from pathlib import Path
import secrets
import socket
import subprocess
import tempfile
import time
import urllib.request


def port():
    with socket.socket() as s:
        s.bind(('127.0.0.1',0))
        return s.getsockname()[1]


@contextmanager
def instance(binary, folder, ports, password):
    web, dns, upstream = (f'127.0.0.1:{p}' for p in ports)
    client = urllib.request.build_opener(urllib.request.ProxyHandler({}),
                                        urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
    proc = subprocess.Popen([str(binary.resolve()), '-web', web, '-data', folder,
                             '-dns', dns, '-upstream', upstream])
    csrf = ''
    def api(operation, **data):
        req = urllib.request.Request('http://'+web+'/api/'+operation, data=json.dumps(data).encode(),
                                     headers={'Content-Type':'application/json','X-CSRF':csrf})
        with client.open(req, timeout=8) as response:
            return json.load(response)
    try:
        for _ in range(100):
            if proc.poll() is not None:
                raise RuntimeError('startup failed')
            try:
                with client.open('http://'+web+'/',timeout=1):
                    break
            except OSError:
                time.sleep(.05)
        csrf = api('login', username='root', password=password)['csrf']
        yield api
    finally:
        proc.terminate()
        if proc.wait(timeout=10):
            raise RuntimeError('unclean shutdown')


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('previous', type=Path)
    parser.add_argument('candidate', type=Path)
    args=parser.parse_args()
    ports=set()
    while len(ports)<3:
        ports.add(port())
    ports=tuple(ports)
    password=secrets.token_hex(16)
    with tempfile.TemporaryDirectory() as folder:
        with instance(args.previous,folder,ports,'password') as api:
            for row in api('subscriptions')['items']:
                api('subscription',action='save',id=row['id'],name=row['name'],url=row['url'],enabled=False)
            api('rule',kind='black',action='add',domains=['tree.example.org'],subdomains=True)
            api('rule',kind='white',action='add',domains=['safe.tree.example.org'])
            api('observe',action='auto',auto=False)
            old=api('backup')
            api('password',current='password',password=password,confirm=password)
        files=[Path(folder)/f for f in ('admin.json','secret.key','dns/policy.json')]
        previous=[p.read_bytes() for p in files]
        with instance(args.candidate,folder,ports,password) as api:
            if old!=api('backup') or previous!=[p.read_bytes() for p in files]:
                raise ValueError('state changed during upgrade')
            print('PASS previous password, admin settings, private key, subscriptions, observation, exact whitelist and subtree blacklist')
            api('rule',kind='black',action='add',domains=['extra.example.org'])
            api('restore',backup=old,confirm=True)
            if old!=api('backup'):
                raise ValueError('restore mismatch')
            print('PASS restore previous release JSON after editing rules')


if __name__ == '__main__':
    main()
