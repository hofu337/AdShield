#!/usr/bin/env python3
"""Cross-check named hardware targets against local OpenWrt profiles and package inventory."""
import argparse
from collections import Counter, defaultdict
import json
from pathlib import Path
import re

from devices import HERE, load

DOC = HERE.parent / 'docs' / 'targets.md'
README = HERE.parent / 'README.md'
BEGIN = '<!-- BEGIN packaging/targets.py -->'
END = '<!-- END packaging/targets.py -->'
DATA = HERE / 'targets.json'
SECTIONS = {'openwrt': '01. OpenWrt 开源路由器', 'x86': '02. x86_64 软路由', 'ikuai': '03. iKuai 爱快软路由'}
DOWNLOAD = 'https://github.com/hofu337/AdShield/releases'
INSTALL = """(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)"""
CURL = INSTALL.replace('wget -O', "curl -q -fL --proto '=https' --proto-redir '=https' -o")


def inventory(sources):
    files = {line.split()[1] for line in (HERE.parent / 'SHA256SUMS').read_text().splitlines()}
    versions = {m[1] for f in files if (m := re.fullmatch(r'adshield_([0-9.]+-r\d+)_.*\.ipk', f))}
    if len(versions) != 1:
        raise ValueError('missing or mixed package versions')
    version, = versions
    arches = sorted({item[1] for item in sources.values()})
    links = {}

    def link(filename, name):
        if filename not in files:
            raise ValueError(f'missing package in SHA256SUMS: {filename}')
        return f'[{name}]({DOWNLOAD}/download/v{version}/{filename})'

    for arch in arches:
        ipk = link(f'adshield_{version}_{arch}.ipk', 'IPK')
        apk = link(f'adshield-{arch}-{version}.apk', 'APK')
        links[arch] = f'{ipk} · {apk}'
    external = [link(f'adshield-ikuai-external-{version}-{arch}.tar.gz', arch) for arch in ('x86_64', 'aarch64')]
    return version, links, ' · '.join(external)


def render(directory):
    data = json.loads(DATA.read_text(encoding='utf-8'))
    sources, catalogue = load(directory)
    version, links, external = inventory(sources)
    profiles = defaultdict(dict)
    for board, group in catalogue.items():
        for (name, key), releases in group.items():
            profiles[key][board, name] = releases

    # Include new profiles only when the upstream name identifies one model.
    routers = data['openwrt']
    for key in data['additional_profiles']:
        (_, name), = profiles[key]
        brand, model = name.split(' ', 1)
        if brand == 'FriendlyARM':
            brand = 'FriendlyElec'
        routers.append([brand, model, '', '', key])

    models = {s: [] for s in SECTIONS}
    evidence = {}
    for state, label in [('verified', '真机通过'), ('incompatible', '不兼容')]:
        for name, url in data[state].items():
            if name in evidence or not url.startswith(('https://', 'compatibility.md#')):
                raise ValueError(f'conflicting state or missing evidence: {name}')
            evidence[name] = (label, url)

    seen = set()

    def add(section, name):
        identity = re.sub(r'[\s._-]', '', name.casefold())
        if not identity or identity in seen:
            raise ValueError(f'duplicate model: {name}')
        seen.add(identity)
        models[section].append(name)
        if name not in evidence:
            return '待验证'
        label, url = evidence[name]
        return f'[{label}]({url})'

    table = ['| 序号 | 品牌 | 型号 | CPU 或 SoC | iStoreOS 目录版本 | OpenWrt 目录版本与 Profile ID | OpenWrt 包架构 | 真机 |',
             '|---:|---|---|---|---|---|---|---|']
    keys = set()
    for n, (brand, name, store, cpu, *profile) in enumerate(routers, 1):
        state = add('openwrt', name)
        target, arch = '待核对', '待预检'
        if profile:
            key, = profile
            if key in keys or not profiles[key]:
                raise ValueError(f'unknown or repeated OpenWrt profile {key}')
            keys.add(key)
            (board,) = {board for board, name in profiles[key]}
            releases = {v: a for match in profiles[key].values() for v, a in match.items()}
            (arch,) = set(releases.values())
            if arch not in links:
                raise ValueError(f'missing architecture {arch}')
            target = f'{"、".join(sorted(releases))} [`{key}`](devices.md#{board.replace("/", "")})'
            arch = f'`{arch}`'
        if not store:
            store = '待核对' if not profile else '—'
        table.append(f'| {n:02} | {brand} | {name} | {cpu or arch} | {store} | {target} | {arch} | {state} |')

    other = {}
    for section in ('x86', 'ikuai'):
        other[section] = ['| 品牌与厂商资料 | 处理器或类型 | 完整型号 | 数量 | 真机 |', '|---|---|---|---:|---|']
        for brand, kind, url, names in data[section]:
            states = defaultdict(list)
            for name in names:
                states[add(section, name)].append(name)
            for state, items in states.items():
                other[section].append(f'| [{brand}]({url}) | {kind} | {"、".join(items)} | {len(items)} | {state} |')

    all_names = [name for names in models.values() for name in names]
    if set(evidence) - set(all_names):
        raise ValueError('test result for unknown model')
    totals = ['| 部署范围 | 目标型号 | 真机通过 | 待验证 | 已证实不兼容 |', '|---|---:|---:|---:|---:|']
    for section, names in [*models.items(), ('合计', all_names)]:
        counts = Counter(evidence.get(name, ('待验证',))[0] for name in names)
        title = f'[{SECTIONS[section]}](#{section})' if section in SECTIONS else section
        totals.append(f'| {title} | {len(names)} | {counts["真机通过"]} | {counts["待验证"]} | {counts["不兼容"]} |')

    note = '每个型号只计一次。固件版本、别名、通用镜像与虚拟机不另计。仅有编译或虚拟机记录的型号仍列为待验证。'
    source = ('[iStoreOS 安装索引](https://doc.istoreos.com/zh/guide/istoreos/install.html) · '
              '[iStoreOS 固件目录](https://site.istoreos.com/firmware/) · '
              '[OpenWrt 官方目录与全部名称](devices.md) · [测试记录](compatibility.md)')
    ssh = ['**安装 · wget**', '', '```sh', INSTALL, '```', '', '**安装 · curl**　与上面任选一条。', '', '```sh', CURL, '```']
    instructions = {
        'openwrt': [f'**OpenWrt SSH一键安装** · {len(routers)} 个目标。以 **root** 登录路由器，备份配置并保留管理通道。'
                    '无 LuCI 的精简固件在命令末尾的 `install` 后加 `--no-luci`。**爱快请用[独立旁路部署](#ikuai)**。',
                    '', *ssh, '',
                    'OpenWrt、Kwrt、iStoreOS、ImmortalWrt 和 FriendlyWrt 可先执行 [SSH 预检](install.md)。'
                    '安装器识别 21.02、22.03、23.05、24.10、25.12 及 SNAPSHOT，按本机软件包数据库与 libc 选择 opkg/IPK 或 apk/APK。',
                    '', f'{len(keys)} 个型号关联了 OpenWrt 官方构建目录。ARM、ARM64、MIPS 大小端的 IPK 和 APK 已通过离线安装与卸载测试。'
                    '虚拟机仅测试部分镜像和固件用户空间，详见[编译和测试记录](compatibility.md)。',
                    '', '[按架构下载 IPK 或 APK](targets.md#路由器安装包) · [逐机核对固件和包架构](targets.md#openwrt)'],
        'x86': [f'**x86_64 SSH一键安装** · {len(models["x86"])} 个目标。在运行兼容 OpenWrt 系固件的 x86_64 主机或虚拟机内以 **root** 执行。'
                '无 LuCI 时在 `install` 后加 `--no-luci`。爱快系统请跳至[独立旁路部署](#ikuai)。',
                '', *ssh, '',
                'x86_64 的 IPK 和 APK 已通过离线安装与卸载测试。OpenWrt 21.02.7、22.03.7、23.05.6、24.10.5、25.12.0、SNAPSHOT，'
                'Kwrt 25.12-SNAPSHOT 和 iStoreOS 25.12.6 '
                '有[虚拟机记录](compatibility.md)。实机网卡和存储驱动仍须单独核实。',
                '', f'[OpenWrt x86/64](devices.md#x8664) · x86_64 构建，按 opkg/IPK 或 apk/APK 选择 · {links["x86_64"]}'],
        'ikuai': [f'**iKuai 爱快独立部署** · {len(models["ikuai"])} 个旁路接入目标。爱快的固件版本、CPU 和 DNS 接入能力均待逐机核实。'
                  '爱快本机不安装软件包，不运行上面的 SSH 命令。',
                  '', f'在独立 Linux 主机或虚拟机上使用 systemd 和 tar.gz，按旁路主机架构选择 {external}。'
                  '两个架构均已构建。请查看[隔离运行记录](compatibility.md)确认测试范围。',
                  '', '按[旁路指南](ikuai.md)校验并解包后，在归档目录内执行以下命令。将示例地址换成旁路主机私网 IP 和独立上游 DNS。',
                  '', '```sh', 'sudo sh ./install.sh install 192.168.10.20 192.168.10.1', '```'],
    }
    package_table = ['| OpenWrt 包架构 | opkg 与 apk 下载 |', '|---|---|']
    package_table += [f'| `{arch}` | {value} |' for arch, value in links.items() if arch != 'x86_64']
    special = ('EasePi-ARS4 尚无精确来源。[电犀牛安装页](https://doc.istoreos.com/zh/guide/istoreos/install_r6xs.html)'
               '使用 R66S，保留电犀牛R66 待核对。EasePi-ARS2、ZX3000、GL-MT3000 的 iStoreOS 21.02 固件仍须逐机验证。')
    intro = [*totals, '', note, '', f'[v{version} 安装包](https://github.com/hofu337/AdShield/releases/tag/v{version}) · '
             '[SSH 预检、升级与卸载](install.md) · [编译与虚拟机测试范围](compatibility.md)']
    other['openwrt'] = [source, '',
        'iStoreOS 栏按官方目录选取一个可查版本，“—”表示未收录。OpenWrt 包架构只对应所列官方版本。'
        '装有定制固件时请执行 `check`，不要根据 SoC 名称猜测安装包。', '', special, '',
        'FriendlyARM 与 FriendlyElec 合并展示，H28K 的 LinkStar 别名不单列。莱因特T68M 也写作莱茵特 T68M。'
        'NanoPi-R4S 的官方记录为 4GB LPDDR4。树莓派只引用 64 位构建。'
        '[EasePi-ARS2 硬件资料](https://doc.istoreos.com/zh/guide/easepi-ars2/)。', '', *table]
    doc = ['# AdShield 设备目标与验证状态', '', *intro]
    readme = intro.copy()
    for section, title in SECTIONS.items():
        for out in (doc, readme):
            out.extend(['', f'<a name="{section}"></a>', '', '## ' + title, '', *instructions[section], ''])
        doc.extend(other[section])
        if section == 'openwrt':
            doc.extend(['', '### 路由器安装包', '', *package_table])
        readme.extend([f'<details><summary>查看全部 {len(models[section])} 个型号、资料来源与真机状态</summary>',
                       '', *other[section], '', '</details>'])
    doc.extend(['', '## 复核与更新', '',
                '参照[官方目录校验说明](devices.md#复核清单)准备本地 profiles.json。'
                '在仓库根目录运行 `python3 -B packaging/targets.py 目录路径 --check` 校验本文和首页安装专区。'
                '去掉 `--check` 重新生成，可以附加 `--sections /tmp/sections.md` 导出首页摘要。',
                '', '[目标数据](../packaging/targets.json)中 openwrt 每行依次为品牌、型号、iStoreOS 版本、CPU 和可选 Profile ID。'
                'additional_profiles 仅接受单一标题的官方配置。x86 和 ikuai 每行记录品牌、类型、官方链接、型号列表。'
                'verified 与 incompatible 按型号关联实机证据链接。缺少证据时保持待验证。'
                '发布链接取自 [SHA256SUMS](../SHA256SUMS)，清单只检查文件名，不替代下载和内容校验。'])
    return '\n'.join(doc) + '\n', re.sub(r'\(([a-z]+\.md)', r'(docs/\1', '\n'.join(readme)) + '\n'


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('profiles', type=Path)
    parser.add_argument('--check', action='store_true')
    parser.add_argument('--sections', type=Path, help='Optional Markdown excerpt for the project README')
    args = parser.parse_args()
    document, sections = render(args.profiles)
    readme = README.read_text(encoding='utf-8')
    if readme.count(BEGIN) != 1 or readme.count(END) != 1 or readme.index(BEGIN) > readme.index(END):
        parser.error('missing, duplicate or unordered README section markers')
    updated = readme.partition(BEGIN)[0] + BEGIN + '\n\n' + sections + '\n' + END + readme.partition(END)[2]
    outputs = [(DOC, document), (README, updated)]
    if args.sections:
        outputs.append((args.sections, sections))
    for path, content in outputs:
        if args.check:
            if path.read_bytes() != content.encode('utf-8'):
                parser.error(f'{path} is out of date')
        else:
            path.write_bytes(content.encode('utf-8'))
    print('\n'.join(document.splitlines()[2:8]))
