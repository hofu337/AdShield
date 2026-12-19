<p align="center"><img src="web/logo.svg" width="72" alt="广告卫士盾牌标志"></p>
<h1 align="center">广告卫士 AdShield</h1>
<p align="center">项目署名 · 卢克　｜　v0.1.0-r4　｜　OpenWrt · DNS 广告过滤</p>
<p align="center"><a href="https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/AdShield-0.1.0-r4-packages.zip"><b>下载全部安装包</b></a>　·　<a href="docs/install.md">安装与升级</a>　·　<a href="docs/ui.md">使用指南</a>　·　<a href="https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/SHA256SUMS">SHA-256 校验</a></p>

## SSH 一键安装

在路由器上以 **root** 登录 SSH。适用 OpenWrt、iStoreOS 和兼容 Kwrt，需已有 LuCI。**爱快请用[独立旁路安装说明](docs/ikuai.md)**。升级前请先备份并保留管理通道。无 LuCI 的精简固件可在命令末尾的 `install` 后加 `--no-luci`。

**安装 · wget**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

**安装 · curl**　与上面任选一条。

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

安装后进入 **LuCI → 服务 → 广告卫士 AdShield**，或打开命令末尾打印的控制台地址。首次登录请立即改密。脚本不接管 DNS，默认只过滤发到 `127.0.0.1:5354` 的请求。

**升级 · 保留配置**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" update)
```

**卸载 · 保留配置**　如果客户端已使用广告卫士，请先切回可用的 DNS。

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" uninstall)
```

[只检查不安装、curl 升级与卸载、失败回滚](docs/install.md) · [查看安装脚本](install.sh) · [实测范围与版本说明](docs/compatibility.md) · [设备型号清单](docs/devices.md)

广告卫士在路由器上合并国内外广告规则，默认开启本地自动观察，无需配置 AI。白名单优先。网页管理支持 20 种语言和四个时段的本地壁纸。

![广告卫士系统首页，展示九个栏目和实时 DNS 统计](images/desktop.jpg)

## 首次登录

| 项目 | 全新安装的默认值 |
|---|---|
| 管理地址 | `http://路由器局域网IP:8088/` |
| 登录示例 | `http://192.168.1.1:8088/`，请替换为设备的实际地址 |
| 登录名称 | `root` |
| 初始密码 | `password` |
| 修改密码 | 右上角用户图标 → 修改密码 |

> [!WARNING]
> 以上账号仅用于 AdShield 网页管理，与路由器系统和 GitHub 账号相互独立。升级后沿用原密码。请在可信隔离网络完成首次登录并立即改密。默认 HTTP 不加密，请勿向公网开放 8088。

<p align="center"><a href="images/login.jpg"><img src="images/login.jpg" width="70%" alt="登录页与星空壁纸"></a>　<a href="images/mobile.jpg"><img src="images/mobile.jpg" width="20%" alt="移动端管理页面"></a></p>

## 选择安装包

先用 `grep '^DISTRIB_ARCH=' /etc/openwrt_release` 查看固件的软件包架构，再用 `opkg print-architecture` 或 `apk --no-network list --installed libc` 核对。仅看 `apk --print-arch` 可能只能得到 `aarch64` 等处理器类型。只下载与固件匹配的一份包和 [manage.sh](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/manage.sh)。OpenWrt APK 适用于 apk-tools。NanoPi R5S 请先确认固件是否报告 `aarch64_generic`。

| 软件包架构 | opkg · IPK | apk-tools 3 · APK |
|---|---|---|
| `x86_64` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_x86_64.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-x86_64-0.1.0-r4.apk) |
| `aarch64_generic` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_aarch64_generic.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-aarch64_generic-0.1.0-r4.apk) |
| `aarch64_cortex-a53` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_aarch64_cortex-a53.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-aarch64_cortex-a53-0.1.0-r4.apk) |
| `aarch64_cortex-a72` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_aarch64_cortex-a72.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-aarch64_cortex-a72-0.1.0-r4.apk) |
| `aarch64_cortex-a76` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_aarch64_cortex-a76.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-aarch64_cortex-a76-0.1.0-r4.apk) |
| `arm_cortex-a7_neon-vfpv4` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_arm_cortex-a7_neon-vfpv4.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-arm_cortex-a7_neon-vfpv4-0.1.0-r4.apk) |
| `arm_cortex-a15_neon-vfpv4` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_arm_cortex-a15_neon-vfpv4.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-arm_cortex-a15_neon-vfpv4-0.1.0-r4.apk) |
| `mips_24kc` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_mips_24kc.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-mips_24kc-0.1.0-r4.apk) |
| `mipsel_24kc` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield_0.1.0-r4_mipsel_24kc.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-mipsel_24kc-0.1.0-r4.apk) |

**爱快 iKuai 旁路服务**　在另一台 Linux 主机上运行。选择 [x86_64](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-ikuai-external-0.1.0-r4-x86_64.tar.gz) 或 [ARM64](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/adshield-ikuai-external-0.1.0-r4-aarch64.tar.gz)。请勿把 OpenWrt 安装包装到爱快系统中。

**可选浏览器扩展**　[下载 Chromium 扩展](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r4/AdShield-0.1.0-r4-browser-extension.zip) · [配置说明](docs/browser.md)

## 安装后如何验证

1. 对照 [SHA256SUMS](SHA256SUMS) 检查安装包和管理脚本。r4 的 OpenWrt APK 还会校验发布签名。IPK 通过 SHA-256 核对。按[安装说明](docs/install.md)安装，保留原有管理通道。
2. 登录后查看规则订阅的更新时间及有效条数。获取不到局域网私有 IP 时，管理服务只监听 `127.0.0.1:8088`。
3. 默认 DNS 链路为 `127.0.0.1:5354` → `127.0.0.1:53` 上的 dnsmasq。只过滤主动发往 5354 的请求。请先用一台设备试运行，避免把上游再指回广告卫士。

## 版本与适用范围

- [v0.1.0-r4 更新与测试记录](docs/compatibility.md)涵盖 OpenWrt、Kwrt 和 iStoreOS 的虚拟机安装与回滚。安装器根据活动包数据库和 libc 判断包格式，支持正式版和 SNAPSHOT。Kwrt 25.12-SNAPSHOT 使用 opkg 时应匹配 IPK。
- [动态广告追踪](docs/engine.md)对 DNS 别名链复核白名单及广告证据，订阅更新时撤销失去依据的自动拦截。可选 AI 仅提供建议。软件定时升级需管理员自行启用，详见[安装说明](docs/install.md#定时升级)。
- [设备清单](docs/devices.md)列出 9 个板型的官方构建配置。尚无路由器真机验证。NanoPi R5S 验证范围限于 Kwrt 固件用户空间。DNS 无法完整区分同域名正文与广告。截图来自隔离测试环境。

## 开发与复验

在项目根目录执行以下命令，Go 版本见 [go.mod](go.mod)。订阅启用时运行程序会请求默认 HTTPS 规则源。请使用单独的空数据目录和可用的回环端口。

```sh
go mod download
go mod verify
go test -race ./...
go build -trimpath -o adshield .
./adshield -data ./private -web 127.0.0.1:8088 -dns 127.0.0.1:5354 -upstream 127.0.0.1:53
```

- [测试入口与隔离 VM](checks/README.md)介绍可选的实时下载、DNS 验收、浏览器及外部模式测试。
- [SDK 完整构建](docs/sdk.md)使用 [release.py](packaging/release.py)生成 20 个部署归档、管理脚本和清单。
- [项目许可证](LICENSE)、[第三方许可](licenses/)、[上游原始版权](engine/LICENSE.esp32-c3-adblock)和[原仓库说明](docs/original-README.md)均保留。移植来源为 [M-Abozaid/esp32-c3-adblock](https://github.com/M-Abozaid/esp32-c3-adblock/tree/263a907386bedfe6cdbb834227dbc0ce42c6c50c)。源码包不携带 ESP32 固件、路由器内核、SDK 归档、生产凭据或第三方动态订阅正文。
