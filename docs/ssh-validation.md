# r3 SSH 安装器验证记录

本页保留 r3 历史测试数据。当前版本请看 [r6 兼容性与测试](compatibility.md)及 [r6 附件与安装器复验](../checks/README.md#r6-附件与安装器复验)。

验证时间为 2026-12-18 UTC，目标附件为 [v0.1.0-r3](https://github.com/hofu337/AdShield/releases/tag/v0.1.0-r3)。[实测安装脚本](https://github.com/hofu337/AdShield/blob/9e3135d74c1146aee13b1846a41e9df5079201af/install.sh) SHA-256 为 `ab5d919ff8406f1972ce5ed396aadbaa566106a65e68611e439ebf43a0a5f96a`。这一版安装器通过 main 分支单独交付，不改写 r3 历史标签或软件包。

## 下载与完整性

通过 GitHub 公共 API 读取发布状态和附件元数据，独立访问 22 个公开下载地址并逐字节计算 SHA-256，共 159,634,467 字节。8 个 IPK、8 个 OpenWrt APK、2 个爱快外部 Linux 归档、安装包合集、扩展、管理脚本和校验清单的文件名、字节数、摘要全部匹配。r3 清单自身的 SHA-256 为 `10c32d140c766e4566b9f727df031ebb5b18b18faee1df142cea517c0d02d8ae`。附件未签名。[下载验证明细](ssh-r3-assets.json)列出全部附件的公开地址、长度和摘要。

复查时，安装包合集 ZIP 的一次传输中途断开。重新完整下载后，22 项结果与先前验证一致。另一次 curl 断点续传合并后的 ZIP 与本地原件逐字节相同。路由器安装只下载对应架构的单个包，不下载合集。

## 联网 SSH 测试

在三台使用临时磁盘和用户态 NAT 的 OpenWrt 虚拟机中，使用临时密钥经 SSH 登录客体自身的 Dropbear。先下载并比对 main 分支脚本的 SHA-256，再逐条执行[安装说明](install.md)里的完整命令，直接访问 GitHub 获取脚本、发布信息、清单和软件包。没有连接生产路由器。

| OpenWrt | 架构 | 下载工具 | 包格式 | 安装 | 同版更新 | 保留配置卸载 |
|---|---|---|---|---|---|---|
| 24.10.5 | x86_64 | wget | IPK | 通过 | 通过 | 通过 |
| 25.12.0 | x86_64 | curl | APK | 通过 | 通过 | 通过 |
| 25.12.0 | aarch64_generic | wget | APK | 通过 | 通过 | 通过 |

安装和同版更新后检查开机启动、服务进程、局域网地址上的控制台、DNS 查询、LuCI 菜单路由与静态资源。卸载后检查程序和 LuCI 文件已移除。三次操作均比对原有网络、DHCP、防火墙、LuCI 和 uHTTPd 的配置摘要及 dnsmasq 进程号。跨版本升级使用下节的离线环境。

另在 OpenWrt 24.10.5 x86_64 联网虚拟机上通过 SSH 运行[固定脚本并校验散列的命令](install.md#可选的脚本校验)。脚本与安装包均通过 SHA-256 校验，`check` 结束后没有安装服务或 LuCI 文件。

## 无网卡 OpenWrt 测试

每组使用全新虚拟磁盘、2 个虚拟 CPU、384 MiB 内存。重放 GitHub 返回的版本列表和真实 r3 文件，只替换外网下载命令。系统包管理器、启动服务、页面服务器和本地 DNS 都在客体内运行。

| 固件 | 软件包架构 | 包管理器 | 新装 | 从 r2 升级 |
|---|---|---|---|---|
| 22.03.7 | x86_64 | opkg | 通过 | 未测 |
| 23.05.6 | x86_64 | opkg | 通过 | 未测 |
| 24.10.5 | x86_64 | opkg | 通过 | 通过 |
| 24.10.5 | aarch64_generic | opkg | 通过 | 通过 |
| 25.12.0 | x86_64 | apk | 通过 | 通过 |
| 25.12.0 | aarch64_generic | apk | 通过 | 通过 |

- 故意损坏下载包后，10 组都在调用包管理器前停止。
- 在真实安装完成后注入非零返回码。6 组新装恢复到无软件包状态。4 组升级用本机提供且校验过的 r2 旧包恢复原版本，并核对原服务与配置。r2 没有公开的 GitHub Release，此路径使用 `--rollback-package`。
- 正常安装后检查开机启动、服务运行、HTTP 控制台、LuCI 菜单 JSON、Web 服务器返回的 JavaScript，以及 `127.0.0.1:5354` 对 localhost 的实际解析。
- 同版本更新和卸载前后核对 admin.json 与 secret.key 的 SHA-256。检查卸载后服务、二进制文件、菜单和前端文件均已移除。
- 对比 network、dhcp、firewall、luci、uhttpd 配置文件哈希，检查 dnsmasq 进程号不变，原本地解析器仍可用。

### 测试中修复的问题

- r2 的包版本是 `0.1.0-r2`，程序只报告 `AdShield 0.1.0`。安装器现在只对这个旧版本接受省略修订号的输出，仍会拒绝其他版本不符的组合。
- ARM64 虚拟机启动期间，曾在检查原解析器时中断。复测观察到回环接口尚未就绪，以及 `pidof` 短暂列出额外进程。测试现在先确认原解析器可查询且服务进程稳定，再记录 procd 管理的 dnsmasq 进程号。安装、回滚、卸载后均检查原进程和实际应答，避免将服务器地址误当成解析结果。

## 本机回归

Python 共 15 项测试通过，包含安装脚本和 LuCI 的隔离测试。前端与浏览器扩展的 13 项 Node.js 测试通过。Go 模块校验、静态检查、竞态检测测试和本机构建通过。过滤与白名单优先级的 r3 测试见[原有验证报告](validation.md)。

## 适用边界

- iStoreOS 通过模拟固件字段测试。Kwrt、NanoPi R5S、爱快与所有路由器真机均未实测。
- 已检查全部 16 份 OpenWrt 包与脚本选包结果。未在 `aarch64_cortex-a53`、`aarch64_cortex-a72`、`aarch64_cortex-a76`、`arm_cortex-a7_neon-vfpv4`、`mips_24kc` 或 `mipsel_24kc` 的对应平台运行安装器。ARM64 虚拟机为通用 armsr，不代表实机。
- LuCI 状态展示与权限受限的分支通过 Node 模拟 RPC 测试。网页在路由器真机上的交互、断电恢复和第三方插件组合仍需单独验证。

## 复验

以下命令仅适用于保留该版安装器、校验清单和测试脚本的[历史源码](https://github.com/hofu337/AdShield/tree/9e3135d74c1146aee13b1846a41e9df5079201af)根目录。附件验证需要外网。其余单元测试使用隔离临时目录，LuCI 的 JavaScript 测试需要 Node.js。

```sh
python3 -B checks/verify_release_assets.py --report /tmp/adshield-r3-assets.json
python3 -B -m unittest discover -s checks -p 'test_*.py'
node --test web/_test.mjs checks/browser.test.mjs
go mod verify
go vet ./...
ADSHIELD_DIG=1 go test -count=1 -race ./...
go build -trimpath -o /tmp/adshield-check .
```

镜像来源与散列见[测试说明](../checks/README.md)及[镜像清单](../checks/VM-SHA256SUMS)。设置 VM_IMAGES 为存放原版内核与根文件系统的目录，准备 QEMU。下例的 release 是按 GitHub 独立附件名存放的目录，releases.json 是仅含 r3 的 API 列表快照。不要把合集解压后的多层目录当成独立附件目录。

```sh
python3 -B checks/installer_vm.py 25.12.0 arm64 release releases.json --fetch wget
python3 -B checks/installer_vm.py 24.10.5 amd64 release releases.json --fetch curl --upgrade-from previous-r2/packages
```
