# OpenWrt 与 iStoreOS 手动接入

本页供管理员在维护窗口内按需操作。安装器不执行这些命令。先用串口或可独立访问的 SSH 会话确认能恢复配置。双栈必须同时可用。仅在本机监听，局域网仍由原有解析器接收请求。关闭其他代理的重复 DNS 转发，已有分流、专有规则、多实例和自定义配置须单独审查。

## 一、先测试本机

在 `/etc/adshield/adshield.conf` 手工指定独立上游。普通 IP 可直接填写，也可以用 `tls://dns.google#8.8.8.8,https://cloudflare-dns.com/dns-query#1.1.1.1` 这样的显式列表。该示例仅示范语法，服务没有预设提供商。可用 `[8.8.0.0/16|2606:4700::/32]@` 前缀限定该项匹配的客户子网，至少保留一项不限定地区的上游。该功能使用管理员维护的 GeoIP 网段，不推断地理位置。无公共 ECS 时只走通用组。禁止回送至本机 DNS、代理循环或网关自身接口。多节点定期查询根区 NS 检测健康。

```sh
adshield -check && /etc/init.d/adshield reload_rules
adshield -health
dig @127.0.0.1 -p 5354 ads.example.com A +short
dig @::1 -p 5354 ads.example.com AAAA +tcp +short
dig @127.0.0.1 -p 5354 example.org A +short
dig @::1 -p 5354 example.org AAAA +short
/etc/init.d/adshield stats
logread -e adshield | tail -10
```

示例黑名单依次返回 `0.0.0.0` 和 `::`，正常域名应返回上游的有效记录。每次成功到达监听器的外部请求都计数，内部探针除外。留空上游会造成 `NO_UPSTREAM`，转发超时为 `TIMEOUT`，上游拒绝为 `REFUSED`，上游解析失败为 `SERVFAIL`。`BUSY` 表示并发已满。请求数不增时先查缓存和实际转发路径，DoH、DoT、硬编码 DNS 或分流绕过无法靠本机统计证明。

## 二、管理员选择一种转发方式

先保存当前配置，已有未提交 UCI 变更、上游或多个实例时停止。以下命令使用同一终端，备份目录只供管理员读取。

```sh
set -eu
umask 077
test -z "$(uci changes dhcp)"
test -z "$(uci changes firewall)"
test "$(uci show dhcp | grep -c '=dnsmasq$')" = 1
test -z "$(uci -q get dhcp.@dnsmasq[0].server || true)"
test -z "$(uci -q get dhcp.@dnsmasq[0].serversfile || true)"
backup=$(mktemp -d /root/adshield-net.XXXXXX)
cp -p /etc/config/dhcp /etc/config/firewall "$backup/"
echo "$backup"
```

**固定转发**。此方式没有后备解析器。直接写入的等价 dnsmasq 配置为 `server=127.0.0.1#5354` 与 `server=::1#5354`，同时设置 `no-resolv`。通过 UCI 设置时执行以下命令。

```sh
uci set dhcp.@dnsmasq[0].noresolv='1'
uci add_list dhcp.@dnsmasq[0].server='127.0.0.1#5354'
uci add_list dhcp.@dnsmasq[0].server='::1#5354'
uci commit dhcp
/etc/init.d/dnsmasq restart
```

**可选故障切换**。与上方固定转发二选一。仅用于安装了新版 procd 服务且具备 `serversfile` 支持的系统。允许过滤进程中断时暂时放行，期间后备 DNS 能看到查询。先设置环境变量 `NATIVE_DNS` 为自己已验证的独立 IPv4 或 IPv6 解析器地址，不能填本机、代理回路或 AdShield。不得与另一项 `server` 共用。请先确认该解析器允许处理这些查询。

```sh
: "${NATIVE_DNS:?请先设置独立后备解析器的纯 IP 地址}"
case "$NATIVE_DNS" in ''|*[!0-9a-fA-F:.]*|127.*|::1|0.0.0.0|::) exit 1 ;; esac
grep -q serversfile /etc/init.d/dnsmasq
nslookup example.org "$NATIVE_DNS"
dir=/etc/adshield-failover
mkdir -m 755 "$dir"
touch "$backup/relay-created"
printf '%s\n' "$NATIVE_DNS" >"$dir/native"
printf 'server=%s#53\n' "$NATIVE_DNS" >"$dir/servers"
chmod 600 "$dir/native"
chmod 644 "$dir/servers"
uci set dhcp.@dnsmasq[0].noresolv='1'
uci set dhcp.@dnsmasq[0].serversfile="$dir/servers"
uci commit dhcp
/etc/init.d/dnsmasq restart
/etc/init.d/adshield restart
sleep 5
cat "$dir/servers"
logread -e adshield | tail -12
```

健康检查通过且已配置上游时应出现两条回环规则。监督进程只切换该专用文件，并向实际引用此文件的 dnsmasq 实例发送 HUP。不会修改 UCI 或重启网络。停止服务或工作进程崩溃后切换至后备，procd 重新拉起并通过健康检查后恢复过滤。监督进程本身被强杀、系统断电或上游不可达时不保证切换。不要在生产环境注入故障。

如需按终端放行，优先在可信转发器上为直连设备选用独立路径。默认 `trust_relay=false`。仅当本机转发器能清除客户端伪造信息、按设备分隔缓存或禁用共享缓存时，才可启用 `trust_relay=true`。支持来自回环的完整私网 ECS 和二进制 MAC 元数据，缺少可信标识就无法区分不同终端。不要把转发器的回环 IP 加入例外。公网 ECS 仅保留 IPv4 /24 或 IPv6 /56 以内的前缀，不扩展已有短前缀。

## 三、边界与恢复

从有线和无线设备分别向路由器查询，先将 `ROUTER_IP` 设为局域网解析器地址。

```sh
: "${ROUTER_IP:?请设置局域网解析器地址}"
nslookup ads.example.com "$ROUTER_IP"
nslookup example.org "$ROUTER_IP"
dig @"$ROUTER_IP" ads.example.com AAAA +tcp +short
```

如需禁止来自外网的 DNS 入站，先确认外网区域确实名为 `wan`，不存在优先级更高的放行、端口映射或运营商管理要求。下列规则只限 WAN 到本机，覆盖两种 IP 协议，不接管 LAN 或转发流量。已有入站默认拒绝时通常无需添加。

```sh
test -f "$backup/firewall"
test "$(uci show firewall | grep -c "\\.name='wan'$")" = 1
if uci -q get firewall.adshield_wan_dns >/dev/null; then exit 1; fi
uci set firewall.adshield_wan_dns=rule
uci set firewall.adshield_wan_dns.name='AdShield WAN DNS'
uci set firewall.adshield_wan_dns.src='wan'
uci add_list firewall.adshield_wan_dns.proto='tcp'
uci add_list firewall.adshield_wan_dns.proto='udp'
uci set firewall.adshield_wan_dns.dest_port='53'
uci set firewall.adshield_wan_dns.family='any'
uci set firewall.adshield_wan_dns.target='REJECT'
fw4 check || { uci revert firewall.adshield_wan_dns; exit 1; }
uci commit firewall
/etc/init.d/firewall reload
```

恢复前确认备份后没有其他需要保留的编辑。若终端已关闭，请把 `backup` 设为先前打印的备份目录。按需执行恢复，最后两行只在本次确实安装了防火墙规则时使用。

```sh
set -eu
test -f "$backup/dhcp"
cp -p "$backup/dhcp" /etc/config/dhcp
/etc/init.d/dnsmasq restart
if test -f "$backup/relay-created" && test -d /etc/adshield-failover; then mv /etc/adshield-failover "$backup/relay-disabled"; fi
test -f "$backup/firewall"
cp -p "$backup/firewall" /etc/config/firewall
/etc/init.d/firewall reload
```

UDP 和 TCP 套接字请求各 1 MiB 收发缓冲区。只读检查 `sysctl net.core.rmem_max net.core.wmem_max`。上限偏低时内核可能截断，需由管理员按物理内存单独评估，服务不写 sysctl。

参考 [dnsmasq 手册](https://thekelleys.org.uk/dnsmasq/docs/dnsmasq-man.html)、[OpenWrt 启动脚本](https://github.com/openwrt/openwrt/blob/openwrt-24.10/package/network/services/dnsmasq/files/dnsmasq.init)、[Linux 网络参数](https://docs.kernel.org/admin-guide/sysctl/net.html)和 [OpenWrt firewall4](https://github.com/openwrt/firewall4/blob/master/root/usr/share/ucode/fw4.uc)。
