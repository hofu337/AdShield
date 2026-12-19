#!/bin/sh
# Read-only. Never source system files or print resolver addresses.
export LC_ALL=C
printf 'kernel=%s\narch=%s\n' "$(uname -s)" "$(uname -m)"
if [ -r /etc/openwrt_release ]; then
  grep -E '^DISTRIB_(ID|RELEASE|TARGET|ARCH)=' /etc/openwrt_release
else
  echo 'openwrt_release=unknown'
fi
for tool in opkg apk dnsmasq AdGuardHome; do
  if command -v "$tool" >/dev/null 2>&1; then echo "$tool=found"; else echo "$tool=unknown"; fi
done
if [ -r /proc/meminfo ]; then
  grep -E '^Mem(Total|Available):' /proc/meminfo
elif [ "$(uname -s)" = Darwin ]; then
  printf 'memory_bytes=%s\n' "$(sysctl -n hw.memsize 2>/dev/null || echo unknown)"
else
  echo memory=unknown
fi
df -k / | awk 'NR==2 { print "root_available_KiB=" $4 }'
if command -v netstat >/dev/null && [ "$(uname -s)" = Linux ]; then
  netstat -ln 2>/dev/null | awk '
    $1 ~ /^(tcp|udp)/ && $4 ~ /:(53|5354|8088)$/ {split($4,a,":");print "bound=" $1 "/" a[length(a)]}
    END {if (!NR) print "listeners=unknown"}'
else
  echo listeners=unknown
fi
