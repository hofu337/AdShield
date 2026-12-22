<p align="center"><img src="web/logo.svg" width="72" alt="广告卫士盾牌标志"></p>
<h1 align="center">广告卫士 AdShield</h1>
<p align="center">项目署名 · 卢克　｜　v0.1.0-r6　｜　OpenWrt · DNS 广告过滤</p>
<p align="center"><a href="https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/AdShield-0.1.0-r6-packages.zip"><b>下载全部安装包</b></a>　·　<a href="docs/install.md">安装与升级</a>　·　<a href="docs/ui.md">使用指南</a>　·　<a href="https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/SHA256SUMS">SHA-256 校验</a></p>

<!-- BEGIN packaging/targets.py -->

| 部署范围 | 目标型号 | ✅ 真机通过 | 🟡 待验证 | ❌ 不兼容 |
|---|---:|---:|---:|---:|
| [01. OpenWrt 开源路由器](#openwrt) | 1034 | 0 | 1034 | 0 |
| [02. x86_64 软路由](#x86) | 23 | 0 | 23 | 0 |
| [03. iKuai 爱快软路由](#ikuai) | 26 | 0 | 26 | 0 |
| 合计 | 1083 | 0 | 1083 | 0 |

✅ 仅限有真机安装与运行证据的型号。🟡 包含仅有厂商资料、编译、离线装包或虚拟机记录的型号。❌ 需要明确的不兼容证据。设备清单涵盖候选型号，安装前请核对硬件修订和固件。

[v0.1.0-r6 下载页](https://github.com/hofu337/AdShield/releases/tag/v0.1.0-r6) · [升级、保留配置卸载与回滚](docs/install.md) · [型号与包架构对照](docs/targets.md) · [验证记录](docs/compatibility.md)

<a name="openwrt"></a>

## 01. OpenWrt 开源路由器

**OpenWrt SSH一键安装** · 1,034 个目标。适用于运行 OpenWrt、Kwrt、iStoreOS、ImmortalWrt 或 FriendlyWrt 的兼容设备。以 **root** 登录，备份配置并保留管理通道。无 LuCI 的精简固件在命令末尾的 `install` 后加 `--no-luci`。爱快请用[独立旁路部署](#ikuai)。

**安装 · wget**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

**安装 · curl**　两条命令任选一条。

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

### 固件版本与软件包

| 固件系列 | 官方镜像参考 | 选择依据 |
|---|---|---|
| 21.02 | 21.02.7 | opkg 使用 IPK，旧版需核对证书和可用空间 |
| 22.03 | 22.03.7 | opkg 使用 IPK |
| 23.05 | 23.05.6 | opkg 使用 IPK |
| 24.10 | 24.10.5 | opkg 使用 IPK |
| 25.12 | 25.12.0 | apk-tools 3 使用 APK，仍使用 opkg 的衍生固件选 IPK |
| SNAPSHOT | 滚动更新 | 每次核对活动包数据库、libc、CPU 和完整架构 |

版本号只用于预检。Kwrt 25.12-SNAPSHOT 若仍用 opkg，应选 IPK。同一包架构和管理器共用一个安装包。第三方固件以设备上的实际环境为准。

<a name="istore"></a>

### 路由器安装包

在路由器执行 [SSH 预检](docs/install.md)，核对固件、libc、包管理器、架构和可用资源。首次安装至少需要 48 MiB 可用内存、`/usr` 16 MiB、`/etc` 2 MiB、`/tmp` 8 MiB 可用空间，升级和备份另计。小闪存机型常需扩容。预检失败时停止安装。

iStoreOS 用户先核实**完整包架构**，再按 [iStore 手动安装说明](docs/istore.md)上传同一行的 `.run`。它在本机选择随包提供的 IPK 或 OpenWrt APK。其他固件使用 SSH 或按[安装指南](docs/install.md)离线安装。请校验 [SHA-256](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/SHA256SUMS)。

| CPU | 固件包架构 | opkg | apk-tools 3 | iStore 本地上传 |
|---|---|---|---|---|
| ARM64 | <a name="pkg-aarch64_cortex-a53"></a>`aarch64_cortex-a53` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_aarch64_cortex-a53.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-aarch64_cortex-a53-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-aarch64_cortex-a53.run) |
| ARM64 | <a name="pkg-aarch64_cortex-a72"></a>`aarch64_cortex-a72` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_aarch64_cortex-a72.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-aarch64_cortex-a72-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-aarch64_cortex-a72.run) |
| ARM64 | <a name="pkg-aarch64_cortex-a76"></a>`aarch64_cortex-a76` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_aarch64_cortex-a76.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-aarch64_cortex-a76-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-aarch64_cortex-a76.run) |
| ARM64 | <a name="pkg-aarch64_generic"></a>`aarch64_generic` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_aarch64_generic.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-aarch64_generic-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-aarch64_generic.run) |
| ARMv7 | <a name="pkg-arm_cortex-a15_neon-vfpv4"></a>`arm_cortex-a15_neon-vfpv4` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_arm_cortex-a15_neon-vfpv4.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-arm_cortex-a15_neon-vfpv4-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-arm_cortex-a15_neon-vfpv4.run) |
| ARMv7 | <a name="pkg-arm_cortex-a7_neon-vfpv4"></a>`arm_cortex-a7_neon-vfpv4` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_arm_cortex-a7_neon-vfpv4.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-arm_cortex-a7_neon-vfpv4-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-arm_cortex-a7_neon-vfpv4.run) |
| MIPS 大端 | <a name="pkg-mips_24kc"></a>`mips_24kc` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_mips_24kc.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-mips_24kc-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-mips_24kc.run) |
| MIPS 小端 | <a name="pkg-mipsel_24kc"></a>`mipsel_24kc` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_mipsel_24kc.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-mipsel_24kc-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-mipsel_24kc.run) |

### 设备审核

[iStoreOS 机型索引](https://doc.istoreos.com/zh/guide/istoreos/) · [iStoreOS 固件目录](https://site.istoreos.com/firmware/) · [OpenWrt 原始名称与版本](docs/devices.md) · [实测范围](docs/compatibility.md)

下面的版本代表可查的固件目录。IPK、APK 链接对应所列 OpenWrt 官方版本。iStoreOS 使用的 ABI 可能不同，单独核对后选择 .run。ARMv7 通用 EFI 镜像不计入实体型号。

第 22 项保留电犀牛R66 原名。[厂商安装页](https://doc.istoreos.com/zh/guide/istoreos/install_r6xs.html)和 OpenWrt 配置对应 R66S。不能确认 S 后缀时请先核对铭牌。第 6 项 ZX3000 的独立品牌仍待核实。

<details><summary>01–38　原有设备 · 38 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 01 | LinkEase EasePi-R2 | ARM64 · RK3588 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 02 | LinkEase EasePi-A2 | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 03 | LinkEase EasePi-R1 | ARM64 · `aarch64_generic` · RK3568 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 04 | LinkEase EasePi-ARS2 | ARM64 · RTD1296 | iStoreOS 21.02.3 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 05 | LinkEase EasePi-ARS4 | ARM64 · RK3568B2 | iStoreOS 24.10.8 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 06 | 品牌待核 ZX3000 | ARM64 · MT7981BA | iStoreOS 21.02.7 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 07 | HinLink-H88K | ARM64 · RK3588 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 08 | HinLink-H66K | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 09 | HinLink-H68K | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 10 | HinLink-H69K | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 11 | HinLink-H28K | ARM64 · `aarch64_generic` · RK3528A | iStoreOS 25.12.6 / OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 12 | FriendlyElec NanoPi-R76S | ARM64 · `aarch64_generic` · RK3576 | iStoreOS 25.12.6 / OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 13 | FriendlyElec NanoPi-R6S | ARM64 · `aarch64_generic` · RK3588S | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 14 | FriendlyElec NanoPi-R6C | ARM64 · `aarch64_generic` · RK3588S | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 15 | FriendlyElec NanoPi-R5S | ARM64 · `aarch64_generic` · RK3568 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 16 | FriendlyElec NanoPi-R5C | ARM64 · `aarch64_generic` · RK3568B2 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 17 | FriendlyElec NanoPi-R4S | ARM64 · `aarch64_generic` · RK3399 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 18 | FriendlyElec NanoPi-R4SE | ARM64 · RK3399 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 19 | FriendlyElec NanoPi-R3S | ARM64 · `aarch64_generic` · RK3566 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 20 | FriendlyElec NanoPi-R2S | ARM64 · `aarch64_generic` · RK3328 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 21 | FriendlyElec NanoPi-R2C | ARM64 · `aarch64_generic` · RK3328 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 22 | 电犀牛R66（Lunzn FastRhino R66S，核对后缀） | ARM64 · `aarch64_generic` · RK3568 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 23 | 电犀牛R68S | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 24 | 莱因特T68M | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 25 | Firefly Station-P2 | ARM64 · RK3568 | iStoreOS 22.03.7 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 26 | Raspberry Pi 5（树莓派5） | ARM64 · `aarch64_cortex-a76` | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a76) · [.run](#istore) | 🟡 |
| 27 | Raspberry Pi 4（树莓派4） | ARM64 · `aarch64_cortex-a72` | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a72) · [.run](#istore) | 🟡 |
| 28 | Radxa-E54C | ARM64 · RK3582 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 29 | Radxa-E52C | ARM64 · `aarch64_generic` · RK3582 | iStoreOS 25.12.6 / OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 30 | Radxa-E24C | ARM64 · RK3528A | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 31 | Radxa-E20C | ARM64 · `aarch64_generic` · RK3528A | iStoreOS 25.12.6 / OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 |
| 32 | BeeconMini SEED-AC1 | ARM64 · MT7981 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 33 | BeeconMini SEED-AC2 | ARM64 · MT7981 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 34 | BeeconMini SEED-AC3 | ARM64 · MT7986 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 35 | BeeconMini SEED-AC5 | ARM64 · MT7987 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 36 | BeeconMini SEED-AC5S | ARM64 · MT7987 | iStoreOS 25.12.6 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 37 | GL.iNet GL-BE3600 | ARM · 位宽待核 | iStoreOS 23.05.3 | [预检选包](docs/install.md) · [.run](#istore) | 🟡 |
| 38 | GL.iNet GL-MT3000 | ARM64 · `aarch64_cortex-a53` · MT7981B | iStoreOS 21.02.4 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) · [.run](#istore) | 🟡 |

</details>

<details><summary>39–64　已有扩展型号 · 26 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 39 | FriendlyElec NanoPC T4 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 40 | FriendlyElec NanoPC T6 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 41 | FriendlyElec NanoPi R2C Plus | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 42 | OpenWrt One | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 43 | Bananapi BPi-R3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 44 | Bananapi BPi-R3 Mini | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 45 | Bananapi BPi-R4 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 46 | GL.iNet GL-MT6000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 47 | GL.iNet GL-X3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 48 | GL.iNet GL-XE3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 49 | ASUS RT-AX52 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 50 | ASUS RT-AX59U | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 51 | Cudy WR3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 52 | GL.iNet GL-A1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 53 | GL.iNet GL-AP1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 54 | GL.iNet GL-B1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 55 | Linksys EA8300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 56 | Linksys EA6350 v3 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 57 | TP-Link Archer C7 v5 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 58 | GL.iNet GL-AR750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 59 | Ubiquiti EdgeRouter X | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 60 | NETGEAR R6800 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 61 | MikroTik RouterBOARD 750Gr3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 62 | MikroTik RouterBOARD 760iGS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 63 | NETGEAR R6220 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 64 | TP-Link Archer AX23 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |

</details>

<details><summary>65–461　ath79/generic · 397 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 65 | 8devices Carambola2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 66 | 8devices Carambola3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 67 | 8devices Lima | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 68 | Adtran/Bluesocket BSAP-1800 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 69 | Adtran/Bluesocket BSAP-1840 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 70 | AirTight Networks C-75 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 71 | Alcatel HH40V | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 72 | ALFA Network AP121F | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 73 | ALFA Network AP121FE | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 74 | ALFA Network N2Q | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 75 | ALFA Network N5Q | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 76 | ALFA Network Pi-WiFi4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 77 | ALFA Network R36A | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 78 | ALFA Network Tube-2HQ | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 79 | ALFA Network WiFi CampPro Nano Duo | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 80 | ALLNET ALL-WAP02860AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 81 | Araknis AN-300-AP-I-N | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 82 | Araknis AN-500-AP-I-AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 83 | Araknis AN-700-AP-I-AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 84 | Arduino Yun | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 85 | Aruba AP-105 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 86 | Aruba AP-115 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 87 | Aruba AP-175 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 88 | ASUS PL-AC56 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 89 | ASUS RP-AC51 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 90 | ASUS RP-AC66 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 91 | ASUS RT-AC1200GE | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 92 | ASUS RT-AC1300G PLUS v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 93 | ASUS RT-AC1500G PLUS | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 94 | ASUS RT-AC1500UHP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 95 | ASUS RT-AC57U v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 96 | ASUS RT-AC57U v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 97 | ASUS RT-AC58U v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 98 | ASUS RT-AC58U v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 99 | ASUS RT-AC59U | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 100 | ASUS RT-AC59U v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 101 | ASUS RT-ACRH12 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 102 | ASUS ZenWiFi CD6N | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 103 | ASUS ZenWiFi CD6R | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 104 | Atheros DB120 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 105 | AVM FRITZ!Box 4020 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 106 | AVM FRITZ!WLAN Repeater 1750E | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 107 | AVM FRITZ!WLAN Repeater 300E | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 108 | AVM FRITZ!WLAN Repeater 450E | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 109 | AVM FRITZ!WLAN Repeater DVB-C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 110 | Belkin F9J1108 v2 (AC1750 DB Wi-Fi) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 111 | Belkin F9K1115 v2 (AC1750 DB Wi-Fi) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 112 | Buffalo BHR-4GRV | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 113 | Buffalo BHR-4GRV2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 114 | Buffalo WZR-450HP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 115 | Buffalo WZR-450HP2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 116 | Buffalo WZR-450HP2D | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 117 | Buffalo WZR-600DHP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 118 | Buffalo WZR-HP-AG300H | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 119 | Buffalo WZR-HP-G300NH (RTL8366RB switch) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 120 | Buffalo WZR-HP-G300NH (RTL8366S switch) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 121 | Buffalo WZR-HP-G302H A1A0 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 122 | Buffalo WZR-HP-G450H | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 123 | COMFAST CF-E110N v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 124 | COMFAST CF-E120A v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 125 | COMFAST CF-E130N v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 126 | COMFAST CF-E313AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 127 | COMFAST CF-E314N v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 128 | COMFAST CF-E355AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 129 | COMFAST CF-E375AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 130 | COMFAST CF-E380AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 131 | COMFAST CF-E5 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 132 | COMFAST CF-E560AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 133 | COMFAST CF-E7 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 134 | COMFAST CF-EW71 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 135 | COMFAST CF-EW72 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 136 | COMFAST CF-WR650AC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 137 | COMFAST CF-WR650AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 138 | COMFAST CF-WR752AC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 139 | Compex WPJ344 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 140 | Compex WPJ531 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 141 | Compex WPJ558 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 142 | Compex WPJ563 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 143 | D-Link COVR-C1200 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 144 | D-Link COVR-P2500 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 145 | D-Link DAP-1330 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 146 | D-Link DAP-1365 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 147 | D-Link DAP-2230 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 148 | D-Link DAP-2660 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 149 | D-Link DAP-2680 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 150 | D-Link DAP-2695 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 151 | D-Link DAP-3320 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 152 | D-Link DAP-3662 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 153 | D-Link DCH-G020 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 154 | D-Link DIR-505 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 155 | D-Link DIR-629 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 156 | D-Link DIR-825 B1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 157 | D-Link DIR-825 C1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 158 | D-Link DIR-835 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 159 | D-Link DIR-842 C1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 160 | D-Link DIR-842 C2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 161 | D-Link DIR-842 C3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 162 | Dell SonicPoint ACe (APL26-0AE) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 163 | Dell SonicPoint ACi (APL27-0B1) | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 |
| 164 | devolo dLAN pro 1200+ WiFi ac | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 165 | devolo Magic 2 WiFi | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 166 | devolo WiFi pro 1200e | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 167 | devolo WiFi pro 1200i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 168 | devolo WiFi pro 1750c | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 169 | devolo WiFi pro 1750e | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 170 | devolo WiFi pro 1750i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 171 | devolo WiFi pro 1750x | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 172 | ELECOM WAB-I1750-PS | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 173 | ELECOM WAB-S1167-PS | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 174 | ELECOM WAB-S600-PS | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 175 | ELECOM WRC-1750GHBK2-I/C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 176 | ELECOM WRC-300GHBK2-I | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 177 | Embedded Wireless Balin | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 178 | Embedded Wireless Dorin | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 179 | EnGenius EAP1200H | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 180 | EnGenius EAP1750H | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 181 | EnGenius EAP300 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 182 | EnGenius EAP600 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 183 | EnGenius ECB1200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 184 | EnGenius ECB1750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 185 | EnGenius ECB600 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 186 | EnGenius ENS1750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 187 | EnGenius ENS202EXT v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 188 | EnGenius EnStationAC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 189 | EnGenius EPG5000 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 190 | EnGenius ESR1200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 191 | EnGenius ESR1750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 192 | EnGenius ESR900 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 193 | EnGenius EWS511AP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 194 | EnGenius EWS660AP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 195 | Enterasys WS-AP3705i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 196 | eTactica EG200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 197 | Extreme Networks WS-AP3805i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 198 | Fortinet FAP-220-B | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 199 | Fortinet FAP-221-B | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 200 | Fortinet FAP-221-C | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 |
| 201 | GL.iNet 6408 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 202 | GL.iNet 6416 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 203 | GL.iNet GL-AR150 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 204 | GL.iNet GL-AR300M Lite | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 205 | GL.iNet GL-AR300M16 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 206 | GL.iNET GL-MiFi | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 207 | GL.iNET GL-USB150 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 208 | GL.iNet GL-X300B | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 209 | GL.iNet GL-X750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 210 | Hak5 LAN Turtle | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 211 | Hak5 Packet Squirrel | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 212 | Hak5 WiFi Pineapple NANO | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 213 | HiWiFi HC6361 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 214 | Huawei AP5030DN | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 215 | Huawei AP6010DN | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 216 | I-O DATA ETG3-R | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 217 | I-O DATA WN-AC1167DGR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 218 | I-O DATA WN-AC1600DGR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 219 | I-O DATA WN-AC1600DGR2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 220 | I-O DATA WN-AC1600DGR3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 221 | I-O DATA WN-AG300DGR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 222 | jjPlus JA76PF2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 223 | jjPlus JWAP230 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 224 | Joy-IT JT-OR750i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 225 | KuWFi C910 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 226 | KuWfi CPE830(D) | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 |
| 227 | KuWFi N650 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 228 | Letv LBA-047-CH | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 229 | Librerouter LibreRouter v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 230 | LONGDATA APS256 | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 |
| 231 | Meraki MR12 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 232 | Meraki MR16 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 233 | Mercury MW4530R v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 234 | MOXA AWK-1137C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 235 | NEC Aterm WF1200CR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 236 | NEC Aterm WG1200CR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 237 | NEC Aterm WG1400HP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 238 | NEC Aterm WG1800HP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 239 | NEC Aterm WG1800HP2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 240 | NEC Aterm WG2200HP | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 |
| 241 | NEC Aterm WG800HP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 242 | NETGEAR EX6250 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 243 | NETGEAR EX6400 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 244 | NETGEAR EX6400 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 245 | NETGEAR EX6410 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 246 | NETGEAR EX6420 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 247 | NETGEAR EX7300 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 248 | NETGEAR EX7300 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 249 | NETGEAR EX7320 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 250 | NETGEAR WNDAP360 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 251 | NETGEAR WNDR3700 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 252 | NETGEAR WNDR3700 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 253 | NETGEAR WNDR3800 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 254 | NETGEAR WNDR3800CH | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 255 | NETGEAR WNDRMAC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 256 | NETGEAR WNDRMAC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 257 | NETGEAR WNR2200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 258 | Ocedo Koala | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 259 | Ocedo Raccoon | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 260 | Ocedo Ursus | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 261 | Onion Omega | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 262 | OpenMesh A40 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 263 | OpenMesh A60 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 264 | OpenMesh MR1750 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 265 | OpenMesh MR1750 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 266 | OpenMesh MR600 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 267 | OpenMesh MR600 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 268 | OpenMesh MR900 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 269 | OpenMesh MR900 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 270 | OpenMesh OM2P v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 271 | OpenMesh OM2P v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 272 | OpenMesh OM2P v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 273 | OpenMesh OM2P-HS v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 274 | OpenMesh OM2P-HS v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 275 | OpenMesh OM2P-HS v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 276 | OpenMesh OM2P-HS v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 277 | OpenMesh OM2P-LC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 278 | OpenMesh OM5P | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 279 | OpenMesh OM5P-AC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 280 | OpenMesh OM5P-AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 281 | OpenMesh OM5P-AN | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 282 | Phicomm K2T | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 283 | PISEN Cloud Easy Power (WMM003N) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 284 | PISEN TS-D084 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 285 | PISEN WMB001N | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 286 | Plasma Cloud PA300 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 287 | Plasma Cloud PA300E | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 288 | PowerCloud Systems CAP324 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 289 | PowerCloud Systems CR3000 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 290 | PowerCloud Systems CR5000 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 291 | Qihoo C301 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 292 | Qualcomm Atheros AP143 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 293 | Qxwlan E1700AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 294 | Qxwlan E558 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 295 | Qxwlan E600G v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 296 | Qxwlan E600GAC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 297 | Qxwlan E750A v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 298 | Qxwlan E750G v8 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 299 | Rosinson WR818 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 300 | Ruckus R500 | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 |
| 301 | Ruckus ZoneFlex 7025 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 302 | Ruckus ZoneFlex 7321\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 303 | Ruckus ZoneFlex 7341\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 304 | Ruckus ZoneFlex 7343\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 305 | Ruckus ZoneFlex 7351\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 306 | Ruckus ZoneFlex 7352/7372\[-E/-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 307 | Ruckus ZoneFlex 7363\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 308 | Samsung WAM250 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 309 | Siemens WS-AP3610 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 310 | Sitecom WLR-7100 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 311 | Sitecom WLR-8100 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 312 | Sophos AP100 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 313 | Sophos AP100C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 314 | Sophos AP15 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 315 | Sophos AP15C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 316 | Sophos AP55 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 317 | Sophos AP55C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 318 | Telco T1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 319 | Teltonika RUT230 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 320 | Teltonika RUT240 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 |
| 321 | Teltonika RUT300 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 322 | Teltonika RUT955 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 323 | Teltonika RUT955 H7V3C0 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 324 | TP-Link Archer A6 v2 (US/TW) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 325 | TP-Link Archer A7 v5 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 326 | TP-Link Archer A9 v6 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 327 | TP-Link Archer C2 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 328 | TP-Link Archer C25 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 329 | TP-Link Archer C5 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 330 | TP-Link Archer C58 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 331 | TP-Link Archer C59 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 332 | TP-Link Archer C59 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 333 | TP-Link Archer C6 v2 (EU/RU/JP) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 334 | TP-Link Archer C6 v2 (US) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 335 | TP-Link Archer C60 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 336 | TP-Link Archer C60 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 337 | TP-Link Archer C60 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 338 | TP-Link Archer C7 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 339 | TP-Link Archer C7 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 340 | TP-Link Archer C7 v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 341 | TP-Link Archer D50 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 342 | TP-Link Archer D7 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 343 | TP-Link Archer D7b v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 344 | TP-Link CPE210 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 345 | TP-Link CPE210 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 346 | TP-Link CPE210 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 347 | TP-Link CPE220 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 348 | TP-Link CPE220 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 349 | TP-Link CPE510 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 350 | TP-Link CPE510 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 351 | TP-Link CPE510 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 352 | TP-Link CPE605 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 353 | TP-Link CPE610 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 354 | TP-Link CPE610 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 355 | TP-Link CPE710 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 356 | TP-Link CPE710 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 357 | TP-Link Deco M4R v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 358 | TP-Link Deco S4 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 359 | TP-Link EAP225 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 360 | TP-Link EAP225 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 361 | TP-Link EAP225 v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 362 | TP-Link EAP225-Outdoor v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 363 | TP-Link EAP225-Outdoor v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 364 | TP-Link EAP225-Wall v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 365 | TP-Link EAP245 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 366 | TP-Link EAP245 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 367 | TP-Link EAP265 HD v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 368 | TP-Link RE350K v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 369 | TP-Link RE450 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 370 | TP-Link RE455 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 371 | TP-Link TL-MR6400 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 372 | TP-Link TL-WA1201 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 373 | TP-Link TL-WDR3500 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 374 | TP-Link TL-WDR3600 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 375 | TP-Link TL-WDR4300 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 376 | TP-Link TL-WDR4300 v1 (IL) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 377 | TP-Link TL-WDR4310 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 378 | TP-Link TL-WDR4900 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 379 | TP-Link TL-WDR6500 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 380 | TP-Link TL-WDR7500 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 381 | TP-Link TL-WPA8630 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 382 | TP-Link TL-WR1043N v5 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 383 | TP-Link TL-WR1043N/ND v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 384 | TP-Link TL-WR1043N/ND v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 385 | TP-Link TL-WR1043N/ND v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 386 | TP-Link TL-WR1045ND v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 387 | TP-Link TL-WR2543N/ND v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 388 | TP-Link TL-WR810N v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 389 | TP-Link TL-WR841HP v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 390 | TP-Link TL-WR841HP v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 391 | TP-Link TL-WR842N v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 392 | TP-Link TL-WR902AC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 393 | TP-Link TL-WR941HP v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 394 | TP-Link WBS210 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 395 | TP-Link WBS210 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 396 | TP-Link WBS510 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 397 | TP-Link WBS510 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 398 | Trendnet TEW-673GRU v1.0R | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 399 | Trendnet TEW-823DRU v1.0R | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 400 | Ubiquiti airCube AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 401 | Ubiquiti airCube ISP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 402 | Ubiquiti AirGrid M5 HP XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 403 | Ubiquiti AmpliFi Router HD | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 404 | Ubiquiti Bullet AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 405 | Ubiquiti Bullet M XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 406 | Ubiquiti EdgeSwitch 5XP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 407 | Ubiquiti EdgeSwitch 8XP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 408 | Ubiquiti LiteAP ac (LAP-120) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 409 | Ubiquiti LiteBeam AC Gen2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 410 | Ubiquiti LiteBeam M5 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 411 | Ubiquiti NanoBeam AC Gen1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 412 | Ubiquiti NanoBeam AC Gen1 (XC) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 413 | Ubiquiti NanoBeam AC Gen2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 414 | Ubiquiti NanoBeam M5 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 415 | Ubiquiti Nanostation AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 416 | Ubiquiti Nanostation AC loco | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 417 | Ubiquiti Nanostation Loco M XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 418 | Ubiquiti Nanostation M XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 419 | Ubiquiti PowerBeam 5AC 500 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 420 | Ubiquiti PowerBeam 5AC Gen2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 421 | Ubiquiti PowerBeam M2 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 422 | Ubiquiti PowerBeam M5 300 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 423 | Ubiquiti PowerBeam M5 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 424 | Ubiquiti PowerBridge M XM | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 425 | Ubiquiti Rocket 5AC Lite | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 426 | Ubiquiti Rocket M XM | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 427 | Ubiquiti Rocket M XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 428 | Ubiquiti RouterStation | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 429 | Ubiquiti RouterStation Pro | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 430 | Ubiquiti UniFi AC Lite | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 431 | Ubiquiti UniFi AC LR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 432 | Ubiquiti UniFi AC Mesh | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 433 | Ubiquiti UniFi AC Mesh Pro | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 434 | Ubiquiti UniFi AC Pro | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 435 | Ubiquiti UniFi AP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 436 | Ubiquiti UniFi AP LR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 437 | Ubiquiti UniFi AP Outdoor+ | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 438 | Ubiquiti UniFi AP Pro | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 439 | Ubiquiti UniFi Swiss Army Knife Ultra | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 440 | Wallys DR531 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 441 | WatchGuard AP100 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 442 | WatchGuard AP200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 443 | WatchGuard AP300 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 444 | WatchGuard AP320 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 445 | Western Digital My Net N600 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 446 | Western Digital My Net N750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 447 | Winchannel WB2000 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 448 | Xiaomi AIoT AC2350 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 449 | Xiaomi Mi Router 4Q | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 450 | YunCore A770 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 451 | YunCore A782 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 452 | YunCore A930 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 453 | YunCore CPE830(D) | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 |
| 454 | YunCore XD3200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 455 | YunCore XD4200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 456 | ZBT WD323 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 457 | Zyxel NBG6616 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 458 | Zyxel NWA1100 NH | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 459 | Zyxel NWA1121 NI | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 460 | Zyxel NWA1123 AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |
| 461 | Zyxel NWA1123 NI | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 |

</details>

<details><summary>462–463　bcm27xx/bcm2711 · 2 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 462 | Raspberry Pi 400 | ARM64 · `aarch64_cortex-a72` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a72) | 🟡 |
| 463 | Raspberry Pi Compute Module 4 | ARM64 · `aarch64_cortex-a72` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a72) | 🟡 |

</details>

<details><summary>464–465　bcm27xx/bcm2712 · 2 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 464 | Raspberry Pi 500 | ARM64 · `aarch64_cortex-a76` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a76) | 🟡 |
| 465 | Raspberry Pi Compute Module 5 | ARM64 · `aarch64_cortex-a76` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a76) | 🟡 |

</details>

<details><summary>466–540　ipq40xx/generic · 75 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 466 | 8devices Habanero DVK | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 467 | 8devices Jalapeno | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 468 | ALFA Network AP120C-AC | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 469 | Aruba AP-303 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 470 | Aruba AP-303H | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 471 | Aruba AP-365 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 472 | ASUS Lyra (MAP-AC2200) | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 473 | ASUS Lyra Mini (MAP-AC1300) | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 474 | ASUS RT-AC2200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 475 | ASUS RT-AC42U | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 476 | ASUS RT-AC58U | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 477 | ASUS RT-ACRH13 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 478 | ASUS RT-ACRH17 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 479 | AVM FRITZ!Box 4040 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 480 | AVM FRITZ!Box 7520 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 481 | AVM FRITZ!Box 7530 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 482 | AVM FRITZ!Repeater 1200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 483 | AVM FRITZ!Repeater 3000 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 484 | Buffalo WTR-M2133HP | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 485 | Cell C RTL30VW | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 486 | Cisco Meraki GX20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 487 | Cisco Meraki MR30H | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 488 | Cisco Meraki MR33 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 489 | Cisco Meraki MR74 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 490 | Cisco Meraki Z3 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 491 | D-Link DAP-2610 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 492 | Edgecore ECW5211 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 493 | EnGenius EAP1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5 | [IPK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 494 | EnGenius EAP1300EXT | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5 | [IPK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 495 | Extreme Networks WS-AP3915i | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 496 | Extreme Networks WS-AP391x | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 497 | EZVIZ CS-W3-WD1200G EUP | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 498 | GL.iNet GL-B2200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 499 | GL.iNet GL-S1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 500 | Linksys MR6350 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 501 | Linksys MR8300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 502 | Linksys VLP01 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 503 | Linksys WHW01 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 504 | Linksys WHW03 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 505 | Linksys WHW03 V2 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 506 | Luma Home WRTQ-329ACN | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 507 | MobiPromo CM520-79F | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 508 | NETGEAR EX6100 v2 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 509 | NETGEAR EX6150 v2 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 510 | NETGEAR LBR20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 511 | NETGEAR RBR20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 512 | NETGEAR RBR40 v1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 513 | NETGEAR RBR50 v1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 514 | NETGEAR RBS20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 515 | NETGEAR RBS40 v1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 516 | NETGEAR RBS50 v1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 517 | NETGEAR SRR60 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 518 | NETGEAR SRS60 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 519 | Netgear WAC510 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 520 | OpenMesh A42 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 521 | OpenMesh A62 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 522 | P&amp;W R619AC | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 523 | Pakedge WR-1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 524 | Plasma Cloud PA1200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 525 | Plasma Cloud PA2200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 526 | Qxwlan E2600AC C1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 527 | Qxwlan E2600AC C2 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 528 | SKSpruce WIA3300-20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 529 | Sony NCP-HG100/Cellular | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 530 | Teltonika RUTX50 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 531 | Wallys DR40X9 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 532 | YYeTs LE1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 533 | ZTE MF18A | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 534 | ZTE MF282Plus | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 535 | ZTE MF286D | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 536 | ZTE MF287 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 537 | ZTE MF287Plus | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 538 | ZTE MF287Pro | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 539 | ZTE MF289F | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |
| 540 | Zyxel NBG6617 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 |

</details>

<details><summary>541–698　mediatek/filogic · 158 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 541 | 7Links WLR-1300 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 542 | ABT ASR3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 543 | Acelink EW-7886CAX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 544 | Acer Connect Vero W6m | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 545 | Acer Predator Connect W6 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 546 | Acer Predator Connect W6d | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 547 | Acer Predator Connect W6x | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 548 | Adtran SDG-8612 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 549 | Adtran SDG-8614 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 550 | Adtran SDG-8622 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 551 | Adtran SDG-8632 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 552 | Adtran SDG-8733 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 553 | Adtran SDG-8733A | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 554 | Adtran SDG-8734 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 555 | Airpi AP3000M | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 556 | Arcadyan Mozart | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 557 | AsiaRF AP7986 003 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 558 | ASUS RT-AX1800HP V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 559 | ASUS RT-AX1800S V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 560 | ASUS RT-AX3000S | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 561 | ASUS RT-AX54HP V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 562 | ASUS RT-AX57M | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 563 | ASUS TUF-AX4200 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 564 | ASUS TUF-AX4200Q | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 565 | ASUS TUF-AX6000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 566 | ASUS ZenWiFi BT8 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 567 | Bananapi BPi-R4 2.5GE | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 568 | Bananapi BPi-R4 Lite | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 569 | Bazis AX3000WM | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 570 | Buffalo WSR-6000AX8 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 571 | Buffalo WSR-6000AX8P | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 572 | Cetron CT3003 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 573 | CMCC A10 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 574 | CMCC RAX3000M | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 575 | CMCC RAX3000Me | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 576 | COMFAST CF-E393AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 577 | COMFAST CF-E395AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 578 | COMFAST CF-WR632AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 579 | Confiabits MT7981 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 580 | CreatLentem CLT-R30B1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 581 | Cudy AP3000 Outdoor v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 582 | Cudy AP3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 583 | Cudy AP3000 Wall v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 584 | Cudy M3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 585 | Cudy RE3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 586 | Cudy TR3000 256mb v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 587 | Cudy TR3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 588 | Cudy WBR3000UAX v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 589 | Cudy WR3000E v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 590 | Cudy WR3000H v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 591 | Cudy WR3000P v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 592 | Cudy WR3000S v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 593 | D-Link AQUILA PRO AI M30 A1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 594 | D-Link AQUILA PRO AI M60 A1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 595 | Dragonglass DGX21 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 596 | E-Life ETR631-T | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 597 | E-Life ETR635-U | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 598 | Edgecore EAP111 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 599 | EDUP RT2980 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 600 | ELECOM WRC-X3000GS3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 601 | GatoNetworks gdsp | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 602 | GL.iNet GL-MT2500 Airoha PHY | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 603 | GL.iNet GL-MT2500 MaxLinear PHY | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 604 | GLC W7 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 605 | GWBN GW3001 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 606 | H3C Magic NX30 Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 607 | Huasifei WH3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 608 | Huasifei WH3000 Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 609 | Imou HX21 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 610 | ipTIME AX3000M | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 611 | ipTIME AX3000Q | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 612 | ipTIME AX3000SE | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 613 | ipTIME AX3000SM | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 614 | ipTIME AX7800M-6E | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 615 | JCG Q30 PRO | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 616 | JDCloud RE-CP-03 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 617 | Kebidumei AX3000-U22 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 618 | Keenetic KN-1812 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 619 | Keenetic KN-3711 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 620 | Keenetic KN-3811 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 621 | Keenetic KN-3911 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 622 | Konka KOMI A31 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 623 | Livinet Li228 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 624 | MediaTek MT7981 rfb | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 625 | MediaTek MT7986 rfba AP (NAND) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 626 | MediaTek MT7987A rfb | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 627 | MediaTek MT7988A rfb | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 628 | MediaTek MTK7986 rfbb AP | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 629 | MERCUSYS MR80X v3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 630 | MERCUSYS MR85X | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 631 | MERCUSYS MR90X v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 632 | MERCUSYS MR90X v1 (UBI) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 633 | Netcore N30PRO | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 634 | Netcore N60 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 635 | Netcore N60 Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 636 | Netcore POWER30AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 637 | Netcraze NC-1812 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 638 | NETGEAR EAX11 v3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 639 | NETGEAR EAX12 v2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 640 | NETGEAR EAX14 v3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 641 | NETGEAR EAX15 v3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 642 | NETGEAR EAX16 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 643 | NETGEAR EAX17 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 644 | NETGEAR EAX19 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 645 | NETGEAR WAX220 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 646 | Netis NX30V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 647 | netis NX31 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 648 | netis NX32U | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 649 | Nokia EA0326GMP | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 650 | NRadio C8-668GL | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 651 | OpenEmbed SOM7981 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 652 | OpenFi 6C | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 653 | Qihoo 360T7 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 654 | Routerich AX3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 655 | Routerich AX3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 656 | Routerich BE7200 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 657 | Ruijie RG-X60 Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 658 | SNR SNR-CPE-AX2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 659 | SuperElectron ZN-M5 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 660 | SuperElectron ZN-M8 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 661 | Teltonika RUTC50 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 662 | Tenbay WR3000K | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 663 | TOTOLINK X6000R | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 664 | TP-Link Archer AX80 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 665 | TP-Link Archer AX80 v1 (EU) | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 666 | TP-Link BE450 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 667 | TP-Link EAP683-LR | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 668 | TP-Link EAP683-UR | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 669 | TP-Link FR365 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 670 | TP-Link RE6000XD | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 671 | TP-Link TL-XDR4288 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 672 | TP-Link TL-XDR6086 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 673 | TP-Link TL-XDR6088 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 674 | TP-Link TL-XTR8488 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 675 | Ubiquiti UniFi U6+ | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 676 | UeeVii UAP200 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 677 | Unielec U7981-01 (EMMC) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 678 | Unielec U7981-01 (NAND) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 679 | WAVLINK WL-WN536AX6 Rev a | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 680 | WAVLINK WL-WN551X3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 681 | WAVLINK WL-WN573HX3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 682 | WAVLINK WL-WN586X3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 683 | WAVLINK WL-WN586X3B | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 684 | Widelantech WAP430X | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 685 | Xiaomi Mi Router AX3000T | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 686 | Xiaomi Mi Router WR30U | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 687 | Xiaomi Redmi Router AX6000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 688 | YunCore AX835 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 689 | Zbtlink ZBT-Z8102AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 690 | Zbtlink ZBT-Z8102AX-V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 691 | Zbtlink ZBT-Z8103AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 692 | Zbtlink ZBT-Z8103AX-C | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 693 | Zyxel EX5601-T0 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 694 | Zyxel EX5601-T1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 695 | Zyxel EX5700 (Telenor) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 696 | Zyxel NWA50AX Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 697 | Zyxel NWA90AX Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 |
| 698 | Zyxel T-56 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 |

</details>

<details><summary>699–1001　ramips/mt7621 · 303 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 699 | ADSLR G7 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 700 | AFOUNDRY EW1200 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 701 | ALFA Network AX1800RM | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 702 | ALFA Network Quad-E4G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 703 | Amped Wireless ALLY-00X19K | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 704 | Amped Wireless ALLY-R1900K | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 705 | Arcadyan WE410443 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 706 | Arcadyan WE420223-99 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 707 | AsiaRF AP7621-001 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 708 | AsiaRF AP7621-004 v3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 709 | AsiaRF AP7621-NV1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 710 | ASUS 4G-AX56 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 711 | ASUS RP-AC56 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 712 | ASUS RP-AC87 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 713 | ASUS RT-AC1200GU | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 714 | ASUS RT-AC57U v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 715 | ASUS RT-AC65P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 716 | ASUS RT-AC85P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 717 | ASUS RT-AX1800HP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 718 | ASUS RT-AX1800S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 719 | ASUS RT-AX1800U | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 720 | ASUS RT-AX53U | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 721 | ASUS RT-AX54 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 722 | ASUS RT-AX54HP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 723 | ASUS RT-N56U B1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 724 | Beeline SmartBox Flash | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 725 | Beeline SmartBox GIGA | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 726 | Beeline SmartBox PRO | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 727 | Beeline SmartBox TURBO | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 728 | Beeline SmartBox TURBO+ | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 729 | Belkin RT1800 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 730 | BOLT Arion | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 731 | Buffalo WSR-1166DHP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 732 | Buffalo WSR-2533DHP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 733 | Buffalo WSR-2533DHPL | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 734 | Buffalo WSR-2533DHPL2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 735 | Buffalo WSR-2533DHPLS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 736 | Buffalo WSR-600DHP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 737 | COMFAST CF-E390AX | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 738 | COMFAST CF-EW72 V2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 739 | Confiabits MT7621 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 740 | CreativeBox v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 741 | Cudy AP1300 Outdoor v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 742 | Cudy C200P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 743 | Cudy M1300 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 744 | Cudy M1800 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 745 | Cudy R700 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 746 | Cudy WR1300 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 747 | Cudy WR1300 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 748 | Cudy WR1300 v3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 749 | Cudy WR2100 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 750 | Cudy X6 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 751 | Cudy X6 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 752 | D-Link COVR-X1860 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 753 | D-Link DAP-1620 B1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 754 | D-Link DAP-X1860 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 755 | D-Link DIR-1360 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 756 | D-Link DIR-1935 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 757 | D-Link DIR-1960 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 758 | D-Link DIR-2055 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 759 | D-Link DIR-2150 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 760 | D-Link DIR-2150 R1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 761 | D-Link DIR-2640 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 762 | D-Link DIR-2660 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 763 | D-Link DIR-2660 A2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 764 | D-Link DIR-3040 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 765 | D-Link DIR-3060 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 766 | D-Link DIR-853 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 767 | D-Link DIR-853 A3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 768 | D-Link DIR-853 R1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 769 | D-Link DIR-860L B1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 770 | D-Link DIR-867 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 771 | D-Link DIR-878 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 772 | D-Link DIR-878 R1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 773 | D-Link DIR-882 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 774 | D-Link DIR-882 R1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 775 | D-Link DIR-X1550 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 776 | D-Link DIR-X1860 B1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 777 | D-Link DRA-1360 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 778 | D-Team Newifi D2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 779 | DNA Valokuitu Plus EX400 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 780 | Dual-Q H721 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 781 | Edimax Gemini AC2600 RG21S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 782 | Edimax RA21S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 783 | Edimax RE23S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 784 | EDUP EP-RT2960S | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 785 | ELECOM WMC-M1267GST2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 786 | ELECOM WMC-S1267GS2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 787 | ELECOM WMC-X1800GST | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 788 | ELECOM WRC-1167GHBK2-S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 789 | ELECOM WRC-1167GS2-B | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 790 | ELECOM WRC-1167GST2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 791 | ELECOM WRC-1750GS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 792 | ELECOM WRC-1750GST2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 793 | ELECOM WRC-1750GSV | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 794 | ELECOM WRC-1900GST | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 795 | ELECOM WRC-2533GHBK-I | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 796 | ELECOM WRC-2533GHBK2-T | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 797 | ELECOM WRC-2533GS2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 798 | ELECOM WRC-2533GST | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 799 | ELECOM WRC-2533GST2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 800 | ELECOM WRC-X1800GS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 801 | ELECOM WSC-X1800GS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 802 | Etisalat S3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 803 | Firefly FireWRT | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 804 | GeHua GHL-R-001 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 805 | Gemeita AC2100 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 806 | Gemtek WVRTM-127ACN | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 807 | Gemtek WVRTM-130ACN | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 808 | Genexis Pulse EX400 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 809 | GL.iNet GL-MT1300 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 810 | GnuBee GB-PC1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 811 | GnuBee GB-PC2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 812 | H3C TX1800 Plus | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 813 | H3C TX1801 Plus | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 814 | H3C TX1806 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 815 | Haier HAR-20S2U1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 816 | Hanyang CJ-Hello HYC-G920 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 817 | HiLink HLK-7621A evaluation board | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 818 | HiWiFi HC5962 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 819 | Huasifei WS1208V2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 820 | HUMAX E10 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 821 | I-O DATA WN-AX1167GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 822 | I-O DATA WN-AX1167GR2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 823 | I-O DATA WN-AX2033GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 824 | I-O DATA WN-DEAX1800GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 825 | I-O DATA WN-DX1167R | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 826 | I-O DATA WN-DX1200GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 827 | I-O DATA WN-DX2033GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 828 | I-O DATA WN-GX300GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 829 | I-O DATA WNPR2600G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 830 | Inteno Pulse EX400 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 831 | ipTIME A3002MESH | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 832 | ipTIME A3004NS-dual | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 833 | ipTIME A3004T | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 834 | ipTIME A6004NS-M | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 835 | ipTIME A6ns-M | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 836 | ipTIME A8004T | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 837 | ipTIME AX2002MESH | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 838 | ipTIME AX2004M | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 839 | ipTIME T5004 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 840 | JCG JHR-AC876M | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 841 | JCG Q20 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 842 | JCG Y2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 843 | JD-Cloud RE-CP-02 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 844 | JDCloud RE-SP-01B | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 845 | Keenetic KN-1910 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 846 | Keenetic KN-3010 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 847 | Keenetic KN-3510 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 848 | KPN Experia WiFi | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 849 | Lenovo Newifi D1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 850 | Linksys E5600 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 851 | Linksys E7350 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 852 | Linksys EA6350 v4 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 853 | Linksys EA7300 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 854 | Linksys EA7300 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 855 | Linksys EA7500 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 856 | Linksys EA8100 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 857 | Linksys EA8100 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 858 | Linksys RE6500 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 859 | Linksys RE7000 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 860 | Maginon MC-1200AC | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 861 | Mediatek AP-MT7621A-V60 EVB | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 862 | MediaTek MT7621 EVB | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 863 | MeiG SLT866 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 864 | MERCUSYS MR1800X | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 865 | MERCUSYS MR70X v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 866 | MikroTik LtAP-2HnD | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 867 | MikroTik RouterBOARD M11G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 868 | MikroTik RouterBOARD M33G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 869 | MoFi Network MOFI5500-5GXeLTE | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 870 | MQmaker WiTi | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 871 | MTC Wireless Router WR1201 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 872 | MTS WG430223 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 873 | NETGEAR EAX11 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 874 | NETGEAR EAX12 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 875 | NETGEAR EAX15 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 876 | NETGEAR EX6150 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 877 | NETGEAR Nighthawk AC2100 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 878 | NETGEAR Nighthawk AC2400 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 879 | NETGEAR R6260 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 880 | NETGEAR R6350 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 881 | NETGEAR R6700 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 882 | NETGEAR R6850 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 883 | NETGEAR R6900 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 884 | NETGEAR R7200 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 885 | NETGEAR R7450 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 886 | NETGEAR WAC104 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 887 | NETGEAR WAC124 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 888 | NETGEAR WAX202 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 889 | NETGEAR WAX214v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 890 | NETGEAR WNDR3700 v5 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 891 | netis N6 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 892 | NETIS WF2881 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 893 | Nokia A-040W-Q | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 894 | OpenFi 5Pro | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 895 | OrayBox X3A | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 896 | PandoraBox PBR-M1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 897 | Phicomm K2P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 898 | Phicomm KE 2P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 899 | Planex VR500 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 900 | Plasma Cloud PAX1800-Lite | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 901 | RAISECOM MSG1500 X.00 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 902 | Renkforce WS-WN530HP3-A | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 903 | Rostelecom RT-FE-1A | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 904 | Rostelecom RT-SF-1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 905 | Routerich AX1800 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 906 | Ruijie RG-EW1200G PRO v1.1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 907 | SamKnows Whitebox 8 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 908 | SERCOMM NA502 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 909 | SERCOMM NA502S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 910 | Sercomm RT-FE-1A | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 911 | Sercomm S1500 AWI | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 912 | Sercomm S1500 BUC | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 913 | Sercomm S3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 914 | SIM SIMAX1800T | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 915 | SIM SIMAX1800U | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 916 | SNR SNR-CPE-ME1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 917 | SNR SNR-CPE-ME2-Lite | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 918 | SNR SNR-CPE-ME2-SFP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 919 | STORYLiNK SAP-G3200U3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 920 | Telco Electronics X1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 921 | Tenbay T-MB5EU-V01 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 922 | Thunder Timecloud | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 923 | TOTOLINK A7000R | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 924 | TOTOLINK X5000R | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 925 | TOZED ZLT S12 PRO | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 926 | TP-Link Archer A6 V3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 927 | TP-Link Archer AX21 v4 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 928 | TP-Link Archer C6 V3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 929 | TP-Link Archer C6U v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 930 | TP-Link Archer C9ERT | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 931 | TP-Link Deco M4R v4 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 932 | TP-Link EAP235-Wall v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5 | [IPK](#pkg-mipsel_24kc) | 🟡 |
| 933 | TP-Link EAP613 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 934 | TP-Link EAP615-Wall v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 935 | TP-Link EC330-G5u v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 936 | TP-Link ER605 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 937 | TP-Link EX220 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 938 | TP-Link EX220 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 939 | TP-Link FR205 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 940 | TP-Link MR600 v2 (EU) | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 941 | TP-Link RE350 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 942 | TP-Link RE500 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 943 | TP-Link RE650 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 944 | TP-Link RE650 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 945 | TP-Link TL-WPA8631P v3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 946 | Ubiquiti EdgePoint R6 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 947 | Ubiquiti EdgeRouter X SFP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 948 | Ubiquiti UniFi FlexHD | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 949 | Ubiquiti UniFi nanoHD | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 950 | Ubiquiti UniFi Switch Flex | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 951 | Ubiquiti UniFi U6 Lite | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 952 | UniElec U7621-01 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 953 | UniElec U7621-06 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 954 | Wavlink WL-WN531A6 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 955 | Wavlink WL-WN533A8 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 956 | Wavlink WL-WN573HX1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 957 | Wavlink WS-WN572HP3 4G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 958 | WeVO 11AC NAS Router | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 959 | WeVO W2914NS v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 960 | WiFire S1500.NBN | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 961 | Wiflyer WF3526-P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 962 | Winstars WS-WN536P3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 963 | Winstars WS-WN583A6 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 964 | Wodesys WD-R1802U | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 965 | Xiaomi Mi Router 3 Pro | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 966 | Xiaomi Mi Router 3G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 967 | Xiaomi Mi Router 3G v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 968 | Xiaomi Mi Router 4 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 969 | Xiaomi Mi Router 4A Gigabit Edition | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 970 | Xiaomi Mi Router 4A Gigabit Edition v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 971 | Xiaomi Mi Router AC2100 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 972 | Xiaomi Mi Router CR6606 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 973 | Xiaomi Mi Router CR6608 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 974 | Xiaomi Mi Router CR6609 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 975 | Xiaomi Redmi Router AC2100 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 976 | XiaoYu XY-C5 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 977 | YouHua WR1200JS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 978 | Youku YK-L2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 979 | YunCore AX820 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 980 | YunCore FAP640 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 981 | YunCore FAP690 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 982 | YunCore G720 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 983 | Z-ROUTER ZR-2660 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 984 | Zbtlink ZBT-WE1326 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 985 | Zbtlink ZBT-WE3526 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 986 | Zbtlink ZBT-WG108 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 987 | Zbtlink ZBT-WG1602 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 988 | Zbtlink ZBT-WG1602-V04 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 989 | Zbtlink ZBT-WG1608 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 990 | Zbtlink ZBT-WG2626 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 991 | Zbtlink ZBT-WG3526 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 992 | ZIO FREEZIO | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 993 | Zyxel LTE3301-PLUS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 994 | Zyxel LTE5398-M904 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 995 | Zyxel LTE7490-M904 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 996 | Zyxel NR7101 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 997 | Zyxel NWA50AX | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 998 | Zyxel NWA55AXE | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 999 | Zyxel NWA90AX | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 |
| 1000 | Zyxel WAP6805 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |
| 1001 | Zyxel WSM20 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 |

</details>

<details><summary>1002–1034　rockchip/armv8 · 33 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 1002 | ArmSoM Sige7 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1003 | Bananapi BPi-M7 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1004 | Firefly ROC-RK3328-CC | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1005 | FriendlyElec NanoPi R4S Enterprise Edition 4GB LPDDR4 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1006 | Pine64 Rock64 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1007 | Pine64 RockPro64 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1008 | Radxa CM3 IO | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1009 | Radxa E25 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1010 | Radxa ROCK 2A | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1011 | Radxa ROCK 2F | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1012 | Radxa ROCK 3A | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1013 | Radxa ROCK 3B | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1014 | Radxa ROCK 3C | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1015 | Radxa ROCK 4C+ | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1016 | Radxa ROCK 4D | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1017 | Radxa ROCK 4SE | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1018 | Radxa ROCK 5 ITX | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1019 | Radxa ROCK 5 ITX+ | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1020 | Radxa ROCK 5A | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1021 | Radxa ROCK 5B | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1022 | Radxa ROCK 5B+ | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1023 | Radxa ROCK 5C | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1024 | Radxa ROCK 5C Lite | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1025 | Radxa ROCK 5T | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 |
| 1026 | Radxa ROCK Pi 4A | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1027 | Radxa ROCK Pi E | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1028 | Radxa ROCK Pi E v3.0 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1029 | Radxa ROCK Pi S | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1030 | Radxa ZERO 3E | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1031 | Radxa ZERO 3W | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1032 | Sinovoip Bananapi-R2 Pro | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1033 | Xunlong Orange Pi R1 Plus | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |
| 1034 | Xunlong Orange Pi R1 Plus LTS | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 |

</details>

<a name="x86"></a>

## 02. x86_64 软路由

**x86_64 SSH一键安装** · 23 个目标。适用于运行兼容 OpenWrt 系固件的 Intel、AMD、多网口工控机、迷你主机及 x86_64 虚拟机。以 **root** 登录。无 LuCI 时在 `install` 后加 `--no-luci`。

**安装 · wget**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

**安装 · curl**　两条命令任选一条。

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

<a name="x86-versions"></a>

### x86_64 固件与下载

候选系列包括 OpenWrt 21.02、22.03、23.05、24.10、25.12、SNAPSHOT 及兼容衍生固件。[OpenWrt x86/64 目录](docs/devices.md#x8664)为通用镜像。硬件网卡、磁盘和启动方式需逐机验证。iStoreOS 可用 [x86_64 专用 .run](docs/istore.md)。先执行 [SSH 预检](docs/install.md)。

| CPU | 固件包架构 | opkg | apk-tools 3 | iStore 本地上传 |
|---|---|---|---|---|
| x86_64 | <a name="pkg-x86_64"></a>`x86_64` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_x86_64.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-x86_64-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-x86_64.run) |

<details><summary>1035–1057　x86_64 · 23 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 1035 | [PC Engines apu2e0](https://www.pcengines.ch/apu2.htm) | x86_64 · AMD GX-412TC | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1036 | [PC Engines apu2e2](https://www.pcengines.ch/apu2.htm) | x86_64 · AMD GX-412TC | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1037 | [PC Engines apu2e4](https://www.pcengines.ch/apu2.htm) | x86_64 · AMD GX-412TC | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1038 | [PC Engines apu3d2](https://www.pcengines.ch/apu2.htm) | x86_64 · AMD GX-412TC | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1039 | [PC Engines apu3d4](https://www.pcengines.ch/apu2.htm) | x86_64 · AMD GX-412TC | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1040 | [PC Engines apu4d2](https://www.pcengines.ch/apu2.htm) | x86_64 · AMD GX-412TC | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1041 | [PC Engines apu4d4](https://www.pcengines.ch/apu2.htm) | x86_64 · AMD GX-412TC | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1042 | [PC Engines apu6b4](https://www.pcengines.ch/apu2.htm) | x86_64 · AMD GX-412TC | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1043 | [Protectli Vault Pro VP2410](https://kb.protectli.com/kb/vp2400-series-hardware-overview/) | x86_64 · Intel Celeron J4125 | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1044 | [Protectli Vault Pro VP2420](https://kb.protectli.com/kb/vp2400-series-hardware-overview/) | x86_64 · Intel Celeron J6412 | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1045 | [Protectli Vault Pro VP4630](https://kb.protectli.com/kb/vp4600-hardware-overview/) | x86_64 · Intel Core i3-10110U | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1046 | [Protectli Vault Pro VP4650](https://kb.protectli.com/kb/vp4600-hardware-overview/) | x86_64 · Intel Core i5-10210U | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1047 | [Protectli Vault Pro VP4670](https://kb.protectli.com/kb/vp4600-hardware-overview/) | x86_64 · Intel Core i7-10810U | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1048 | [Seeed Studio ODYSSEY X86J4105](https://wiki.seeedstudio.com/ODYSSEY-X86J4105/) | x86_64 · Intel Celeron | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1049 | [Seeed Studio ODYSSEY X86J4125](https://wiki.seeedstudio.com/ODYSSEY-X86J4105/) | x86_64 · Intel Celeron | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1050 | [Seeed Studio ODYSSEY X86J4125 V2](https://wiki.seeedstudio.com/ODYSSEY-X86J4105/) | x86_64 · Intel Celeron | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1051 | [Advantech ARK-1124U](https://www.advantech.com/emt/products/1-2jkbyz/ark-1124u/mod_e4faa6eb-0cd1-4c55-b2d9-0dea6c8cbdff) | x86_64 · Intel Celeron N3350 | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1052 | [ASUS NUC 14 Pro NUC14RVKI3](https://www.asus.com/displays-desktops/nucs/nuc-mini-pcs/asus-nuc-14-pro/techspec/?id=NUC14RVKI3) | x86_64 · Intel Core | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1053 | [Gowin GW-R86S-B1](https://www.gowinfanless.com/products/network-device/r86s-firewall-router/gw-r86s-b-series) | x86_64 · Intel Celeron N5100 | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1054 | [Gowin GW-R86S-B2](https://www.gowinfanless.com/products/network-device/r86s-firewall-router/gw-r86s-b-series) | x86_64 · Intel Celeron N5100 | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1055 | [Gowin GW-R86S-B3](https://www.gowinfanless.com/products/network-device/r86s-firewall-router/gw-r86s-b-series) | x86_64 · Intel Celeron N5100 | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1056 | [Gowin GW-R86S-G3](https://site.istoreos.com/device/) | x86_64 · Intel | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |
| 1057 | [Gowin GW-R86S-U3](https://site.istoreos.com/device/) | x86_64 · Intel | [x86/64 固件表](#x86-versions) | [IPK · APK · .run](#pkg-x86_64) | 🟡 |

</details>

<a name="ikuai"></a>

## 03. iKuai 爱快软路由

**iKuai 爱快独立部署** · 26 个旁路接入目标。爱快本机不安装 OpenWrt 包或 .run，也不运行上面的 SSH 命令。请核实路由器系统版本及 DNS 接入能力。路由器自身的 CPU 不决定旁路安装包。

<a name="external"></a>

### 独立 Linux 旁路下载

按外部 Linux 主机或虚拟机的架构选择 tar.gz，使用 systemd 管理。[x86_64](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-ikuai-external-0.1.0-r6-x86_64.tar.gz) · [aarch64](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-ikuai-external-0.1.0-r6-aarch64.tar.gz) · [隔离运行记录](docs/compatibility.md)

根据[旁路指南](docs/ikuai.md)校验并解包。在旁路主机的归档目录内运行以下命令，将两个示例地址依次换成旁路主机私网 IP 和独立上游 DNS。

```sh
sudo sh ./install.sh install 192.168.10.20 192.168.10.1
```

<details><summary>1058–1083　iKuai · 26 个型号</summary>

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 |
|---:|---|---|---|---|---|
| 1058 | [爱快 iKuai IK-MEG100](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1059 | [爱快 iKuai IK-MEG200](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1060 | [爱快 iKuai IK-M360X](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1061 | [爱快 iKuai IK-A220PRO](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1062 | [爱快 iKuai IK-R300](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1063 | [爱快 iKuai IK-R400](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1064 | [爱快 iKuai IK-R1200](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1065 | [爱快 iKuai IK-MSG100](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1066 | [爱快 iKuai IK-MSG200](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1067 | [爱快 iKuai IK-MSG260](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1068 | [爱快 iKuai IK-MSG300](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1069 | [爱快 iKuai IK-MSG400](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1070 | [爱快 iKuai IK-Q3](https://www.ikuai8.com/file/2024/08/30/6db5ff4d56b0bfc8.pdf) | 无线路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1071 | [爱快 iKuai IK-Q3S](https://www.ikuai8.com/file/2024/08/30/a027863b05f917b1.pdf) | 无线路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1072 | [爱快 iKuai IK-Q6000](https://www.ikuai8.com/file/2024/12/26/4ba30619ae131900.pdf) | 无线路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1073 | [爱快 iKuai IK-G2226](https://www.ikuai8.com/product/hardware/router.html) | 企业路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1074 | [爱快 iKuai IK-M100](https://www.ikuai8.com/product/hardware/router.html) | 企业路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1075 | [爱快 iKuai IK-A160](https://www.ikuai8.com/product/hardware/router.html) | 企业路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1076 | [爱快 iKuai IK-M200](https://www.ikuai8.com/product/hardware/router.html) | 企业路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1077 | [爱快 iKuai IK-C50](https://www.ikuai8.com/product/hardware/router.html) | 无线路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1078 | [爱快 iKuai IK-Q3000](https://www.ikuai8.com/product/hardware/router.html) | 无线路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1079 | [爱快 iKuai IK-Y3000G Pro](https://www.ikuai8.com/product/hardware/router.html) | 无线路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1080 | [爱快 iKuai IK-Y6000G Pro](https://www.ikuai8.com/product/hardware/router.html) | 无线路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1081 | [爱快 iKuai IK-A50X-P](https://www.ikuai8.com/product/hardware/router.html) | PoE 网关或路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1082 | [爱快 iKuai IK-A135S](https://www.ikuai8.com/product/hardware/router.html) | PoE 网关或路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |
| 1083 | [爱快 iKuai IK-A139S](https://www.ikuai8.com/product/hardware/router.html) | PoE 网关或路由 · CPU 待核 | iKuai 版本待核 | [独立 Linux 旁路](#external) | 🟡 |

</details>

<!-- END packaging/targets.py -->

## OpenWrt 与 x86_64 的管理、升级和卸载

安装后进入 **LuCI → 服务 → 广告卫士 AdShield**，或打开命令末尾打印的控制台地址。首次登录请立即改密。脚本不接管 DNS，默认只过滤发到 `127.0.0.1:5354` 的请求。

**升级 · 保留配置**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" update)
```

**卸载 · 保留配置**　如果客户端已使用广告卫士，请先切回可用的 DNS。

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" uninstall)
```

[只检查不安装、curl 升级与卸载、失败回滚](docs/install.md) · [查看安装脚本](install.sh) · [实测范围与版本说明](docs/compatibility.md) · [设备型号清单](docs/targets.md)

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

## 选择 OpenWrt 安装包

先用 `grep '^DISTRIB_ARCH=' /etc/openwrt_release` 查看固件的软件包架构，再用 `opkg print-architecture` 或 `apk --no-network list --installed libc` 核对。仅看 `apk --print-arch` 可能只能得到 `aarch64` 等处理器类型。只下载与固件匹配的一份包和 [manage.sh](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/manage.sh)。OpenWrt APK 适用于 apk-tools。NanoPi R5S 请先确认固件是否报告 `aarch64_generic`。

[路由器 IPK、APK 与 iStore .run 下载](#istore) · [x86_64 专用下载](#x86-versions) · [iStore 上传指南](docs/istore.md)

**可选浏览器扩展**　[下载 Chromium 扩展](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/AdShield-0.1.0-r6-browser-extension.zip) · [配置说明](docs/browser.md)

## 安装后如何验证

1. 对照 [SHA256SUMS](SHA256SUMS) 检查安装包和管理脚本。OpenWrt APK 还会校验发布签名。IPK 通过 SHA-256 核对。按[安装说明](docs/install.md)安装，保留原有管理通道。
2. 登录后查看规则订阅的更新时间及有效条数。获取不到局域网私有 IP 时，管理服务只监听 `127.0.0.1:8088`。
3. 默认 DNS 链路为 `127.0.0.1:5354` → `127.0.0.1:53` 上的 dnsmasq。只过滤主动发往 5354 的请求。请先用一台设备试运行，避免把上游再指回广告卫士。

## 版本与适用范围

- [v0.1.0-r6 更新与测试记录](docs/compatibility.md)涵盖 OpenWrt、Kwrt、iStoreOS、ImmortalWrt 和 FriendlyWrt 的虚拟机安装与回滚。安装器根据活动包数据库和 libc 判断包格式，支持正式版和 SNAPSHOT。Kwrt 25.12-SNAPSHOT 使用 opkg 时应匹配 IPK。
- 网络检测按 IPv4、IPv6、路由器接入管理分区。绑定和锁定只作用于本地记录，检测不会更改实际路由器配置。详见[使用指南](docs/ui.md)。
- [单设备规则](docs/engine.md#单设备规则)按来源 IP 设置独立名单，保留全局白名单优先级。识别策略和 AI 候选上限可分别验证签名和回退。
- [动态广告追踪](docs/engine.md)对 DNS 别名链复核白名单及广告证据，订阅更新时撤销失去依据的自动拦截。可选 AI 仅提供建议。软件定时升级需管理员自行启用，详见[安装说明](docs/install.md#定时升级)。
- [OpenWrt 目录](docs/devices.md)列出 9 个板型的官方构建配置。NanoPi R5S 等目标的[验证状态](docs/targets.md)按型号单独记录。DNS 无法完整区分同域名正文与广告。截图来自隔离测试环境。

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
- [开源来源与许可清单](docs/sources.md) · [工作区清理报告](docs/cleanup.md)
- [项目许可证](LICENSE)、[第三方许可](licenses/)、[上游原始版权](engine/LICENSE.esp32-c3-adblock)和[原仓库说明](docs/original-README.md)均保留。移植来源为 [M-Abozaid/esp32-c3-adblock](https://github.com/M-Abozaid/esp32-c3-adblock/tree/263a907386bedfe6cdbb834227dbc0ce42c6c50c)。源码包不携带 ESP32 固件、路由器内核、SDK 归档、生产凭据或第三方动态订阅正文。
