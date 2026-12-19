#!/bin/sh
# Deliberately never invokes uci, firewall, dnsmasq, DHCP or network reloads.
set -eu
umask 077
[ -f /etc/openwrt_release ] && [ "$(awk '/^Uid:/ {print $2}' /proc/self/status)" = 0 ] || {
  echo "OpenWrt/Kwrt root terminal required" >&2; exit 1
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
      *.apk)
        keys=$(mktemp -d /tmp/adshield-keys.XXXXXX)
        trap 'rm -rf "$keys"' EXIT
        apk_release_key "$keys"
        apk --no-network --keys-dir "$keys" verify "$pkg"
        apk --no-network --keys-dir "$keys" add "$pkg" ;;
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
