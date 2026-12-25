<p align="center"><img src="web/logo.svg" width="72" alt="广告卫士盾牌标志"></p>
<h1 align="center">广告卫士 AdShield</h1>
<p align="center">面向多种路由器固件的 DNS 广告过滤与规则管理工具</p>
<p align="center"><a href="https://github.com/hofu337/AdShield/releases/latest"><b>下载安装包</b></a>　·　<a href="docs/targets.md">查找设备</a>　·　<a href="docs/install.md">安装指南</a>　·　<a href="docs/ui.md">使用指南</a>　·　<a href="https://github.com/hofu337/AdShield/releases/latest/download/SHA256SUMS">SHA-256 校验</a></p>

## SSH 一键安装

适用于运行 OpenWrt、Kwrt、iStoreOS、ImmortalWrt 或 FriendlyWrt 的兼容路由器。以管理员身份登录 SSH，任选一条命令。安装器会检查固件、包管理器、架构和可用资源，并校验下载文件。**爱快用户请直接阅读[独立旁路指南](docs/ikuai.md)。**

**wget**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

**curl**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

想先确认环境，可将末尾的 `install` 换成 `check`。也可以[按架构手动安装](docs/install.md)或[在 iStore 上传安装包](docs/istore.md)。

### 已安装却没有请求？

进入 **网络检测 → DNS 接入 → 测试连接**，查看 dnsmasq、回环监听、独立上游及已载入的订阅规则。满足条件时，可以确认后[临时接入 DNS 并验证或回滚](docs/install.md#dns-接入)。也可通过 SSH [仅试用一台设备](docs/install.md#单设备接入)。安装本身不会更改全网 DNS。

## 核心功能

- **DNS 过滤**　国内外广告规则合并去重，匹配时复核完整域名。全局白名单优先，支持按设备设置规则。
- **自动观察**　默认在本地分析域名和别名链，依据规则证据更新名单。可选 AI 提供判断建议。[了解识别机制](docs/engine.md)
- **实时管理**　从网页查看查询量、拦截趋势和订阅状态，管理黑白名单，检查 DNS 链路。支持手机浏览器和 20 种界面语言。
- **规则维护**　按计划更新已启用的订阅，支持配置备份与恢复。需要页面元素过滤时可选用[浏览器扩展](docs/browser.md)。

DNS 过滤以域名为单位，无法可靠分离同一域名上的广告与正文。

## 平台与设备

覆盖 x86_64、ARM64、ARMv7 和大端、小端 MIPS 的多种包架构。正式版及 SNAPSHOT 均按运行环境匹配，opkg 使用 IPK，apk-tools 使用 OpenWrt APK。iStore 可上传 `.run` 文件。爱快通过独立 Linux 主机接入。

<!-- BEGIN packaging/targets.py -->

| 设备类别 | 目标型号数量 | 安装包下载入口 |
|---|---:|---|
| [OpenWrt 开源路由器](docs/targets.md#openwrt) | 1034 | [IPK、APK 与 iStore](docs/targets.md#istore) |
| [x86_64 软路由](docs/targets.md#x86) | 23 | [x86_64 安装包](docs/targets.md#pkg-x86_64) |
| [iKuai 爱快软路由](docs/targets.md#ikuai) | 26 | [独立 Linux 旁路服务](docs/targets.md#external) |
| **合计** | **1083** | [全部下载](https://github.com/hofu337/AdShield/releases/latest) |

<!-- END packaging/targets.py -->

数量按目标型号统计。具体可用性取决于硬件修订、固件架构、内存与存储空间。请查阅[设备明细](docs/targets.md)和[验证记录](docs/compatibility.md)确认测试范围。

## 首次使用

1. 在可信局域网打开 **LuCI → 服务 → 广告卫士 AdShield**，或使用安装结束时显示的管理地址，默认端口为 `8088`。
2. 全新安装使用独立管理账号 `root` 和初始密码 `password`。请立即通过右上角账号菜单修改密码。升级沿用原密码。管理页默认使用 HTTP，请勿开放到公网。
3. 在 **规则订阅** 查看更新时间与有效规则数，再到 **网络检测** 核对解析结果。默认由 AdShield 监听 `127.0.0.1:5354`，上游为原有的 dnsmasq `127.0.0.1:53`。只有送到 AdShield 的查询会被过滤。请避免将上游指回 AdShield。

[管理界面指南](docs/ui.md) · [配置与故障排查](docs/install.md) · [订阅与名单策略](docs/engine.md)

## 升级与卸载

升级前请备份配置并保留旧安装包。卸载前请先让使用 AdShield 的客户端切回可用的 DNS。

**升级并保留配置**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" update)
```

**卸载并保留配置**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" uninstall)
```

[curl 命令与失败回滚](docs/install.md) · [历史版本](https://github.com/hofu337/AdShield/releases)

## 开源与致谢

[项目许可证](LICENSE) · [第三方许可](licenses/) · [来源清单](docs/sources.md) · [上游 esp32-c3-adblock](https://github.com/M-Abozaid/esp32-c3-adblock) · [原始版权声明](engine/LICENSE.esp32-c3-adblock)
