#!/usr/bin/env python3
"""Generate the OpenWrt profile catalogue from local, verified profiles.json files."""
import argparse
from collections import defaultdict
import csv
import hashlib
import html
import json
from pathlib import Path
import re


HERE = Path(__file__).resolve().parent
TARGETS = HERE / "sdk" / "targets.tsv"
OUTPUT = HERE.parent / "docs" / "devices.md"


def load(directory):
    sources = {}
    rows = defaultdict(lambda: defaultdict(dict))
    with TARGETS.open(encoding="utf-8", newline="") as f:
        for sdk, version, target, arch, _ in csv.reader(f, delimiter="\t"):
            path = directory / (sdk + ".json")
            data = path.read_bytes()
            obj = json.loads(data)
            identity = obj["version_number"], obj["target"], obj["arch_packages"]
            if identity != (version, target, arch) or not obj["profiles"]:
                raise ValueError(f"{path}: inconsistent version, target, architecture or empty profiles")
            if (target, version) in sources:
                raise ValueError(f"{path}: duplicate target and version")
            sources[target, version] = (sdk, arch, len(obj["profiles"]), hashlib.sha256(data).hexdigest())
            for key, profile in obj["profiles"].items():
                if not re.fullmatch(r"[A-Za-z0-9_.+-]+", key) or not profile["titles"]:
                    raise ValueError(f"{path}: invalid or unnamed profile {key}")
                for title in profile["titles"]:
                    name = title.get("title") or " ".join(
                        title.get(field, "") for field in ("vendor", "model", "variant")
                    )
                    name = " ".join(name.split())
                    if not name:
                        raise ValueError(f"{path}: empty title for {key}")
                    rows[target][name, key][version] = arch
    return sources, rows


def render(directory):
    sources, rows = load(directory)
    versions = sorted({v for _, v in sources}, key=lambda v: tuple(map(int, v.split("."))))
    targets = sorted(rows)
    profiles = sum(len({key for name, key in group}) for group in rows.values())
    titles = sum(map(len, rows.values()))
    lines = [
        "# AdShield 路由器型号与 OpenWrt 构建目标", "",
        "**本表仅列出上游固件的构建目标，不能据此认定某台设备已通过真机测试。** "
        "请先看[兼容性与实测范围](compatibility.md)，再按[安装指南](install.md)检查本机环境。",
        "",
        f"清单覆盖 [SDK 目标表](../packaging/sdk/targets.tsv) 的 {len(targets)} 个板型，"
        f"读取 {len(sources)} 份 OpenWrt 官方目录。按板型和 Profile ID 合并不同版本后，"
        f"共 {profiles} 个固件配置、{titles} 条型号名称记录。"
        "别名、硬件修订、通用镜像和不同刷写布局分别列出，行数不能当作独立设备数。",
        "",
        "搜索设备型号或 Profile ID。版本列填写该版本收录此名称时的精确包架构，"
        "“—”表示该名称和 ID 组合未列入对应目录。型号更名也会产生单独一行。",
        "",
        "Kwrt、iStoreOS、SNAPSHOT 和其他定制固件可能使用不同的包管理器与架构。"
        "请以本机包数据库和安装器预检为准，避免仅凭型号选包。可用空间和内存也会限制安装。",
        "",
        "## 按板型查找", "",
        "| 板型 | " + " | ".join(f"{v} 目录配置数" for v in versions) + " | 型号名称记录 |",
        "|---|" + "---:|" * (len(versions) + 1),
    ]
    for target in targets:
        counts = []
        for ver in versions:
            _, _, count, _ = sources[target, ver]
            url = f"https://downloads.openwrt.org/releases/{ver}/targets/{target}/profiles.json"
            counts.append(f"[{count}]({url})")
        anchor = target.replace("/", "")
        lines.append(f"| [{target}](#{anchor}) | " + " | ".join(counts) + f" | {len(rows[target])} |")
    totals = [str(sum(sources[target, ver][2] for target in targets)) for ver in versions]
    lines.append("| 合计 | " + " | ".join(totals) + f" | {titles} |")
    lines += ["", "点击配置数打开对应版本的 OpenWrt 官方 `profiles.json`。"]
    for target in targets:
        lines += [
            "", f"## {target}", "",
            "| 厂商与型号 | Profile ID | " + " | ".join(versions) + " |",
            "|---|---|" + "---|" * len(versions),
        ]
        for name, key in sorted(rows[target], key=lambda pair: (pair[0].casefold(), pair)):
            by_version = rows[target][name, key]
            cells = [f"`{by_version[v]}`" if v in by_version else "—" for v in versions]
            label = re.sub(r"([|\[\]*_`\\])", r"\\\1", html.escape(name, quote=False))
            lines.append(f"| {label} | `{key}` | " + " | ".join(cells) + " |")
    lines += [
        "", "## 复核清单", "",
        "按上表链接下载各板型的 `profiles.json`，按下表保存到同一目录并核对摘要。"
        "在仓库根目录执行 `python3 -B packaging/devices.py 目录路径 --check`。"
        "去掉 `--check` 可重新生成本文。脚本只读取本地元数据。",
        "",
        "| 本地文件名 | SHA-256 |",
        "|---|---|",
    ]
    for target, ver in sorted(sources):
        sdk, _, _, digest = sources[target, ver]
        url = f"https://downloads.openwrt.org/releases/{ver}/targets/{target}/sha256sums"
        lines.append(f"| `{sdk}.json` | [`{digest}`]({url}) |")
    return "\n".join(lines) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("profiles", type=Path, help="Directory of <sdk_name>.json files")
    parser.add_argument("--check", action="store_true", help="Verify the committed catalogue without writing")
    args = parser.parse_args()
    data = render(args.profiles).encode("utf-8")
    if args.check:
        if OUTPUT.read_bytes() != data:
            parser.error("docs/devices.md is out of date")
    else:
        OUTPUT.write_bytes(data)
    print(hashlib.sha256(data).hexdigest(), "docs/devices.md")


if __name__ == "__main__":
    main()
