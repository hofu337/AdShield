#!/bin/sh
# Deliberately never invokes uci, firewall, dnsmasq, DHCP or network reloads.
set -eu
umask 077
[ -f /etc/openwrt_release ] && [ "$(awk '/^Uid:/ {print $2}' /proc/self/status)" = 0 ] || {
  echo "OpenWrt/Kwrt root terminal required" >&2; exit 1
}
case "${1:-}" in
  install|upgrade)
    [ "$#" = 3 ] || { echo 'Expected package path and SHA256 value' >&2; exit 2; }
    case "$2" in /*) pkg=$2 ;; *) pkg="$PWD/$2" ;; esac
    case "$pkg" in
      *.ipk) command -v opkg >/dev/null ;;
      *.apk) command -v apk >/dev/null ;;
      *) exit 2 ;;
    esac
    [ -f "$pkg" ] && [ "$(sha256sum "$pkg" | cut -d' ' -f1)" = "$3" ] || {
       echo "SHA256 check failed" >&2; exit 1
    }
    if [ -d /etc/adshield ]; then
        [ ! -L /etc/adshield ] || exit 1
        backup=$(mktemp /tmp/adshield-backup.XXXXXX)
        tar -czf "$backup" -C /etc adshield
        echo "Private data backup, copy off volatile storage: $backup"
    fi
    case "$pkg" in
      *.ipk) opkg install "$pkg" ;;
      *.apk) apk --no-network add --allow-untrusted "$pkg" ;;
    esac
    ;;
  remove)
    if command -v opkg >/dev/null && opkg status adshield | grep -q '^Package: adshield$'; then
        opkg remove adshield
    elif command -v apk >/dev/null && apk --no-network info -e adshield; then
        apk --no-network del adshield
    else
        echo 'No managed AdShield installation found.' >&2; exit 1
    fi
    echo 'Preserved /etc/adshield and reserved service account.'
    ;;
  *) echo 'Usage: sh manage.sh install|upgrade PACKAGE SHA256 | remove'; exit 2 ;;
esac
