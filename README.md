# 广告卫士 AdShield

AdShield 是 Linux ARM64 独立 DNS 过滤服务。一个程序提供 UDP 和 TCP 查询处理、IPv4 与 IPv6 记录过滤、本地黑白名单、规则订阅、设备例外、智能观察和网页控制台。

**只有发到 AdShield 的 DNS 查询才会被过滤。** 默认安装、启动、升级和卸载均不修改固件、内核、系统默认 DNS、防火墙、网关或 `dnsmasq`。仅当管理员手工启用专用故障切换时，监督进程才会切换专用列表并通知匹配的解析器。默认只在本机监听，默认上游留空。请先配置并测试上游，再让需要过滤的客户端使用该服务。

[正式发行记录](https://github.com/hofu337/AdShield/releases) · [双栈配置与故障切换](docs/network.md) · [测试范围](docs/verification.md)

[下载 ARM64 安装包、对应源码与 SHA256SUMS](https://github.com/hofu337/AdShield/releases/tag/4.0.0)。从旧版升级前，请先备份配置，核对双栈回环监听与独立上游。

## 安装（ARM64 独立服务）

先用 `uname -m` 确认目标为 `aarch64` 或 `arm64`。以下两种方式任选一种。请在空目录中操作，保留原有配置和安装包。不要在当前服务目录里解压新版。

### 独立目录运行

使用具备该目录写权限的普通账号，从官方 Releases 获取 ARM64 归档与同版 `SHA256SUMS`。以下命令仅校验所选附件，任一步失败都会停止。

```sh
set -eu
url=https://github.com/hofu337/AdShield/releases/download/4.0.0
pkg=adshield-4.0.0-linux-arm64.tar.gz
wget -O "$pkg" "$url/$pkg"
wget -O SHA256SUMS "$url/SHA256SUMS"
awk -v name="$pkg" '$2==name {print; n++} END {if(n!=1) exit 1}' SHA256SUMS > selected.sha256
sha256sum -c selected.sha256
mkdir -m 700 AdShield
tar -xzf "$pkg" -C AdShield
cd AdShield
./adshield -data ./config -check
./adshield -data ./config -console
./adshield -data ./config
```

最后一条命令在前台运行，退出时请发送终止信号或按 Ctrl+C。需要开机启动时可使用下方独立安装包。控制台地址由 `-console` 根据当前配置打印。在本机浏览器打开，默认免密直连。管理远端机器时优先使用可信的 SSH 隧道，并保持浏览器访问地址和程序输出一致。

**免密模式下，能访问控制台的人都能管理服务。** 在「系统设置 → 登录」启用密码登录，设置新密码后用 `root` 和新密码重新登录。关闭密码登录需要验证当前密码。管理账号独立于系统账号。控制台使用 HTTP，请勿直接暴露到公网。

### OpenWrt 与 iStoreOS 命令行安装

需要 Linux ARM64、procd、ubus、jsonfilter、tar、sha256sum 和可信 CA。依赖齐全时无需包管理器。使用 opkg 的固件可运行 `opkg update`，再按需运行 `opkg install ca-bundle curl` 或 `opkg install ca-bundle wget-ssl`。其他固件使用配套软件源。不要关闭证书校验。

下面的在线下载步骤仅适用于已发布版本。在可信环境核对发行页和摘要，进入同一终端执行下一节校验。

```sh
set -eu
cd /tmp
url=https://github.com/hofu337/AdShield/releases/download/4.0.0
for f in AdShield-4.0.0-linux-arm64.run SHA256SUMS; do
    if command -v curl >/dev/null; then
        curl -q -fL --proto '=https' --proto-redir '=https' -o "$f" "$url/$f"
    else
        wget -O "$f" "$url/$f"
    fi
done
```

### 手动上传与安装

在具有 `procd`、`ubus` 和 `jsonfilter` 的 ARM64 系统上，将 独立安装包 与同版 `SHA256SUMS` 上传到 `/tmp`，以管理员身份执行。安装器仅管理自身服务，已有其他安装或冲突时停止。

```sh
set -eu
cd /tmp
pkg=AdShield-4.0.0-linux-arm64.run
awk -v name="$pkg" '$2==name {print; n++} END {if(n!=1) exit 1}' SHA256SUMS > selected.sha256
sha256sum -c selected.sha256
sh "$pkg" check
sh "$pkg" install
adshield -health
adshield -console
```

安装器创建或复用专用账号。监督进程负责升级和进程管理，DNS 与控制台以低权限账号运行。配置位于 `/etc/adshield`，运行状态位于其 `state` 子目录。旧插件配置不会被自动导入或覆盖。

### 手动配置与过滤验证

归档使用 `config/adshield.conf`，托管服务使用 `/etc/adshield/adshield.conf`。初始配置如下。

```ini
listen=loopback
console=loopback
upstream=
trust_relay=false
```

- `listen=loopback` 固定启用双栈回环。旧配置如绑定局域网或自定义 DNS 端点，升级前请手工迁移，预检不通过时不会自动接管。控制台仍可独立指定私网地址。需要外部设备使用过滤，请按[手动接入指南](docs/network.md)配置可信转发器。
- `upstream` 由管理员填写可信 DNS 的 IP 或完整端点，不能直接或间接指回 AdShield。留空时仍可拦截，其他请求包括白名单域名会返回 `SERVFAIL`，记录 `NO_UPSTREAM`。
- `allow.txt` 和 `block.txt` 每行一个域名，支持 hosts 格式和 `||example.org^`，子域一并匹配。两份文件都要有有效规则。白名单优先。先在同目录完成编辑和校验，保持原属主与读写权限，再原子替换。控制台维护的规则和订阅另存于 `state`。
- 归档可用 `./adshield -data ./config -health` 检查服务。向监督进程发送 `HUP` 重载上游和名单，发送 `USR1` 输出计数。托管服务可执行以下命令。

```sh
adshield -check && /etc/init.d/adshield reload_rules
/etc/init.d/adshield stats
logread -e adshield | tail -10
```

使用允许自定义目标的 DNS 客户端向 **AdShield 实际监听地址** 查询 `ads.example.com`。默认示例名单应使 A 返回 `0.0.0.0`、AAAA 返回 `::`。填入有效上游后再查询 `example.org`，核对控制台的请求数和拦截数。内置检测探针不计入真实业务查询。

请求数为零时先核对客户端目标、缓存、加密 DNS 和代理分流。`TIMEOUT` 表示上游未按时回应，`REFUSED` 表示对方拒绝，`SERVFAIL` 表示解析失败。先查运行日志，再对照上游可用性和名单。DNS 无法可靠分离同域名的广告与正文。

## 规则、缓存与维护

全新安装只启用 HaGeZi。按照可用预算选择 Pro、Multi 或 Lite，内存紧张时保留已有快照。旧配置延续已选来源。国内源和自定义源分别管理，默认关闭。依次检查全局白名单、内置精确保护与 `@@` 例外、手动黑名单、启用的订阅。未命中时放行。订阅的普通主机行按来源语义处理，明确的 `||` 子树和 HaGeZi 通配清单匹配子域。保留原有敏感域名保护。40 位哈希筛选后复核完整域名，使用 AdGuard urlfilter 验证后缀和例外。CNAME 仅沿响应里可达的链检查，原始请求与命中跳点在日志中分列。

合并同键回源请求。正缓存最多 131072 项，过期后最多 30 秒内可返回零 TTL 并异步刷新。NXDOMAIN 单独存放，最多 65536 项，不返回过期响应。本地拦截不会写入负缓存。正负缓存均按需分配。每次使用缓存仍执行当前裁决。内存治理按服务预算的七成和八成五分级回收，间隔至少一分钟。

规则页提供 SHA-256、去重率与上一份快照回滚。后台已定期检查。需要自定 Cron 时，从同一已校验的独立归档提取 `update/adshield-cron-update.sh`，复制到管理员拥有的 `/usr/sbin/adshield-cron-update`，设为仅管理员可执行。把下行加入管理员 Crontab，避免重复配置。

```cron
19 4 * * * /usr/sbin/adshield-cron-update
```

服务复用 ETag 与 Last-Modified，仅更新启用的订阅，组合清单会同时检查两份内容。更新失败保留已校验版本。Cron 不安装软件。旧安装若只换了二进制，旧启动脚本不支持该命令，请使用内置定时更新。日志中的常规查询保留在内存，审计和服务事件写入 `state/dns/events.log`，达到 50 MiB 时轮转压缩，归档保留七天。诊断导出仅含汇总数据。控制台写请求使用同源校验、会话防伪令牌与 `X-Requested-With: XMLHttpRequest`。登录前尚无会话，仍须携带该请求头。

## 升级（保留配置与黑白名单）

点击标题栏地球图标左侧的圆形更新按钮，或进入「系统设置 → 软件更新」。默认每天检查正式版，可关闭或立即检查。红点表示有可用版本。**仅在点击下载安装并确认目标版本后才下载升级。** 更新器核对 GitHub 发行摘要、SHA-256 清单、ARM64 程序和版本。校验失败时保留当前服务。

替换前将程序和配置目录备份到配置目录旁的 `config-backups` 或 `/etc/adshield-backups`，每次生成带时间戳的 `.bak` 目录。更新只替换程序。新进程启动后核对进程、版本及 DNS 监听，失败时自动恢复旧程序并复查健康状态。升级后刷新页面，启用密码时重新登录。

**命令行升级** 适用于后续发布的更高版本。先从同一官方发行页下载新归档和清单并核对来源。停止当前 AdShield，在原独立目录中运行。预先将 `NEXT` 设为目标纯数字版本，`DOWNLOAD` 设为下载目录绝对路径。

```sh
: "${NEXT:?请设置更高版本}" "${DOWNLOAD:?请设置下载目录}"
./adshield -data ./config -upgrade "$NEXT" \
  -archive "$DOWNLOAD/adshield-$NEXT-linux-arm64.tar.gz" \
  -sums "$DOWNLOAD/SHA256SUMS" &&
./adshield -data ./config
```

托管服务可按以下方式操作。命令行升级仅临时启动进程用于验证，结束后仍需按原方式启动。失败时请核对回滚提示和备份位置。

```sh
: "${NEXT:?请设置更高版本}" "${DOWNLOAD:?请设置下载目录}"
/etc/init.d/adshield stop || exit 1
rc=0
adshield -service -upgrade "$NEXT" \
  -archive "$DOWNLOAD/adshield-$NEXT-linux-arm64.tar.gz" \
  -sums "$DOWNLOAD/SHA256SUMS" || rc=$?
/etc/init.d/adshield start || exit 1
exit "$rc"
```

### 备份与回滚演练

在测试机上停止服务，执行 `umask 077`，用 `tar -czf "/root/adshield-$(date +%Y%m%d-%H%M%S).bak" /etc/adshield /usr/sbin/adshield /etc/init.d/adshield` 保存私有副本并拷到受控位置。先用追加无效字节的副本验证摘要拒绝，再在隔离机用启动失败的测试归档验证自动恢复。核对 `adshield -version`、`adshield -health` 和两份名单的摘要。演练时不要动正在提供解析的实例。升级时若旧配置指回本机，须先改为独立上游。

## 卸载与旧版清理

先按接入指南恢复解析路径。若手工添加过 Cron，先移除该条目和对应脚本。独立目录运行时停止进程，核实退出后移除自行创建的启动项。备份 `config` 后只清理本次解压的独立目录。托管服务请用安装包卸载。

```sh
sh ./AdShield-4.0.0-linux-arm64.run uninstall
```

卸载会停止服务、禁用自启动并移除匹配的程序与启动脚本，保留配置、黑白名单和服务账号。历史备份可能包含密钥。先核对目录、版本、大小和保留需求，确认后再逐项清理。请勿递归删除系统配置目录。

## 多代理互斥启停与防冲突联动

使用 KWall、OpenClash、PassWall、PassWall2 或 Open-Box 时，建议按需选择主代理，切换时**先停旧、清残留、再启新**。只处理已确认属于旧插件的残留，避免多个插件同时抢占 DNS。AdShield 不会替你修改其他服务。

国内外广告规则统一在 AdShield「规则订阅」管理。代理侧可关闭重复广告过滤，核对转发方向，避免代理与 AdShield 相互回送。直连设备可继续使用原有解析路径。需要过滤的设备须显式选择 AdShield，按设备设置例外需要服务能看到真实客户端地址。

## 构建与许可

使用 `go.mod` 指定的 Go 工具链、Python 3 和 Node.js，在项目根目录执行 `go test -race ./...`、`node --test web/_test.mjs` 和 `./build-release.sh 4.0.0`。发布目录为 `release-4.0.0/`，两个包共用同一个静态 ARM64 程序。脚本只清理自己的临时目录，其他版本文件须先核对再删除。

包含 urlfilter 的组合程序按 [GPL 第三版](licenses/urlfilter@v0.23.4.txt) 分发。分发二进制时须同步提供对应源码及构建依赖。见[组件声明](licenses/NOTICE.txt)。

[原有 MIT 许可](LICENSE) · [第三方许可](licenses/) · [上游 esp32-c3-adblock](https://github.com/M-Abozaid/esp32-c3-adblock) · [原始版权声明](engine/LICENSE.esp32-c3-adblock)
