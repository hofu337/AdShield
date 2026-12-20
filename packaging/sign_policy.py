"""Sign public data-only policy revisions without storing any private key in Git."""
import argparse
import base64
import json
from pathlib import Path
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("channel", choices=("ai", "recognition"))
parser.add_argument("key", type=Path)
args = parser.parse_args()
root = Path(__file__).resolve().parents[1]
key = args.key.resolve()
if root == key or root in key.parents or key.stat().st_mode & 0o077:
    parser.error("Supply an owner-only key outside the source tree")
path = root / "policies" / (args.channel + ".json")
payload = json.loads(path.read_text())["payload"]
if payload["channel"] != args.channel:
    parser.error("Channel mismatch")
raw = json.dumps(payload, separators=(",", ":"), sort_keys=True)
signature = subprocess.check_output(["openssl", "dgst", "-sha256", "-sign", key], input=raw.encode())
path.write_text('{"payload":' + raw + ',"signature":"' + base64.b64encode(signature).decode() + '"}\n')
