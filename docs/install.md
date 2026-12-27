# 路由器部署

安装前保留路由器管理通道和先前软件包。默认账号为 `root`、密码为 `password`，仅属于 AdShield。请在受信任、隔离的局域网进行首次配置并尽快改密。默认 HTTP 不加密，不应直接暴露在访客网络或广域网。可通过管理隧道访问，或在手动启动时指定 `-tls-cert` 和 `-tls-key`。

[下载 0.2.0](https://github.com/hofu337/AdShield/releases/tag/0.2.0) · [按设备与架构选包](targets.md) · [iStore 手动上传 .run](istore.md)

> 以下固定版本链接在该版本正式发布后生效。SSH 安装器只会发现已公开且兼容的版本，无法安装发布草稿。

## SSH 自动安装

在可信网络内以 root 使用 SSH。以下命令下载 [main 分支脚本](../install.sh)，下载成功才执行，退出后清理临时文件。脚本会以管理员权限操作本机，运行前可以先下载审阅。所有安装命令都需能访问 GitHub、正确的系统时间和可信 CA。

| 操作 | 行为 |
|---|---|
| `check` | 检测环境、选择版本、下载并核对安装包，不安装、不启停服务 |
| `install`（默认） | 安装或更新，启用并启动服务，部署 LuCI 管理页 |
| `update` 或 `upgrade` | 更新已有安装，保留配置，不降级。同版本重新校验下载并刷新管理页 |
| `auto-update` | 只升级已启用且运行中的服务，只选正式版本，同版本直接退出 |
| `uninstall` 或 `remove` | 停止并卸载软件包，删除本脚本管理的 LuCI 文件，保留 `/etc/adshield` 和专用服务账号 |

### 先检查

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" check)
```

### 使用 wget

安装

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

升级

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" update)
```

卸载

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" uninstall)
```

### 使用 curl

安装

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

升级

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" update)
```

卸载

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" uninstall)
```

### 可选的脚本校验

以上一键命令会下载 main 分支的最新安装器。若希望固定使用本次测试过的脚本，可执行下面这条命令。它会先核对脚本本身的 SHA-256，再运行 `check` 检测和校验最新兼容安装包。把最后的 `check` 改为 `install` 即可安装。

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/0.2.0/install.sh && echo "b59c840972d074b3ee99e1e2095d18521861ec2e5edf89391990da65550ea954  $s" | sha256sum -c - && sh "$s" check)
```

### 从 r9 升级到 0.2.0

旧版安装器只能识别带修订后缀的标签。请先核对并换用新版脚本，已启用定时更新的设备还需替换 `/root/adshield-install.sh`。升级保留原有订阅。需要新的配对规则时，在“规则订阅”手动添加 [GOODBYEADS 原始地址](https://raw.githubusercontent.com/8680/GOODBYEADS/master/data/rules/dns.txt)，详见[来源选择](engine.md#订阅存储和限制)。

保留 [r9 安装包和校验清单](https://github.com/hofu337/AdShield/releases/tag/v0.1.0-r9)，单独安全备份 `/etc/adshield`，然后按上文运行 `check`。核实候选版本、包架构和管理地址，再执行 `update`。精简固件两步都要加 `--no-luci`。原账号、密码、配置和规则继续使用。升级后运行 `/usr/sbin/adshield -version`、`/etc/init.d/adshield status`，检查原密码登录、放行与拦截，再恢复计划任务。

固定脚本版本只固定安装器。它仍选择最新兼容的 Release。需要指定 0.2.0 时，请按下文的[手动安装与升级](#安装与升级)核验并安装 0.2.0 文件。手动方式需自行备份、回退和维护 LuCI 入口。

### 定时升级

默认仅自动刷新启用的规则订阅，域名索引随订阅重建。核心引擎与程序一同升级。固件识别和安装逻辑在安装器内，定时任务不会自动替换该脚本。软件定时升级由管理员选择启用。将核验过的 0.2.0 脚本保存为 root 独占、其他用户不可写的 `/root/adshield-install.sh`，在现有计划任务中按需加入下面一行。不要用它覆盖已有任务。

```cron
17 4 * * * /bin/sh /root/adshield-install.sh auto-update
```

该任务每天按路由器本地时间 04:17 检查。只对正在运行并已启用开机启动的服务生效，不把无 LuCI 安装转成有 LuCI 安装。更新失败沿用交互式回滚机制。发布签名密钥变化时须重新核对并更新本地安装脚本。卸载后可移除自己添加的这一行。

### 签名策略更新与回退

0.2.0 可单独更新[识别标签](../policies/recognition.json)和 [AI 批量上限](../policies/ai.json)。前者仅用于已有订阅证据的判断，后者只限制每批处理数量。更新不会启用模型、设置服务地址、发送查询记录或直接增删黑白名单。两个通道均须管理员主动执行或添加定时任务。

在已安装 0.2.0 的 OpenWrt 系路由器上按需选择通道。命令中的目录须与服务实际数据目录一致。

```sh
/usr/sbin/adshield -data /etc/adshield -update-policy recognition
/usr/sbin/adshield -data /etc/adshield -update-policy ai
```

程序从本仓库 main 分支的 `policies/` 通过 HTTPS 下载单个文件，超时 25 秒，拒绝重定向和超过 16 KiB 的文件。使用内置[发布公钥](../packaging/openwrt/adshield-r4.pem)核验签名，并检查通道、格式、字段范围和修订号。相同文件不重复写入，内容不同须有更高修订号。校验失败保留当前文件。正在运行的服务每分钟复核一次本地策略并重新加载。

若要定时更新，按需在 root 计划任务中加入对应行，错开软件升级时段。仅在服务已部署且允许联网的设备上启用。策略任务不会检查服务是否开机自启。回退或卸载前先移除相应任务。

```cron
47 4 * * * /usr/sbin/adshield -data /etc/adshield -update-policy recognition
57 4 * * * /usr/sbin/adshield -data /etc/adshield -update-policy ai
```

遇到误判时只回退受影响的通道。回退无需联网，每个通道只保留上一版签名文件。第一次安装策略后回退会恢复程序内置默认值。网页配置恢复、签名策略回退和软件包回滚分别操作。

```sh
/usr/sbin/adshield -data /etc/adshield -update-policy recognition -rollback-policy
/usr/sbin/adshield -data /etc/adshield -update-policy ai -rollback-policy
```

### 安装条件

- 识别 OpenWrt、iStoreOS、Kwrt、ImmortalWrt、FriendlyWrt 的 21.02、22.03、23.05、24.10、25.12 系列正式版、RC、带版本号的快照及单独的 SNAPSHOT 标识。以唯一活动的 opkg 或 apk-tools 3 数据库为准，核对 libc 包、固件架构、CPU 和 MIPS 字节序。未知系列、架构矛盾或同时发现两套活动包数据库时停止。21.02.7 的虚拟机记录限于 OpenWrt x86_64。详见[测试范围](compatibility.md)及[设备清单](targets.md)。
- 预检显示可读取的设备型号、端口占用、已发现的代理服务配置及 procd 运行状态。首次安装若本地 5354 或管理端口 8088 冲突会停止，未发现本机 UDP 53 时会提示核对上游。安装器不会停用其他插件。Kwrt 25.12-SNAPSHOT 若使用 opkg 且 libc 与固件均报告 `aarch64_generic`，应选择对应 IPK。通过预检后仍需实测现有代理与 DNS 路径。
- 要求常规 OpenWrt BusyBox 工具、`jsonfilter`、`ubus`、`sha256sum`、`netstat`、CA 根证书，以及可用的 curl 或支持 HTTPS 和自定义请求头的 wget。默认需要现有 LuCI 框架。没有 LuCI 时，在安装或升级命令的操作名后追加 `--no-luci`，仅使用独立控制台。不会替你刷新软件源、安装整套 Web 服务器或替换其他插件。
- 为 0.2.0 预留 `/usr` 至少 16 MiB，`/etc` 至少 2 MiB，`/tmp` 至少 8 MiB 加两倍配置目录大小。可用内存至少 48 MiB 加一份配置目录大小。已有安装需再为临时空间和可用内存各预留 6 MiB。实际运行还需为订阅、日志和并发查询留余量。
- 使用最新 100 条 GitHub Release 记录，按数字分段比较 `主.次.补丁` 与历史的 `v主.次.补丁-r修订` 标签，手动操作包含预发布版本。仅使用当前仓库、对应平台且已上传的精确文件名和 SHA256SUMS。脚本核对 GitHub 的附件摘要和下载清单，另固定 r3 至 r9 和 0.2.0 清单的 SHA-256。校验失败会在安装前退出。0.2.0 沿用 r4 的 [OpenWrt APK 发布公钥](../packaging/openwrt/adshield-r4.pem)校验签名。IPK 不含独立签名。
- 通过 curl 下载 Release 原始文件，OpenWrt wget 优先使用 GitHub 附件 API 并在传输失败时重试直链。若被限流，请稍后再试。请勿关闭证书验证。仅恢复经过摘要核对的 r2、r3 历史 APK 时使用旧版未签名包兼容路径，不能借此安装新包。

### 控制台与回滚

安装后刷新 **LuCI → 服务 → 广告卫士 AdShield**。页面展示服务状态和开机启动信息，管理操作在 AdShield 独立控制台中完成。登录使用插件账号。若权限不足，页面会显示无法读取状态。自定义了管理地址或端口时使用安装结果打印的地址。LuCI 菜单与前端分别在 `/usr/share/luci/menu.d/luci-app-adshield.json` 和 `/www/luci-static/resources/view/adshield.js`，同名外部文件会阻止覆盖。

跨版本升级前会预先下载并校验旧版包，再停服务、备份配置。旧版本未公开时，请提前准备对应架构旧包和独立可信摘要，否则脚本会在改动服务前停止。`--rollback-package` 指定升级失败时的恢复包，不会主动降级。

下例只适用于已安装 r9 的 x86_64 opkg 设备。先把核验过的 r9 原包放到示例位置，在保存 0.2.0 安装器的目录下执行。其他设备使用对应的旧版本、架构和摘要。

```sh
sh install.sh update --rollback-package /tmp/adshield_0.1.0-r9_x86_64.ipk 03291f7cae0dd5a2809608f1edcbd4a4b0d50696a53ad90129e4398a66ece913
```

安装、服务检查或 LuCI 部署失败时，会尝试移除新装包或恢复旧版本、配置、服务状态及 LuCI 文件。若恢复不完整，终端会打印临时目录位置。目录内可能有口令哈希、令牌和配置，只能由管理员查看。断电或强制终止会中断回滚，重启还会清空临时目录。升级前仍建议离线备份。卸载已安装的版本可直接运行本地保存的 `sh install.sh uninstall`，无需联网，也不会清空配置。

## 手动安装 OpenWrt 系软件包

把[只读检测脚本](../checks/inspect.sh)传到设备，进入脚本目录后运行 `sh inspect.sh`，核实实际包管理器与架构。检查剩余空间至少能容纳解压后的二进制、两代规则和私有数据。小闪存设备优先选用外部 DNS 方案。对照 [OpenWrt 24.10.5 的 rockchip 软件包](https://downloads.openwrt.org/releases/24.10.5/targets/rockchip/armv8/packages/) 和 [25.12 架构目录](https://downloads.openwrt.org/releases/25.12.0/packages/) 选择构建。以设备实际架构输出为准。

| 设备环境 | 检查 | 应用包 |
|---|---|---|
| 使用 opkg 的兼容系统 | `opkg print-architecture` | `packages/openwrt/<架构>/adshield_0.2.0_<架构>.ipk` |
| 使用 apk-tools v3 的兼容系统 | `apk --no-network list --installed libc` 的第二列 | `packages/openwrt/<架构>/adshield-0.2.0.apk` |
| iStoreOS 手动上传 | [核对架构与上传方式](istore.md) | `istore/adshield-istore-0.2.0-<架构>.run` |

同时核对 `grep '^DISTRIB_ARCH=' /etc/openwrt_release` 的结果。`apk --print-arch` 可能只显示处理器类型，不能仅凭 `aarch64` 选包。

本版打包目标为 x86_64、aarch64_generic、aarch64_cortex-a53、aarch64_cortex-a72、aarch64_cortex-a76、arm_cortex-a7_neon-vfpv4、arm_cortex-a15_neon-vfpv4、mips_24kc 和 mipsel_24kc。同一硬件使用不同固件时也需重新核对包架构。不可强制跨架构安装。ARM64 使用同一份 arm64 v8.0 静态程序和不同的包架构字段。MIPS 使用软浮点。无内核模块，无飞牛适配。

### 安装与升级

表中的相对路径适用于完整安装包 ZIP。单独下载的 APK 在文件名中加了架构，安装时使用实际下载的文件名。相同架构的单独下载文件和 ZIP 内原文件内容完全相同。

以下步骤仅用于 IPK 和 OpenWrt APK。iStoreOS 也可选择上述 `.run` 入口，每个架构使用一个文件，内含对应 IPK 和 APK，由安装器选用其中一个。

在可信机器上核对交付的 SHA-256 清单。把对应的一个包及 `packages/openwrt/manage.sh` 传到路由器的私有临时目录。不要从未经核实的镜像同时取得包与校验值。下例变量必须换成实际包和来自可信清单的完整摘要。

```sh
(
set -eu
cd /tmp/adshield-install
echo '8d622b956e87747ecb1ba46fc8f4ace5db61be58a90ac2538359f47131a93276  manage.sh' | sha256sum -c -
pkg=./adshield_0.2.0_x86_64.ipk
sum='249b49486dd0308ad558709cb9e0c92321d1372f7e32c3ba9824d82b752c9afa'
sh manage.sh install "$pkg" "$sum"
# 以后升级使用 sh manage.sh upgrade "$pkg" "$sum"
/etc/init.d/adshield status
logread -e adshield
)
```

脚本需要设备管理员权限。升级前在 /tmp 生成带随机后缀的私有备份，含密码哈希、扩展令牌和模型密钥材料，应在重启前安全转存。手动安装 0.2.0 APK 使用脚本内置公钥及临时密钥目录，不更改软件源或系统信任库。IPK 使用本机 opkg。

安装脚本创建无交互登录的专用账号 adshield、0700 数据目录 /etc/adshield 和 procd 服务。首次启动尝试获取逻辑接口 lan 的私有 IPv4。无私网 IPv4 时尝试 LAN 的 IPv6 ULA 地址，否则仅监听本机。正常情况下访问 `http://路由器局域网地址:8088/`。默认 DNS 使用回环 5354，尝试同时监听 IPv4 和 IPv6，转发到本机 53，默认不接管任何客户端。缺少 dnsmasq、证书信任库或系统时间异常时先补齐对应环境；订阅需要 CA 证书及正确时间。

- 单机验证可先在路由器上查询 127.0.0.1 的 5354 端口。若要从另一台电脑测试，在系统设置明确确认后选择本机私网 IP 和未占用的高端口，并限定试用设备 IP，重启插件后运行 `dig @路由器局域网地址 -p 5354 example.org`。用 `+tcp` 再测试一次。普通系统 DNS 设置常常不支持高端口，不能仅填写路由器 IP 就认定已通过本插件。
- 过滤进程以普通用户运行，保留原有 53 端口。默认安装不改 dnsmasq、DHCP、网关、防火墙或系统 DNS。标准服务另有受限的本地管理进程，用于管理员确认后的 DNS 接入和故障回滚。单设备模式单独维护临时转发规则。对接 AdGuard Home 时应指定现有 DNS 监听地址，避免上游再转发回插件造成环路。
- 管理员可运行 `/etc/init.d/adshield restart`、`stop`、`disable`、`enable`。启停前检查依赖该服务的客户端。监听参数只用于初始化，后续配置从数据目录读取。
- 没有设备管理员权限时，可以把已校验、解包后的 `usr/sbin/adshield` 放到同架构且允许执行的 Linux 工作目录。用 `./adshield -data ./private -web 127.0.0.1:8088 -dns 127.0.0.1:5354 -upstream 127.0.0.1:53` 前台试运行。不会注册服务。
- 卸载前先将试用客户端恢复到原 DNS，再运行 `sh /usr/share/adshield/manage.sh remove`。仅卸载包本身，保留专用账号和 /etc/adshield。需要回退整包时先停服务、保存现状，卸载后使用已核验的旧包并在停服状态恢复对应版本私有目录。备份只应恢复到原设备，先核对归属和权限。

## DNS 接入

1. 首次登录后请改掉默认密码。保留 SSH 管理通道。到 **网络检测 → DNS 接入 → 测试连接**。检查使用真实套接字、dnsmasq 实例配置和 WAN 下发的解析器。DNS 记录类型 A、AAAA 与传输使用 IPv4 或 IPv6 是两个独立问题。
2. 未接入时，5354 默认把未命中的请求发回本机 53。**不要直接往 DHCP/DNS 转发框填入本机 5354**，这会让请求在两端循环。发现已经指回本机的配置时先由原配置管理员撤销冲突。在有 nft 工具的系统上会检查可识别的 53、5354 重定向、DNAT 和 TPROXY 规则，也会检查 DHCP 指定的其他解析器。此检查不会更改第三方规则，无法穷举动态集合、加密 DNS 和应用自带的解析器。自定义转发、未提交的 DHCP 修改、多实例、已识别的运行中代理以及不具备可用上游的环境不会自动接入。
3. 核对显示的路径。点击 **一键修复** 并确认后，服务先在内存目录 `/var/run/adshield-link/` 备份 DHCP 配置、dnsmasq 运行配置和 WAN 解析器。再把 AdShield 的实际出口切换到已验证的独立上游，在当前实例的临时目录添加 `90-adshield.conf`，使用 `no-resolv` 和实际可用的 `127.0.0.1#5354`、`::1#5354`。会重启 dnsmasq，使用它的设备可能短暂无法解析。不会提交 UCI，也不会改写 DHCP 租约、网关和防火墙。不要与单设备试用同时开启。
4. 确认后通过随机 TXT 请求验证本机 53 到 5354 的 UDP 和 TCP 路径。只有成功才显示转发通过。在手机或电脑上使用路由器作为 DNS，访问未缓存的新域名，查看请求数和日志。dnsmasq 缓存命中不产生新转发，转发来源汇总为本机，无法按客户端应用独立规则。订阅数量不代表已载入域名数量，域名为零时请到规则订阅检查证书、时间及更新状态。
5. 再次测试连接后点击 **回滚** 并确认，或停止本服务。回滚只删除本次写入且内容仍一致的片段，重启 dnsmasq，再撤销独立上游，避免用整份旧备份覆盖他人修改。验证失败时自动撤销，持续丢失本机转发或独立上游地址被移除时也会尝试恢复。服务停止、更新或重启后需重新确认。备份在重启路由器后失效。若回滚未完成，请保持 SSH，核对临时片段与备份并由管理员检查 dnsmasq，勿覆盖其他插件的文件。

没有接入路由器 DNS 的设备、自带加密 DNS 的应用、移动数据、缓存和同域内容不在这条链路的保证范围内。浏览器页面元素过滤需单独授权扩展。不要为屏蔽单条广告而封禁整个站点。

## 单设备接入

适用于已安装 0.2.0 且使用默认 DNS 配置的 OpenWrt 系路由器。管理页可访问只说明网页服务可用。打开管理页或使用内置连接测试不会生成客户端拦截记录。

1. 在路由器的 DHCP 租约中找到目标设备的**当前局域网 IPv4**，确认设备直接连接到这个 LAN。建议先固定租约，避免地址转给其他设备。手机应使用这条 Wi-Fi 网络。
2. 保留 SSH 管理通道。以下命令会重启插件，当前网页会话需重新登录。将示例地址替换为目标设备地址，不要填路由器地址。

```sh
/etc/init.d/adshield connect 192.168.1.22
```

3. 在所选设备访问新域名，查看首页和网络检测中该来源的过滤时间。只有相应来源出现真实查询才说明这条路径生效。拦截计数只记录实际命中的规则。不要把整个电商或视频平台加入黑名单。
4. 如出现解析异常、需切换设备或准备更新插件，执行下面的命令退出试用。服务重启或路由器重启也会退出。已建立的连接和缓存可能需要等待过期。

```sh
/etc/init.d/adshield disconnect
```

**范围与限制**

- 逐次只选一个直连私网 IPv4。要求 procd、nftables、ip、netstat、nslookup、ubus、jsonfilter 等工具可用，且 127.0.0.1 的 53 端口可解析 localhost。自定义监听、上游或不匹配的试用设备限制会阻止附加监听。使用其他 DNS 管理软件前请核对自己的转发路径，避免环路。
- 只有显式执行 connect 才建立临时 nftables 表 `ip adshield_trial`。只处理所选来源经 LAN 进入的普通 UDP/TCP 53 查询，转至路由器 LAN IPv4 的 5354。附加监听拒绝其他来源。排除其他私网解析器，保留原有优先级更高的地址转换。未命中规则的查询转给原有本地 53 端口。不会重写网络、DHCP 或防火墙配置文件。
- 接入前检查路由与规则语法。运行期间监测端口、进程和本地上游，异常时撤下转发。看护进程突然退出后，集合元素最多约 25 秒过期，已建立的连接可能继续保留。请以实际解析情况为准。
- 不处理 IPv6 传输、加密 DNS、VPN 隧道内的查询、移动网络、应用内缓存或固定 IP。选择 IPv4 传输的 AAAA 查询仍可经过过滤。已有代理提前接管的流量可能绕过此路径。未验证所有代理组合。DNS 无法单独移除与正常内容共用域名的广告。
- 仅显示最近五分钟内有过滤记录的来源状态。最近过滤与最近拦截的时间可早于五分钟，来自本次服务启动后的记录。使用代理、NAT 或转发器时，看到的来源可能是转发器。

## 构建与验收边界

本次 0.2.0 的 18 个 OpenWrt 安装包由[18 份官方 SDK 的构建流程](sdk.md)生成。旧版固件的历史测试请参阅对应发布记录。安装、升级和内存测试汇总见[验证摘要](compatibility.md)。以下是无需解包 SDK 的通用打包器用法，适用于开发调试。

项目根目录执行以下命令，需要 Go（版本参见 go.mod）、Python 3.9+、apk-tools 3.x，离线安装验证还需要 OpenWrt opkg 主机工具。Linux 普通用户运行 apk mkpkg 时使用 fakeroot 确保包属主为 root。构建脚本会拒绝错误的架构、权限和元数据。

```sh
python3 packaging/build.py --formats ipk
# 全量构建，OPKG 可指向 opkg-cl 的绝对路径
fakeroot python3 packaging/build.py --test-install
```

可通过 `--arches amd64 arm64` 限定目标，或用 `--binaries 路径` 复用 `linux-GOARCH/adshield`。输出默认在 dist。构建在临时目录中逐一比较安装后字节、执行位、卸载以及未归属包的测试数据保留情况。opkg 采用 offline-root，apk 采用独立 root 且禁用安装脚本。此方式不会运行目标架构二进制、修改路由器或验证真实 procd。对外部署前仍需验证目标固件、账户创建、监听冲突、实际联网、升级恢复和长期性能。

### 在 Apple Silicon 上重建主机工具

如 Mac 缺少 apk-tools 与 opkg，可先安装 Xcode Command Line Tools、Go 和 Python 3.9+，再在项目根目录执行下列命令。目录必须尚不存在且路径不含空格。此步骤下载源码并校验 tar.gz 的 SHA-256，主机编译工具仅供本项目打包，不要作为系统包管理器使用。

```sh
sh packaging/build-tools-macos.sh ./local-tools
PATH="$PWD/local-tools/bin:$PATH" python3 packaging/build.py --test-install
```

该脚本采用 [apk-tools 3.0.5](https://github.com/alpinelinux/apk-tools/tree/v3.0.5)，将 mkpkg 生成的属主和组限定为 root，并禁用包内 macOS 扩展属性。打包参数参照 [OpenWrt 25.12 的 package-pack.mk](https://github.com/openwrt/openwrt/blob/openwrt-25.12/include/package-pack.mk)。[opkg-lede](https://github.com/openwrt/opkg-lede/tree/38eccbb1fd694d4798ac1baf88f9ba83d1eac616) 及 [libubox](https://github.com/openwrt/libubox/tree/49056d178f42da98048a5d4c23f83a6f6bc6dd80) 使用 OpenWrt 24.10 分支记录的源码版本。主机工具不打入路由器交付包。可用 ARCHIVE_CACHE 指向预先保存的四份源代码归档目录，BUILD_TOOLS_PREINSTALLED=1 表示直接使用现有 Meson、Ninja 与 CMake 3.x。
