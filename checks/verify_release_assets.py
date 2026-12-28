#!/usr/bin/env python3
"""匿名下载 AdShield Release 的全部附件，核对公开 API 和本地 SHA256SUMS。"""

import argparse
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timezone
import hashlib
from http.client import HTTPException
import json
from pathlib import Path
import re
import sys
import time
from urllib.error import HTTPError
from urllib.parse import urlsplit
from urllib.request import HTTPRedirectHandler, Request, build_opener


REPO = "hofu337/AdShield"
BASE = "https://github.com/" + REPO + "/releases"
SUMS = "SHA256SUMS"
HOSTS = {"github.com", "api.github.com", "release-assets.githubusercontent.com",
         "objects.githubusercontent.com", "github-releases.githubusercontent.com"}


class GitHubRedirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        if urlsplit(newurl).netloc not in HOSTS or urlsplit(newurl).scheme != "https":
            raise ValueError("拒绝非 GitHub HTTPS 重定向")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def fetch(url, size=None):
    """Return API JSON bytes or the digest of a streamed file. Never log signed URLs."""
    req = Request(url, headers={"User-Agent": "AdShield-release-check"})
    for attempt in range(3):
        try:
            with build_opener(GitHubRedirect()).open(req, timeout=90) as response:
                if response.status != 200:
                    raise ValueError(f"非完整响应 HTTP {response.status}")
                if size is None:
                    return response.read(4 * 1024 * 1024)
                received = 0
                digest = hashlib.sha256()
                for block in iter(lambda: response.read(256 * 1024), b""):
                    received += len(block)
                    if received > size:
                        raise ValueError("下载内容超过声明大小")
                    digest.update(block)
                if received == size:
                    return digest.hexdigest()
                error = "下载内容不完整"
        except HTTPError as exc:
            error = f"HTTP {exc.code}"
            if exc.code != 429 and exc.code < 500:
                break
        except (HTTPException, OSError) as exc:
            error = type(exc).__name__
        if attempt < 2:
            time.sleep(2 ** attempt)
    raise ValueError(f"下载失败，{urlsplit(url).path.rsplit('/', 1)[-1]}，{error}")


def read_manifest(path):
    data = path.read_bytes()
    hashes = {SUMS: hashlib.sha256(data).hexdigest()}
    for line in data.decode("ascii").splitlines():
        match = re.fullmatch(r"([0-9a-f]{64}) [ *]([A-Za-z0-9][A-Za-z0-9._+-]*)", line)
        if not match or match[2] in hashes:
            raise ValueError("本地清单包含无效或重复的文件名")
        hashes[match[2]] = match[1]
    if len(hashes) < 2:
        raise ValueError("本地清单为空")
    return hashes


def verify(tag, path):
    if not re.fullmatch(r"(?:v[0-9]+\.[0-9]+\.[0-9]+-r[0-9]+|[0-9]+\.[0-9]+\.[0-9]+)", tag):
        raise ValueError("版本标签格式错误")
    hashes = read_manifest(path)
    release = json.loads(fetch(f"https://api.github.com/repos/{REPO}/releases/tags/{tag}"))
    page = f"{BASE}/tag/{tag}"
    if release["draft"] or release["tag_name"] != tag or release["html_url"] != page:
        raise ValueError("公开发布版本不匹配")
    assets = release["assets"]
    if len(assets) != len(hashes) or {a["name"] for a in assets} != set(hashes):
        raise ValueError("附件集合与清单不一致")

    def check(asset):
        name = asset["name"]
        url = f"{BASE}/download/{tag}/{name}"
        size = asset["size"]
        if (asset["state"] != "uploaded" or asset["browser_download_url"] != url
                or size <= 0 or asset.get("digest") != "sha256:" + hashes[name]):
            raise ValueError(f"GitHub 附件元数据不匹配，{name}")
        actual = fetch(url, size)
        if actual != hashes[name]:
            raise ValueError(f"SHA-256 不匹配，{name}")
        print(f"校验通过  {name}  {size} B", flush=True)
        return {"name": name, "url": url, "bytes": size, "sha256": actual}

    # A byte-identical SHA256SUMS binds all other downloads to the repository copy.
    results = [check(next(a for a in assets if a["name"] == SUMS))]
    with ThreadPoolExecutor(max_workers=3) as pool:
        results.extend(pool.map(check, (a for a in assets if a["name"] != SUMS)))
    return {"release": page, "release_id": release["id"], "tag": tag,
            "prerelease": release["prerelease"], "verified_utc": datetime.now(timezone.utc).isoformat(),
            "asset_count": len(results), "total_bytes": sum(x["bytes"] for x in results),
            "assets": sorted(results, key=lambda row: row["name"])}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", default="0.2.0")
    parser.add_argument("--manifest", type=Path, default=Path(__file__).resolve().parents[1] / SUMS)
    parser.add_argument("--report", type=Path, help="全部通过后写入 JSON 报告")
    args = parser.parse_args()
    result = verify(args.tag, args.manifest)
    if args.report:
        args.report.write_text(json.dumps(result, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"{args.tag} 全部 {result['asset_count']} 个附件校验通过，共 {result['total_bytes']} 字节")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError) as error:
        sys.exit(f"发布验证失败，{error}")
