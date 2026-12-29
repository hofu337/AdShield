# 广告卫士 AdShield

AdShield 是 Linux ARM64 独立 DNS 过滤服务。一个程序提供 UDP 和 TCP 查询处理、IPv4 与 IPv6 记录过滤、本地黑白名单、规则订阅、设备例外、智能观察和网页控制台。

**只有发到 AdShield 的 DNS 查询才会被过滤。** 安装、启动、升级和卸载均不修改固件、内核、系统默认 DNS、防火墙、网关或 `dnsmasq`，也不替你启停其他插件。默认只在本机监听，默认上游留空。请先配置并测试上游，再让需要过滤的客户端使用该服务。

[下载 0.3.0](https://github.com/hofu337/AdShield/releases/tag/0.3.0) · [发行记录](https://github.com/hofu337/AdShield/releases) · [测试范围](docs/verification.md)

## 安装（ARM64 独立服务）

先用 `uname -m` 确认目标为 `aarch64` 或 `arm64`。以下两种方式任选一种。请在空目录中操作，保留原有配置和安装包。不要在当前服务目录里解压新版。

### 独立目录运行

使用具备该目录写权限的普通账号，从官方 Releases 获取 [ARM64 归档](https://github.com/hofu337/AdShield/releases/download/0.3.0/adshield-0.3.0-linux-arm64.tar.gz) 与 [SHA256SUMS](https://github.com/hofu337/AdShield/releases/download/0.3.0/SHA256SUMS)。以下命令仅校验所选附件，任一步失败都会停止。

```sh
set -eu
url=https://github.com/hofu337/AdShield/releases/download/0.3.0
pkg=adshield-0.3.0-linux-arm64.tar.gz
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

### OpenWrt 兼容的 procd 服务

在具有 `procd`、`ubus` 和 `jsonfilter` 的 ARM64 系统上，将 [独立安装包](https://github.com/hofu337/AdShield/releases/download/0.3.0/AdShield-0.3.0-linux-arm64.run) 与同版 `SHA256SUMS` 下载到同一目录，以管理员身份执行。安装器仅管理自身服务，已有其他安装或冲突时停止。

```sh
set -eu
pkg=AdShield-0.3.0-linux-arm64.run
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
```

- `listen` 和 `console` 可分别填写回环或私网 IP。可用 `IP:端口` 或 `[IPv6]:端口` 指定完整端点。更改监听后只重启 AdShield。遇到占用提示时检查现有代理、过滤服务和本机地址。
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

## 卸载与旧版清理

先让使用该服务的客户端切换至可用解析器。独立目录运行时停止进程，核实退出后移除自行创建的启动项。备份 `config` 后只清理本次解压的独立目录。托管服务请用安装包卸载。

```sh
sh ./AdShield-0.3.0-linux-arm64.run uninstall
```

卸载会停止服务、禁用自启动并移除匹配的程序与启动脚本，保留配置、黑白名单和服务账号。历史备份可能包含密钥。先核对目录、版本、大小和保留需求，确认后再逐项清理。请勿递归删除系统配置目录。

## 多代理互斥启停与防冲突联动

使用 KWall、OpenClash、PassWall、PassWall2 或 Open-Box 时，建议按需选择主代理，切换时**先停旧、清残留、再启新**。只处理已确认属于旧插件的残留，避免多个插件同时抢占 DNS。AdShield 不会替你修改其他服务。

国内外广告规则统一在 AdShield「规则订阅」管理。代理侧可关闭重复广告过滤，核对转发方向，避免代理与 AdShield 相互回送。直连设备可继续使用原有解析路径。需要过滤的设备须显式选择 AdShield，按设备设置例外需要服务能看到真实客户端地址。

## 构建与许可

使用 `go.mod` 指定的 Go 工具链、Python 3 和 Node.js，在项目根目录执行 `go test -race ./...`、`node --test web/_test.mjs` 和 `./build-release.sh 0.3.0`。发布目录为 `release-0.3.0/`，两个包共用同一个静态 ARM64 程序。脚本只清理自己的临时目录，其他版本文件须先核对再删除。

[MIT 许可](LICENSE) · [第三方许可](licenses/) · [上游 esp32-c3-adblock](https://github.com/M-Abozaid/esp32-c3-adblock) · [原始版权声明](engine/LICENSE.esp32-c3-adblock)
