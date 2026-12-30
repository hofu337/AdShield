#!/bin/sh
# Refresh enabled rule feeds only. The daemon owns ETag/Last-Modified state,
# validates content and publishes or retains the last verified snapshot.
set -eu
PATH=/usr/sbin:/usr/bin:/sbin:/bin
export PATH
service=/etc/init.d/adshield
if [ ! -x "$service" ] || ! grep -q '^refresh_rules()' "$service"; then
    echo '当前启动脚本不支持订阅刷新，请先核对安装版本。' >&2
    exit 1
fi
"$service" running || { echo 'AdShield 未运行，未请求刷新。' >&2; exit 1; }
exec "$service" refresh_rules
