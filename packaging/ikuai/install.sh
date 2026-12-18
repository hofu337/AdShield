#!/bin/sh
# Dedicated, external Linux machine only. Never run on iKuai or OpenWrt.
set -eu
cd "$(dirname "$0")"
sha256sum -c FILES.sha256
[ "$(uname -s)" = Linux ] && [ ! -e /etc/openwrt_release ] && [ -d /run/systemd/system ] && [ "$(id -u)" = 0 ] || {
  echo 'Requires a separate Linux host with systemd, as root.' >&2
  exit 1
}
[ "$(uname -m)" = "$(cat MACHINE)" ] || { echo 'Wrong architecture.' >&2; exit 1; }
app=/opt/adshield
unit=/etc/systemd/system/adshield.service
conf=/etc/adshield-external.conf
backup=/var/backups/adshield
umask 077
valid_ip() {
    printf '%s\n' "$1" | awk -F. '
        NF!=4 || NR!=1 {exit 1}
        {for(i=1;i<=4;i++) if($i!~/^[0-9]+$/ || $i>255 || $i!=int($i) || ($i~/^0./)) exit 1}'
}
check_owned() {
    [ ! -L "$app" ] && [ -f "$app/.adshield-install" ] && [ -f "$unit" ] &&
        [ ! -L "$unit" ] && [ ! -L "$conf" ] && [ -f "$conf" ]
}
case "${1:-}" in
  install)
    [ "$#" = 3 ] || { echo 'install LAN_IP UPSTREAM_IP'; exit 2; }
    [ ! -e "$app" ] && [ ! -L "$app" ] && [ ! -e "$unit" ] && [ ! -L "$unit" ] &&
        [ ! -e "$conf" ] && [ ! -L "$conf" ] && [ ! -e /var/lib/adshield ] || {
        echo 'Existing install or conflicting paths, inspect before proceeding.' >&2; exit 1; }
    valid_ip "$2" && valid_ip "$3" && [ "$2" != "$3" ] || exit 2
    case "$2" in 10.*|192.168.*|172.1[6-9].*|172.2[0-9].*|172.3[0-1].*) ;; *) exit 2 ;; esac
    ip -4 -o addr show | awk -v ip="$2" 'index($4,ip"/")==1{ok=1} END{exit !ok}' || {
        echo 'LAN IP is not assigned on this host.' >&2; exit 1; }
    mkdir -p /opt
    mkdir -m 0755 "$app"
    touch "$app/.adshield-install"
    printf 'AS_WEB=%s:8088\nAS_DNS=%s:53\nAS_UPSTREAM=%s:53\n' "$2" "$2" "$3" > "$conf"
    ;;
  upgrade)
    check_owned || { echo 'Cannot verify existing AdShield deployment.' >&2; exit 1; }
    install -d -m 0700 "$backup"
    snap=$(mktemp -d "$backup/snapshot.XXXXXX")
    echo "Previous deployment stored at $snap"
    cp -p "$unit" "$conf" "$snap/"
    cp -Rp "$app" "$snap/"
    systemctl stop adshield.service
    if [ -d /var/lib/adshield ]; then
        tar -czf "$snap/data.tar.gz" -C /var/lib/adshield . || { systemctl start adshield.service; exit 1; }
    fi
    ;;
  remove)
    check_owned || { echo 'Cannot verify existing AdShield deployment.' >&2; exit 1; }
    systemctl disable --now adshield.service
    rm -f "$unit" "$app/adshield" "$app/.adshield-install"
    systemctl daemon-reload
    echo "Retained data /var/lib/adshield, deployment files $conf and $app/licenses, backups $backup."
    exit 0 ;;
  *) echo 'Usage: ./install.sh install LAN_IP UPSTREAM_IP | upgrade | remove'; exit 2 ;;
esac
deploy() {
    install -m 0755 adshield "$app/adshield.new" &&
        mv -f "$app/adshield.new" "$app/adshield" &&
        cp -R licenses "$app/" &&
        install -m 0644 adshield.service "$unit" &&
        systemctl daemon-reload &&
        systemctl enable --now adshield.service &&
        sleep 6 &&
        systemctl is-active --quiet adshield.service
}
if ! deploy; then
    echo 'Service did not remain active. Inspect journalctl -u adshield.' >&2
    systemctl stop adshield.service || :
    if [ "$1" = upgrade ]; then
        cp -p "$snap/adshield/adshield" "$app/"
        cp -p "$snap/adshield.service" "$unit"
        systemctl daemon-reload
        systemctl start adshield.service
        echo "Previous executable and unit restored. Data snapshot: $snap" >&2
    else
        systemctl disable adshield.service || :
    fi
    exit 1
fi
