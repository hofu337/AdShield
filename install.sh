#!/bin/sh
# Run from a trusted, unpacked release. Only this service is managed here.
set -eu
umask 077
PATH=/usr/sbin:/usr/bin:/sbin:/bin
export PATH LC_ALL=C
BIN=/usr/sbin/adshield
INIT=/etc/init.d/adshield
DATA=/etc/adshield
MARK=$DATA/.standalone
LOCK=/var/run/adshield-install.lock
FILES='adshield.conf allow.txt block.txt'
action=${1:-install}

die() { echo "错误：$*" >&2; exit 1; }
regular() { [ -f "$1" ] && [ ! -L "$1" ]; }
absent() { [ ! -e "$1" ] && [ ! -L "$1" ]; }

[ "$#" -le 1 ] || die '用法：sh install.sh [check|install|uninstall]'
case "$action" in check|install|uninstall) ;; *) die '用法：sh install.sh [check|install|uninstall]' ;; esac
[ "$(id -u)" = 0 ] && [ -x /sbin/procd ] && [ -f /etc/rc.common ] && [ -r /lib/functions.sh ] ||
    die '需要 root 权限和 OpenWrt 兼容的 procd 服务环境。'
for cmd in awk sha256sum mktemp ubus jsonfilter readlink; do
    command -v "$cmd" >/dev/null || die "缺少 $cmd。"
done

mkdir "$LOCK" 2>/dev/null || die "安装任务锁已存在，请检查 $LOCK。"
stage= installing=0 fresh=0
cleanup() {
    trap - EXIT HUP INT TERM
    set +e
    if [ "$installing" = 1 ]; then
        if [ -x "$INIT" ]; then "$INIT" stop; "$INIT" disable; fi
        rm -f "$BIN" "$INIT"
        echo '安装未完成，已撤销本次程序部署。' >&2
    fi
    if [ "$fresh" = 1 ] && [ ! -d "$DATA/state" ]; then
        for name in $FILES; do rm -f "$DATA/$name"; done
        rm -f "$MARK"
        rmdir "$DATA"
    fi
    if [ -n "$stage" ]; then rm -rf "$stage"; fi
    rmdir "$LOCK"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

# Match this installer's own file pair before invoking or removing anything.
if ! absent "$DATA"; then
    [ -d "$DATA" ] && [ ! -L "$DATA" ] && regular "$MARK" &&
        ls -nd "$DATA" | awk '$1=="drwxr-x---" && $3==0 {ok=1} END{exit !ok}' ||
        die '已有其他版本或非托管配置目录，未改动。'
fi
if ! absent "$BIN" || ! absent "$INIT"; then
    regular "$BIN" && regular "$INIT" && regular "$MARK" &&
        [ "$(sha256sum "$BIN" "$INIT")" = "$(cat "$MARK")" ] ||
        die '已有其他程序、文件缺失或校验不符，未改动。'
    if [ "$action" = uninstall ]; then
        "$INIT" stop
        "$INIT" disable
        rm -f "$INIT" "$BIN"
        echo '已卸载独立服务，保留配置、名单及服务账号。'
        exit 0
    fi
    if [ "$action" = install ]; then die '已安装独立服务。更换版本前请备份配置并卸载。'; fi
elif [ "$action" = uninstall ]; then
    echo '未发现已安装的独立服务。'
    exit 0
fi

# Copy into a private directory before validation. Read only fixed names.
cd "$(dirname "$0")"
regular SHA256SUMS || die '缺少校验清单。'
stage=$(mktemp -d /tmp/adshield.XXXXXX)
for name in adshield adshield.init $FILES; do
    regular "$name" || die "缺少普通文件 $name。"
    cat "$name" > "$stage/$name"
    sum=$(awk -v f="$name" '$2==f || $2=="./" f {if (NF!=2 || ++n>1) exit 1; print $1} END{if(n!=1) exit 1}' SHA256SUMS) ||
        die "校验清单缺少或重复列出 $name。"
    got=$(sha256sum "$stage/$name")
    [ "${got%% *}" = "$sum" ] || die "$name 的 SHA-256 校验失败。"
done
chmod 0700 "$stage/adshield"
[ "$("$stage/adshield" -version)" = 'AdShield 4.0.0' ] || die '程序无法运行或版本不匹配。'
rules=$stage
if [ -d "$DATA" ]; then
    for name in $FILES; do regular "$DATA/$name" || die "保留的 $name 无效。"; done
    rules=$DATA
fi
"$stage/adshield" -check -data "$rules" || die '配置或名单检查失败。'
if [ "$action" = check ]; then echo '文件、程序和配置检查通过。'; exit 0; fi

"$stage/adshield" -preflight -data "$rules" || die '监听检查未通过，未安装。'
# Only root edits the listener and local lists. The worker owns runtime state.
(
    set +u
    . /lib/functions.sh
    gid=$(group_add_next adshield) || exit 1
    case "$gid" in ''|0|*[!0-9]*) exit 1 ;; esac
    user_exists adshield || user_add adshield '' "$gid" 'AdShield DNS' "$DATA" /bin/false || exit 1
    awk -F: -v gid="$gid" '$1=="adshield" && $3>0 && $4==gid && $6=="/etc/adshield" && $7=="/bin/false" {safe=1} END{exit !safe}' /etc/passwd
) || die '无法安全创建或复用服务账号。'
if [ ! -d "$DATA" ]; then
    mkdir "$DATA"
    fresh=1
    for name in $FILES; do
        cat "$stage/$name" > "$DATA/$name"
        chown root:adshield "$DATA/$name"
        chmod 0640 "$DATA/$name"
    done
    chown root:adshield "$DATA"
    chmod 0750 "$DATA"
fi
if absent "$DATA/state"; then
    mkdir "$DATA/state"
    chown adshield:adshield "$DATA/state"
    chmod 0700 "$DATA/state"
fi
[ -d "$DATA/state" ] && [ ! -L "$DATA/state" ] &&
    ls -ld "$DATA/state" | awk '$1=="drwx------" && $3=="adshield" {ok=1} END{exit !ok}' ||
    die '服务状态目录权限异常，未覆盖。'
installing=1
cat "$stage/adshield" > "$BIN"
cat "$stage/adshield.init" > "$INIT"
sha256sum "$BIN" "$INIT" > "$MARK"
chmod 0755 "$BIN" "$INIT"
"$INIT" enable
"$INIT" start
tries=0
until "$INIT" running instance1 >/dev/null 2>&1 && "$BIN" -health -data "$DATA" >/dev/null 2>&1; do
    tries=$((tries+1))
    [ "$tries" -lt 15 ] || die '服务启动失败，请检查配置、监听占用和系统日志。'
    sleep 1
done
"$INIT" stats || die '服务启动失败，请检查配置、端口和系统日志。'
installing=0 fresh=0
echo 'AdShield 独立服务已启动。请核对 /etc/adshield/adshield.conf 中的监听地址与上游设置。'
