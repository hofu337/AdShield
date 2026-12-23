#!/bin/sh
# Optional single-client trial. No UCI writes, no router-originated redirects.
set -eu
export LC_ALL=C
table=adshield_trial
client=${2:-}
router=${3:-}
device=${4:-}
fail() { echo "$*" >&2; exit 1; }
validate() {
    case "$device" in ''|*[!a-zA-Z0-9_.-]*) return 1;; esac
    for ip in "$client" "$router"; do
        case "$ip" in
            *[!0-9.]*) return 1;;
            10.*|192.168.*|172.1[6-9].*|172.2[0-9].*|172.3[0-1].*) ;;
            *) return 1;;
        esac
        echo "$ip" | awk -F. 'NF!=4{exit 1} {for(i=1;i<=4;i++)if($i!~/^(0|[1-9][0-9]?[0-9]?)$/ || $i>255)exit 1}' || return 1
    done
    [ "$client" != "$router" ] && ip -4 route get "$client" | awk -v d="$device" -v r="$router" '
        $2=="dev" && $3==d {for(i=4;i<NF;i++)if($i=="src" && $(i+1)==r)ok=1}
        END {exit !ok}'
}
rules() {
    # Existing destination NAT takes precedence. Never match OUTPUT or
    # other private resolvers on the LAN. Only the named source is eligible.
    cat <<RULES
create table ip $table
add set ip $table clients { type ipv4_addr; flags timeout; timeout 25s; }
add chain ip $table incoming { type nat hook prerouting priority -90; policy accept; }
add rule ip $table incoming iifname "$device" ip saddr @clients ip daddr != $router ip daddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 127.0.0.0/8, 169.254.0.0/16, 224.0.0.0/3 } return
add rule ip $table incoming iifname "$device" ip saddr @clients udp dport 53 counter dnat to $router:5354
add rule ip $table incoming iifname "$device" ip saddr @clients tcp dport 53 counter dnat to $router:5354
RULES
}
ready() {
    local pid
    pid=$(ubus call service list '{"name":"adshield"}' | jsonfilter -q -e '@.adshield.instances.instance1.pid') || return 1
    case "$pid" in ''|*[!0-9]*) return 1;; esac
    [ "$(readlink "/proc/$pid/exe")" = /usr/sbin/adshield ] || return 1
    netstat -lnptu 2>/dev/null | awk -v lan="$router:5354" -v pid="$pid/" '
        index($NF,pid)==1 && $4==lan {if ($1=="tcp") t=1; if ($1=="udp") u=1}
        END {exit !(t && u)}' || return 1
    nslookup localhost 127.0.0.1 >/dev/null 2>&1
}
case "${1:-}" in
    check|watch) validate || fail '需要同一 LAN 直连网段中一台设备的私网 IPv4。';;
    *) exit 2;;
esac
for cmd in nft netstat nslookup ubus jsonfilter readlink; do
    command -v "$cmd" >/dev/null || fail "缺少 $cmd，未接入。"
done
if [ "$1" = check ]; then
    nft list table ip "$table" >/dev/null 2>&1 && fail '同名表已存在。请先核实接入状态。'
    nslookup localhost 127.0.0.1 >/dev/null 2>&1 || fail '原 DNS 未就绪。'
    rules | nft -c -f -
    exit
fi
# The timed element expires even on SIGKILL. Refresh it atomically so
# existing TCP and UDP connections are not disturbed by rule replacement.
trap 'exit 0' INT TERM HUP
owned=0
cleanup() {
    if [ "$owned" = 1 ]; then nft delete table ip "$table" 2>/dev/null || :; owned=0; fi
}
trap cleanup EXIT
while :; do
    if validate && ready; then
        if [ "$owned" = 0 ]; then
            rules | nft -f -
            owned=1
        fi
        printf 'flush set ip %s clients\nadd element ip %s clients { %s }\n' "$table" "$table" "$client" | nft -f -
    else
        cleanup
    fi
    sleep 5
done
