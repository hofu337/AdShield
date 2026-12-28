# 只运行 DNS 过滤

**先确认流量经过哪里。** 刚安装时，客户端通常只问 dnsmasq 的 53 端口。AdShield 虽然已监听 5354，也可以一直显示零请求。仅凭这个数字，设备的实际 DNS 路径、广告来源和是否使用 DoH 都未核实。

本分支提供可选的 `adshield-core` 测试包。复用原引擎，使用本地名单，不开管理页、不拉订阅、不运行观察或 AI 建议。随包只有 4 条黑名单示例和 1 条白名单示例。需要原来的网页、订阅或在线更新时请保留完整版。两个包共用服务名和数据目录，安装器会拒绝混装。请在独立测试环境验证，勿直接卸载在用的完整版。

## 现场验证与恢复，最多三步

仅供已装**本分支精简包**的管理员。旧发行包没有这些命令。选择一个方案，保留 SSH 会话。临时全网接入会重启 dnsmasq，可能短暂中断解析。有直连例外、其他 DNS 插件或代理时，先看下面的单设备方案。

1. 在路由器执行 `adshield -dns-check`。只有检查通过、确认允许全网临时接入后才执行 `adshield -dns-apply`。检查发现代理、端口冲突、DNS 重定向、自定义配置或上游不可达时停止，不强行改写。不要手动把 dnsmasq 上游指回默认使用它的 AdShield。

2. **在目标电脑**查询一个未缓存的子域，使用这台电脑自己的 DNS 设置。也可在路由器上给同一命令末尾加 `127.0.0.1`，这只能证明本机 53 的路径。

   ```sh
   nslookup "probe-$(date +%s).ads.example.com"
   ```

   预期 A 返回 `0.0.0.0`，AAAA 返回 `::`。在路由器上取计数，检查 `requests` 和 `total` 是否一起增加。重复测试时更换子域，dnsmasq 可能缓存结果。一个命令可发起多种查询。

   ```sh
   /etc/init.d/adshield stats && sleep 1 && logread -e adshield | grep 'DNS {' | tail -2
   ```

3. 路由器执行 `sh ./install.sh rollback`。若已移除脚本，全网模式用 `adshield -dns-rollback`，单设备模式用 `/etc/init.d/adshield disconnect`。前者撤销本次临时转发并复查 53，后者重启 AdShield 退出试用。再用新域名复查。不要覆盖其他人后来修改的 DHCP 配置。

## 有直连例外时

只把**需要过滤**的一台设备接入，其他来源保持原路径。将第 1 步的全网接入换成 `/etc/init.d/adshield connect 192.168.1.22`，把地址换成已核实的直连 LAN 客户端 IPv4。若已有代理 DNS 规则，先核对其优先级和端口，勿叠加接管。全网接入和单设备试用不可同时用。

[单设备脚本](../../packaging/openwrt/lan.sh)只在 LAN 入站匹配指定源的 TCP/UDP 53，DNAT 到路由器 LAN 地址的 5354。排除其他私网解析器及路由器自身发起的请求。试用限 IPv4，nft 集合元素有 25 秒超时。守护正常时会刷新，重启退出。单设备试用时请在被选设备发起测试，路由器本机查询不会命中这条 DNAT。

需要长期分组时，应按设备分配不同的解析路径，并同时检查 IPv4 DHCP 和 IPv6 RA、DHCPv6。全网经 dnsmasq 转发时引擎看到回环地址，无法依靠它识别原客户端。DNS 例外不改变代理路由。请勿截获 443 或把 TLS 流量改送普通 DNS 端口。

## 看到什么，下一步查哪里

| 现象或状态 | 解释与处理 |
| --- | --- |
| `no53`、`port`、`loop` | [接入检测](../../dnslink.go)根据 dnsmasq 实际监听的协议栈分别检查 53 和 5354 的 UDP、TCP。双栈需同时通过 `127.0.0.1#5354` 与 `::1#5354`。核对端口归属。接入前先从 WAN 选择独立上游，排除本机地址。 |
| `custom`、`proxy`、`bypass`、`wan` | 存在自定义配置、活动代理、另行下发的 DNS 或重定向风险，或找不到可用上游。保留原设置，核对 DHCP、IPv6 和分流。每个状态只说明检测到的条件。 |
| `requests` 不动 | 用新域名对比电脑默认 DNS 与路由器 53。仅后者增长时排查缓存、硬编码 DNS、加密 DNS、VPN 或旁路由。链路外请求数不可观测，不能把零请求计成一次绕过。内部 TXT 链路探测不计入广告统计。 |
| `unmatched` 增长、`total` 不动 | 成功处理但未匹配，检查域名是否在名单和白名单范围内。白名单命中另行放行，`excluded` 表示到达引擎但跳过过滤。失败不会计作成功拦截。广告和内容共用同一个域名、已缓存素材或应用直连 IP 时，DNS 无法单独消除广告。 |
| `dnsErrors.TIMEOUT`、`REFUSED`、`SERVFAIL` | 分别表示上游未及时回答、明确拒绝、解析失败。检查路由和连通性、上游访问权限、上游解析状态。超时对客户端返回 SERVFAIL，以引擎计数区分原因。未出现的错误项不会输出。 |
| `BUSY`、`TRANSPORT`、`INVALID_REPLY`、`WRITE_FAILED` | 排查并发过高或循环、上游地址和端口、答非所问、客户端断连。[转发器](../../engine/dns.go)单次上限 2 秒，含截断转 TCP 总计最多 4 秒。并发槽为 128，低内存为 32。 |
| `changed`、`backup`、`reverted`、`restoreFailed` | 依次为检测后配置改变、快照失败、验证失败已回退、仍未恢复。最后一种请保留 SSH 及私有快照，检查 dnsmasq 日志和临时文件，再重试撤销。 |

接入写入前在 `/var/run/adshield-link/` 保存 DHCP、dnsmasq、额外配置及解析器快照。唯一的转发改动为 dnsmasq 临时目录中的 `90-adshield.conf`，不写 `/etc/config/dhcp`。先切换独立上游，再添加临时转发，并从 53 与 5354 发随机 TXT 验证。接入验证失败会回退。运行中上游从解析器列表消失或链路连续两次核查失败会触发撤销。撤销只移除内容仍匹配的临时文件，复查 53 后才释放独立上游。保留 IP 但上游失联仍需关注 TIMEOUT。临时快照不跨重启。

## 本地规则

[allow.txt](allow.txt) 和 [block.txt](block.txt) 放在 `/etc/adshield/`。一行一个域名，允许 hosts 行、`||域名^`、白名单 `@@||域名^`、注释、大小写和尾点。[加载器](../../engine/local.go)会去重并拒绝空表、坏行和符号链接。每份最多 5 MiB、16 万个不同域名。按标签边界查找父域，先检查全部白名单，再检查黑名单。40 位哈希只作索引，命中仍复核完整域名。

例如封锁 `ads.example.com`，放行 `safe.ads.example.com` 及其子域。保留现有文件后，在精简版路由器上用下面的命令替换一份已备妥的完整名单。先在同一目录校验临时文件，成功才改名。两份同时修改时先分别校验并替换，再统一重载一次。磁盘上的两次改名独立，内存中两张表一起切换。切勿直接截断正在使用的文件。

```sh
(
  set -eu
  cd /etc/adshield
  t=$(mktemp .block.XXXXXX)
  trap 'rm -f "$t"' EXIT
  cat /tmp/block.new > "$t"
  adshield -check-list block.txt < "$t"
  chown adshield:adshield "$t"
  mv -f "$t" block.txt
  /etc/init.d/adshield reload_rules
  sleep 1
  logread -e adshield | tail -5
)
```

重载失败时继续使用旧表。先修复磁盘文件再重启，启动时缺少任一表或校验失败会拒绝监听。精简版没有远程订阅和自动添加域名。

## 安装与删减清单

精简包只面向使用原生 opkg 或 apk 的 ARM64、x86_64 环境。使用同一份候选包目录中的脚本，先核验可信渠道取得的 SHA-256。将 `pkg` 和 `sum` 设为实际文件路径与对应的 64 位小写摘要。切勿直接用目标文件现算的值代替可信摘要。

```sh
sh ./install.sh check --core "$pkg" "$sum"
sh ./install.sh install --core "$pkg" "$sum"
```

卸载前先退出临时接入，执行 `sh ./install.sh uninstall --core`，保留配置及服务账号。省略 `--core` 会走完整版流程。DNS 撤销不降级软件。完整版从已撤下的旧版本升级时，需要可信同版本旧包配合 `--rollback-package`，缺包则停止，不绕过校验。

**以下为精简部署可省项。直接从共享仓库删除为高风险。** 这条命令只列出跟踪文件。生成精简包时由构建标签和打包白名单排除，不需要执行 rm。

```sh
git ls-files -- extension/ policies/ policy.go policy_test.go advice_test.go models.go routers.go routers_test.go web/ images/ packaging/sdk/ packaging/assets.py packaging/devices.py packaging/istore.py packaging/release.py packaging/sign_policy.py packaging/targets.py packaging/targets.json checks/browser.test.mjs checks/content-dom.js checks/ui.cjs
```

| 从精简交付中省去 | 依赖和风险 |
| --- | --- |
| `extension/`、浏览器检查 | 只处理浏览器页面，全量附件生成器和浏览器测试仍依赖它。 |
| `policies/`、`policy*.go`、`models.go`、`advice_test.go` | 精简入口不加载签名策略与建议服务。完整版仍有签名验证、隐私与请求预算测试，保留这些测试。 |
| `web/`、`images/`、`routers*.go`、界面检查 | 不提供网页、趋势图、远程路由管理。完整版嵌入网页资源。 |
| 多平台目录、设备目录生成、SDK 发布与 iStore 上传封装 | 精简包仅按 ARM64 与 x86_64 生成原生包，跳过 ARMv7、MIPS 等。原发布矩阵仍供完整版使用。 |

共享的 `engine/`、入口与配置、`runtime.go`、`dnslink.go`、`packaging/build.py`、OpenWrt 服务脚本和签名公钥、Go 模块校验、许可及回滚逻辑均保留。完整构建仍用原入口。精简入口在 [main_core.go](../../main_core.go)。

### 复验

```sh
go test -race ./...
go test -race -tags dnscore ./...
python3 -B packaging/build.py --core --formats ipk --test-install
python3 -B checks/lan_vm.py dist/core/openwrt/x86_64/*.ipk --core --loss
```

打包需要相应宿主包管理工具，APK 另需匹配项目公钥的签名密钥。虚拟机使用 [验证说明](../../checks/README.md) 中的 QEMU 与已校验镜像。两台客机只通过私有套接字互通，第二台模拟 LAN 客户端和可控上游。计数取实际请求，缓存、系统后台请求以及 A、AAAA 分开查询都会影响总数。

### 本分支验证边界

| 范围 | 实际结果 |
| --- | --- |
| OpenWrt 24.10.5 opkg、25.12.0 apk，各含 x86_64 和 aarch64_generic | 4 组隔离 QEMU 测试通过。核对坏摘要拒装、正常安装、双栈 UDP/TCP 解析、白名单、黑名单、空表重载保护、手动撤销、切换 WAN 解析器后自动恢复、卸载保留规则。网络、DHCP、防火墙文件摘要不变。 |
| 同网段不同来源地址 | 在上述 x86_64 IPK、ARM64 APK 上，指定 IPv4 查询网关及硬编码普通 DNS 得到拦截响应，另一源地址解析正常。一个客户端虚拟机模拟两个地址。 |
| 本地可控上游 | 6 个 UDP 请求中，黑名单 1、白名单 1、正常未命中 1，另有 TIMEOUT、REFUSED、SERVFAIL 各 1。仅黑名单计入拦截。 |
| ARM64 Cortex-A53、A72、A76 的 IPK 和 APK | 编译及离线包管理器安装、文件、卸载检查通过。未核实这些子架构的系统启动及真机运行。 |
| iStoreOS、实际部署设备、电脑网页及手机 App | 本次精简包的真机拦截效果未核实。未测试长期负载、生产代理共存或真实加密 DNS。 |

既有 Git 提交、发布记录和完整版升级路径保持独立。精简包为本分支候选构建，没有发布至稳定更新通道。
