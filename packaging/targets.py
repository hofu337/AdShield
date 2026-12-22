#!/usr/bin/env python3
"""Generate the named device audit and README from upstream profiles and the release manifest."""
import argparse
from collections import Counter, defaultdict
import html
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
CPU = {'x86_64': 'x86_64', 'aarch64': 'ARM64', 'arm': 'ARMv7', 'mips': 'MIPS 大端', 'mipsel': 'MIPS 小端'}
PENDING = '🟡'
STATES = {'verified': '✅', 'incompatible': '❌'}

# Upstream sometimes supplies several models in one title, or several titles for
# one product. Never split on "/" in general (e.g. regions or vendor names).
TITLES = {
    'Raspberry Pi 4B/400/CM4 (64bit)': ['Raspberry Pi 4 Model B', 'Raspberry Pi 400', 'Raspberry Pi Compute Module 4'],
    'Raspberry Pi 5/500/CM5': ['Raspberry Pi 5', 'Raspberry Pi 500', 'Raspberry Pi Compute Module 5'],
    'Radxa ROCK 5 ITX/ITX+': ['Radxa ROCK 5 ITX', 'Radxa ROCK 5 ITX+'],
    'Radxa ROCK 5C/5C Lite': ['Radxa ROCK 5C', 'Radxa ROCK 5C Lite'],
    'Buffalo WZR-HP-G450H/WZR-450HP': ['Buffalo WZR-HP-G450H', 'Buffalo WZR-450HP'],
    'COMFAST CF-E5/E7': ['COMFAST CF-E5', 'COMFAST CF-E7'],
    'I-O DATA WN-AC1600DGR2/DGR3': ['I-O DATA WN-AC1600DGR2', 'I-O DATA WN-AC1600DGR3'],
    'LinkStar H28K': ['HINLINK H28K'],
    'TP-Link Archer AX80V1': ['TP-Link Archer AX80 v1'],
    'NETGEAR WNR2200 CN/RU': ['NETGEAR WNR2200'],
    'Mojo Networks C-75': ['AirTight Networks C-75'],
    'Sitecom X8 AC1750': ['Sitecom WLR-8100'],
    'HUMAX QUANTUM E10': ['HUMAX E10'],
    'Edimax Gemini RA21S': ['Edimax RA21S'],
    'Edimax Gemini RE23S': ['Edimax RE23S'],
    'SonicWall SonicPoint ACe (APL26-0AE)': ['Dell SonicPoint ACe (APL26-0AE)'],
    'SonicWall SonicPoint ACi (APL27-0B1)': ['Dell SonicPoint ACi (APL27-0B1)'],
}
CPU_DETAILS = {
    'Vault Pro VP2410': 'Intel Celeron J4125', 'Vault Pro VP2420': 'Intel Celeron J6412',
    'Vault Pro VP4630': 'Intel Core i3-10110U', 'Vault Pro VP4650': 'Intel Core i5-10210U',
    'Vault Pro VP4670': 'Intel Core i7-10810U',
}


def inventory(sources):
    files = set()
    for line in (HERE.parent / 'SHA256SUMS').read_text().splitlines():
        match = re.fullmatch(r'[0-9a-f]{64} [ *]([A-Za-z0-9._+-]+)', line)
        if not match or match[1] in files:
            raise ValueError('invalid release manifest or duplicate file')
        files.add(match[1])
    versions = {m[1] for f in files if (m := re.fullmatch(r'adshield_([0-9.]+-r\d+)_.*\.ipk', f))}
    if len(versions) != 1:
        raise ValueError('missing or mixed package versions')
    version, = versions
    arches = sorted({item[1] for item in sources.values()})
    if any(not v.startswith(('24.10.', '25.12.')) for _, v in sources):
        raise ValueError('check package manager before adding a new upstream release series')
    links = {}

    def link(filename, name):
        if filename not in files:
            raise ValueError(f'missing package in SHA256SUMS: {filename}')
        return f'[{name}]({DOWNLOAD}/download/v{version}/{filename})'

    for arch in arches:
        ipk = link(f'adshield_{version}_{arch}.ipk', 'IPK')
        apk = link(f'adshield-{arch}-{version}.apk', 'APK')
        run = link(f'adshield-istore-{version}-{arch}.run', '.run')
        links[arch] = [ipk, apk, run]
    external = [link(f'adshield-ikuai-external-{version}-{arch}.tar.gz', arch) for arch in ('x86_64', 'aarch64')]
    return version, links, ' · '.join(external)


def identity(name):
    # Keep "+" (e.g. ROCK 5B and 5B+), hardware revisions and region qualifiers.
    return re.sub(r'[\s._-]', '', name.casefold())


def cpu(arch):
    return CPU['x86_64' if arch == 'x86_64' else arch.split('_')[0]]


def safe(name):
    return re.sub(r'([|\[\]*_`\\])', r'\\\1', html.escape(name, quote=False))


def routers(data, catalogue):
    """One entry per named target. Multiple layout IDs retain their common ABI."""
    index, by_key = {}, defaultdict(list)
    for board, entries in catalogue.items():
        for (title, key), releases in entries.items():
            if key == 'generic' and board in ('x86/64', 'armsr/armv7'):
                continue
            for name in TITLES.get(title, [title]):
                name = re.sub(r' (?:\((?:stock|OpenWrt U-Boot) layout\)|U-Boot mod|\(?(?:8|16|32|64|112|128)M(?: NAND)?\)?)$', '', name, flags=re.I)
                name = name.replace('FriendlyARM ', 'FriendlyElec ')
                uid = identity(name)
                entry = index.setdefault(uid, {'name': name, 'board': board, 'keys': set(), 'releases': {}})
                if board != entry['board'] or len(set(entry['releases'].values()) | set(releases.values())) != 1:
                    raise ValueError(f'conflicting targets for {name}')
                entry['keys'].add(key)
                entry['releases'].update(releases)
                if uid not in by_key[key]:
                    by_key[key].append(uid)

    # Keep the original 38 and the following 26 manually ordered IDs stable.
    ordered, keys = [], set()
    for brand, name, store, chip, *profile in data['openwrt']:
        label = name if identity(name).startswith(identity(brand)) else brand + ' ' + name
        entry = {}
        if profile:
            key, = profile
            if not by_key[key] or key in keys:
                raise ValueError(f'unknown or repeated OpenWrt profile {key}')
            expected = {'friendlyarm_nanopi-r4s': 'FriendlyElec NanoPi R4S 4GB LPDDR4',
                        'rpi-4': 'Raspberry Pi 4 Model B', 'rpi-5': 'Raspberry Pi 5',
                        'lunzn_fastrhino-r66s': 'Lunzn FastRhino R66S'}.get(key, label)
            uid = identity(expected)
            if uid not in by_key[key]:
                raise ValueError(f'profile does not match {label}')
            entry = index.pop(uid)
            keys.add(key)
            if key == 'lunzn_fastrhino-r66s':
                label = name + '（Lunzn FastRhino R66S，核对后缀）'
        entry.update(name=label, store=store, chip=chip)
        ordered.append(entry)
    for key in data['additional_profiles']:
        if len(by_key[key]) != 1 or key in keys:
            raise ValueError(f'unknown, ambiguous or repeated profile {key}')
        ordered.append(index.pop(by_key[key][0]))
        keys.add(key)
    ordered.extend(sorted(index.values(), key=lambda e: (e['board'], e['name'].casefold())))
    return ordered


def render(directory):
    data = json.loads(DATA.read_text(encoding='utf-8'))
    sources, catalogue = load(directory)
    version, links, external = inventory(sources)
    entries = routers(data, catalogue)
    models = {s: [] for s in SECTIONS}
    evidence = {}
    for state, label in STATES.items():
        for name, url in data[state].items():
            if name in evidence or not url.startswith(('https://', 'compatibility.md#')):
                raise ValueError(f'conflicting state or missing evidence: {name}')
            evidence[name] = (label, url)

    seen = set()

    def add(section, name):
        uid = identity(name)
        if not uid or uid in seen:
            raise ValueError(f'duplicate model: {name}')
        seen.add(uid)
        models[section].append(name)
        if name not in evidence:
            return PENDING
        label, url = evidence[name]
        return f'[{label}]({url})'

    tables = {s: {} for s in SECTIONS}
    def row(section, group, name, label, hardware, firmware, package, profile=''):
        state = add(section, name)
        if state.startswith('[❌]'):
            package = '禁止安装'
        tables[section].setdefault(group, []).append((
            f'| {len(seen):02} | {label} | {hardware} | {firmware} | {package} | {state} |', profile or '—'))

    initial = len(data["openwrt"])
    for n, entry in enumerate(entries, 1):
        name = entry['name']
        board = entry.get('board')
        revisions = entry.get('releases')
        firmware, target = [], ''
        if entry.get('store'):
            firmware.append('iStoreOS ' + entry['store'])
        if revisions:
            arch, = set(revisions.values())
            target = '、'.join(f'[`{key}`](devices.md#{board.replace("/", "")})' for key in sorted(entry['keys']))
            firmware.append('OpenWrt ' + '、'.join(sorted(revisions)))
            labels = ['IPK' if v.startswith('24.10.') else 'APK' for v in sorted(revisions)]
            package = f'[{" · ".join(labels)}](#pkg-{arch})'
            hardware = f'{cpu(arch)} · `{arch}`'
            if entry.get('chip') and entry['chip'] != cpu(arch):
                hardware += ' · ' + entry['chip']
        else:
            hardware = 'ARM64 · ' + entry['chip'] if entry['chip'] != 'ARM' else 'ARM · 位宽待核'
            package = '[预检选包](install.md)'
        if entry.get('store'):
            package += ' · [.run](#istore)'
        group = board
        if n <= initial + len(data['additional_profiles']):
            group = '原有设备' if n <= initial else '已有扩展型号'
        row('openwrt', group, name, safe(name), hardware, ' / '.join(firmware), package, target)

    for section in ('x86', 'ikuai'):
        for brand, kind, url, names in data[section]:
            for name in names:
                label = f'[{brand} {name}]({url})'
                if section == 'x86':
                    row(section, 'x86_64', brand + ' ' + name, label,
                        'x86_64 · ' + CPU_DETAILS.get(name, kind), '[x86/64 固件表](#x86-versions)',
                        '[IPK · APK · .run](#pkg-x86_64)')
                else:
                    row(section, 'iKuai', brand + ' ' + name, label,
                        kind + ' · CPU 待核', 'iKuai 版本待核', '[独立 Linux 旁路](#external)')

    all_names = [name for names in models.values() for name in names]
    if set(evidence) - set(all_names):
        raise ValueError('test result for unknown model')
    totals = ['| 部署范围 | 目标型号 | ✅ 真机通过 | 🟡 待验证 | ❌ 不兼容 |', '|---|---:|---:|---:|---:|']
    for section, names in [*models.items(), ('合计', all_names)]:
        counts = Counter(evidence.get(name, (PENDING,))[0] for name in names)
        title = f'[{SECTIONS[section]}](#{section})' if section in SECTIONS else section
        totals.append(f'| {title} | {len(names)} | {counts["✅"]} | {counts[PENDING]} | {counts["❌"]} |')

    def downloads(x86):
        lines = ['| CPU | 固件包架构 | opkg | apk-tools 3 | iStore 本地上传 |',
                 '|---|---|---|---|---|']
        for arch, (ipk, apk, run) in links.items():
            if (arch == 'x86_64') != x86:
                continue
            lines.append(f'| {cpu(arch)} | <a name="pkg-{arch}"></a>`{arch}` | {ipk} | {apk} | {run} |')
        return lines

    ssh = ['**安装 · wget**', '', '```sh', INSTALL, '```', '', '**安装 · curl**　两条命令任选一条。', '', '```sh', CURL, '```']
    source = ('[iStoreOS 机型索引](https://doc.istoreos.com/zh/guide/istoreos/) · '
              '[iStoreOS 固件目录](https://site.istoreos.com/firmware/) · '
              '[OpenWrt 原始名称与版本](devices.md) · [实测范围](compatibility.md)')
    matrix = [
        '| 固件系列 | 官方镜像参考 | 选择依据 |',
        '|---|---|---|',
        '| 21.02 | 21.02.7 | opkg 使用 IPK，旧版需核对证书和可用空间 |',
        '| 22.03 | 22.03.7 | opkg 使用 IPK |',
        '| 23.05 | 23.05.6 | opkg 使用 IPK |',
        '| 24.10 | 24.10.5 | opkg 使用 IPK |',
        '| 25.12 | 25.12.0 | apk-tools 3 使用 APK，仍使用 opkg 的衍生固件选 IPK |',
        '| SNAPSHOT | 滚动更新 | 每次核对活动包数据库、libc、CPU 和完整架构 |',
        '', '版本号只用于预检。Kwrt 25.12-SNAPSHOT 若仍用 opkg，应选 IPK。'
        '同一包架构和管理器共用一个安装包。第三方固件以设备上的实际环境为准。']
    preflight = ('在路由器执行 [SSH 预检](install.md)，核对固件、libc、包管理器、架构和可用资源。'
                 '首次安装至少需要 48 MiB 可用内存、`/usr` 16 MiB、`/etc` 2 MiB、`/tmp` 8 MiB 可用空间，升级和备份另计。'
                 '小闪存机型常需扩容。预检失败时停止安装。')
    intro = [*totals, '',
             '✅ 仅限有真机安装与运行证据的型号。🟡 包含仅有厂商资料、编译、离线装包或虚拟机记录的型号。'
             '❌ 需要明确的不兼容证据。设备清单涵盖候选型号，安装前请核对硬件修订和固件。',
             '', f'[v{version} 下载页]({DOWNLOAD}/tag/v{version}) · [升级、保留配置卸载与回滚](install.md) · '
             '[型号与包架构对照](targets.md) · [验证记录](compatibility.md)']
    instructions = {
        'openwrt': [f'**OpenWrt SSH一键安装** · {len(entries):,} 个目标。适用于运行 OpenWrt、Kwrt、iStoreOS、'
                    'ImmortalWrt 或 FriendlyWrt 的兼容设备。以 **root** 登录，备份配置并保留管理通道。'
                    '无 LuCI 的精简固件在命令末尾的 `install` 后加 `--no-luci`。'
                    '爱快请用[独立旁路部署](#ikuai)。',
                    '', *ssh, '', '### 固件版本与软件包', '', *matrix,
                    '', '<a name="istore"></a>', '', '### 路由器安装包', '', preflight,
                    '', 'iStoreOS 用户先核实**完整包架构**，再按 [iStore 手动安装说明](istore.md)上传同一行的 `.run`。'
                    '它在本机选择随包提供的 IPK 或 OpenWrt APK。其他固件使用 SSH 或按[安装指南](install.md)离线安装。'
                    '请校验 [SHA-256](https://github.com/hofu337/AdShield/releases/download/v' + version + '/SHA256SUMS)。',
                    '', *downloads(False), '', '### 设备审核', '', source, '',
                    '下面的版本代表可查的固件目录。IPK、APK 链接对应所列 OpenWrt 官方版本。'
                    'iStoreOS 使用的 ABI 可能不同，单独核对后选择 .run。'
                    'ARMv7 通用 EFI 镜像不计入实体型号。', '',
                    '第 22 项保留电犀牛R66 原名。[厂商安装页](https://doc.istoreos.com/zh/guide/istoreos/install_r6xs.html)'
                    '和 OpenWrt 配置对应 R66S。不能确认 S 后缀时请先核对铭牌。'
                    '第 6 项 ZX3000 的独立品牌仍待核实。'],
        'x86': [f'**x86_64 SSH一键安装** · {len(models["x86"])} 个目标。适用于运行兼容 OpenWrt 系固件的 '
                'Intel、AMD、多网口工控机、迷你主机及 x86_64 虚拟机。以 **root** 登录。'
                '无 LuCI 时在 `install` 后加 `--no-luci`。',
                '', *ssh, '', '<a name="x86-versions"></a>', '', '### x86_64 固件与下载', '',
                '候选系列包括 OpenWrt 21.02、22.03、23.05、24.10、25.12、SNAPSHOT 及兼容衍生固件。'
                '[OpenWrt x86/64 目录](devices.md#x8664)为通用镜像。硬件网卡、磁盘和启动方式需逐机验证。'
                'iStoreOS 可用 [x86_64 专用 .run](istore.md)。先执行 [SSH 预检](install.md)。', '', *downloads(True)],
        'ikuai': [f'**iKuai 爱快独立部署** · {len(models["ikuai"])} 个旁路接入目标。爱快本机不安装 OpenWrt 包或 .run，也不运行上面的 SSH 命令。'
                  '请核实路由器系统版本及 DNS 接入能力。路由器自身的 CPU 不决定旁路安装包。',
                  '', '<a name="external"></a>', '', '### 独立 Linux 旁路下载', '',
                  f'按外部 Linux 主机或虚拟机的架构选择 tar.gz，使用 systemd 管理。{external} · [隔离运行记录](compatibility.md)',
                  '', '根据[旁路指南](ikuai.md)校验并解包。在旁路主机的归档目录内运行以下命令，'
                  '将两个示例地址依次换成旁路主机私网 IP 和独立上游 DNS。',
                  '', '```sh', 'sudo sh ./install.sh install 192.168.10.20 192.168.10.1', '```'],
    }

    doc = ['# AdShield 设备目标与验证状态', '', *intro]
    readme = ['| 设备类别 | 目标型号数量 | 安装包下载入口 |', '|---|---:|---|']
    packages = {'openwrt': ('istore', 'IPK、APK 与 iStore'),
                'x86': ('pkg-x86_64', 'x86_64 安装包'),
                'ikuai': ('external', '独立 Linux 旁路服务')}
    for section, title in SECTIONS.items():
        anchor, label = packages[section]
        readme.append(f'| [{title.split(" ", 1)[1]}](docs/targets.md#{section}) | {len(models[section])} | '
                      f'[{label}](docs/targets.md#{anchor}) |')
    readme.append(f'| **合计** | **{len(all_names)}** | [全部下载]({DOWNLOAD}/latest) |')
    start = 1
    for section, title in SECTIONS.items():
        doc.extend(['', f'<a name="{section}"></a>', '', '## ' + title, '', *instructions[section]])
        for group, records in tables[section].items():
            end = start + len(records) - 1
            heading = f'{start:02}–{end:02}　{group} · {len(records)} 个型号'
            head = '| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |'
            rule = '|---:|---|---|---|---|---|'
            doc.extend(['', '### ' + heading, ''])
            if section == 'openwrt':
                head += ' OpenWrt Profile ID |'
                rule += '---|'
            doc.extend([head, rule])
            for summary, profile in records:
                doc.append(summary + (f' {profile} |' if section == 'openwrt' else ''))
            start = end + 1

    unique_profiles = len({(e['board'], key) for e in entries for key in e.get('keys', [])})
    doc.extend(['', '## 核对依据与计数方法', '',
                f'从 {len(sources)} 份 [OpenWrt 官方目录](devices.md)读取 {sum(map(len, catalogue.values())):,} 条名称记录。'
                f'保留 {unique_profiles} 个具名固件配置，排除 x86/64 和 ARMv7 的两条通用镜像。'
                '同名多版本、闪存容量和引导布局合并。硬件修订和不同销售型号分别列出，'
                '即使共用同一个固件配置也需各自验证。树莓派 400、500、CM4、CM5 分开登记。'
                '未拆分区域后缀和无法确定的组合名称。原始标题与对应版本见[逐项记录](devices.md)。',
                '', '厂商信息与固件目录均不能替代实机通电、安装、解析和回滚测试。厂商未公开的硬件架构或版本列为待核。'
                '查看 IPK、OpenWrt APK、.run、旁路和虚拟机的各自进度，请以[本版验证报告](compatibility.md)为准。', '',
                '- [iStoreOS 设备索引](https://site.istoreos.com/device/)与[固件目录](https://site.istoreos.com/firmware/)提供型号和版本。'
                '[EasePi-ARS4 规格](https://doc.ddnsto.com/zh/guide/easepi-ars4/hardware.html)与[固件归档](https://fw.koolcenter.com/iStoreOS/ars4/)可交叉核对。'
                '[ZX3000 参数](https://www.koolcenter.com/t/topic/6576)列出处理器。',
                '- [HinLink H66K/H68K/H69K](https://www.hinlink.cn/wp-content/uploads/2024/03/20240604094845067636.pdf)采用 RK3568 系列。'
                '[Firefly Station P2](https://en.t-firefly.com/product?series_id=36)和[莱因特 T68M](https://topstip.com/t68m-rk3568/)同样需要核实固件用户空间。'
                'HinLink-H28K 和 LinkStar H28K 共用目录项。',
                '- [FriendlyElec NanoPi R4S](https://wiki.friendlyelec.com/wiki/index.php/NanoPi_R4S)配置指 4GB LPDDR4 版本。'
                '其 Enterprise Edition 与[带 eMMC 的 R4SE](https://wiki.friendlyelec.com/wiki/index.php/NanoPi_R4SE)分开列示。'
                '[R5C 规格](https://wiki.friendlyelec.com/wiki/index.php/NanoPi_R5C)仅作平台参考。'
                'x86_64 和爱快设备名称链接至对应产品或厂商目录。',
                '', '## 复核与更新', '',
                '参照[官方目录校验说明](devices.md#复核清单)准备本地 profiles.json。'
                '在仓库根目录运行 `python3 -B packaging/targets.py 目录路径 --check` 校验本文和首页安装专区。'
                '去掉 `--check` 重新生成，可以附加 `--sections /tmp/sections.md` 导出首页安装专区。',
                '', '[目标数据](../packaging/targets.json)中 openwrt 每行依次为品牌、型号、iStoreOS 版本、CPU 和可选 Profile ID。'
                'additional_profiles 指定之前已列出的扩展型号，其他条目从固件目录自动归入对应板型。'
                'x86 和 ikuai 每行记录品牌、类型、官方链接、型号列表。'
                'verified 与 incompatible 按完整名称关联实机证据链接。缺少证据时保持待验证。'
                '下载地址取自 [SHA256SUMS](../SHA256SUMS)，生成器检查文件名，下载后仍须验证内容。'])
    return '\n'.join(doc) + '\n', '\n'.join(readme) + '\n'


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
