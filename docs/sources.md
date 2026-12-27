# AdShield 0.2.0 的上游来源与复验材料

[主项目](../README.md) 使用 [MIT 许可证](../LICENSE)，版权归 AdShield contributors。下列第三方代码保留各自的许可与署名。固件、SDK、测试镜像和在线规则仅列明来源与校验依据，安装包不含这些归档。判断兼容性请查看[验证报告](compatibility.md)和[设备状态](targets.md)。

## iStore 安装封装

[生成脚本](../packaging/istore.py)使用 [Makeself 2.5.0](https://github.com/megastep/makeself/tree/release-2.5.0)，版权归 Stephane Peter，GPL-2.0-or-later。构建归档的 SHA-256 为 `705d0376db9109a8ef1d4f3876c9997ee6bed454a23619e1dbc03d25033e46ea`。每份 `.run` 附原始脚本、模板和 COPYING。[构建复验与 iStore 上游链接](istore.md)列出具体步骤。

## 过滤引擎的移植

上游为 [M-Abozaid/esp32-c3-adblock，提交 263a907386bedfe6cdbb834227dbc0ce42c6c50c](https://github.com/M-Abozaid/esp32-c3-adblock/tree/263a907386bedfe6cdbb834227dbc0ce42c6c50c)。保留 [Copyright (c) 2026 zed，MIT](../engine/LICENSE.esp32-c3-adblock) 及[随包许可副本](../licenses/esp32-c3-adblock.txt)。

- 从上游 `src/main.cpp` 移植 40 位 FNV-1a、分桶和二分查找。[索引代码](../engine/index.go)合并不同来源的重复域名，保留各来源标志。哈希相同或命中缓存时仍逐字核对完整域名。[碰撞测试](../engine/index_test.go)覆盖真实同哈希域名。
- 从 `tools/build_blocklist.py` 和对应测试移植域名、hosts 和部分 AdGuard 规则的解析与去重。原二进制表只保存哈希，缺少完整域名，无法直接导入。订阅更新沿用条件请求和校验后替换的做法，见[更新实现](../engine/subscriptions.go)。
- DNS 转发与应答使用 Go 实现，保留自定义规则、暂停和设备统计。路由器端不依赖 Arduino、GPIO、Flash 分区或 ESP32 配网与固件升级代码。详见[逐项迁移对照](engine.md#上游代码与验证)。

## 过滤行为与来源配置参考

- [AdGuard Home 源码](https://github.com/AdguardTeam/AdGuardHome/tree/36a052686c3f75b4f122d61d190e04d007413aa0)采用 [GPL 第三版](https://github.com/AdguardTeam/AdGuardHome/blob/36a052686c3f75b4f122d61d190e04d007413aa0/LICENSE.txt)。对照其 `internal/dnsforward/filter.go` 检查请求、响应与别名的处理边界，在原有 Go 引擎内独立实现相应检查。没有复制 GPL 源码、打包上游二进制或启用另一套解析器。
- [Adguard-Home-For-Magisk-Mod 源码](https://github.com/liuzq2002/Adguard-Home-For-Magisk-Mod/tree/f9947c6c904e0c295eeb9f02b656de978dc94c4c)的 DNS 规则和例外来源配对用于[订阅实现](../engine/curated.go)。保留 [MIT 许可及 liuzq2002 的版权声明](../licenses/Adguard-Home-For-Magisk-Mod.txt)。仅使用原站 HTTPS 地址。未引入移动系统框架、特权脚本、透明重定向或其预置的规则文件。

## 依赖与版本

构建使用 [Go 1.27.5](https://go.dev/dl/#go1.27.5)。保留 [Go Authors 的 BSD 三条款许可](../licenses/Go.txt)及[专利授权](../licenses/Go-PATENTS.txt)。下表的版本取自 [go.mod](../go.mod)，可用 [go.sum](../go.sum) 和 `go mod verify` 核对模块。提交链接取自本次下载的模块元数据，只有标签记录的模块按版本列出。

| 模块 | 版本与上游 | 用途 | 保留的许可 |
|---|---|---|---|
| github.com/miekg/dns | [v1.1.68 · 54c180d](https://github.com/miekg/dns/tree/54c180dc19ce2b2cf1500b51f3c640d1c25272d7) | DNS 报文、查询和服务端 | [BSD 三条款，Go Authors 与 Miek Gieben](../licenses/dns@v1.1.68.txt) |
| golang.org/x/crypto | [v0.62.0 · e3d827e](https://go.googlesource.com/crypto/+/e3d827ec689428c63f8691979ac3058a4b1a4cb9) | bcrypt 密码校验 | [BSD 三条款](../licenses/crypto@v0.62.0.txt) |
| golang.org/x/net | [v0.65.0 · 58ee280](https://go.googlesource.com/net/+/58ee280cb858adbec19a82a7ed60523faa49953b) | 公共后缀判断、监听连接数限制 | [BSD 三条款](../licenses/net@v0.65.0.txt) |
| golang.org/x/sys | [v0.51.0 · 705e4ff](https://go.googlesource.com/sys/+/705e4ffdf943cc1b235b125c5665d767d9e58a57) | 间接依赖 | [BSD 三条款](../licenses/sys@v0.51.0.txt) |
| golang.org/x/mod | [v0.24.0](https://go.googlesource.com/mod/+/refs/tags/v0.24.0) | 间接依赖 | [BSD 三条款](../licenses/mod@v0.24.0.txt) |
| golang.org/x/sync | [v0.14.0](https://go.googlesource.com/sync/+/refs/tags/v0.14.0) | 间接依赖 | [BSD 三条款](../licenses/sync@v0.14.0.txt) |
| golang.org/x/tools | [v0.33.0](https://go.googlesource.com/tools/+/refs/tags/v0.33.0) | 间接依赖 | [BSD 三条款](../licenses/tools@v0.33.0.txt) |

`x/net/publicsuffix` 生成表记录的 [Public Suffix List 数据版本为 d6c92f1](https://github.com/publicsuffix/list/blob/d6c92f1bbb7433e5db7b8405c25d4035fb8ff376/public_suffix_list.dat)。前端测试使用 [jsdom 27.2.0](https://www.npmjs.com/package/jsdom/v/27.2.0) 与 [@napi-rs/canvas 1.2.1](https://www.npmjs.com/package/@napi-rs/canvas/v/1.2.1)，均在[测试锁文件](../checks/package-lock.json)中记录为 MIT。路由器运行时无需 Node.js。

## 订阅、策略与安装包

三个默认订阅通过 HTTPS 分别下载，进入同一索引。下列版本来自测试原文的文件头，保存的 [RULE-SHA256SUMS](../checks/RULE-SHA256SUMS) 对应原始字节。订阅地址会滚动更新，当前下载的内容可能不同。项目保留订阅地址和测试摘要，原始规则的使用与再分发遵循各自的许可。

| 来源与在线文件 | 测试快照 | 许可与范围 |
|---|---|---|
| [AWAvenue 秋风广告规则](https://github.com/TG-Twilight/AWAvenue-Ads-Rule) · [原文](https://raw.githubusercontent.com/TG-Twilight/AWAvenue-Ads-Rule/main/AWAvenue-Ads-Rule.txt) | `awa.txt` · 1.7.9-release | [作者许可](https://github.com/TG-Twilight/AWAvenue-Ads-Rule/blob/main/LICENSE) · 使用支持的域名规则 |
| [HaGeZi Multi LIGHT](https://github.com/hagezi/dns-blocklists) · [域名文件](https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/light-onlydomains.txt) | `hgz.txt` · 2026.1216.1503.25 | [作者许可](https://github.com/hagezi/dns-blocklists/blob/main/LICENSE) · 包括广告、跟踪及遥测域名，按精确域名匹配 |

新增 [GOODBYEADS](https://github.com/8680/GOODBYEADS) 的 [DNS 列表](https://raw.githubusercontent.com/8680/GOODBYEADS/master/data/rules/dns.txt)和[配套例外](https://raw.githubusercontent.com/8680/GOODBYEADS/master/data/rules/allow.txt)。可选 [shiyi](https://github.com/liuzq2002/shiyi) 的[广告列表](https://raw.githubusercontent.com/liuzq2002/shiyi/main/shiyi-block.txt)和[配套例外](https://raw.githubusercontent.com/liuzq2002/shiyi/main/shiyi-allow.txt)。只在运行时下载，遵循各来源的许可。上表记录原有两份固定回归样本，本次在线结果见[验证记录](compatibility.md)。

重复内容只算一份证据。订阅命中、自动学习与手动规则分别管理，白名单优先。[引擎说明](engine.md)列出可解析语法、保护条件与限制。

本仓库的[识别标签](../policies/recognition.json)和 [AI 批量参数](../policies/ai.json)为两个独立的数据文件，初始修订均为 1。[策略加载器](../policy.go)使用[内置公钥](../packaging/openwrt/adshield-r4.pem)核对签名、通道和字段。AI 连接由用户选配，策略文件不含第三方模型权重或 API 密钥。

[SSH 安装器](../install.sh)从 [AdShield Releases](https://github.com/hofu337/AdShield/releases) 选择与活动包管理器和完整包架构匹配的附件，核对 GitHub 摘要、[发布清单](../SHA256SUMS)及下载文件。0.2.0 和 r5 至 r9 的 OpenWrt APK 另验包签名。r2、r3 的历史未签名 APK 仅供相应旧版升级失败后恢复已校验的原包。

## 构建与隔离测试使用的固件

[OpenWrt 正式版](https://downloads.openwrt.org/releases/)和 [SNAPSHOT](https://downloads.openwrt.org/snapshots/targets/) 的虚拟机输入见 [VM-SHA256SUMS](../checks/VM-SHA256SUMS)。打包使用 OpenWrt 24.10.5 与 25.12.0 的 18 个 SDK，详见[构建方式](sdk.md)、[目标与文件名](../packaging/sdk/targets.tsv)及 [SDK 校验表](../packaging/sdk/SDK-SHA256SUMS)。[设备目录](devices.md)列出各版官方 `profiles.json`。目录收录仅表明上游提供该固件目标。

| 固件与下载目录 | 输入及原始校验依据 | 测试环境 |
|---|---|---|
| [Kwrt 25.12-SNAPSHOT x86/64](https://dl.openwrt.ai/releases/25.12/targets/x86/64/) | `profiles.json` 中的整盘镜像和 SHA-256，文件名日期 12.18.2026，固件修订 12.17.2026 | x86_64 整盘 |
| [Kwrt 25.12-SNAPSHOT rockchip/armv8](https://dl.openwrt.ai/releases/25.12/targets/rockchip/armv8/) | `profiles.json` 中 NanoPi R5S 的根文件系统归档和 SHA-256，修订 12.18.2026 | R5S 用户空间配 OpenWrt 25.12.0 通用 ARM64 内核 |
| [iStoreOS 25.12.6 x86_64](https://fw.koolcenter.com/iStoreOS/x86_64/) | 修订 2026112721，下载时的 `version.latest.v2` 中记录了整盘文件名和 SHA-256 | x86_64 整盘 |
| ImmortalWrt 24.10.5 · [x86/64](https://downloads.immortalwrt.org/releases/24.10.5/targets/x86/64/) · [armsr/armv8](https://downloads.immortalwrt.org/releases/24.10.5/targets/armsr/armv8/) | r33805-7c4e882aaf6f，各目录的 `sha256sums` | 对应架构的原版内核与 ext4 根文件系统 |
| ImmortalWrt 25.12.0 · [x86/64](https://downloads.immortalwrt.org/releases/25.12.0/targets/x86/64/) · [armsr/armv8](https://downloads.immortalwrt.org/releases/25.12.0/targets/armsr/armv8/) | r37854-4b24da3b4c5c，各目录的 `sha256sums` | 对应架构的原版内核与 ext4 根文件系统 |
| [FriendlyWrt-2026-10-13](https://github.com/friendlyarm/Actions-FriendlyWrt/releases/tag/FriendlyWrt-2026-10-13) · R5S/R5C 系列 | Release 的两个 `images-*.tgz` 附件和 API 的 `digest`。24.10 与 25.12 归档内的系统分别报告 OpenWrt 24.10.4、25.12.5 | 仅使用厂商用户空间，分别搭配 OpenWrt 24.10.5、25.12.0 通用 ARM64 虚拟机内核 |

ImmortalWrt 部分文件通过[中国科学技术大学](https://mirrors.ustc.edu.cn/immortalwrt/)与[南京大学](https://mirrors.nju.edu.cn/immortalwrt/)镜像获取，均逐项与项目发布目录的摘要核对。[衍生版校验表](../checks/derivative-SHA256SUMS)包含 ImmortalWrt 的四对原始文件和 FriendlyWrt 的两个压缩归档，共 10 项。只校验原始下载文件，解包后的可写盘和未完成的下载分片不在表内。

另三份 Kwrt 与 iStoreOS 输入沿用 [r4 验证记录](https://github.com/hofu337/AdShield/blob/v0.1.0-r4/docs/compatibility.md) 中的原始镜像，摘要如下。滚动目录可能已替换旧文件。

| 文件名 | SHA-256 |
|---|---|
| kwrt-12.18.2026-x86-64-generic-squashfs-combined.img.gz | `5607c0489d6d27aac9a6fe13538aee536542ae6bc602eb4b160e31ceb1f23f2c` |
| kwrt-12.18.2026-rockchip-armv8-friendlyarm_nanopi-r5s-targz-rootfs.tar.gz | `8b91df6515e7571064d8be51ec381dc5199d23c0cea7b0dfc812da36aa22858d` |
| istoreos-25.12.6-2026112721-x86-64-squashfs-combined.img.gz | `da562d907bd3fbbece1a9dc54eccec74031f81a3ce7ee73ac588f8223bfda32f` |

从源码根目录执行以下命令。将 `IMAGES` 指向存放上述 10 个同名文件的目录。macOS 可将 `sha256sum` 换成 `shasum -a 256`。

```sh
IMAGES=/path/to/derivative-images
SUMS="$PWD/checks/derivative-SHA256SUMS"
(cd "$IMAGES" && sha256sum -c "$SUMS")
```

摘要可核对复验输入是否相同。镜像与包管理器测试在无网络适配器的 QEMU 客机内进行，下载环节回放本地附件和元数据。实际联网下载、真机硬件和厂商驱动须分别验证。复验步骤见[验收工具说明](../checks/README.md)。

## AdMask 审核

核对了 [ilxp/admask-openwrt 固定提交](https://github.com/ilxp/admask-openwrt/tree/258dd5505c373d3468f5405358645c1039535e60) 的 README、Makefile、启动脚本及安装内容。README 声明 MIT。启动脚本的 DNS 部分用于内部域名映射，架构选择用于安装预编译代理。仓库未提供可抽取的 Go 或 Rust DNS 过滤核心源文件。未引入其二进制、证书或透明代理规则。本次继续复用项目既有 miekg/dns、策略引擎、白名单与 OpenWrt 的 dnsmasq 和 procd。
