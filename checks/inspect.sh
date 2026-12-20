#!/bin/sh
# Read-only. Never source system files, dump ubus objects, or print addresses or serials.
export LC_ALL=C
kernel=$(uname -s)
cpu=$(uname -m)
printf 'kernel=%s\narch=%s\n' "$kernel" "$cpu"
if [ -r /etc/openwrt_release ]; then
  grep -E '^DISTRIB_(ID|RELEASE|TARGET|ARCH)=' /etc/openwrt_release | tr -d '\000-\011\013-\037\177'
else
  echo 'openwrt_release=unknown'
fi
if [ -r /etc/os-release ]; then
  grep -E '^(ID|VERSION_ID|OPENWRT_BOARD|OPENWRT_ARCH)=' /etc/os-release | tr -d '\000-\011\013-\037\177'
fi
for tool in opkg apk dnsmasq AdGuardHome ubus jsonfilter netstat curl wget sha256sum; do
  if command -v "$tool" >/dev/null 2>&1; then echo "$tool=found"; else echo "$tool=unknown"; fi
done
if [ "$kernel" = Linux ] && [ -f /etc/rc.common ]; then
  if [ "$cpu" = x86_64 ]; then
    for field in sys_vendor product_name board_vendor board_name; do
      file="/sys/class/dmi/id/$field"
      if [ -r "$file" ]; then
        awk -v key="$field" 'NR==1 {gsub(/[[:cntrl:]]/, " "); print key "=" substr($0,1,128)}' "$file"
      fi
    done
  fi
  model=$(ubus call system board 2>/dev/null | jsonfilter -q -e '@.model' 2>/dev/null)
  if [ -z "$model" ] && [ -r /tmp/sysinfo/model ]; then model=$(cat /tmp/sysinfo/model); fi
  printf '%s\n' "${model:-unknown}" | awk 'NR==1 {gsub(/[[:cntrl:]]/, " "); print "model=" substr($0,1,128)}'
  if [ -s /usr/lib/opkg/status ] && [ -s /lib/apk/db/installed ]; then
    echo database=ambiguous
  elif [ -s /usr/lib/opkg/status ]; then
    echo database=opkg
    opkg status libc 2>/dev/null | awk '$1=="Architecture:" {print "libc_arch=" $2}'
  elif [ -s /lib/apk/db/installed ]; then
    echo database=apk
    apk --no-network list --installed libc 2>/dev/null | awk '$1~/^libc-[0-9]/ {print "libc_arch=" $2}'
  else
    echo database=unknown
  fi
  if [ -s /www/luci-static/resources/luci.js ] && [ -s /www/luci-static/resources/rpc.js ] &&
     [ -d /usr/share/luci/menu.d ] && [ -d /www/luci-static/resources/view ]; then
    echo luci=found
  else
    echo luci=incomplete
  fi
  for name in dnsmasq netifd uhttpd nginx passwall passwall2 openclash open-box openbox open_box \
      adguardhome AdGuardHome mosdns smartdns homeproxy nikki sing-box https-dns-proxy; do
    [ -f "/etc/init.d/$name" ] || [ -f "/etc/config/$name" ] || continue
    printf 'service_entry=%s\n' "$name"
  done
  for dir in /tmp /usr /etc; do
    df -k "$dir" | awk -v dir="$dir" 'END {if (NF>=3) print dir "_available_KiB=" $(NF-2)}'
  done
fi
if [ -r /proc/meminfo ]; then
  grep -E '^Mem(Total|Available):' /proc/meminfo
elif [ "$kernel" = Darwin ]; then
  printf 'memory_bytes=%s\n' "$(sysctl -n hw.memsize 2>/dev/null || echo unknown)"
else
  echo memory=unknown
fi
df -k / | awk 'END {if (NF>=3) print "root_available_KiB=" $(NF-2)}'
if command -v netstat >/dev/null && [ "$kernel" = Linux ]; then
  netstat -lntu 2>/dev/null | awk '
    $1 ~ /^(tcp|udp)6?$/ && $4 ~ /:(53|5354|8088)$/ {port=$4; sub(/^.*:/,"",port); if (!seen[$1,port]++) print "bound=" $1 "/" port}
    END {if (!NR) print "listeners=unknown"}'
else
  echo listeners=unknown
fi
