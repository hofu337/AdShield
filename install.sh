#!/bin/sh
# AdShield • OpenWrt and compatible derivatives. BusyBox ash. No UCI or firewall changes.
set -eu
umask 077
export LC_ALL=C
PKG=adshield
REPO=hofu337/AdShield
BASE=https://github.com/$REPO/releases/download
API=https://api.github.com/repos/$REPO/releases
DATA=/etc/adshield
INIT=/etc/init.d/adshield
BIN=/usr/sbin/adshield
LOCK=/tmp/adshield-install.lock
WORK= OLD= OLD_FILE= OLD_SUM= ACTIVE=0 KEEP=0 LOCKED=0
WAS_ON=0 WAS_UP=0 CHANGING=0 LUCI=1 PROGRESS=
say() { printf '%s\n' "$*"; }
warn() { say "提示：$*" >&2; }
die() { say "错误：$*" >&2; exit 1; }
help_text() {
    say '广告卫士 · 用法：sh install.sh [install | update | auto-update | uninstall | check] [--no-luci]'
    say '精简版仅限本地包：check 或 install --core 包路径 可信SHA256，卸载用 uninstall --core。'
    say 'rollback 仅撤销本工具临时 DNS 接入，不降级软件包。'
    say '默认安装。update 升级，uninstall 卸载并保留配置，check 只检查并下载校验。'
    say 'auto-update 供定时任务使用，只升级正在运行且启用了开机启动的服务，仅接受正式版。'
    say '旧包未发布时可随升级指定 --rollback-package 旧包路径 可信SHA256。'
}
need() { for cmd in "$@"; do command -v "$cmd" >/dev/null 2>&1 || die "缺少命令 $cmd，请先补齐系统依赖。"; done; }
field() {
    # Read plain distribution fields as data. Never source or eval their contents.
    awk -F= -v key="$2" '$1==key {if (++n>1) exit 1; v=substr($0,length(key)+2)
        sub(/\r$/,"",v); if (v ~ /^".*"$/ || v ~ /^\047.*\047$/) v=substr(v,2,length(v)-2)
        if (v ~ /[[:cntrl:]]/) exit 1; print v}' "$1" || die "固件字段 $2 重复或无效。"
}
platform() {
    local id='' osid='' arch2='' release2='' native='' arches='' apk_arch='' apk_cpu='' endian='' target='' board=''
    [ "$(uname -s)" = Linux ] && [ -f /etc/rc.common ] &&
        { [ -r /etc/openwrt_release ] || [ -r /etc/os-release ]; } ||
        die '仅支持兼容的 OpenWrt、Kwrt、iStoreOS、ImmortalWrt 和 FriendlyWrt。'
    [ "$(awk '/^Uid:/ {print $2}' /proc/self/status)" = 0 ] || die '请使用路由器 root 账号执行。'
    OS='' RELEASE='' ARCH=''
    if [ -r /etc/openwrt_release ]; then
        OS=$(field /etc/openwrt_release DISTRIB_ID)
        RELEASE=$(field /etc/openwrt_release DISTRIB_RELEASE)
        ARCH=$(field /etc/openwrt_release DISTRIB_ARCH)
        target=$(field /etc/openwrt_release DISTRIB_TARGET)
    fi
    if [ -r /etc/os-release ]; then
        osid=$(field /etc/os-release ID)
        osid=$(printf '%s' "$osid" | tr A-Z a-z)
        arch2=$(field /etc/os-release OPENWRT_ARCH)
        board=$(field /etc/os-release OPENWRT_BOARD)
        release2=$(field /etc/os-release VERSION_ID)
        [ -n "$OS" ] || OS=$osid
        [ -n "$RELEASE" ] || RELEASE=$release2
        [ -n "$ARCH" ] || ARCH=$arch2
        [ -n "$target" ] || target=$board
    fi
    id=$(printf '%s' "$OS" | tr A-Z a-z)
    case "$id" in
        openwrt|istoreos|kwrt|immortalwrt|friendlywrt) ;;
        *) die "无法确认系统兼容性：$OS。" ;;
    esac
    case "$osid" in
        ''|openwrt|"$id") ;;
        istoreos|kwrt|immortalwrt|friendlywrt) [ "$id" = openwrt ] || die '两个固件标识不一致。'; id=$osid ;;
        *) die '系统标识与 OpenWrt 固件不一致。' ;;
    esac
    case "$id" in
        istoreos) OS=iStoreOS ;; kwrt) OS=Kwrt ;; openwrt) OS=OpenWrt ;;
        immortalwrt) OS=ImmortalWrt ;; friendlywrt) OS=FriendlyWrt ;;
    esac
    CPU=$(uname -m)
    say "系统：$OS $RELEASE，处理器：$CPU，固件目标：${target:-未知}"
    # Never infer the package format from a release number. Forks can retain
    # opkg, and an opkg compatibility wrapper may coexist with the apk binary.
    local op=0 apkdb=0
    if [ -s /usr/lib/opkg/status ]; then op=1; fi
    if [ -s /lib/apk/db/installed ]; then apkdb=1; fi
    case "$op:$apkdb" in
        1:0) PM=opkg ;;
        0:1) PM=apk ;;
        *) die '未找到唯一有效的 opkg 或 apk 软件包数据库。' ;;
    esac
    command -v "$PM" >/dev/null || die "已发现 $PM 数据库，但缺少对应包管理器。"
    [ "$ACTION" != uninstall ] || return 0
    printf '%s\n' "$RELEASE" | grep -Eiq '^(SNAPSHOT|(21\.02|22\.03|23\.05|24\.10|25\.12)(\.[0-9]+)?(-SNAPSHOT|-rc[0-9]+)?([_-][0-9]{6,14})?)$' ||
        die "未验证的固件版本：$RELEASE。已停止，禁止强装。"
    [ -z "$arch2" ] || [ "$ARCH" = "$arch2" ] || die "固件架构冲突：$ARCH / $arch2。"
    [ -z "$board" ] || [ "$target" = "$board" ] || die "固件目标冲突：$target / $board。"
    # VERSION_ID is often lowercase, e.g. Kwrt 25.12-snapshot.
    [ -z "$release2" ] || [ "$(printf '%s' "$RELEASE" | tr A-Z a-z)" = "$(printf '%s' "$release2" | tr A-Z a-z)" ] ||
        die "固件版本冲突：$RELEASE / $release2。"
    if [ "$PM" = opkg ]; then
        arches=$(opkg print-architecture | awk '$1=="arch" && $2!="all" && $2!="noarch" && $3+0>0 {print $2}')
        native=$(opkg status libc 2>/dev/null | awk '$1=="Architecture:"{a=$2; count++} $1=="Status:" && $NF=="installed"{ok++} END{if(ok==1 && count==1) print a}')
        [ -n "$ARCH" ] || ARCH=$native
        printf '%s\n' "$arches" | grep -Fxq "$ARCH" || die "opkg 不接受固件架构 $ARCH。"
    else
        apk --version 2>&1 | grep -q 'apk-tools 3[.]' || die '需要 OpenWrt apk-tools 3.x。'
        apk_cpu=$(apk --print-arch) || die '读取 apk 处理器架构失败。'
        native=$(apk --no-network list --installed libc 2>/dev/null | awk '$1~/^libc-[0-9]/ {a=$2; count++} END{if(count==1) print a}')
        [ -n "$ARCH" ] || ARCH=$native
        if [ -r /etc/apk/arch ]; then
            apk_arch=$(awk 'NF {if (++count>1 || NF!=1) exit 1; print $1}' /etc/apk/arch) || die 'apk 配置架构不唯一。'
            case "$apk_arch" in
                ''|"$ARCH"|"$apk_cpu") ;;
                *) die "apk 配置架构 $apk_arch 与固件 $ARCH 不符。" ;;
            esac
        fi
        case "$apk_cpu:$ARCH" in
            "$ARCH:$ARCH"|aarch64:aarch64_*|armv7*:arm_*|arm:arm_*|mipsel:mipsel_*|mips:mips_*) ;;
            *) die "apk 架构 $apk_cpu 与固件 $ARCH 不符。" ;;
        esac
    fi
    [ -n "$native" ] && [ "$native" = "$ARCH" ] || die "libc 包架构 ${native:-未知} 与固件 $ARCH 不符，无法安全安装。"
    case "$CPU:$ARCH" in
        x86_64:x86_64|aarch64:aarch64_generic|aarch64:aarch64_cortex-a53|aarch64:aarch64_cortex-a72|aarch64:aarch64_cortex-a76) ;;
        armv7l:arm_cortex-a15_neon-vfpv4|armv8l:arm_cortex-a15_neon-vfpv4|aarch64:arm_cortex-a15_neon-vfpv4|armv7l:arm_cortex-a7_neon-vfpv4|armv8l:arm_cortex-a7_neon-vfpv4|aarch64:arm_cortex-a7_neon-vfpv4) ;;
        mips*:mips_24kc|mips*:mipsel_24kc)
            need hexdump
            endian=$(hexdump -s 5 -n 1 -e '1/1 "%u"' /bin/busybox)
            case "$ARCH:$endian" in mips_24kc:2|mipsel_24kc:1) ;; *) die 'MIPS 大小端与软件包不符。' ;; esac ;;
        *) die "没有匹配 $CPU / $ARCH 的受支持安装包。不会跨架构安装。" ;;
    esac
    say "包管理器：$PM，软件包架构：$ARCH"
    case "$RELEASE" in *[Ss][Nn][Aa][Pp][Ss][Hh][Oo][Tt]*) warn '检测到开发快照，已核对本机包数据库、libc 与固件架构。请保留管理通道。' ;; esac
}

# Only display model fields. Never dump the board JSON, DMI serials or service arguments.
model_text() {
    awk 'NR==1 {
        gsub(/[[:cntrl:]]/, " "); sub(/^ +/,""); sub(/ +$/,"")
        if (tolower($0) !~ /^(default string|system product name|system manufacturer|to be filled by o[.]e[.]m[.]|unknown|none)$/)
            print substr($0,1,128)
    }'
}
device_info() {
    local vendor='' model='' path=''
    if [ "$CPU" = x86_64 ]; then
        for path in /sys/class/dmi/id/sys_vendor /sys/class/dmi/id/board_vendor; do
            if [ -r "$path" ]; then vendor=$(model_text < "$path"); fi
            [ -z "$vendor" ] || break
        done
        for path in /sys/class/dmi/id/product_name /sys/class/dmi/id/board_name; do
            if [ -r "$path" ]; then model=$(model_text < "$path"); fi
            [ -z "$model" ] || break
        done
    fi
    if [ -z "$model" ]; then
        model=$(ubus call system board 2>/dev/null | jsonfilter -q -e '@.model' 2>/dev/null | model_text)
    fi
    for path in /tmp/sysinfo/model /tmp/sysinfo/board_name; do
        [ -z "$model" ] || break
        if [ -r "$path" ]; then model=$(model_text < "$path"); fi
    done
    say "设备品牌及型号：${vendor:+$vendor }${model:-未知}"
}
network_info() {
    local item name detected='' running=''
    for item in dnsmasq netifd uhttpd nginx passwall:PassWall passwall2:PassWall2 openclash:OpenClash \
        open-box:Open-Box openbox:Open-Box open_box:Open-Box adguardhome:AdGuardHome AdGuardHome \
        mosdns smartdns homeproxy nikki sing-box https-dns-proxy; do
        name=${item%:*}
        [ -f "/etc/init.d/$name" ] || [ -f "/etc/config/$name" ] || continue
        detected="$detected ${item#*:}"
        if ubus call service list "{\"name\":\"$name\"}" 2>/dev/null |
           jsonfilter -q -e '@.*.instances.*.running' 2>/dev/null | grep -qx true; then
            running="$running ${item#*:}"
        fi
    done
    say "网络及代理服务（发现启动脚本或配置）：${detected:-未发现已知服务}"
    say "procd 确认运行：${running:-未确认}。仅检查，不修改现有服务。"
}
port_info() {
    # Report protocol and port only. Do not disclose interface addresses.
    awk 'function status(port) {
        if (tcp[port] && udp[port]) return "TCP/UDP"
        return tcp[port] ? "TCP" : (udp[port] ? "UDP" : "未监听")
    }
    $1 ~ /^(tcp|udp)/ {port=$4; sub(/^.*:/,"",port)
        if ($1 ~ /^tcp/) tcp[port]=1; else udp[port]=1}
    END {printf "端口监听：DNS 53 %s，5354 %s，管理端口 8088 %s。\n", status(53), status(5354), status(8088)}' "$WORK/ports"
}
memory_check() {
    local available
    available=$(awk '/^MemAvailable:/ && $3=="kB" {print $2}' /proc/meminfo)
    case "$available" in ''|*[!0-9]*) die '无法确认可用内存。' ;; esac
    say "可用内存：$available KiB，需要至少 $1 KiB。"
    [ "$available" -ge "$1" ] || die '可用内存不足，建议释放内存后重试。'
}
valid_version() {
    printf '%s\n' "$1" | awk -F '[.r-]+' '
    NR==1 && /^[0-9]+\.[0-9]+\.[0-9]+(-r[0-9]+)?$/ && length<=32 {
        ok=1
        for (i=1; i<=NF; i++) if (length($i)>9 || $i~/^0[0-9]/) ok=0
    }
    END{exit !(NR==1 && ok)}'
}
release_tag() {
    case "$1" in *-r*) printf 'v%s' "$1" ;; *) printf '%s' "$1" ;; esac
}
version_key() {
    printf '%s\n' "$1" | awk -F '[.r-]+' '{printf "%010d%010d%010d%010d\n",$1,$2,$3,$4}'
}
installed() {
    if [ "$PM" = opkg ]; then
        opkg status "$PKG" 2>/dev/null | awk '$1=="Version:"{v=$2} $1=="Status:" && $NF=="installed"{ok=1} END{if(ok)print v}'
    else
        apk --no-network list --installed "$PKG" 2>/dev/null |
            awk -v p="$PKG-" 'index($1,p)==1 && substr($1,length(p)+1,1)~/[0-9]/ {print substr($1,length(p)+1);exit}'
    fi
}
matches_installed() {
    # The r2 package revision is absent from that binary's -version output.
    [ "$2" = "AdShield $1" ] || { [ "$1" = 0.1.0-r2 ] && [ "$2" = 'AdShield 0.1.0' ]; }
}
pkg_name() {
    if [ "$PM" = opkg ]; then printf 'adshield_%s_%s.ipk\n' "$1" "$ARCH"
    else printf 'adshield-%s-%s.apk\n' "$ARCH" "$1"; fi
}
space() {
    local free
    free=$(df -k "$1" | awk 'END{print $(NF-2)}')
    case "$free" in ''|*[!0-9]*) die "无法读取 $1 的可用空间。" ;; esac
    [ "$free" -ge "$2" ] || die "$1 只剩 $free KiB，至少需要 $2 KiB。"
    say "$1 可用 $free KiB，检查通过。"
}
download() {
    local url="$1" dest="$2" asset="${4:-}" done_ok=0
    say "下载开始：$3（0%）"
    if command -v curl >/dev/null 2>&1; then
        if curl -q -fL --proto '=https' --proto-redir '=https' --connect-timeout 20 --max-time 240 --retry 2 -# -o "$dest" "$url"; then
            done_ok=1
        fi
    fi
    if [ "$done_ok" = 0 ] && command -v wget >/dev/null 2>&1; then
        # Some uclient-fetch versions stall on github.com download redirects.
        # The GitHub assets API serves the same bytes; never execute a URL read from JSON.
        if [ -t 2 ]; then
            (while sleep 2; do
                if [ -s "$dest" ]; then printf '\r已下载 %s 字节…' "$(wc -c < "$dest")" >&2; fi
            done) &
            PROGRESS=$!
        fi
        case "$asset" in
            ''|*[!0-9]*) ;;
            *) if wget -q -T 40 --header='Accept: application/octet-stream' -O "$dest" "$API/assets/$asset"; then
                   done_ok=1
               else
                   warn 'GitHub 附件接口暂不可达，重试同一版本的下载链接。'
               fi ;;
        esac
        if [ "$done_ok" = 0 ] && wget -q -T 40 -O "$dest" "$url"; then done_ok=1; fi
        stop_progress
    fi
    [ "$done_ok" = 1 ] || die "下载失败，请检查网络、GitHub 访问限额、系统时间和 CA 证书：$url"
    [ -s "$dest" ] || die "下载内容为空：$3"
    say "下载完成：$3，$(wc -c < "$dest") 字节（100%）。"
}
stop_progress() {
    if [ -n "$PROGRESS" ]; then
        kill "$PROGRESS" 2>/dev/null || :
        wait "$PROGRESS" 2>/dev/null || :
        PROGRESS=
        printf '\r' >&2
    fi
}
verify_sha() {
    local got
    printf '%s\n' "$2" | grep -Eq '^[a-f0-9]{64}$' && [ "${#2}" = 64 ] || die '缺少有效的 SHA-256。'
    got=$(sha256sum "$1" | awk '{print $1}')
    [ "$got" = "$2" ] || die "SHA-256 校验失败，禁止安装：${1##*/}"
}
# Only consume exact, uploaded, versioned assets from this repository.
choose_release() {
    local idx tag ver part url key best='' pick='' urls
    download "$API?per_page=100" "$WORK/list" 'GitHub 版本列表'
    jsonfilter -i "$WORK/list" -e '@[*].tag_name' > "$WORK/tags" || die '无法解析发布列表。'
    idx=0
    while IFS= read -r tag; do
        part="@[$idx]"
        idx=$((idx + 1))
        ver=${tag#v}
        valid_version "$ver" && [ "$(release_tag "$ver")" = "$tag" ] || continue
        key=$(version_key "$ver")
        [ -z "$best" ] || [ "$key" \> "$best" ] || continue
        [ "$(jsonfilter -i "$WORK/list" -e "$part.draft")" = false ] || continue
        if [ "$ACTION" = auto-update ]; then
            [ "$(jsonfilter -i "$WORK/list" -e "$part.prerelease")" = false ] || continue
        fi
        url="$BASE/$tag"
        urls=$(jsonfilter -i "$WORK/list" -e "$part.assets[@.state='uploaded'].browser_download_url") || continue
        printf '%s\n' "$urls" | grep -Fxq "$url/$(pkg_name "$ver")" || continue
        printf '%s\n' "$urls" | grep -Fxq "$url/SHA256SUMS" || continue
        best=$key; pick=$part; NEW=$ver
    done < "$WORK/tags"
    [ -n "$best" ] || die "Release 中没有与 $PM / $ARCH 匹配且含校验清单的版本。"
    if [ -n "$OLD" ] && [ "$(version_key "$OLD")" \> "$best" ]; then
        die "已安装版本 $OLD 更新，拒绝自动降级。"
    fi
    if [ "$(jsonfilter -i "$WORK/list" -e "$pick.prerelease")" = true ]; then
        warn "当前最新兼容版本 $NEW 是预发布版。"
    fi
    MANIFEST_HASH=$(jsonfilter -i "$WORK/list" -e "$pick.assets[@.name='SHA256SUMS'].digest") || die '发布清单没有 GitHub 摘要。'
    NAME=$(pkg_name "$NEW")
    ASSET_HASH=$(jsonfilter -i "$WORK/list" -e "$pick.assets[@.name='$NAME'].digest") || die '安装包没有 GitHub 摘要。'
    SUM_ID=$(jsonfilter -i "$WORK/list" -e "$pick.assets[@.name='SHA256SUMS'].id") || die '没有清单编号。'
    PKG_ID=$(jsonfilter -i "$WORK/list" -e "$pick.assets[@.name='$NAME'].id") || die '没有附件编号。'
    say "已匹配：$NEW / $NAME"
}
fetch_package() {
    local ver="$1" out="$2" mh="$3" ph="$4" pkg target sum
    pkg=$(pkg_name "$ver")
    target="$BASE/$(release_tag "$ver")"
    download "$target/SHA256SUMS" "$WORK/sums" "$ver 校验清单" "${5:-}"
    if [ "$ver" = 0.1.0-r3 ]; then
        verify_sha "$WORK/sums" 10c32d140c766e4566b9f727df031ebb5b18b18faee1df142cea517c0d02d8ae
    fi
    if [ "$ver" = 0.1.0-r4 ]; then
        verify_sha "$WORK/sums" f105aec249b4084f179ba05bd7c93019ca95dd409dc09c5f413c661fcb159525
    fi
    if [ "$ver" = 0.1.0-r5 ]; then
        verify_sha "$WORK/sums" 1ac933e97dc54f95fd8f4eed7478186097696f2ebcc7e34e75aa1ed6f55346e5
    fi
    if [ "$ver" = 0.1.0-r6 ]; then
        verify_sha "$WORK/sums" 50a3f64b5573c0bd0f0f1032f8955dea0394c7c720676fba410059164dfd4ec9
    fi
    if [ "$ver" = 0.1.0-r7 ]; then
        verify_sha "$WORK/sums" 2f0d95c72ed787bf4c7fdf350ca958d65bc9f991ec7a0310e95a86abccbce4af
    fi
    if [ "$ver" = 0.1.0-r8 ]; then
        verify_sha "$WORK/sums" c321bab81949a5386d1b50a24c12bf7eb13bc4d170dc1dc346a664075e310fd0
    fi
    if [ "$ver" = 0.1.0-r9 ]; then
        verify_sha "$WORK/sums" fec67fb47f1c2e41632bfae92e2fb88fdcbffa8b8a5c8a2e48d4f5d46a5db91c
    fi
    if [ "$ver" = 0.2.0 ]; then
        verify_sha "$WORK/sums" 4b18ac65f36d5ffd74f9c791dbac708a827da75063d91a23a05e52d6eaf4ab70
    fi
    verify_sha "$WORK/sums" "${mh#sha256:}"
    sum=$(awk -v name="$pkg" 'NF==2 && $2==name {count++;v=$1} END{if(count==1) print v}' "$WORK/sums")
    [ -n "$sum" ] && [ "sha256:$sum" = "$ph" ] || die '安装包摘要缺失、重复或与 GitHub 记录不一致。'
    download "$target/$pkg" "$out" "$pkg" "${6:-}"
    verify_sha "$out" "$sum"
    if [ "$PM" = apk ]; then
        case "$ver" in
            0.1.0-r2|0.1.0-r3) [ "$out" = "${PREVIOUS:-}" ] || die '旧版未签名 APK 仅可用于校验后的回滚。' ;;
            *) apk_release_key "$WORK/keys" && apk --no-network --keys-dir "$WORK/keys" verify "$out" ||
                   die 'APK 签名校验失败，禁止安装。请确认使用最新官方脚本。' ;;
        esac
    fi
    say "$pkg 的 SHA-256 校验通过。"
}

# BEGIN ADSHIELD LUCI
LUCI_MENU=/usr/share/luci/menu.d/luci-app-adshield.json
LUCI_VIEW=/www/luci-static/resources/view/adshield.js

luci_owned() {
    [ ! -L "${1%/*}" ] && [ ! -L "$1" ] &&
        { [ ! -e "$1" ] || { [ -f "$1" ] && grep -Fqx "$2" "$1"; }; } && return 0
    warn "发现外部文件或符号链接，保留原状：$1"
    return 1
}

luci_check_files() {
    luci_owned "$LUCI_MENU" '    "_owner": "hofu337/AdShield",' &&
    luci_owned "$LUCI_VIEW" '// hofu337/AdShield LuCI'
}

luci_preflight() {
    if [ ! -s /www/luci-static/resources/luci.js ] || [ ! -s /www/luci-static/resources/rpc.js ] ||
       [ ! -d "${LUCI_MENU%/*}" ] || [ ! -d "${LUCI_VIEW%/*}" ]; then
        warn '缺少完整 LuCI 框架。请先安装 luci-base 和管理模块，或加 --no-luci 仅安装独立控制台。'
        return 1
    fi
    luci_check_files
}

# The dispatcher fingerprints menu files on each request. No shared cache purge or restart.
luci_templates() {
    cat > "$WORK/luci-menu.new" <<'ADSHIELD_MENU' || return 1
{
  "admin/services/adshield": {
    "_owner": "hofu337/AdShield",
    "title": "广告卫士 AdShield",
    "order": 86,
    "action": { "type": "view", "path": "adshield" },
    "depends": { "acl": ["luci-base"], "fs": { "/etc/init.d/adshield": "executable" } }
  }
}
ADSHIELD_MENU
    cat > "$WORK/luci-view.new" <<'ADSHIELD_VIEW' || return 1
'use strict';
'require view';
'require rpc';
// hofu337/AdShield LuCI

var rcStatus = rpc.declare({ object: 'rc', method: 'list', params: ['name'], expect: { adshield: {} } });
var initStatus = rpc.declare({ object: 'luci', method: 'getInitList', params: ['name'], expect: { adshield: {} } });
var serviceStatus = rpc.declare({ object: 'service', method: 'list', params: ['name'], expect: { adshield: {} } });
var networks = rpc.declare({ object: 'network.interface', method: 'dump', expect: { interface: [] } });

function loadStatus() {
    return L.resolveDefault(rcStatus('adshield'), {}).then(function(info) {
        // Older LuCI provides enablement separately from procd's running state.
        var init = info.enabled == null ? L.resolveDefault(initStatus('adshield'), {}) : info;
        var service = info.running == null ? L.resolveDefault(serviceStatus('adshield'), {}) : {};
        return Promise.all([init, service]).then(function(pair) {
            var instances = pair[1].instances || {};
            var states = Object.keys(instances).map(function(k) { return instances[k].running; });
            var running = info.running;
            if (states.some(function(v) { return v === true || v === 1; })) running = true;
            else if (states.length && states.every(function(v) { return v === false || v === 0; })) running = false;
            return { enabled: pair[0].enabled, running: running };
        });
    });
}

function privateIPv4(host) {
    if (typeof host !== 'string' || !/^\d{1,3}(\.\d{1,3}){3}$/.test(host)) return false;
    var a = host.split('.').map(Number);
    return a.join('.') === host && Math.max.apply(null, a) < 256 &&
        (a[0] === 10 || (a[0] === 192 && a[1] === 168) || (a[0] === 172 && a[1] >= 16 && a[1] < 32));
}

function label(value, yes, no) {
    if (value === true || value === 1) return yes;
    if (value === false || value === 0) return no;
    return '无法读取';
}

return view.extend({
    load: function() {
        return Promise.all([loadStatus(), L.resolveDefault(networks(), [])]);
    },
    render: function(data) {
        var info = data[0], host = window.location.hostname;
        var lan = data[1].find(function(n) { return n.interface === 'lan' && n.up; });
        var first = lan && (lan['ipv4-address'] || [])[0];
        var address = first && privateIPv4(first.address) ? first.address : host;
        var url = privateIPv4(address) ? 'http://' + address + ':8088/' : null;
        return E('div', { style: 'max-width:760px;background:#fff;color:#183b2e;border:1px solid #cde6d7;border-radius:12px;padding:20px' }, [
            E('h2', { style: 'color:#096444;margin:0 0 14px' }, '广告卫士 AdShield'),
            E('div', { style: 'background:#e8f8f0;color:#12583c;border-radius:8px;padding:14px' }, [
                E('strong', {}, '服务 · ' + label(info.running, '运行中', '未运行')),
                E('span', {}, '　开机启动 · ' + label(info.enabled, '已启用', '已禁用'))
            ]),
            E('p', {}, '服务状态由系统启动管理接口提供。无法读取时，请在 SSH 中运行 /etc/init.d/adshield status。'),
            E('p', {}, '先到网络检测检查 DNS 接入。管理员确认后可临时接入 dnsmasq，53 端口保留，5354 负责过滤。'),
            E('p', {}, '在独立控制台管理黑白名单、订阅、拦截日志与密码。默认 HTTP 仅供可信局域网使用，请在首次登录后改密。'),
            url ? E('a', { href: url, target: '_blank', rel: 'noopener noreferrer', referrerpolicy: 'no-referrer',
                style: 'display:inline-block;padding:9px 14px;border-radius:6px;background:#08764e;color:#fff;text-decoration:none' },
                '打开默认控制台 · ' + address + ':8088') : E('strong', {}, '未找到可用的私网 IPv4，请使用实际控制台地址。'),
            E('button', { class: 'btn', type: 'button', style: 'margin:8px', click: function() { window.location.reload(); } }, '刷新状态'),
            E('p', {}, '如果使用 HTTPS、自定义端口或本地隧道，请直接访问实际监听地址。仅监听 127.0.0.1 时无法从其他设备直接连接。')
        ]);
    },
    handleSave: null,
    handleSaveApply: null,
    handleReset: null
});
ADSHIELD_VIEW
}

luci_replace() {
    local tmp
    if [ ! -f "$1" ]; then
        rm -f "$2"
        return $?
    fi
    tmp=$(mktemp "${2%/*}/.adshield.XXXXXX") || return 1
    if ! { cp -p "$1" "$tmp" && mv -f "$tmp" "$2"; }; then
        rm -f "$tmp"
        return 1
    fi
}

luci_rollback() {
    [ -f "$WORK/luci-started" ] || return 0
    luci_check_files || return 1
    luci_replace "$WORK/luci-view.old" "$LUCI_VIEW" &&
    luci_replace "$WORK/luci-menu.old" "$LUCI_MENU" &&
    rm -f "$WORK/luci-started"
}

luci_save() {
    luci_check_files || return 1
    if [ -f "$LUCI_MENU" ]; then cp -p "$LUCI_MENU" "$WORK/luci-menu.old" || return 1; fi
    if [ -f "$LUCI_VIEW" ]; then cp -p "$LUCI_VIEW" "$WORK/luci-view.old" || return 1; fi
    : > "$WORK/luci-started"
}

luci_install() {
    luci_preflight && luci_templates &&
    chmod 0644 "$WORK/luci-menu.new" "$WORK/luci-view.new" && luci_save || return 1
    if ! { luci_replace "$WORK/luci-view.new" "$LUCI_VIEW" &&
           luci_replace "$WORK/luci-menu.new" "$LUCI_MENU"; }; then
        luci_rollback || warn 'LuCI 文件恢复失败。'
        return 1
    fi
    say '已安装 LuCI 页面。请刷新后进入「服务 → 广告卫士 AdShield」。'
}

luci_remove() {
    luci_check_files || return 1
    [ -f "$LUCI_VIEW" ] || [ -f "$LUCI_MENU" ] || return 0
    luci_save || return 1
    if ! rm -f "$LUCI_MENU" "$LUCI_VIEW"; then
        luci_rollback || warn 'LuCI 文件恢复失败。'
        return 1
    fi
    say '已移除广告卫士的 LuCI 页面。'
}
# END ADSHIELD LUCI
stage_previous() {
    local name mh ph mid pid
    name=$(pkg_name "$OLD")
    mkdir "$WORK/previous"
    PREVIOUS="$WORK/previous/$name"
    say "先准备旧版本 $OLD，确保升级失败时可以恢复。"
    if [ -n "$OLD_FILE" ]; then
        [ -f "$OLD_FILE" ] && [ ! -L "$OLD_FILE" ] || die '找不到指定的本地回滚包。'
        case "$PM:${OLD_FILE##*/}" in
            "opkg:$name"|"apk:$name"|"apk:adshield-$OLD.apk") ;;
            *) die "回滚包文件名与已安装版本 $OLD 不符。" ;;
        esac
        cp "$OLD_FILE" "$PREVIOUS"
        verify_sha "$PREVIOUS" "$OLD_SUM"
    else
        download "$API/tags/$(release_tag "$OLD")" "$WORK/old.json" "旧版本 $OLD 元数据"
        [ "$(jsonfilter -i "$WORK/old.json" -e '@.tag_name')" = "$(release_tag "$OLD")" ] || die '无法预备旧版，原服务未改动。'
        mh=$(jsonfilter -i "$WORK/old.json" -e "@.assets[@.name='SHA256SUMS'].digest") || die '旧版缺少校验清单。'
        ph=$(jsonfilter -i "$WORK/old.json" -e "@.assets[@.name='$name'].digest") || die '旧版缺少回滚包。'
        mid=$(jsonfilter -i "$WORK/old.json" -e "@.assets[@.name='SHA256SUMS'].id") || die '没有旧版清单编号。'
        pid=$(jsonfilter -i "$WORK/old.json" -e "@.assets[@.name='$name'].id") || die '没有旧版包编号。'
        fetch_package "$OLD" "$PREVIOUS" "$mh" "$ph" "$mid" "$pid"
    fi
}
apk_release_key() {
    mkdir -p "$1" || return 1
    cat > "$1/adshield-r4.pem" <<'ADSHIELD_KEY'
-----BEGIN PUBLIC KEY-----
MIIBojANBgkqhkiG9w0BAQEFAAOCAY8AMIIBigKCAYEA3Uh96xPJ0ogzr/8WuHQy
hkPwEeZB98f4TsN2v+0y71Unf+9F8h4L6W4fmYYziwVV92zc7oOzcdeDnInmVt4n
hc/kU9+a+wKenwK28Yuw6HqLuP22zQye82VqTYT0THC20ytHQtHKQI3gKh/JTtkm
PgrPClSh8LogsSNZJIwQRkAogB4Kd7BOaMVdBfFOpU/DeMC5XoNZSf3EU3vIRBB+
Vk0fYNZxUk0qtJHkAmzyT0HqvblUBSFmSXTik0pi9jqAV18pSj0D5TfIW3smpcmg
Ai108IWKi/dWSjfFu65kVKwuMfSbc9ZOQf+wZaFZO3jX5PGyfLDrpbXqRarUuzIf
wCyLbXc2rrO8QwL9ytToYRmHrJKptq9RVaP+IjOT4gqg/Vu4jWJ7fRXln7dp/i9s
QCI2AnONb9HFjXeR+M/HbAgfsy06CGocBIdgL187N0Bv+xyBwesEt0gX6he8nEAr
FyFkvL9p6rU9Tk1HYzUrDdwnXyfgi0qUEodwiTRB8XY1AgMBAAE=
-----END PUBLIC KEY-----
ADSHIELD_KEY
}
package_add() {
    if [ "$PM" = opkg ]; then opkg install "$1"
    elif [ "$1" = "${PREVIOUS:-}" ] && { [ "$OLD" = 0.1.0-r2 ] || [ "$OLD" = 0.1.0-r3 ]; }; then
        # Historical releases predate signing. Only the staged, verified
        # rollback file may use this path, never a new install or update.
        apk --no-network add --allow-untrusted "$1"
    else
        apk --no-network --keys-dir "$WORK/keys" add "$1"
    fi
}
package_del() {
    if [ "$PM" = opkg ]; then opkg remove "$PKG"
    else apk --no-network del "$PKG"; fi
}
service_pid() {
    local pid
    pid=$(ubus call service list '{"name":"adshield"}' 2>/dev/null |
        jsonfilter -q -e '@.adshield.instances.instance1.pid' 2>/dev/null) || return 1
    case "$pid" in ''|*[!0-9]*) return 1 ;; esac
    [ "$(readlink "/proc/$pid/exe" 2>/dev/null)" = "$BIN" ] || return 1
    printf '%s\n' "$pid"
}
running() {
    service_pid >/dev/null
}
stop_service() {
    local previous guard tries=0
    # procd can drop the instance before SIGTERM finishes flushing DNS state.
    # Keep the original PID until the process exits, even if ubus loses it.
    previous=$(service_pid) || previous=''
    guard=$(ubus call service list '{"name":"adshield"}' 2>/dev/null |
        jsonfilter -q -e '@.adshield.instances.dnslink.pid' 2>/dev/null) || guard=''
    case "$guard" in ''|*[!0-9]*) guard='' ;; esac
    if [ ! -x "$INIT" ]; then [ -z "$previous$guard" ]; return; fi
    "$INIT" stop >/dev/null 2>&1 || return 1
    while { [ -n "$previous" ] && [ -d "/proc/$previous" ]; } ||
          { [ -n "$guard" ] && [ -d "/proc/$guard" ]; } || running; do
        if [ "$tries" -ge 22 ]; then
            warn '广告卫士仍在运行，无法安全替换程序或配置。'
            return 1
        fi
        sleep 1
        tries=$((tries + 1))
    done
    if [ -f /var/run/adshield-link/session ]; then
        warn 'DNS 接入还未撤销，请检查 dnsmasq 后再操作。'
        return 1
    fi
    return 0
}
healthy() {
    local tries=0
    while [ "$tries" -lt 12 ]; do
        if running && { [ "$PKG" = adshield-core ] || [ -s "$DATA/admin.json" ]; }; then
            sleep 2
            if running && "$INIT" running >/dev/null 2>&1; then return 0; fi
        fi
        sleep 1
        tries=$((tries + 1))
    done
    return 1
}
remember_state() {
    if [ -n "$OLD" ]; then
        if "$INIT" enabled >/dev/null 2>&1; then WAS_ON=1; fi
        if running; then WAS_UP=1; fi
    fi
}
snapshot() {
    if [ -d "$DATA" ]; then
        if running; then die '服务仍在写入配置，已停止备份，未修改软件包。'; fi
        cp -a "$DATA" "$WORK/config.new" && mv "$WORK/config.new" "$WORK/config" || die '备份配置失败，未修改软件包。'
    fi
}
restore_installation() {
    local current
    if [ "$CHANGING" = 1 ]; then
        stop_service || return 1
        current=$(installed)
        if [ -z "$OLD" ] || [ "$current" != "$OLD" ]; then
            if [ -n "$current" ] || [ -e "$INIT" ] || [ -e "$BIN" ]; then
                package_del >>"$WORK/rollback.log" 2>&1 || return 1
            fi
            if [ -n "$OLD" ]; then
                package_add "$PREVIOUS" >>"$WORK/rollback.log" 2>&1 || return 1
                stop_service || return 1
            fi
        fi
        [ "$(installed)" = "$OLD" ] || return 1
    fi
    if [ "$ACTION" != uninstall ] && [ -d "$WORK/config" ]; then
        if running; then return 1; fi
        if [ -e "$DATA" ]; then mv "$DATA" "$WORK/failed-data" || return 1; fi
        cp -a "$WORK/config" "$DATA" || return 1
    fi
    if [ -n "$OLD" ]; then
        if [ "$WAS_ON" = 1 ]; then "$INIT" enable || return 1
        else "$INIT" disable || return 1; fi
        if [ "$WAS_UP" = 1 ]; then
            if ! running; then "$INIT" start || return 1; fi
            healthy || return 1
        else stop_service || return 1; fi
    elif [ -e "$BIN" ] || [ -e "$INIT" ]; then
        return 1
    fi
    return 0
}
rollback() {
    local bad=0
    warn '操作未完成，正在恢复原有状态。'
    if [ "$PKG" = adshield ]; then luci_rollback || bad=1; fi
    restore_installation || bad=1
    if [ "$bad" = 0 ]; then
        warn '已回滚。保留配置目录及专用服务账号。'
    else
        KEEP=1
        warn "自动回滚未完全成功。请保护并检查私有备份及日志 $WORK，不要重启或公开这些文件。"
    fi
}
finish() {
    local rc="$?"
    trap - EXIT
    trap '' HUP INT TERM
    set +e
    stop_progress
    if [ "$ACTIVE" = 1 ]; then rollback; rc=1; fi
    if [ "$KEEP" = 0 ] && [ -n "$WORK" ]; then rm -rf "$WORK"; fi
    if [ "$LOCKED" = 1 ]; then rmdir "$LOCK" 2>/dev/null; fi
    if [ "$rc" != 0 ]; then warn '操作失败。请根据上方提示处理后重试。'; fi
    exit "$rc"
}
prepare() {
    local size=0 extra=0
    need awk grep tr uname
    platform
    need cp mkdir mktemp rm mv rmdir chmod sleep ubus jsonfilter readlink du df cat
    mkdir "$LOCK" 2>/dev/null || die "已有安装任务。若确认没有任务在运行，请检查 $LOCK。"
    LOCKED=1
    trap finish EXIT
    trap 'exit 1' HUP INT TERM
    WORK=$(mktemp -d /tmp/adshield.XXXXXX) || die '无法创建私有临时目录。'
    if [ "$PKG" = adshield-core ]; then
        case "$ARCH" in aarch64_*|x86_64) ;; *) die '精简版仅提供 ARM64 和 x86_64 包。' ;; esac
        [ -z "$(PKG=adshield installed)" ] || die '检测到完整版，拒绝覆盖。请在独立测试环境使用精简包。'
    elif [ -n "$(PKG=adshield-core installed)" ]; then
        die '检测到精简包，不能混装。卸载精简版请用 uninstall --core。'
    fi
    OLD=$(installed)
    for path in "$BIN" "$INIT" "$DATA"; do
        [ ! -L "$path" ] || die "拒绝修改符号链接 $path。"
    done
    if [ -n "$OLD" ]; then
        valid_version "$OLD" && [ -x "$BIN" ] && [ -x "$INIT" ] || die '现有安装不完整，已停止。'
        [ "$ACTION" = uninstall ] || matches_installed "$OLD" "$("$BIN" -version)" || die '现有程序与软件包记录不符，已停止。'
        say "当前版本：$OLD"
    elif [ -e "$INIT" ] || [ -e "$BIN" ]; then
        die '检测到非包管理器安装的同名程序，已停止。'
    fi
    if [ -e "$DATA" ]; then
        [ -d "$DATA" ] && awk -F: '$1=="adshield" && $3>0 && $4>0 && $6=="/etc/adshield" && $7=="/bin/false"{ok=1} END{exit !ok}' /etc/passwd ||
            die '现有配置目录或服务账号不属于广告卫士，未改动。'
        size=$(du -sk "$DATA" | awk 'NR==1 {print $1}')
        case "$size" in ''|*[!0-9]*) die '无法计算配置备份大小。' ;; esac
    fi
    remember_state
    if [ "$ACTION" = uninstall ]; then return 0; fi
    if [ "$ACTION" = auto-update ]; then
        if [ -z "$OLD" ] || [ "$WAS_ON" != 1 ] || [ "$WAS_UP" != 1 ]; then
            say '自动更新跳过未安装、已停止或未设为开机启动的服务。'
            exit 0
        fi
        if [ ! -e "$LUCI_MENU" ] && [ ! -e "$LUCI_VIEW" ]; then LUCI=0; fi
    fi
    [ "$ACTION" != update ] || [ -n "$OLD" ] || die '尚未安装，请先执行安装命令。'
    need wc sha256sum netstat
    if [ "$PKG" = adshield-core ]; then
        [ -z "$OLD" ] || die '已有精简版，拒绝覆盖或降级。'
        [ -f /lib/functions/network.sh ] && [ -x /sbin/procd ] || die '缺少 procd 或网络函数库。'
        netstat -lntu > "$WORK/ports" || die '无法检查端口。'
        port_info
        if awk '$1~/^(tcp|udp)/ && $4~/:5354$/ {busy=1} END{exit !busy}' "$WORK/ports"; then
            die 'DNS 端口 5354 已占用，请先核对现有服务。'
        fi
        space /tmp $((8192 + size * 2))
        space /usr 16384
        space /etc 2048
        memory_check $((49152 + size))
        return
    fi
    command -v curl >/dev/null || command -v wget >/dev/null || die '请先安装支持 HTTPS 的 curl 或 wget。'
    [ -s /etc/ssl/certs/ca-certificates.crt ] || [ -s /etc/ssl/cert.pem ] || die '缺少 CA 根证书，请先安装 ca-bundle。'
    [ -f /lib/functions/network.sh ] && [ -x /sbin/procd ] || die '缺少 OpenWrt procd 或网络函数库。'
    device_info
    network_info
    if [ "$LUCI" = 1 ]; then
        luci_preflight || die 'LuCI 预检未通过。'
        say 'LuCI 框架和菜单目录检查通过。'
    else
        say '已选择独立控制台，跳过 LuCI 页面。'
    fi
    netstat -lntu > "$WORK/ports" || die '无法检查监听端口。'
    port_info
    if [ ! -f "$DATA/admin.json" ]; then
        if awk '{sub(/%[^:]*:/,":",$4)}
              $1~/^tcp/ && $4~/:8088$/ || $1~/^(tcp|udp)/ && $4~/^(127[.]0[.]0[.]1|0[.]0[.]0[.]0|::|\[::\]|[*]):5354$/ {busy=1} END{exit !busy}' "$WORK/ports"; then
            die '默认管理端口 8088 或本地 DNS 端口 5354 已占用。不会停止其他服务。'
        fi
        if ! awk '$1~/^udp/ {sub(/%[^:]*:/,":",$4); if ($4~/^(127[.]0[.]0[.]1|0[.]0[.]0[.]0|::|\[::\]|[*]):53$/) ok=1} END{exit !ok}' "$WORK/ports"; then
            warn '未发现本机 UDP 53 上游。请在控制台确认转发地址，安装程序不接管 DNS。'
        fi
    fi
    if [ -n "$OLD" ]; then extra=6144; fi
    space /tmp $((8192 + extra + size * 2))
    space /usr 16384
    space /etc 2048
    memory_check $((49152 + extra + size))
}
uninstall() {
    say '正在卸载广告卫士。将保留 /etc/adshield 和专用账号。'
    ACTIVE=1
    if [ "$PKG" = adshield ]; then luci_remove || die '无法安全移除 LuCI 页面。'; fi
    if [ -n "$OLD" ]; then
        stop_service || die '无法停止广告卫士。'
        package_del >"$WORK/remove.log" 2>&1 || { cat "$WORK/remove.log" >&2; die '卸载失败。'; }
        [ -z "$(installed)" ] && [ ! -e "$BIN" ] || die '软件包仍存在，请检查系统包管理器。'
    fi
    ACTIVE=0
    say '卸载完成。请确认客户端不再使用本插件的 DNS 端口。'
}
apply() {
    local current addr dns
    if [ -n "$OLD" ] && [ "$OLD" != "$NEW" ]; then stage_previous; fi
    ACTIVE=1
    if [ "$NEW" != "$OLD" ]; then
        if [ -n "$OLD" ]; then stop_service || die '无法停止旧服务。'; fi
        snapshot
        CHANGING=1
        say "正在安装 $NAME …"
        if ! package_add "$WORK/$NAME" >"$WORK/pkg.log" 2>&1; then
            cat "$WORK/pkg.log" >&2
            die '包管理器安装失败。'
        fi
    else
        say '已是最新版本，核对服务和管理界面，不重复安装软件包。'
    fi
    current=$(installed)
    [ "$current" = "$NEW" ] && [ -x "$INIT" ] && [ -x "$BIN" ] || die '安装后的软件包版本不符。'
    [ "$("$BIN" -version)" = "AdShield $NEW" ] || die '程序版本或架构不符。'
    "$INIT" enable || die '启用开机启动失败。'
    running || "$INIT" start || die '服务启动失败。'
    healthy || die '服务健康检查失败，请核对配置、监听端口和系统日志。'
    if [ "$PKG" = adshield-core ]; then
        "$INIT" running dnslink || die 'DNS 接入守护进程未启动。'
        ACTIVE=0
        say "精简版 $current 已启动，未接管 DNS。请先运行 adshield -dns-check。"
        return
    fi
    if [ "$LUCI" = 1 ]; then luci_install || die 'LuCI 安装失败。'; fi
    addr=$(jsonfilter -i "$DATA/admin.json" -e '@.Settings.web') || die '未读到控制台地址。'
    dns=$(jsonfilter -i "$DATA/admin.json" -e '@.Settings.dnsAddr') || die '未读到 DNS 地址。'
    ACTIVE=0
    say "广告卫士 $current 软件包已安装，服务已启动。尚未验证设备流量。"
    say "控制台：http://$addr/　DNS 监听：$dns"
    case "$addr" in 127.*|'[::1]'*) warn '控制台仅监听本机，请使用 SSH 隧道。' ;; esac
    say '全新安装默认账号 root，初始密码 password。请在可信内网立即改密。原有密码和配置继续有效。'
    say '安装不会自动接管客户端 DNS。请在首页核对最近的设备查询。'
    if [ -x /usr/share/adshield/lan.sh ]; then
        say '可选单设备试用：/etc/init.d/adshield connect 设备IPv4　退出：/etc/init.d/adshield disconnect'
    fi
}
stage_core() {
    NEW=0.2.0
    if [ "$PM" = opkg ]; then NAME="adshield-core_${NEW}_${ARCH}.ipk"
    else NAME="adshield-core-${ARCH}-$NEW.apk"; fi
    [ "${1##*/}" = "$NAME" ] && [ -f "$1" ] && [ ! -L "$1" ] || die "需要可信的本地安装包 $NAME。"
    cp "$1" "$WORK/$NAME" || die '无法暂存精简包。'
    verify_sha "$WORK/$NAME" "$2"
    if [ "$PM" = apk ]; then
        apk_release_key "$WORK/keys" && apk --no-network --keys-dir "$WORK/keys" verify "$WORK/$NAME" ||
            die 'APK 签名校验失败。'
    else
        need tar
        tar -xzOf "$WORK/$NAME" ./control.tar.gz | tar -xzOf - ./control > "$WORK/meta" &&
            grep -Fxq "Package: $PKG" "$WORK/meta" && grep -Fxq "Version: $NEW" "$WORK/meta" &&
            grep -Fxq "Architecture: $ARCH" "$WORK/meta" || die 'IPK 包名、版本或架构不一致。'
    fi
}
undo_dns() {
    [ -f /etc/rc.common ] && [ "$(id -u)" = 0 ] && [ -x "$BIN" ] && [ ! -L "$BIN" ] ||
        die '请在已安装广告卫士的路由器上使用 root 执行。'
    if "$INIT" running dnswatch >/dev/null 2>&1; then
        "$INIT" disconnect || die '单设备接入撤销失败，请检查服务。'
        say '已请求退出单设备试用。'
    else
        "$BIN" -dns-rollback || die 'DNS 撤销未通过验证，保留现状和快照，请检查 dnsmasq。'
    fi
}
main() {
    ACTION=install
    case "${1:-}" in
        install|update|auto-update|check|uninstall) ACTION=$1; shift ;;
        rollback) [ "$#" = 1 ] || die 'rollback 不接受参数。'; undo_dns; return ;;
        upgrade) ACTION=update; shift ;;
        remove) ACTION=uninstall; shift ;;
        help|-h|--help) help_text; return 0 ;;
    esac
    if [ "${1:-}" = --core ]; then
        PKG=adshield-core
        LUCI=0
        shift
        case "$ACTION:$#" in
            uninstall:0) prepare; uninstall ;;
            check:2|install:2)
                prepare
                stage_core "$1" "$2"
                if [ "$ACTION" = check ]; then say '精简包检查通过，未安装。'; else apply; fi ;;
            *) help_text; die '精简版参数不正确。' ;;
        esac
        return
    fi
    while [ "$#" -gt 0 ]; do
        case "$1" in
            --no-luci) LUCI=0; shift ;;
            --rollback-package) [ "$#" -ge 3 ] || die '请提供旧包和可信 SHA-256。'
                OLD_FILE=$2; OLD_SUM=$3; shift 3 ;;
            *) help_text; die "不支持参数 $1。" ;;
        esac
    done
    say '广告卫士 AdShield · SSH 安装工具'
    prepare
    if [ "$ACTION" = uninstall ]; then uninstall; return 0; fi
    choose_release
    if [ "$ACTION" = auto-update ] && [ "$OLD" = "$NEW" ]; then
        say '已是最新正式版，无需下载或重启。'
        return 0
    fi
    fetch_package "$NEW" "$WORK/$NAME" "$MANIFEST_HASH" "$ASSET_HASH" "$SUM_ID" "$PKG_ID"
    if [ "$ACTION" = check ]; then say '下载及兼容性检查通过，未执行安装。'; return 0; fi
    apply
}

main "$@"
