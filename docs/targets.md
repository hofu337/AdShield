# AdShield 设备目标与验证状态

| 部署范围 | 目标型号 | ✅ 真机通过 | 🟡 待验证 | ❌ 不兼容 |
|---|---:|---:|---:|---:|
| [01. OpenWrt 开源路由器](#openwrt) | 1034 | 0 | 1034 | 0 |
| [02. x86_64 软路由](#x86) | 23 | 0 | 23 | 0 |
| [03. iKuai 爱快软路由](#ikuai) | 26 | 0 | 26 | 0 |
| 合计 | 1083 | 0 | 1083 | 0 |

✅ 仅限有真机安装与运行证据的型号。🟡 包含仅有厂商资料、编译、离线装包或虚拟机记录的型号。❌ 需要明确的不兼容证据。设备清单涵盖候选型号，安装前请核对硬件修订和固件。

[v0.1.0-r6 下载页](https://github.com/hofu337/AdShield/releases/tag/v0.1.0-r6) · [升级、保留配置卸载与回滚](install.md) · [型号与包架构对照](targets.md) · [验证记录](compatibility.md)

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

在路由器执行 [SSH 预检](install.md)，核对固件、libc、包管理器、架构和可用资源。首次安装至少需要 48 MiB 可用内存、`/usr` 16 MiB、`/etc` 2 MiB、`/tmp` 8 MiB 可用空间，升级和备份另计。小闪存机型常需扩容。预检失败时停止安装。

iStoreOS 用户先核实**完整包架构**，再按 [iStore 手动安装说明](istore.md)上传同一行的 `.run`。它在本机选择随包提供的 IPK 或 OpenWrt APK。其他固件使用 SSH 或按[安装指南](install.md)离线安装。请校验 [SHA-256](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/SHA256SUMS)。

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

[iStoreOS 机型索引](https://doc.istoreos.com/zh/guide/istoreos/) · [iStoreOS 固件目录](https://site.istoreos.com/firmware/) · [OpenWrt 原始名称与版本](devices.md) · [实测范围](compatibility.md)

下面的版本代表可查的固件目录。IPK、APK 链接对应所列 OpenWrt 官方版本。iStoreOS 使用的 ABI 可能不同，单独核对后选择 .run。ARMv7 通用 EFI 镜像不计入实体型号。

第 22 项保留电犀牛R66 原名。[厂商安装页](https://doc.istoreos.com/zh/guide/istoreos/install_r6xs.html)和 OpenWrt 配置对应 R66S。不能确认 S 后缀时请先核对铭牌。第 6 项 ZX3000 的独立品牌仍待核实。

### 01–38　原有设备 · 38 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 01 | LinkEase EasePi-R2 | ARM64 · RK3588 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 02 | LinkEase EasePi-A2 | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 03 | LinkEase EasePi-R1 | ARM64 · `aarch64_generic` · RK3568 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`linkease_easepi-r1`](devices.md#rockchiparmv8) |
| 04 | LinkEase EasePi-ARS2 | ARM64 · RTD1296 | iStoreOS 21.02.3 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 05 | LinkEase EasePi-ARS4 | ARM64 · RK3568B2 | iStoreOS 24.10.8 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 06 | 品牌待核 ZX3000 | ARM64 · MT7981BA | iStoreOS 21.02.7 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 07 | HinLink-H88K | ARM64 · RK3588 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 08 | HinLink-H66K | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 09 | HinLink-H68K | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 10 | HinLink-H69K | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 11 | HinLink-H28K | ARM64 · `aarch64_generic` · RK3528A | iStoreOS 25.12.6 / OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`hinlink_h28k`](devices.md#rockchiparmv8) |
| 12 | FriendlyElec NanoPi-R76S | ARM64 · `aarch64_generic` · RK3576 | iStoreOS 25.12.6 / OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r76s`](devices.md#rockchiparmv8) |
| 13 | FriendlyElec NanoPi-R6S | ARM64 · `aarch64_generic` · RK3588S | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r6s`](devices.md#rockchiparmv8) |
| 14 | FriendlyElec NanoPi-R6C | ARM64 · `aarch64_generic` · RK3588S | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r6c`](devices.md#rockchiparmv8) |
| 15 | FriendlyElec NanoPi-R5S | ARM64 · `aarch64_generic` · RK3568 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r5s`](devices.md#rockchiparmv8) |
| 16 | FriendlyElec NanoPi-R5C | ARM64 · `aarch64_generic` · RK3568B2 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r5c`](devices.md#rockchiparmv8) |
| 17 | FriendlyElec NanoPi-R4S | ARM64 · `aarch64_generic` · RK3399 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r4s`](devices.md#rockchiparmv8) |
| 18 | FriendlyElec NanoPi-R4SE | ARM64 · RK3399 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 19 | FriendlyElec NanoPi-R3S | ARM64 · `aarch64_generic` · RK3566 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r3s`](devices.md#rockchiparmv8) |
| 20 | FriendlyElec NanoPi-R2S | ARM64 · `aarch64_generic` · RK3328 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r2s`](devices.md#rockchiparmv8) |
| 21 | FriendlyElec NanoPi-R2C | ARM64 · `aarch64_generic` · RK3328 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`friendlyarm_nanopi-r2c`](devices.md#rockchiparmv8) |
| 22 | 电犀牛R66（Lunzn FastRhino R66S，核对后缀） | ARM64 · `aarch64_generic` · RK3568 | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`lunzn_fastrhino-r66s`](devices.md#rockchiparmv8) |
| 23 | 电犀牛R68S | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 24 | 莱因特T68M | ARM64 · RK3568 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 25 | Firefly Station-P2 | ARM64 · RK3568 | iStoreOS 22.03.7 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 26 | Raspberry Pi 5（树莓派5） | ARM64 · `aarch64_cortex-a76` | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a76) · [.run](#istore) | 🟡 | [`rpi-5`](devices.md#bcm27xxbcm2712) |
| 27 | Raspberry Pi 4（树莓派4） | ARM64 · `aarch64_cortex-a72` | iStoreOS 25.12.6 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a72) · [.run](#istore) | 🟡 | [`rpi-4`](devices.md#bcm27xxbcm2711) |
| 28 | Radxa-E54C | ARM64 · RK3582 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 29 | Radxa-E52C | ARM64 · `aarch64_generic` · RK3582 | iStoreOS 25.12.6 / OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`radxa_e52c`](devices.md#rockchiparmv8) |
| 30 | Radxa-E24C | ARM64 · RK3528A | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 31 | Radxa-E20C | ARM64 · `aarch64_generic` · RK3528A | iStoreOS 25.12.6 / OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) · [.run](#istore) | 🟡 | [`radxa_e20c`](devices.md#rockchiparmv8) |
| 32 | BeeconMini SEED-AC1 | ARM64 · MT7981 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 33 | BeeconMini SEED-AC2 | ARM64 · MT7981 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 34 | BeeconMini SEED-AC3 | ARM64 · MT7986 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 35 | BeeconMini SEED-AC5 | ARM64 · MT7987 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 36 | BeeconMini SEED-AC5S | ARM64 · MT7987 | iStoreOS 25.12.6 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 37 | GL.iNet GL-BE3600 | ARM · 位宽待核 | iStoreOS 23.05.3 | [预检选包](install.md) · [.run](#istore) | 🟡 | — |
| 38 | GL.iNet GL-MT3000 | ARM64 · `aarch64_cortex-a53` · MT7981B | iStoreOS 21.02.4 / OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) · [.run](#istore) | 🟡 | [`glinet_gl-mt3000`](devices.md#mediatekfilogic) |

### 39–64　已有扩展型号 · 26 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 39 | FriendlyElec NanoPC T4 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`friendlyarm_nanopc-t4`](devices.md#rockchiparmv8) |
| 40 | FriendlyElec NanoPC T6 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`friendlyarm_nanopc-t6`](devices.md#rockchiparmv8) |
| 41 | FriendlyElec NanoPi R2C Plus | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`friendlyarm_nanopi-r2c-plus`](devices.md#rockchiparmv8) |
| 42 | OpenWrt One | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`openwrt_one`](devices.md#mediatekfilogic) |
| 43 | Bananapi BPi-R3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`bananapi_bpi-r3`](devices.md#mediatekfilogic) |
| 44 | Bananapi BPi-R3 Mini | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`bananapi_bpi-r3-mini`](devices.md#mediatekfilogic) |
| 45 | Bananapi BPi-R4 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`bananapi_bpi-r4`](devices.md#mediatekfilogic) |
| 46 | GL.iNet GL-MT6000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`glinet_gl-mt6000`](devices.md#mediatekfilogic) |
| 47 | GL.iNet GL-X3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`glinet_gl-x3000`](devices.md#mediatekfilogic) |
| 48 | GL.iNet GL-XE3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`glinet_gl-xe3000`](devices.md#mediatekfilogic) |
| 49 | ASUS RT-AX52 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_rt-ax52`](devices.md#mediatekfilogic) |
| 50 | ASUS RT-AX59U | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_rt-ax59u`](devices.md#mediatekfilogic) |
| 51 | Cudy WR3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_wr3000-v1`](devices.md#mediatekfilogic) |
| 52 | GL.iNet GL-A1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`glinet_gl-a1300`](devices.md#ipq40xxgeneric) |
| 53 | GL.iNet GL-AP1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`glinet_gl-ap1300`](devices.md#ipq40xxgeneric) |
| 54 | GL.iNet GL-B1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`glinet_gl-b1300`](devices.md#ipq40xxgeneric) |
| 55 | Linksys EA8300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`linksys_ea8300`](devices.md#ipq40xxgeneric) |
| 56 | Linksys EA6350 v3 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`linksys_ea6350v3`](devices.md#ipq40xxgeneric) |
| 57 | TP-Link Archer C7 v5 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c7-v5`](devices.md#ath79generic) |
| 58 | GL.iNet GL-AR750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_gl-ar750`](devices.md#ath79generic) |
| 59 | Ubiquiti EdgeRouter X | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ubnt_edgerouter-x`](devices.md#ramipsmt7621) |
| 60 | NETGEAR R6800 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6800`](devices.md#ramipsmt7621) |
| 61 | MikroTik RouterBOARD 750Gr3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mikrotik_routerboard-750gr3`](devices.md#ramipsmt7621) |
| 62 | MikroTik RouterBOARD 760iGS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mikrotik_routerboard-760igs`](devices.md#ramipsmt7621) |
| 63 | NETGEAR R6220 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6220`](devices.md#ramipsmt7621) |
| 64 | TP-Link Archer AX23 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_archer-ax23-v1`](devices.md#ramipsmt7621) |

### 65–461　ath79/generic · 397 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 65 | 8devices Carambola2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`8dev_carambola2`](devices.md#ath79generic) |
| 66 | 8devices Carambola3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`8dev_carambola3`](devices.md#ath79generic) |
| 67 | 8devices Lima | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`8dev_lima`](devices.md#ath79generic) |
| 68 | Adtran/Bluesocket BSAP-1800 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`adtran_bsap1800-v2`](devices.md#ath79generic) |
| 69 | Adtran/Bluesocket BSAP-1840 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`adtran_bsap1840`](devices.md#ath79generic) |
| 70 | AirTight Networks C-75 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`airtight_c-75`](devices.md#ath79generic) |
| 71 | Alcatel HH40V | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alcatel_hh40v`](devices.md#ath79generic) |
| 72 | ALFA Network AP121F | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alfa-network_ap121f`](devices.md#ath79generic) |
| 73 | ALFA Network AP121FE | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alfa-network_ap121fe`](devices.md#ath79generic) |
| 74 | ALFA Network N2Q | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alfa-network_n2q`](devices.md#ath79generic) |
| 75 | ALFA Network N5Q | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alfa-network_n5q`](devices.md#ath79generic) |
| 76 | ALFA Network Pi-WiFi4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alfa-network_pi-wifi4`](devices.md#ath79generic) |
| 77 | ALFA Network R36A | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alfa-network_r36a`](devices.md#ath79generic) |
| 78 | ALFA Network Tube-2HQ | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alfa-network_tube-2hq`](devices.md#ath79generic) |
| 79 | ALFA Network WiFi CampPro Nano Duo | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`alfa-network_wifi-camppro-nano-duo`](devices.md#ath79generic) |
| 80 | ALLNET ALL-WAP02860AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`allnet_all-wap02860ac`](devices.md#ath79generic) |
| 81 | Araknis AN-300-AP-I-N | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`araknis_an-300-ap-i-n`](devices.md#ath79generic) |
| 82 | Araknis AN-500-AP-I-AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`araknis_an-500-ap-i-ac`](devices.md#ath79generic) |
| 83 | Araknis AN-700-AP-I-AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`araknis_an-700-ap-i-ac`](devices.md#ath79generic) |
| 84 | Arduino Yun | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`arduino_yun`](devices.md#ath79generic) |
| 85 | Aruba AP-105 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`aruba_ap-105`](devices.md#ath79generic) |
| 86 | Aruba AP-115 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`aruba_ap-115`](devices.md#ath79generic) |
| 87 | Aruba AP-175 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`aruba_ap-175`](devices.md#ath79generic) |
| 88 | ASUS PL-AC56 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_pl-ac56`](devices.md#ath79generic) |
| 89 | ASUS RP-AC51 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rp-ac51`](devices.md#ath79generic) |
| 90 | ASUS RP-AC66 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rp-ac66`](devices.md#ath79generic) |
| 91 | ASUS RT-AC1200GE | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u`](devices.md#ath79generic) |
| 92 | ASUS RT-AC1300G PLUS v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u-v2`](devices.md#ath79generic) |
| 93 | ASUS RT-AC1500G PLUS | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u`](devices.md#ath79generic) |
| 94 | ASUS RT-AC1500UHP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u`](devices.md#ath79generic) |
| 95 | ASUS RT-AC57U v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u`](devices.md#ath79generic) |
| 96 | ASUS RT-AC57U v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u-v2`](devices.md#ath79generic) |
| 97 | ASUS RT-AC58U v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u`](devices.md#ath79generic) |
| 98 | ASUS RT-AC58U v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u-v2`](devices.md#ath79generic) |
| 99 | ASUS RT-AC59U | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u`](devices.md#ath79generic) |
| 100 | ASUS RT-AC59U v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u-v2`](devices.md#ath79generic) |
| 101 | ASUS RT-ACRH12 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_rt-ac59u`](devices.md#ath79generic) |
| 102 | ASUS ZenWiFi CD6N | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_zenwifi-cd6n`](devices.md#ath79generic) |
| 103 | ASUS ZenWiFi CD6R | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`asus_zenwifi-cd6r`](devices.md#ath79generic) |
| 104 | Atheros DB120 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`atheros_db120`](devices.md#ath79generic) |
| 105 | AVM FRITZ!Box 4020 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`avm_fritz4020`](devices.md#ath79generic) |
| 106 | AVM FRITZ!WLAN Repeater 1750E | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`avm_fritz1750e`](devices.md#ath79generic) |
| 107 | AVM FRITZ!WLAN Repeater 300E | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`avm_fritz300e`](devices.md#ath79generic) |
| 108 | AVM FRITZ!WLAN Repeater 450E | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`avm_fritz450e`](devices.md#ath79generic) |
| 109 | AVM FRITZ!WLAN Repeater DVB-C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`avm_fritzdvbc`](devices.md#ath79generic) |
| 110 | Belkin F9J1108 v2 (AC1750 DB Wi-Fi) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`belkin_f9j1108-v2`](devices.md#ath79generic) |
| 111 | Belkin F9K1115 v2 (AC1750 DB Wi-Fi) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`belkin_f9k1115-v2`](devices.md#ath79generic) |
| 112 | Buffalo BHR-4GRV | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_bhr-4grv`](devices.md#ath79generic) |
| 113 | Buffalo BHR-4GRV2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_bhr-4grv2`](devices.md#ath79generic) |
| 114 | Buffalo WZR-450HP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-hp-g450h`](devices.md#ath79generic) |
| 115 | Buffalo WZR-450HP2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-450hp2`](devices.md#ath79generic) |
| 116 | Buffalo WZR-450HP2D | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-450hp2`](devices.md#ath79generic) |
| 117 | Buffalo WZR-600DHP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-600dhp`](devices.md#ath79generic) |
| 118 | Buffalo WZR-HP-AG300H | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-hp-ag300h`](devices.md#ath79generic) |
| 119 | Buffalo WZR-HP-G300NH (RTL8366RB switch) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-hp-g300nh-rb`](devices.md#ath79generic) |
| 120 | Buffalo WZR-HP-G300NH (RTL8366S switch) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-hp-g300nh-s`](devices.md#ath79generic) |
| 121 | Buffalo WZR-HP-G302H A1A0 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-hp-g302h-a1a0`](devices.md#ath79generic) |
| 122 | Buffalo WZR-HP-G450H | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`buffalo_wzr-hp-g450h`](devices.md#ath79generic) |
| 123 | COMFAST CF-E110N v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e110n-v2`](devices.md#ath79generic) |
| 124 | COMFAST CF-E120A v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e120a-v3`](devices.md#ath79generic) |
| 125 | COMFAST CF-E130N v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e130n-v2`](devices.md#ath79generic) |
| 126 | COMFAST CF-E313AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e313ac`](devices.md#ath79generic) |
| 127 | COMFAST CF-E314N v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e314n-v2`](devices.md#ath79generic) |
| 128 | COMFAST CF-E355AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e355ac-v2`](devices.md#ath79generic) |
| 129 | COMFAST CF-E375AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e375ac`](devices.md#ath79generic) |
| 130 | COMFAST CF-E380AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e380ac-v2`](devices.md#ath79generic) |
| 131 | COMFAST CF-E5 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e5`](devices.md#ath79generic) |
| 132 | COMFAST CF-E560AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e560ac`](devices.md#ath79generic) |
| 133 | COMFAST CF-E7 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-e5`](devices.md#ath79generic) |
| 134 | COMFAST CF-EW71 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-ew71-v2`](devices.md#ath79generic) |
| 135 | COMFAST CF-EW72 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-ew72`](devices.md#ath79generic) |
| 136 | COMFAST CF-WR650AC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-wr650ac-v1`](devices.md#ath79generic) |
| 137 | COMFAST CF-WR650AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-wr650ac-v2`](devices.md#ath79generic) |
| 138 | COMFAST CF-WR752AC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`comfast_cf-wr752ac-v1`](devices.md#ath79generic) |
| 139 | Compex WPJ344 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`compex_wpj344-16m`](devices.md#ath79generic) |
| 140 | Compex WPJ531 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`compex_wpj531-16m`](devices.md#ath79generic) |
| 141 | Compex WPJ558 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`compex_wpj558-16m`](devices.md#ath79generic) |
| 142 | Compex WPJ563 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`compex_wpj563`](devices.md#ath79generic) |
| 143 | D-Link COVR-C1200 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_covr-c1200-a1`](devices.md#ath79generic) |
| 144 | D-Link COVR-P2500 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_covr-p2500-a1`](devices.md#ath79generic) |
| 145 | D-Link DAP-1330 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dap-1330-a1`](devices.md#ath79generic) |
| 146 | D-Link DAP-1365 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dap-1365-a1`](devices.md#ath79generic) |
| 147 | D-Link DAP-2230 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dap-2230-a1`](devices.md#ath79generic) |
| 148 | D-Link DAP-2660 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dap-2660-a1`](devices.md#ath79generic) |
| 149 | D-Link DAP-2680 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dap-2680-a1`](devices.md#ath79generic) |
| 150 | D-Link DAP-2695 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dap-2695-a1`](devices.md#ath79generic) |
| 151 | D-Link DAP-3320 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dap-3320-a1`](devices.md#ath79generic) |
| 152 | D-Link DAP-3662 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dap-3662-a1`](devices.md#ath79generic) |
| 153 | D-Link DCH-G020 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dch-g020-a1`](devices.md#ath79generic) |
| 154 | D-Link DIR-505 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dir-505`](devices.md#ath79generic) |
| 155 | D-Link DIR-629 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dir-629-a1`](devices.md#ath79generic) |
| 156 | D-Link DIR-825 B1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dir-825-b1`](devices.md#ath79generic) |
| 157 | D-Link DIR-825 C1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dir-825-c1`](devices.md#ath79generic) |
| 158 | D-Link DIR-835 A1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dir-835-a1`](devices.md#ath79generic) |
| 159 | D-Link DIR-842 C1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dir-842-c1`](devices.md#ath79generic) |
| 160 | D-Link DIR-842 C2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dir-842-c2`](devices.md#ath79generic) |
| 161 | D-Link DIR-842 C3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dlink_dir-842-c3`](devices.md#ath79generic) |
| 162 | Dell SonicPoint ACe (APL26-0AE) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`dell_apl26-0ae`](devices.md#ath79generic) |
| 163 | Dell SonicPoint ACi (APL27-0B1) | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 | [`dell_apl27-0b1`](devices.md#ath79generic) |
| 164 | devolo dLAN pro 1200+ WiFi ac | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`devolo_dlan-pro-1200plus-ac`](devices.md#ath79generic) |
| 165 | devolo Magic 2 WiFi | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`devolo_magic-2-wifi`](devices.md#ath79generic) |
| 166 | devolo WiFi pro 1200e | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`devolo_dvl1200e`](devices.md#ath79generic) |
| 167 | devolo WiFi pro 1200i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`devolo_dvl1200i`](devices.md#ath79generic) |
| 168 | devolo WiFi pro 1750c | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`devolo_dvl1750c`](devices.md#ath79generic) |
| 169 | devolo WiFi pro 1750e | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`devolo_dvl1750e`](devices.md#ath79generic) |
| 170 | devolo WiFi pro 1750i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`devolo_dvl1750i`](devices.md#ath79generic) |
| 171 | devolo WiFi pro 1750x | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`devolo_dvl1750x`](devices.md#ath79generic) |
| 172 | ELECOM WAB-I1750-PS | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`elecom_wab-i1750-ps`](devices.md#ath79generic) |
| 173 | ELECOM WAB-S1167-PS | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`elecom_wab-s1167-ps`](devices.md#ath79generic) |
| 174 | ELECOM WAB-S600-PS | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`elecom_wab-s600-ps`](devices.md#ath79generic) |
| 175 | ELECOM WRC-1750GHBK2-I/C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`elecom_wrc-1750ghbk2-i`](devices.md#ath79generic) |
| 176 | ELECOM WRC-300GHBK2-I | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`elecom_wrc-300ghbk2-i`](devices.md#ath79generic) |
| 177 | Embedded Wireless Balin | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`embeddedwireless_balin`](devices.md#ath79generic) |
| 178 | Embedded Wireless Dorin | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`embeddedwireless_dorin`](devices.md#ath79generic) |
| 179 | EnGenius EAP1200H | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_eap1200h`](devices.md#ath79generic) |
| 180 | EnGenius EAP1750H | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_eap1750h`](devices.md#ath79generic) |
| 181 | EnGenius EAP300 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_eap300-v2`](devices.md#ath79generic) |
| 182 | EnGenius EAP600 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_eap600`](devices.md#ath79generic) |
| 183 | EnGenius ECB1200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_ecb1200`](devices.md#ath79generic) |
| 184 | EnGenius ECB1750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_ecb1750`](devices.md#ath79generic) |
| 185 | EnGenius ECB600 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_ecb600`](devices.md#ath79generic) |
| 186 | EnGenius ENS1750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_ens1750`](devices.md#ath79generic) |
| 187 | EnGenius ENS202EXT v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_ens202ext-v1`](devices.md#ath79generic) |
| 188 | EnGenius EnStationAC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_enstationac-v1`](devices.md#ath79generic) |
| 189 | EnGenius EPG5000 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_epg5000`](devices.md#ath79generic) |
| 190 | EnGenius ESR1200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_esr1200`](devices.md#ath79generic) |
| 191 | EnGenius ESR1750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_esr1750`](devices.md#ath79generic) |
| 192 | EnGenius ESR900 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_esr900`](devices.md#ath79generic) |
| 193 | EnGenius EWS511AP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_ews511ap`](devices.md#ath79generic) |
| 194 | EnGenius EWS660AP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`engenius_ews660ap`](devices.md#ath79generic) |
| 195 | Enterasys WS-AP3705i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`enterasys_ws-ap3705i`](devices.md#ath79generic) |
| 196 | eTactica EG200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`etactica_eg200`](devices.md#ath79generic) |
| 197 | Extreme Networks WS-AP3805i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`extreme-networks_ws-ap3805i`](devices.md#ath79generic) |
| 198 | Fortinet FAP-220-B | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`fortinet_fap-220-b`](devices.md#ath79generic) |
| 199 | Fortinet FAP-221-B | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`fortinet_fap-221-b`](devices.md#ath79generic) |
| 200 | Fortinet FAP-221-C | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 | [`fortinet_fap-221-c`](devices.md#ath79generic) |
| 201 | GL.iNet 6408 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_6408`](devices.md#ath79generic) |
| 202 | GL.iNet 6416 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_6416`](devices.md#ath79generic) |
| 203 | GL.iNet GL-AR150 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_gl-ar150`](devices.md#ath79generic) |
| 204 | GL.iNet GL-AR300M Lite | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_gl-ar300m-lite`](devices.md#ath79generic) |
| 205 | GL.iNet GL-AR300M16 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_gl-ar300m16`](devices.md#ath79generic) |
| 206 | GL.iNET GL-MiFi | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_gl-mifi`](devices.md#ath79generic) |
| 207 | GL.iNET GL-USB150 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_gl-usb150`](devices.md#ath79generic) |
| 208 | GL.iNet GL-X300B | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_gl-x300b`](devices.md#ath79generic) |
| 209 | GL.iNet GL-X750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`glinet_gl-x750`](devices.md#ath79generic) |
| 210 | Hak5 LAN Turtle | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`hak5_lan-turtle`](devices.md#ath79generic) |
| 211 | Hak5 Packet Squirrel | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`hak5_packet-squirrel`](devices.md#ath79generic) |
| 212 | Hak5 WiFi Pineapple NANO | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`hak5_wifi-pineapple-nano`](devices.md#ath79generic) |
| 213 | HiWiFi HC6361 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`hiwifi_hc6361`](devices.md#ath79generic) |
| 214 | Huawei AP5030DN | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`huawei_ap5030dn`](devices.md#ath79generic) |
| 215 | Huawei AP6010DN | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`huawei_ap6010dn`](devices.md#ath79generic) |
| 216 | I-O DATA ETG3-R | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`iodata_etg3-r`](devices.md#ath79generic) |
| 217 | I-O DATA WN-AC1167DGR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`iodata_wn-ac1167dgr`](devices.md#ath79generic) |
| 218 | I-O DATA WN-AC1600DGR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`iodata_wn-ac1600dgr`](devices.md#ath79generic) |
| 219 | I-O DATA WN-AC1600DGR2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`iodata_wn-ac1600dgr2`](devices.md#ath79generic) |
| 220 | I-O DATA WN-AC1600DGR3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`iodata_wn-ac1600dgr2`](devices.md#ath79generic) |
| 221 | I-O DATA WN-AG300DGR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`iodata_wn-ag300dgr`](devices.md#ath79generic) |
| 222 | jjPlus JA76PF2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`jjplus_ja76pf2`](devices.md#ath79generic) |
| 223 | jjPlus JWAP230 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`jjplus_jwap230`](devices.md#ath79generic) |
| 224 | Joy-IT JT-OR750i | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`joyit_jt-or750i`](devices.md#ath79generic) |
| 225 | KuWFi C910 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`kuwfi_c910`](devices.md#ath79generic) |
| 226 | KuWfi CPE830(D) | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 | [`yuncore_cpe830`](devices.md#ath79generic) |
| 227 | KuWFi N650 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`kuwfi_n650`](devices.md#ath79generic) |
| 228 | Letv LBA-047-CH | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`letv_lba-047-ch`](devices.md#ath79generic) |
| 229 | Librerouter LibreRouter v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`librerouter_librerouter-v1`](devices.md#ath79generic) |
| 230 | LONGDATA APS256 | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 | [`longdata_aps256`](devices.md#ath79generic) |
| 231 | Meraki MR12 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`meraki_mr12`](devices.md#ath79generic) |
| 232 | Meraki MR16 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`meraki_mr16`](devices.md#ath79generic) |
| 233 | Mercury MW4530R v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`mercury_mw4530r-v1`](devices.md#ath79generic) |
| 234 | MOXA AWK-1137C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`moxa_awk-1137c`](devices.md#ath79generic) |
| 235 | NEC Aterm WF1200CR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`nec_wf1200cr`](devices.md#ath79generic) |
| 236 | NEC Aterm WG1200CR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`nec_wg1200cr`](devices.md#ath79generic) |
| 237 | NEC Aterm WG1400HP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`nec_wg1400hp`](devices.md#ath79generic) |
| 238 | NEC Aterm WG1800HP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`nec_wg1800hp`](devices.md#ath79generic) |
| 239 | NEC Aterm WG1800HP2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`nec_wg1800hp2`](devices.md#ath79generic) |
| 240 | NEC Aterm WG2200HP | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 | [`nec_wg2200hp`](devices.md#ath79generic) |
| 241 | NEC Aterm WG800HP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`nec_wg800hp`](devices.md#ath79generic) |
| 242 | NETGEAR EX6250 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_ex7300-v2`](devices.md#ath79generic) |
| 243 | NETGEAR EX6400 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_ex7300`](devices.md#ath79generic) |
| 244 | NETGEAR EX6400 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_ex7300-v2`](devices.md#ath79generic) |
| 245 | NETGEAR EX6410 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_ex7300-v2`](devices.md#ath79generic) |
| 246 | NETGEAR EX6420 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_ex7300-v2`](devices.md#ath79generic) |
| 247 | NETGEAR EX7300 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_ex7300`](devices.md#ath79generic) |
| 248 | NETGEAR EX7300 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_ex7300-v2`](devices.md#ath79generic) |
| 249 | NETGEAR EX7320 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_ex7300-v2`](devices.md#ath79generic) |
| 250 | NETGEAR WNDAP360 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_wndap360`](devices.md#ath79generic) |
| 251 | NETGEAR WNDR3700 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_wndr3700`](devices.md#ath79generic) |
| 252 | NETGEAR WNDR3700 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_wndr3700-v2`](devices.md#ath79generic) |
| 253 | NETGEAR WNDR3800 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_wndr3800`](devices.md#ath79generic) |
| 254 | NETGEAR WNDR3800CH | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_wndr3800ch`](devices.md#ath79generic) |
| 255 | NETGEAR WNDRMAC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_wndrmac-v1`](devices.md#ath79generic) |
| 256 | NETGEAR WNDRMAC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_wndrmac-v2`](devices.md#ath79generic) |
| 257 | NETGEAR WNR2200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`netgear_wnr2200-16m`](devices.md#ath79generic)、[`netgear_wnr2200-8m`](devices.md#ath79generic) |
| 258 | Ocedo Koala | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ocedo_koala`](devices.md#ath79generic) |
| 259 | Ocedo Raccoon | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ocedo_raccoon`](devices.md#ath79generic) |
| 260 | Ocedo Ursus | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ocedo_ursus`](devices.md#ath79generic) |
| 261 | Onion Omega | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`onion_omega`](devices.md#ath79generic) |
| 262 | OpenMesh A40 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_a40`](devices.md#ath79generic) |
| 263 | OpenMesh A60 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_a60`](devices.md#ath79generic) |
| 264 | OpenMesh MR1750 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_mr1750-v1`](devices.md#ath79generic) |
| 265 | OpenMesh MR1750 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_mr1750-v2`](devices.md#ath79generic) |
| 266 | OpenMesh MR600 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_mr600-v1`](devices.md#ath79generic) |
| 267 | OpenMesh MR600 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_mr600-v2`](devices.md#ath79generic) |
| 268 | OpenMesh MR900 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_mr900-v1`](devices.md#ath79generic) |
| 269 | OpenMesh MR900 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_mr900-v2`](devices.md#ath79generic) |
| 270 | OpenMesh OM2P v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om2p-v1`](devices.md#ath79generic) |
| 271 | OpenMesh OM2P v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om2p-v2`](devices.md#ath79generic) |
| 272 | OpenMesh OM2P v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om2p-v4`](devices.md#ath79generic) |
| 273 | OpenMesh OM2P-HS v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om2p-hs-v1`](devices.md#ath79generic) |
| 274 | OpenMesh OM2P-HS v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om2p-hs-v2`](devices.md#ath79generic) |
| 275 | OpenMesh OM2P-HS v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om2p-hs-v3`](devices.md#ath79generic) |
| 276 | OpenMesh OM2P-HS v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om2p-hs-v4`](devices.md#ath79generic) |
| 277 | OpenMesh OM2P-LC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om2p-lc`](devices.md#ath79generic) |
| 278 | OpenMesh OM5P | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om5p`](devices.md#ath79generic) |
| 279 | OpenMesh OM5P-AC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om5p-ac-v1`](devices.md#ath79generic) |
| 280 | OpenMesh OM5P-AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om5p-ac-v2`](devices.md#ath79generic) |
| 281 | OpenMesh OM5P-AN | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`openmesh_om5p-an`](devices.md#ath79generic) |
| 282 | Phicomm K2T | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`phicomm_k2t`](devices.md#ath79generic) |
| 283 | PISEN Cloud Easy Power (WMM003N) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`pisen_wmm003n`](devices.md#ath79generic) |
| 284 | PISEN TS-D084 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`pisen_ts-d084`](devices.md#ath79generic) |
| 285 | PISEN WMB001N | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`pisen_wmb001n`](devices.md#ath79generic) |
| 286 | Plasma Cloud PA300 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`plasmacloud_pa300`](devices.md#ath79generic) |
| 287 | Plasma Cloud PA300E | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`plasmacloud_pa300e`](devices.md#ath79generic) |
| 288 | PowerCloud Systems CAP324 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`pcs_cap324`](devices.md#ath79generic) |
| 289 | PowerCloud Systems CR3000 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`pcs_cr3000`](devices.md#ath79generic) |
| 290 | PowerCloud Systems CR5000 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`pcs_cr5000`](devices.md#ath79generic) |
| 291 | Qihoo C301 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`qihoo_c301`](devices.md#ath79generic) |
| 292 | Qualcomm Atheros AP143 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`qca_ap143-16m`](devices.md#ath79generic)、[`qca_ap143-8m`](devices.md#ath79generic) |
| 293 | Qxwlan E1700AC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`qxwlan_e1700ac-v2-16m`](devices.md#ath79generic)、[`qxwlan_e1700ac-v2-8m`](devices.md#ath79generic) |
| 294 | Qxwlan E558 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`qxwlan_e558-v2-16m`](devices.md#ath79generic)、[`qxwlan_e558-v2-8m`](devices.md#ath79generic) |
| 295 | Qxwlan E600G v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`qxwlan_e600g-v2-16m`](devices.md#ath79generic)、[`qxwlan_e600g-v2-8m`](devices.md#ath79generic) |
| 296 | Qxwlan E600GAC v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`qxwlan_e600gac-v2-16m`](devices.md#ath79generic)、[`qxwlan_e600gac-v2-8m`](devices.md#ath79generic) |
| 297 | Qxwlan E750A v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`qxwlan_e750a-v4-16m`](devices.md#ath79generic)、[`qxwlan_e750a-v4-8m`](devices.md#ath79generic) |
| 298 | Qxwlan E750G v8 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`qxwlan_e750g-v8-16m`](devices.md#ath79generic)、[`qxwlan_e750g-v8-8m`](devices.md#ath79generic) |
| 299 | Rosinson WR818 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`rosinson_wr818`](devices.md#ath79generic) |
| 300 | Ruckus R500 | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 | [`ruckus_r500`](devices.md#ath79generic) |
| 301 | Ruckus ZoneFlex 7025 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ruckus_zf7025`](devices.md#ath79generic) |
| 302 | Ruckus ZoneFlex 7321\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ruckus_zf7321`](devices.md#ath79generic) |
| 303 | Ruckus ZoneFlex 7341\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ruckus_zf7341`](devices.md#ath79generic) |
| 304 | Ruckus ZoneFlex 7343\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ruckus_zf7363`](devices.md#ath79generic) |
| 305 | Ruckus ZoneFlex 7351\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ruckus_zf7351`](devices.md#ath79generic) |
| 306 | Ruckus ZoneFlex 7352/7372\[-E/-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ruckus_zf7372`](devices.md#ath79generic) |
| 307 | Ruckus ZoneFlex 7363\[-U\] | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ruckus_zf7363`](devices.md#ath79generic) |
| 308 | Samsung WAM250 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`samsung_wam250`](devices.md#ath79generic) |
| 309 | Siemens WS-AP3610 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`siemens_ws-ap3610`](devices.md#ath79generic) |
| 310 | Sitecom WLR-7100 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`sitecom_wlr-7100`](devices.md#ath79generic) |
| 311 | Sitecom WLR-8100 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`sitecom_wlr-8100`](devices.md#ath79generic) |
| 312 | Sophos AP100 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`sophos_ap100`](devices.md#ath79generic) |
| 313 | Sophos AP100C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`sophos_ap100c`](devices.md#ath79generic) |
| 314 | Sophos AP15 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`sophos_ap15`](devices.md#ath79generic) |
| 315 | Sophos AP15C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`sophos_ap15c`](devices.md#ath79generic) |
| 316 | Sophos AP55 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`sophos_ap55`](devices.md#ath79generic) |
| 317 | Sophos AP55C | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`sophos_ap55c`](devices.md#ath79generic) |
| 318 | Telco T1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`telco_t1`](devices.md#ath79generic) |
| 319 | Teltonika RUT230 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`teltonika_rut230-v1`](devices.md#ath79generic) |
| 320 | Teltonika RUT240 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 | [`teltonika_rut230-v1`](devices.md#ath79generic) |
| 321 | Teltonika RUT300 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`teltonika_rut300`](devices.md#ath79generic) |
| 322 | Teltonika RUT955 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`teltonika_rut955`](devices.md#ath79generic) |
| 323 | Teltonika RUT955 H7V3C0 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`teltonika_rut955-h7v3c0`](devices.md#ath79generic) |
| 324 | TP-Link Archer A6 v2 (US/TW) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c6-v2-us`](devices.md#ath79generic) |
| 325 | TP-Link Archer A7 v5 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-a7-v5`](devices.md#ath79generic) |
| 326 | TP-Link Archer A9 v6 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-a9-v6`](devices.md#ath79generic) |
| 327 | TP-Link Archer C2 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c2-v3`](devices.md#ath79generic) |
| 328 | TP-Link Archer C25 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c25-v1`](devices.md#ath79generic) |
| 329 | TP-Link Archer C5 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c5-v1`](devices.md#ath79generic) |
| 330 | TP-Link Archer C58 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c58-v1`](devices.md#ath79generic) |
| 331 | TP-Link Archer C59 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c59-v1`](devices.md#ath79generic) |
| 332 | TP-Link Archer C59 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c59-v2`](devices.md#ath79generic) |
| 333 | TP-Link Archer C6 v2 (EU/RU/JP) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c6-v2`](devices.md#ath79generic) |
| 334 | TP-Link Archer C6 v2 (US) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c6-v2-us`](devices.md#ath79generic) |
| 335 | TP-Link Archer C60 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c60-v1`](devices.md#ath79generic) |
| 336 | TP-Link Archer C60 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c60-v2`](devices.md#ath79generic) |
| 337 | TP-Link Archer C60 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c60-v3`](devices.md#ath79generic) |
| 338 | TP-Link Archer C7 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c7-v1`](devices.md#ath79generic) |
| 339 | TP-Link Archer C7 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c7-v2`](devices.md#ath79generic) |
| 340 | TP-Link Archer C7 v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-c7-v4`](devices.md#ath79generic) |
| 341 | TP-Link Archer D50 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-d50-v1`](devices.md#ath79generic) |
| 342 | TP-Link Archer D7 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-d7-v1`](devices.md#ath79generic) |
| 343 | TP-Link Archer D7b v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_archer-d7b-v1`](devices.md#ath79generic) |
| 344 | TP-Link CPE210 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe210-v1`](devices.md#ath79generic) |
| 345 | TP-Link CPE210 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe210-v2`](devices.md#ath79generic) |
| 346 | TP-Link CPE210 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe210-v3`](devices.md#ath79generic) |
| 347 | TP-Link CPE220 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe220-v2`](devices.md#ath79generic) |
| 348 | TP-Link CPE220 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe220-v3`](devices.md#ath79generic) |
| 349 | TP-Link CPE510 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe510-v1`](devices.md#ath79generic) |
| 350 | TP-Link CPE510 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe510-v2`](devices.md#ath79generic) |
| 351 | TP-Link CPE510 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe510-v3`](devices.md#ath79generic) |
| 352 | TP-Link CPE605 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe605-v1`](devices.md#ath79generic) |
| 353 | TP-Link CPE610 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe610-v1`](devices.md#ath79generic) |
| 354 | TP-Link CPE610 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe610-v2`](devices.md#ath79generic) |
| 355 | TP-Link CPE710 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe710-v1`](devices.md#ath79generic) |
| 356 | TP-Link CPE710 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_cpe710-v2`](devices.md#ath79generic) |
| 357 | TP-Link Deco M4R v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_deco-m4r-v1`](devices.md#ath79generic) |
| 358 | TP-Link Deco S4 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_deco-s4-v2`](devices.md#ath79generic) |
| 359 | TP-Link EAP225 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap225-v1`](devices.md#ath79generic) |
| 360 | TP-Link EAP225 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap225-v3`](devices.md#ath79generic) |
| 361 | TP-Link EAP225 v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap225-v4`](devices.md#ath79generic) |
| 362 | TP-Link EAP225-Outdoor v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap225-outdoor-v1`](devices.md#ath79generic) |
| 363 | TP-Link EAP225-Outdoor v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap225-outdoor-v3`](devices.md#ath79generic) |
| 364 | TP-Link EAP225-Wall v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap225-wall-v2`](devices.md#ath79generic) |
| 365 | TP-Link EAP245 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap245-v1`](devices.md#ath79generic) |
| 366 | TP-Link EAP245 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap245-v3`](devices.md#ath79generic) |
| 367 | TP-Link EAP265 HD v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_eap245-v3`](devices.md#ath79generic) |
| 368 | TP-Link RE350K v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_re350k-v1`](devices.md#ath79generic) |
| 369 | TP-Link RE450 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_re450-v3`](devices.md#ath79generic) |
| 370 | TP-Link RE455 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_re455-v1`](devices.md#ath79generic) |
| 371 | TP-Link TL-MR6400 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-mr6400-v1`](devices.md#ath79generic) |
| 372 | TP-Link TL-WA1201 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wa1201-v2`](devices.md#ath79generic) |
| 373 | TP-Link TL-WDR3500 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wdr3500-v1`](devices.md#ath79generic) |
| 374 | TP-Link TL-WDR3600 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wdr3600-v1`](devices.md#ath79generic) |
| 375 | TP-Link TL-WDR4300 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wdr4300-v1`](devices.md#ath79generic) |
| 376 | TP-Link TL-WDR4300 v1 (IL) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wdr4300-v1-il`](devices.md#ath79generic) |
| 377 | TP-Link TL-WDR4310 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wdr4310-v1`](devices.md#ath79generic) |
| 378 | TP-Link TL-WDR4900 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wdr4900-v2`](devices.md#ath79generic) |
| 379 | TP-Link TL-WDR6500 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wdr6500-v2`](devices.md#ath79generic) |
| 380 | TP-Link TL-WDR7500 v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wdr7500-v3`](devices.md#ath79generic) |
| 381 | TP-Link TL-WPA8630 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wpa8630-v1`](devices.md#ath79generic) |
| 382 | TP-Link TL-WR1043N v5 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr1043n-v5`](devices.md#ath79generic) |
| 383 | TP-Link TL-WR1043N/ND v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr1043nd-v2`](devices.md#ath79generic) |
| 384 | TP-Link TL-WR1043N/ND v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr1043nd-v3`](devices.md#ath79generic) |
| 385 | TP-Link TL-WR1043N/ND v4 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr1043nd-v4`](devices.md#ath79generic) |
| 386 | TP-Link TL-WR1045ND v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr1045nd-v2`](devices.md#ath79generic) |
| 387 | TP-Link TL-WR2543N/ND v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr2543-v1`](devices.md#ath79generic) |
| 388 | TP-Link TL-WR810N v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr810n-v1`](devices.md#ath79generic) |
| 389 | TP-Link TL-WR841HP v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr841hp-v2`](devices.md#ath79generic) |
| 390 | TP-Link TL-WR841HP v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr841hp-v3`](devices.md#ath79generic) |
| 391 | TP-Link TL-WR842N v3 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr842n-v3`](devices.md#ath79generic) |
| 392 | TP-Link TL-WR902AC v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr902ac-v1`](devices.md#ath79generic) |
| 393 | TP-Link TL-WR941HP v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_tl-wr941hp-v1`](devices.md#ath79generic) |
| 394 | TP-Link WBS210 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_wbs210-v1`](devices.md#ath79generic) |
| 395 | TP-Link WBS210 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_wbs210-v2`](devices.md#ath79generic) |
| 396 | TP-Link WBS510 v1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_wbs510-v1`](devices.md#ath79generic) |
| 397 | TP-Link WBS510 v2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`tplink_wbs510-v2`](devices.md#ath79generic) |
| 398 | Trendnet TEW-673GRU v1.0R | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`trendnet_tew-673gru`](devices.md#ath79generic) |
| 399 | Trendnet TEW-823DRU v1.0R | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`trendnet_tew-823dru`](devices.md#ath79generic) |
| 400 | Ubiquiti airCube AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_aircube-ac`](devices.md#ath79generic) |
| 401 | Ubiquiti airCube ISP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_aircube-isp`](devices.md#ath79generic) |
| 402 | Ubiquiti AirGrid M5 HP XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanostation-loco-m-xw`](devices.md#ath79generic) |
| 403 | Ubiquiti AmpliFi Router HD | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_amplifi-router-hd`](devices.md#ath79generic) |
| 404 | Ubiquiti Bullet AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_bullet-ac`](devices.md#ath79generic) |
| 405 | Ubiquiti Bullet M XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_bullet-m-xw`](devices.md#ath79generic) |
| 406 | Ubiquiti EdgeSwitch 5XP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_edgeswitch-5xp`](devices.md#ath79generic) |
| 407 | Ubiquiti EdgeSwitch 8XP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_edgeswitch-8xp`](devices.md#ath79generic) |
| 408 | Ubiquiti LiteAP ac (LAP-120) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_lap-120`](devices.md#ath79generic) |
| 409 | Ubiquiti LiteBeam AC Gen2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_litebeam-ac-gen2`](devices.md#ath79generic) |
| 410 | Ubiquiti LiteBeam M5 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_litebeam-m5-xw`](devices.md#ath79generic) |
| 411 | Ubiquiti NanoBeam AC Gen1 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanobeam-ac`](devices.md#ath79generic) |
| 412 | Ubiquiti NanoBeam AC Gen1 (XC) | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanobeam-ac-xc`](devices.md#ath79generic) |
| 413 | Ubiquiti NanoBeam AC Gen2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanobeam-ac-gen2`](devices.md#ath79generic) |
| 414 | Ubiquiti NanoBeam M5 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanostation-loco-m-xw`](devices.md#ath79generic) |
| 415 | Ubiquiti Nanostation AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanostation-ac`](devices.md#ath79generic) |
| 416 | Ubiquiti Nanostation AC loco | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanostation-ac-loco`](devices.md#ath79generic) |
| 417 | Ubiquiti Nanostation Loco M XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanostation-loco-m-xw`](devices.md#ath79generic) |
| 418 | Ubiquiti Nanostation M XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanostation-m-xw`](devices.md#ath79generic) |
| 419 | Ubiquiti PowerBeam 5AC 500 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_powerbeam-5ac-500`](devices.md#ath79generic) |
| 420 | Ubiquiti PowerBeam 5AC Gen2 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_powerbeam-5ac-gen2`](devices.md#ath79generic) |
| 421 | Ubiquiti PowerBeam M2 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_powerbeam-m2-xw`](devices.md#ath79generic) |
| 422 | Ubiquiti PowerBeam M5 300 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_nanostation-loco-m-xw`](devices.md#ath79generic) |
| 423 | Ubiquiti PowerBeam M5 XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_powerbeam-m5-xw`](devices.md#ath79generic) |
| 424 | Ubiquiti PowerBridge M XM | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_powerbridge-m`](devices.md#ath79generic) |
| 425 | Ubiquiti Rocket 5AC Lite | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_rocket-5ac-lite`](devices.md#ath79generic) |
| 426 | Ubiquiti Rocket M XM | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_rocket-m`](devices.md#ath79generic) |
| 427 | Ubiquiti Rocket M XW | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_bullet-m-xw`](devices.md#ath79generic) |
| 428 | Ubiquiti RouterStation | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_routerstation`](devices.md#ath79generic) |
| 429 | Ubiquiti RouterStation Pro | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_routerstation-pro`](devices.md#ath79generic) |
| 430 | Ubiquiti UniFi AC Lite | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifiac-lite`](devices.md#ath79generic) |
| 431 | Ubiquiti UniFi AC LR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifiac-lr`](devices.md#ath79generic) |
| 432 | Ubiquiti UniFi AC Mesh | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifiac-mesh`](devices.md#ath79generic) |
| 433 | Ubiquiti UniFi AC Mesh Pro | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifiac-mesh-pro`](devices.md#ath79generic) |
| 434 | Ubiquiti UniFi AC Pro | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifiac-pro`](devices.md#ath79generic) |
| 435 | Ubiquiti UniFi AP | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifi-ap`](devices.md#ath79generic) |
| 436 | Ubiquiti UniFi AP LR | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifi-ap-lr`](devices.md#ath79generic) |
| 437 | Ubiquiti UniFi AP Outdoor+ | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifi-ap-outdoor-plus`](devices.md#ath79generic) |
| 438 | Ubiquiti UniFi AP Pro | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_unifi-ap-pro`](devices.md#ath79generic) |
| 439 | Ubiquiti UniFi Swiss Army Knife Ultra | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`ubnt_uk-ultra`](devices.md#ath79generic) |
| 440 | Wallys DR531 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`wallys_dr531`](devices.md#ath79generic) |
| 441 | WatchGuard AP100 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`watchguard_ap100`](devices.md#ath79generic) |
| 442 | WatchGuard AP200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`watchguard_ap200`](devices.md#ath79generic) |
| 443 | WatchGuard AP300 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`watchguard_ap300`](devices.md#ath79generic) |
| 444 | WatchGuard AP320 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`airtight_c-75`](devices.md#ath79generic) |
| 445 | Western Digital My Net N600 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`wd_mynet-n600`](devices.md#ath79generic) |
| 446 | Western Digital My Net N750 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`wd_mynet-n750`](devices.md#ath79generic) |
| 447 | Winchannel WB2000 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`winchannel_wb2000`](devices.md#ath79generic) |
| 448 | Xiaomi AIoT AC2350 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`xiaomi_aiot-ac2350`](devices.md#ath79generic) |
| 449 | Xiaomi Mi Router 4Q | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`xiaomi_mi-router-4q`](devices.md#ath79generic) |
| 450 | YunCore A770 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`yuncore_a770`](devices.md#ath79generic) |
| 451 | YunCore A782 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`yuncore_a782`](devices.md#ath79generic) |
| 452 | YunCore A930 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`yuncore_a930`](devices.md#ath79generic) |
| 453 | YunCore CPE830(D) | MIPS 大端 · `mips_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mips_24kc) | 🟡 | [`yuncore_cpe830`](devices.md#ath79generic) |
| 454 | YunCore XD3200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`yuncore_xd3200`](devices.md#ath79generic) |
| 455 | YunCore XD4200 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`yuncore_xd4200`](devices.md#ath79generic) |
| 456 | ZBT WD323 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`zbtlink_zbt-wd323`](devices.md#ath79generic) |
| 457 | Zyxel NBG6616 | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`zyxel_nbg6616`](devices.md#ath79generic) |
| 458 | Zyxel NWA1100 NH | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`zyxel_nwa1100-nh`](devices.md#ath79generic) |
| 459 | Zyxel NWA1121 NI | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`zyxel_nwa1121-ni`](devices.md#ath79generic) |
| 460 | Zyxel NWA1123 AC | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`zyxel_nwa1123-ac`](devices.md#ath79generic) |
| 461 | Zyxel NWA1123 NI | MIPS 大端 · `mips_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mips_24kc) | 🟡 | [`zyxel_nwa1123-ni`](devices.md#ath79generic) |

### 462–463　bcm27xx/bcm2711 · 2 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 462 | Raspberry Pi 400 | ARM64 · `aarch64_cortex-a72` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a72) | 🟡 | [`rpi-4`](devices.md#bcm27xxbcm2711) |
| 463 | Raspberry Pi Compute Module 4 | ARM64 · `aarch64_cortex-a72` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a72) | 🟡 | [`rpi-4`](devices.md#bcm27xxbcm2711) |

### 464–465　bcm27xx/bcm2712 · 2 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 464 | Raspberry Pi 500 | ARM64 · `aarch64_cortex-a76` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a76) | 🟡 | [`rpi-5`](devices.md#bcm27xxbcm2712) |
| 465 | Raspberry Pi Compute Module 5 | ARM64 · `aarch64_cortex-a76` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a76) | 🟡 | [`rpi-5`](devices.md#bcm27xxbcm2712) |

### 466–540　ipq40xx/generic · 75 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 466 | 8devices Habanero DVK | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`8dev_habanero-dvk`](devices.md#ipq40xxgeneric) |
| 467 | 8devices Jalapeno | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`8dev_jalapeno`](devices.md#ipq40xxgeneric) |
| 468 | ALFA Network AP120C-AC | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`alfa-network_ap120c-ac`](devices.md#ipq40xxgeneric) |
| 469 | Aruba AP-303 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`aruba_ap-303`](devices.md#ipq40xxgeneric) |
| 470 | Aruba AP-303H | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`aruba_ap-303h`](devices.md#ipq40xxgeneric) |
| 471 | Aruba AP-365 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`aruba_ap-365`](devices.md#ipq40xxgeneric) |
| 472 | ASUS Lyra (MAP-AC2200) | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`asus_map-ac2200`](devices.md#ipq40xxgeneric) |
| 473 | ASUS Lyra Mini (MAP-AC1300) | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`asus_map-ac1300`](devices.md#ipq40xxgeneric) |
| 474 | ASUS RT-AC2200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`asus_rt-ac42u`](devices.md#ipq40xxgeneric) |
| 475 | ASUS RT-AC42U | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`asus_rt-ac42u`](devices.md#ipq40xxgeneric) |
| 476 | ASUS RT-AC58U | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`asus_rt-ac58u`](devices.md#ipq40xxgeneric) |
| 477 | ASUS RT-ACRH13 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`asus_rt-ac58u`](devices.md#ipq40xxgeneric) |
| 478 | ASUS RT-ACRH17 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`asus_rt-ac42u`](devices.md#ipq40xxgeneric) |
| 479 | AVM FRITZ!Box 4040 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`avm_fritzbox-4040`](devices.md#ipq40xxgeneric) |
| 480 | AVM FRITZ!Box 7520 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`avm_fritzbox-7530`](devices.md#ipq40xxgeneric) |
| 481 | AVM FRITZ!Box 7530 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`avm_fritzbox-7530`](devices.md#ipq40xxgeneric) |
| 482 | AVM FRITZ!Repeater 1200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`avm_fritzrepeater-1200`](devices.md#ipq40xxgeneric) |
| 483 | AVM FRITZ!Repeater 3000 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`avm_fritzrepeater-3000`](devices.md#ipq40xxgeneric) |
| 484 | Buffalo WTR-M2133HP | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`buffalo_wtr-m2133hp`](devices.md#ipq40xxgeneric) |
| 485 | Cell C RTL30VW | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`cellc_rtl30vw`](devices.md#ipq40xxgeneric) |
| 486 | Cisco Meraki GX20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`meraki_gx20`](devices.md#ipq40xxgeneric) |
| 487 | Cisco Meraki MR30H | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`meraki_mr30h`](devices.md#ipq40xxgeneric) |
| 488 | Cisco Meraki MR33 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`meraki_mr33`](devices.md#ipq40xxgeneric) |
| 489 | Cisco Meraki MR74 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`meraki_mr74`](devices.md#ipq40xxgeneric) |
| 490 | Cisco Meraki Z3 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`meraki_z3`](devices.md#ipq40xxgeneric) |
| 491 | D-Link DAP-2610 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`dlink_dap-2610`](devices.md#ipq40xxgeneric) |
| 492 | Edgecore ECW5211 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`edgecore_ecw5211`](devices.md#ipq40xxgeneric) |
| 493 | EnGenius EAP1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5 | [IPK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`engenius_eap1300`](devices.md#ipq40xxgeneric) |
| 494 | EnGenius EAP1300EXT | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5 | [IPK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`engenius_eap1300`](devices.md#ipq40xxgeneric) |
| 495 | Extreme Networks WS-AP3915i | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`extreme-networks_ws-ap3915i`](devices.md#ipq40xxgeneric) |
| 496 | Extreme Networks WS-AP391x | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`extreme-networks_ws-ap391x`](devices.md#ipq40xxgeneric) |
| 497 | EZVIZ CS-W3-WD1200G EUP | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`ezviz_cs-w3-wd1200g-eup`](devices.md#ipq40xxgeneric) |
| 498 | GL.iNet GL-B2200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`glinet_gl-b2200`](devices.md#ipq40xxgeneric) |
| 499 | GL.iNet GL-S1300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`glinet_gl-s1300`](devices.md#ipq40xxgeneric) |
| 500 | Linksys MR6350 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`linksys_mr6350`](devices.md#ipq40xxgeneric) |
| 501 | Linksys MR8300 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`linksys_mr8300`](devices.md#ipq40xxgeneric) |
| 502 | Linksys VLP01 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`linksys_whw01`](devices.md#ipq40xxgeneric) |
| 503 | Linksys WHW01 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`linksys_whw01`](devices.md#ipq40xxgeneric) |
| 504 | Linksys WHW03 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`linksys_whw03`](devices.md#ipq40xxgeneric) |
| 505 | Linksys WHW03 V2 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`linksys_whw03v2`](devices.md#ipq40xxgeneric) |
| 506 | Luma Home WRTQ-329ACN | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`luma_wrtq-329acn`](devices.md#ipq40xxgeneric) |
| 507 | MobiPromo CM520-79F | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`mobipromo_cm520-79f`](devices.md#ipq40xxgeneric) |
| 508 | NETGEAR EX6100 v2 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_ex6100v2`](devices.md#ipq40xxgeneric) |
| 509 | NETGEAR EX6150 v2 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_ex6150v2`](devices.md#ipq40xxgeneric) |
| 510 | NETGEAR LBR20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_lbr20`](devices.md#ipq40xxgeneric) |
| 511 | NETGEAR RBR20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_rbr20`](devices.md#ipq40xxgeneric) |
| 512 | NETGEAR RBR40 v1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_rbr40`](devices.md#ipq40xxgeneric) |
| 513 | NETGEAR RBR50 v1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_rbr50`](devices.md#ipq40xxgeneric) |
| 514 | NETGEAR RBS20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 25.12.0 | [APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_rbs20`](devices.md#ipq40xxgeneric) |
| 515 | NETGEAR RBS40 v1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_rbs40`](devices.md#ipq40xxgeneric) |
| 516 | NETGEAR RBS50 v1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_rbs50`](devices.md#ipq40xxgeneric) |
| 517 | NETGEAR SRR60 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_srr60`](devices.md#ipq40xxgeneric) |
| 518 | NETGEAR SRS60 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_srs60`](devices.md#ipq40xxgeneric) |
| 519 | Netgear WAC510 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`netgear_wac510`](devices.md#ipq40xxgeneric) |
| 520 | OpenMesh A42 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`openmesh_a42`](devices.md#ipq40xxgeneric) |
| 521 | OpenMesh A62 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`openmesh_a62`](devices.md#ipq40xxgeneric) |
| 522 | P&amp;W R619AC | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`p2w_r619ac-128m`](devices.md#ipq40xxgeneric)、[`p2w_r619ac-64m`](devices.md#ipq40xxgeneric) |
| 523 | Pakedge WR-1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`pakedge_wr-1`](devices.md#ipq40xxgeneric) |
| 524 | Plasma Cloud PA1200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`plasmacloud_pa1200`](devices.md#ipq40xxgeneric) |
| 525 | Plasma Cloud PA2200 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`plasmacloud_pa2200`](devices.md#ipq40xxgeneric) |
| 526 | Qxwlan E2600AC C1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`qxwlan_e2600ac-c1`](devices.md#ipq40xxgeneric) |
| 527 | Qxwlan E2600AC C2 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`qxwlan_e2600ac-c2`](devices.md#ipq40xxgeneric) |
| 528 | SKSpruce WIA3300-20 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`skspruce_wia3300-20`](devices.md#ipq40xxgeneric) |
| 529 | Sony NCP-HG100/Cellular | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`sony_ncp-hg100-cellular`](devices.md#ipq40xxgeneric) |
| 530 | Teltonika RUTX50 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`teltonika_rutx50`](devices.md#ipq40xxgeneric) |
| 531 | Wallys DR40X9 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`wallys_dr40x9`](devices.md#ipq40xxgeneric) |
| 532 | YYeTs LE1 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`yyets_le1`](devices.md#ipq40xxgeneric) |
| 533 | ZTE MF18A | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`zte_mf18a`](devices.md#ipq40xxgeneric) |
| 534 | ZTE MF282Plus | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`zte_mf282plus`](devices.md#ipq40xxgeneric) |
| 535 | ZTE MF286D | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`zte_mf286d`](devices.md#ipq40xxgeneric) |
| 536 | ZTE MF287 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`zte_mf287`](devices.md#ipq40xxgeneric) |
| 537 | ZTE MF287Plus | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`zte_mf287plus`](devices.md#ipq40xxgeneric) |
| 538 | ZTE MF287Pro | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`zte_mf287pro`](devices.md#ipq40xxgeneric) |
| 539 | ZTE MF289F | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`zte_mf289f`](devices.md#ipq40xxgeneric) |
| 540 | Zyxel NBG6617 | ARMv7 · `arm_cortex-a7_neon-vfpv4` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-arm_cortex-a7_neon-vfpv4) | 🟡 | [`zyxel_nbg6617`](devices.md#ipq40xxgeneric) |

### 541–698　mediatek/filogic · 158 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 541 | 7Links WLR-1300 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`wavlink_wl-wn573hx3`](devices.md#mediatekfilogic) |
| 542 | ABT ASR3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`abt_asr3000`](devices.md#mediatekfilogic) |
| 543 | Acelink EW-7886CAX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`acelink_ew-7886cax`](devices.md#mediatekfilogic) |
| 544 | Acer Connect Vero W6m | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`acer_vero-w6m`](devices.md#mediatekfilogic) |
| 545 | Acer Predator Connect W6 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`acer_predator-w6`](devices.md#mediatekfilogic) |
| 546 | Acer Predator Connect W6d | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`acer_predator-w6d`](devices.md#mediatekfilogic) |
| 547 | Acer Predator Connect W6x | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`acer_predator-w6x-stock`](devices.md#mediatekfilogic)、[`acer_predator-w6x-ubootmod`](devices.md#mediatekfilogic) |
| 548 | Adtran SDG-8612 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`smartrg_sdg-8612`](devices.md#mediatekfilogic) |
| 549 | Adtran SDG-8614 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`smartrg_sdg-8614`](devices.md#mediatekfilogic) |
| 550 | Adtran SDG-8622 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`smartrg_sdg-8622`](devices.md#mediatekfilogic) |
| 551 | Adtran SDG-8632 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`smartrg_sdg-8632`](devices.md#mediatekfilogic) |
| 552 | Adtran SDG-8733 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`smartrg_sdg-8733`](devices.md#mediatekfilogic) |
| 553 | Adtran SDG-8733A | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`smartrg_sdg-8733a`](devices.md#mediatekfilogic) |
| 554 | Adtran SDG-8734 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`smartrg_sdg-8734`](devices.md#mediatekfilogic) |
| 555 | Airpi AP3000M | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`airpi_ap3000m`](devices.md#mediatekfilogic) |
| 556 | Arcadyan Mozart | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`arcadyan_mozart`](devices.md#mediatekfilogic) |
| 557 | AsiaRF AP7986 003 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asiarf_ap7986-003`](devices.md#mediatekfilogic) |
| 558 | ASUS RT-AX1800HP V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_rt-ax57m`](devices.md#mediatekfilogic) |
| 559 | ASUS RT-AX1800S V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_rt-ax57m`](devices.md#mediatekfilogic) |
| 560 | ASUS RT-AX3000S | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_rt-ax57m`](devices.md#mediatekfilogic) |
| 561 | ASUS RT-AX54HP V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_rt-ax57m`](devices.md#mediatekfilogic) |
| 562 | ASUS RT-AX57M | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_rt-ax57m`](devices.md#mediatekfilogic) |
| 563 | ASUS TUF-AX4200 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_tuf-ax4200`](devices.md#mediatekfilogic) |
| 564 | ASUS TUF-AX4200Q | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_tuf-ax4200q`](devices.md#mediatekfilogic) |
| 565 | ASUS TUF-AX6000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_tuf-ax6000`](devices.md#mediatekfilogic) |
| 566 | ASUS ZenWiFi BT8 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`asus_zenwifi-bt8`](devices.md#mediatekfilogic)、[`asus_zenwifi-bt8-ubootmod`](devices.md#mediatekfilogic) |
| 567 | Bananapi BPi-R4 2.5GE | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`bananapi_bpi-r4-poe`](devices.md#mediatekfilogic) |
| 568 | Bananapi BPi-R4 Lite | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`bananapi_bpi-r4-lite`](devices.md#mediatekfilogic) |
| 569 | Bazis AX3000WM | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`bazis_ax3000wm`](devices.md#mediatekfilogic) |
| 570 | Buffalo WSR-6000AX8 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`buffalo_wsr-6000ax8`](devices.md#mediatekfilogic) |
| 571 | Buffalo WSR-6000AX8P | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`buffalo_wsr-6000ax8`](devices.md#mediatekfilogic) |
| 572 | Cetron CT3003 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cetron_ct3003`](devices.md#mediatekfilogic) |
| 573 | CMCC A10 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cmcc_a10-stock`](devices.md#mediatekfilogic)、[`cmcc_a10-ubootmod`](devices.md#mediatekfilogic) |
| 574 | CMCC RAX3000M | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cmcc_rax3000m`](devices.md#mediatekfilogic) |
| 575 | CMCC RAX3000Me | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cmcc_rax3000m`](devices.md#mediatekfilogic) |
| 576 | COMFAST CF-E393AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`comfast_cf-e393ax`](devices.md#mediatekfilogic) |
| 577 | COMFAST CF-E395AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`comfast_cf-e393ax`](devices.md#mediatekfilogic) |
| 578 | COMFAST CF-WR632AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`comfast_cf-wr632ax`](devices.md#mediatekfilogic)、[`comfast_cf-wr632ax-ubootmod`](devices.md#mediatekfilogic) |
| 579 | Confiabits MT7981 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`confiabits_mt7981`](devices.md#mediatekfilogic) |
| 580 | CreatLentem CLT-R30B1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`creatlentem_clt-r30b1`](devices.md#mediatekfilogic)、[`creatlentem_clt-r30b1-112m`](devices.md#mediatekfilogic) |
| 581 | Cudy AP3000 Outdoor v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_ap3000outdoor-v1`](devices.md#mediatekfilogic) |
| 582 | Cudy AP3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_ap3000-v1`](devices.md#mediatekfilogic) |
| 583 | Cudy AP3000 Wall v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_ap3000wall-v1`](devices.md#mediatekfilogic) |
| 584 | Cudy M3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_m3000-v1`](devices.md#mediatekfilogic) |
| 585 | Cudy RE3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_re3000-v1`](devices.md#mediatekfilogic) |
| 586 | Cudy TR3000 256mb v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_tr3000-256mb-v1`](devices.md#mediatekfilogic) |
| 587 | Cudy TR3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_tr3000-v1`](devices.md#mediatekfilogic)、[`cudy_tr3000-v1-ubootmod`](devices.md#mediatekfilogic) |
| 588 | Cudy WBR3000UAX v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_wbr3000uax-v1`](devices.md#mediatekfilogic)、[`cudy_wbr3000uax-v1-ubootmod`](devices.md#mediatekfilogic) |
| 589 | Cudy WR3000E v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_wr3000e-v1`](devices.md#mediatekfilogic) |
| 590 | Cudy WR3000H v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_wr3000h-v1`](devices.md#mediatekfilogic) |
| 591 | Cudy WR3000P v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_wr3000p-v1`](devices.md#mediatekfilogic) |
| 592 | Cudy WR3000S v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cudy_wr3000s-v1`](devices.md#mediatekfilogic) |
| 593 | D-Link AQUILA PRO AI M30 A1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`dlink_aquila-pro-ai-m30-a1`](devices.md#mediatekfilogic) |
| 594 | D-Link AQUILA PRO AI M60 A1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`dlink_aquila-pro-ai-m60-a1`](devices.md#mediatekfilogic) |
| 595 | Dragonglass DGX21 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`creatlentem_clt-r30b1`](devices.md#mediatekfilogic)、[`creatlentem_clt-r30b1-112m`](devices.md#mediatekfilogic) |
| 596 | E-Life ETR631-T | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`konka_komi-a31`](devices.md#mediatekfilogic) |
| 597 | E-Life ETR635-U | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`konka_komi-a31`](devices.md#mediatekfilogic) |
| 598 | Edgecore EAP111 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`edgecore_eap111`](devices.md#mediatekfilogic) |
| 599 | EDUP RT2980 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`creatlentem_clt-r30b1`](devices.md#mediatekfilogic)、[`creatlentem_clt-r30b1-112m`](devices.md#mediatekfilogic) |
| 600 | ELECOM WRC-X3000GS3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`elecom_wrc-x3000gs3`](devices.md#mediatekfilogic) |
| 601 | GatoNetworks gdsp | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`gatonetworks_gdsp`](devices.md#mediatekfilogic) |
| 602 | GL.iNet GL-MT2500 Airoha PHY | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`glinet_gl-mt2500-airoha`](devices.md#mediatekfilogic) |
| 603 | GL.iNet GL-MT2500 MaxLinear PHY | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`glinet_gl-mt2500`](devices.md#mediatekfilogic) |
| 604 | GLC W7 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netis_nx30v2`](devices.md#mediatekfilogic) |
| 605 | GWBN GW3001 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netis_nx30v2`](devices.md#mediatekfilogic) |
| 606 | H3C Magic NX30 Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`h3c_magic-nx30-pro`](devices.md#mediatekfilogic) |
| 607 | Huasifei WH3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`huasifei_wh3000`](devices.md#mediatekfilogic) |
| 608 | Huasifei WH3000 Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`huasifei_wh3000-pro`](devices.md#mediatekfilogic) |
| 609 | Imou HX21 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`imou_hx21`](devices.md#mediatekfilogic) |
| 610 | ipTIME AX3000M | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`iptime_ax3000m`](devices.md#mediatekfilogic) |
| 611 | ipTIME AX3000Q | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`iptime_ax3000q`](devices.md#mediatekfilogic) |
| 612 | ipTIME AX3000SE | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`iptime_ax3000se`](devices.md#mediatekfilogic) |
| 613 | ipTIME AX3000SM | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`iptime_ax3000sm`](devices.md#mediatekfilogic) |
| 614 | ipTIME AX7800M-6E | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`iptime_ax7800m-6e`](devices.md#mediatekfilogic) |
| 615 | JCG Q30 PRO | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`jcg_q30-pro`](devices.md#mediatekfilogic) |
| 616 | JDCloud RE-CP-03 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`jdcloud_re-cp-03`](devices.md#mediatekfilogic) |
| 617 | Kebidumei AX3000-U22 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`kebidumei_ax3000-u22`](devices.md#mediatekfilogic) |
| 618 | Keenetic KN-1812 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`keenetic_kn-1812`](devices.md#mediatekfilogic) |
| 619 | Keenetic KN-3711 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`keenetic_kn-3711`](devices.md#mediatekfilogic) |
| 620 | Keenetic KN-3811 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`keenetic_kn-3811`](devices.md#mediatekfilogic) |
| 621 | Keenetic KN-3911 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`keenetic_kn-3911`](devices.md#mediatekfilogic) |
| 622 | Konka KOMI A31 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`konka_komi-a31`](devices.md#mediatekfilogic) |
| 623 | Livinet Li228 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`creatlentem_clt-r30b1`](devices.md#mediatekfilogic)、[`creatlentem_clt-r30b1-112m`](devices.md#mediatekfilogic) |
| 624 | MediaTek MT7981 rfb | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mediatek_mt7981-rfb`](devices.md#mediatekfilogic) |
| 625 | MediaTek MT7986 rfba AP (NAND) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mediatek_mt7986a-rfb-nand`](devices.md#mediatekfilogic) |
| 626 | MediaTek MT7987A rfb | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mediatek_mt7987a-rfb`](devices.md#mediatekfilogic) |
| 627 | MediaTek MT7988A rfb | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mediatek_mt7988a-rfb`](devices.md#mediatekfilogic) |
| 628 | MediaTek MTK7986 rfbb AP | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mediatek_mt7986b-rfb`](devices.md#mediatekfilogic) |
| 629 | MERCUSYS MR80X v3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mercusys_mr80x-v3`](devices.md#mediatekfilogic) |
| 630 | MERCUSYS MR85X | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mercusys_mr85x`](devices.md#mediatekfilogic) |
| 631 | MERCUSYS MR90X v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mercusys_mr90x-v1`](devices.md#mediatekfilogic) |
| 632 | MERCUSYS MR90X v1 (UBI) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`mercusys_mr90x-v1-ubi`](devices.md#mediatekfilogic) |
| 633 | Netcore N30PRO | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netis_nx30v2`](devices.md#mediatekfilogic) |
| 634 | Netcore N60 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netcore_n60`](devices.md#mediatekfilogic) |
| 635 | Netcore N60 Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netcore_n60-pro`](devices.md#mediatekfilogic) |
| 636 | Netcore POWER30AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netis_nx30v2`](devices.md#mediatekfilogic) |
| 637 | Netcraze NC-1812 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netcraze_nc-1812`](devices.md#mediatekfilogic) |
| 638 | NETGEAR EAX11 v3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netgear_eax17`](devices.md#mediatekfilogic) |
| 639 | NETGEAR EAX12 v2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netgear_eax17`](devices.md#mediatekfilogic) |
| 640 | NETGEAR EAX14 v3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netgear_eax17`](devices.md#mediatekfilogic) |
| 641 | NETGEAR EAX15 v3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netgear_eax17`](devices.md#mediatekfilogic) |
| 642 | NETGEAR EAX16 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netgear_eax17`](devices.md#mediatekfilogic) |
| 643 | NETGEAR EAX17 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netgear_eax17`](devices.md#mediatekfilogic) |
| 644 | NETGEAR EAX19 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netgear_eax17`](devices.md#mediatekfilogic) |
| 645 | NETGEAR WAX220 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netgear_wax220`](devices.md#mediatekfilogic) |
| 646 | Netis NX30V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netis_nx30v2`](devices.md#mediatekfilogic) |
| 647 | netis NX31 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netis_nx31`](devices.md#mediatekfilogic) |
| 648 | netis NX32U | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`netis_nx32u`](devices.md#mediatekfilogic) |
| 649 | Nokia EA0326GMP | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`nokia_ea0326gmp`](devices.md#mediatekfilogic) |
| 650 | NRadio C8-668GL | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`nradio_c8-668gl`](devices.md#mediatekfilogic) |
| 651 | OpenEmbed SOM7981 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`openembed_som7981`](devices.md#mediatekfilogic) |
| 652 | OpenFi 6C | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`openfi_6c`](devices.md#mediatekfilogic) |
| 653 | Qihoo 360T7 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`qihoo_360t7`](devices.md#mediatekfilogic) |
| 654 | Routerich AX3000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`routerich_ax3000`](devices.md#mediatekfilogic)、[`routerich_ax3000-ubootmod`](devices.md#mediatekfilogic) |
| 655 | Routerich AX3000 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`routerich_ax3000-v1`](devices.md#mediatekfilogic) |
| 656 | Routerich BE7200 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`routerich_be7200`](devices.md#mediatekfilogic) |
| 657 | Ruijie RG-X60 Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`ruijie_rg-x60-pro`](devices.md#mediatekfilogic) |
| 658 | SNR SNR-CPE-AX2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`snr_snr-cpe-ax2`](devices.md#mediatekfilogic) |
| 659 | SuperElectron ZN-M5 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cmcc_a10-stock`](devices.md#mediatekfilogic)、[`cmcc_a10-ubootmod`](devices.md#mediatekfilogic) |
| 660 | SuperElectron ZN-M8 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`cmcc_a10-stock`](devices.md#mediatekfilogic)、[`cmcc_a10-ubootmod`](devices.md#mediatekfilogic) |
| 661 | Teltonika RUTC50 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`teltonika_rutc50`](devices.md#mediatekfilogic) |
| 662 | Tenbay WR3000K | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tenbay_wr3000k`](devices.md#mediatekfilogic) |
| 663 | TOTOLINK X6000R | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`totolink_x6000r`](devices.md#mediatekfilogic) |
| 664 | TP-Link Archer AX80 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_archer-ax80-v1`](devices.md#mediatekfilogic) |
| 665 | TP-Link Archer AX80 v1 (EU) | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_archer-ax80-v1-eu`](devices.md#mediatekfilogic) |
| 666 | TP-Link BE450 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_be450`](devices.md#mediatekfilogic) |
| 667 | TP-Link EAP683-LR | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_eap683-lr`](devices.md#mediatekfilogic) |
| 668 | TP-Link EAP683-UR | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_eap683-lr`](devices.md#mediatekfilogic) |
| 669 | TP-Link FR365 v1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_fr365-v1`](devices.md#mediatekfilogic) |
| 670 | TP-Link RE6000XD | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_re6000xd`](devices.md#mediatekfilogic) |
| 671 | TP-Link TL-XDR4288 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_tl-xdr4288`](devices.md#mediatekfilogic) |
| 672 | TP-Link TL-XDR6086 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_tl-xdr6086`](devices.md#mediatekfilogic) |
| 673 | TP-Link TL-XDR6088 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_tl-xdr6088`](devices.md#mediatekfilogic) |
| 674 | TP-Link TL-XTR8488 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`tplink_tl-xtr8488`](devices.md#mediatekfilogic) |
| 675 | Ubiquiti UniFi U6+ | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`ubnt_unifi-6-plus`](devices.md#mediatekfilogic) |
| 676 | UeeVii UAP200 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`widelantech_wap430x`](devices.md#mediatekfilogic) |
| 677 | Unielec U7981-01 (EMMC) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`unielec_u7981-01-emmc`](devices.md#mediatekfilogic) |
| 678 | Unielec U7981-01 (NAND) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`unielec_u7981-01-nand`](devices.md#mediatekfilogic) |
| 679 | WAVLINK WL-WN536AX6 Rev a | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`wavlink_wl-wn536ax6-a`](devices.md#mediatekfilogic) |
| 680 | WAVLINK WL-WN551X3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`wavlink_wl-wn551x3`](devices.md#mediatekfilogic) |
| 681 | WAVLINK WL-WN573HX3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`wavlink_wl-wn573hx3`](devices.md#mediatekfilogic) |
| 682 | WAVLINK WL-WN586X3 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`wavlink_wl-wn586x3`](devices.md#mediatekfilogic) |
| 683 | WAVLINK WL-WN586X3B | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`wavlink_wl-wn586x3b`](devices.md#mediatekfilogic) |
| 684 | Widelantech WAP430X | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`widelantech_wap430x`](devices.md#mediatekfilogic) |
| 685 | Xiaomi Mi Router AX3000T | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`xiaomi_mi-router-ax3000t`](devices.md#mediatekfilogic)、[`xiaomi_mi-router-ax3000t-ubootmod`](devices.md#mediatekfilogic) |
| 686 | Xiaomi Mi Router WR30U | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`xiaomi_mi-router-wr30u-stock`](devices.md#mediatekfilogic)、[`xiaomi_mi-router-wr30u-ubootmod`](devices.md#mediatekfilogic) |
| 687 | Xiaomi Redmi Router AX6000 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`xiaomi_redmi-router-ax6000-stock`](devices.md#mediatekfilogic)、[`xiaomi_redmi-router-ax6000-ubootmod`](devices.md#mediatekfilogic) |
| 688 | YunCore AX835 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`yuncore_ax835`](devices.md#mediatekfilogic) |
| 689 | Zbtlink ZBT-Z8102AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zbtlink_zbt-z8102ax`](devices.md#mediatekfilogic) |
| 690 | Zbtlink ZBT-Z8102AX-V2 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zbtlink_zbt-z8102ax-v2`](devices.md#mediatekfilogic) |
| 691 | Zbtlink ZBT-Z8103AX | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zbtlink_zbt-z8103ax`](devices.md#mediatekfilogic) |
| 692 | Zbtlink ZBT-Z8103AX-C | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zbtlink_zbt-z8103ax-c`](devices.md#mediatekfilogic) |
| 693 | Zyxel EX5601-T0 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zyxel_ex5601-t0-stock`](devices.md#mediatekfilogic)、[`zyxel_ex5601-t0-ubootmod`](devices.md#mediatekfilogic) |
| 694 | Zyxel EX5601-T1 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zyxel_ex5601-t0-stock`](devices.md#mediatekfilogic)、[`zyxel_ex5601-t0-ubootmod`](devices.md#mediatekfilogic) |
| 695 | Zyxel EX5700 (Telenor) | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zyxel_ex5700-telenor`](devices.md#mediatekfilogic) |
| 696 | Zyxel NWA50AX Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zyxel_nwa50ax-pro`](devices.md#mediatekfilogic) |
| 697 | Zyxel NWA90AX Pro | ARM64 · `aarch64_cortex-a53` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zyxel_nwa50ax-pro`](devices.md#mediatekfilogic) |
| 698 | Zyxel T-56 | ARM64 · `aarch64_cortex-a53` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_cortex-a53) | 🟡 | [`zyxel_ex5601-t0-stock`](devices.md#mediatekfilogic)、[`zyxel_ex5601-t0-ubootmod`](devices.md#mediatekfilogic) |

### 699–1001　ramips/mt7621 · 303 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 699 | ADSLR G7 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`adslr_g7`](devices.md#ramipsmt7621) |
| 700 | AFOUNDRY EW1200 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`afoundry_ew1200`](devices.md#ramipsmt7621) |
| 701 | ALFA Network AX1800RM | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`alfa-network_ax1800rm`](devices.md#ramipsmt7621) |
| 702 | ALFA Network Quad-E4G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`alfa-network_quad-e4g`](devices.md#ramipsmt7621) |
| 703 | Amped Wireless ALLY-00X19K | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ampedwireless_ally-00x19k`](devices.md#ramipsmt7621) |
| 704 | Amped Wireless ALLY-R1900K | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ampedwireless_ally-r1900k`](devices.md#ramipsmt7621) |
| 705 | Arcadyan WE410443 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`arcadyan_we410443`](devices.md#ramipsmt7621) |
| 706 | Arcadyan WE420223-99 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`arcadyan_we420223-99`](devices.md#ramipsmt7621) |
| 707 | AsiaRF AP7621-001 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asiarf_ap7621-001`](devices.md#ramipsmt7621) |
| 708 | AsiaRF AP7621-004 v3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`asiarf_ap7621-004-v3`](devices.md#ramipsmt7621) |
| 709 | AsiaRF AP7621-NV1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asiarf_ap7621-nv1`](devices.md#ramipsmt7621) |
| 710 | ASUS 4G-AX56 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`asus_4g-ax56`](devices.md#ramipsmt7621) |
| 711 | ASUS RP-AC56 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rp-ac56`](devices.md#ramipsmt7621) |
| 712 | ASUS RP-AC87 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rp-ac87`](devices.md#ramipsmt7621) |
| 713 | ASUS RT-AC1200GU | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ac57u-v1`](devices.md#ramipsmt7621) |
| 714 | ASUS RT-AC57U v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ac57u-v1`](devices.md#ramipsmt7621) |
| 715 | ASUS RT-AC65P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ac65p`](devices.md#ramipsmt7621) |
| 716 | ASUS RT-AC85P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ac85p`](devices.md#ramipsmt7621) |
| 717 | ASUS RT-AX1800HP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ax54`](devices.md#ramipsmt7621) |
| 718 | ASUS RT-AX1800S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ax54`](devices.md#ramipsmt7621) |
| 719 | ASUS RT-AX1800U | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ax53u`](devices.md#ramipsmt7621) |
| 720 | ASUS RT-AX53U | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ax53u`](devices.md#ramipsmt7621) |
| 721 | ASUS RT-AX54 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ax54`](devices.md#ramipsmt7621) |
| 722 | ASUS RT-AX54HP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-ax54`](devices.md#ramipsmt7621) |
| 723 | ASUS RT-N56U B1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`asus_rt-n56u-b1`](devices.md#ramipsmt7621) |
| 724 | Beeline SmartBox Flash | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`beeline_smartbox-flash`](devices.md#ramipsmt7621) |
| 725 | Beeline SmartBox GIGA | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`beeline_smartbox-giga`](devices.md#ramipsmt7621) |
| 726 | Beeline SmartBox PRO | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`beeline_smartbox-pro`](devices.md#ramipsmt7621) |
| 727 | Beeline SmartBox TURBO | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`beeline_smartbox-turbo`](devices.md#ramipsmt7621) |
| 728 | Beeline SmartBox TURBO+ | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`beeline_smartbox-turbo-plus`](devices.md#ramipsmt7621) |
| 729 | Belkin RT1800 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`belkin_rt1800`](devices.md#ramipsmt7621) |
| 730 | BOLT Arion | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`bolt_arion`](devices.md#ramipsmt7621) |
| 731 | Buffalo WSR-1166DHP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`buffalo_wsr-1166dhp`](devices.md#ramipsmt7621) |
| 732 | Buffalo WSR-2533DHP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`buffalo_wsr-2533dhpl`](devices.md#ramipsmt7621) |
| 733 | Buffalo WSR-2533DHPL | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`buffalo_wsr-2533dhpl`](devices.md#ramipsmt7621) |
| 734 | Buffalo WSR-2533DHPL2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`buffalo_wsr-2533dhpl2`](devices.md#ramipsmt7621) |
| 735 | Buffalo WSR-2533DHPLS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`buffalo_wsr-2533dhpls`](devices.md#ramipsmt7621) |
| 736 | Buffalo WSR-600DHP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`buffalo_wsr-600dhp`](devices.md#ramipsmt7621) |
| 737 | COMFAST CF-E390AX | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`comfast_cf-e390ax`](devices.md#ramipsmt7621) |
| 738 | COMFAST CF-EW72 V2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`comfast_cf-ew72-v2`](devices.md#ramipsmt7621) |
| 739 | Confiabits MT7621 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`confiabits_mt7621-v1`](devices.md#ramipsmt7621) |
| 740 | CreativeBox v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xzwifi_creativebox-v1`](devices.md#ramipsmt7621) |
| 741 | Cudy AP1300 Outdoor v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_ap1300-outdoor-v1`](devices.md#ramipsmt7621) |
| 742 | Cudy C200P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_c200p`](devices.md#ramipsmt7621) |
| 743 | Cudy M1300 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_m1300-v2`](devices.md#ramipsmt7621) |
| 744 | Cudy M1800 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_m1800`](devices.md#ramipsmt7621) |
| 745 | Cudy R700 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_r700`](devices.md#ramipsmt7621) |
| 746 | Cudy WR1300 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_wr1300-v1`](devices.md#ramipsmt7621) |
| 747 | Cudy WR1300 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_wr1300-v2`](devices.md#ramipsmt7621) |
| 748 | Cudy WR1300 v3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_wr1300-v3`](devices.md#ramipsmt7621) |
| 749 | Cudy WR2100 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_wr2100`](devices.md#ramipsmt7621) |
| 750 | Cudy X6 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_x6-v1`](devices.md#ramipsmt7621) |
| 751 | Cudy X6 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`cudy_x6-v2`](devices.md#ramipsmt7621) |
| 752 | D-Link COVR-X1860 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_covr-x1860-a1`](devices.md#ramipsmt7621) |
| 753 | D-Link DAP-1620 B1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dap-1620-b1`](devices.md#ramipsmt7621) |
| 754 | D-Link DAP-X1860 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dap-x1860-a1`](devices.md#ramipsmt7621) |
| 755 | D-Link DIR-1360 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-1360-a1`](devices.md#ramipsmt7621) |
| 756 | D-Link DIR-1935 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-1935-a1`](devices.md#ramipsmt7621) |
| 757 | D-Link DIR-1960 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-1960-a1`](devices.md#ramipsmt7621) |
| 758 | D-Link DIR-2055 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-2055-a1`](devices.md#ramipsmt7621) |
| 759 | D-Link DIR-2150 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-2150-a1`](devices.md#ramipsmt7621) |
| 760 | D-Link DIR-2150 R1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-2150-r1`](devices.md#ramipsmt7621) |
| 761 | D-Link DIR-2640 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-2640-a1`](devices.md#ramipsmt7621) |
| 762 | D-Link DIR-2660 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-2660-a1`](devices.md#ramipsmt7621) |
| 763 | D-Link DIR-2660 A2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-2660-a1`](devices.md#ramipsmt7621) |
| 764 | D-Link DIR-3040 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-3040-a1`](devices.md#ramipsmt7621) |
| 765 | D-Link DIR-3060 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-3060-a1`](devices.md#ramipsmt7621) |
| 766 | D-Link DIR-853 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-853-a1`](devices.md#ramipsmt7621) |
| 767 | D-Link DIR-853 A3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-853-a3`](devices.md#ramipsmt7621) |
| 768 | D-Link DIR-853 R1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-853-r1`](devices.md#ramipsmt7621) |
| 769 | D-Link DIR-860L B1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-860l-b1`](devices.md#ramipsmt7621) |
| 770 | D-Link DIR-867 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-867-a1`](devices.md#ramipsmt7621) |
| 771 | D-Link DIR-878 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-878-a1`](devices.md#ramipsmt7621) |
| 772 | D-Link DIR-878 R1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-878-r1`](devices.md#ramipsmt7621) |
| 773 | D-Link DIR-882 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-882-a1`](devices.md#ramipsmt7621) |
| 774 | D-Link DIR-882 R1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-882-r1`](devices.md#ramipsmt7621) |
| 775 | D-Link DIR-X1550 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-x1860-b1`](devices.md#ramipsmt7621) |
| 776 | D-Link DIR-X1860 B1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dir-x1860-b1`](devices.md#ramipsmt7621) |
| 777 | D-Link DRA-1360 A1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dlink_dra-1360-a1`](devices.md#ramipsmt7621) |
| 778 | D-Team Newifi D2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`d-team_newifi-d2`](devices.md#ramipsmt7621) |
| 779 | DNA Valokuitu Plus EX400 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dna_valokuitu-plus-ex400`](devices.md#ramipsmt7621) |
| 780 | Dual-Q H721 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`dual-q_h721`](devices.md#ramipsmt7621) |
| 781 | Edimax Gemini AC2600 RG21S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`edimax_rg21s`](devices.md#ramipsmt7621) |
| 782 | Edimax RA21S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`edimax_ra21s`](devices.md#ramipsmt7621) |
| 783 | Edimax RE23S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`edimax_re23s`](devices.md#ramipsmt7621) |
| 784 | EDUP EP-RT2960S | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`edup_ep-rt2960s`](devices.md#ramipsmt7621) |
| 785 | ELECOM WMC-M1267GST2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wmc-m1267gst2`](devices.md#ramipsmt7621) |
| 786 | ELECOM WMC-S1267GS2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wmc-s1267gs2`](devices.md#ramipsmt7621) |
| 787 | ELECOM WMC-X1800GST | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wmc-x1800gst`](devices.md#ramipsmt7621) |
| 788 | ELECOM WRC-1167GHBK2-S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-1167ghbk2-s`](devices.md#ramipsmt7621) |
| 789 | ELECOM WRC-1167GS2-B | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-1167gs2-b`](devices.md#ramipsmt7621) |
| 790 | ELECOM WRC-1167GST2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-1167gst2`](devices.md#ramipsmt7621) |
| 791 | ELECOM WRC-1750GS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-1750gs`](devices.md#ramipsmt7621) |
| 792 | ELECOM WRC-1750GST2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-1750gst2`](devices.md#ramipsmt7621) |
| 793 | ELECOM WRC-1750GSV | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-1750gsv`](devices.md#ramipsmt7621) |
| 794 | ELECOM WRC-1900GST | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-1900gst`](devices.md#ramipsmt7621) |
| 795 | ELECOM WRC-2533GHBK-I | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-2533ghbk-i`](devices.md#ramipsmt7621) |
| 796 | ELECOM WRC-2533GHBK2-T | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-2533ghbk2-t`](devices.md#ramipsmt7621) |
| 797 | ELECOM WRC-2533GS2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-2533gs2`](devices.md#ramipsmt7621) |
| 798 | ELECOM WRC-2533GST | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-2533gst`](devices.md#ramipsmt7621) |
| 799 | ELECOM WRC-2533GST2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-2533gst2`](devices.md#ramipsmt7621) |
| 800 | ELECOM WRC-X1800GS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wrc-x1800gs`](devices.md#ramipsmt7621) |
| 801 | ELECOM WSC-X1800GS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`elecom_wsc-x1800gs`](devices.md#ramipsmt7621) |
| 802 | Etisalat S3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`etisalat_s3`](devices.md#ramipsmt7621) |
| 803 | Firefly FireWRT | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`firefly_firewrt`](devices.md#ramipsmt7621) |
| 804 | GeHua GHL-R-001 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`gehua_ghl-r-001`](devices.md#ramipsmt7621) |
| 805 | Gemeita AC2100 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`winstars_ws-wn583a6`](devices.md#ramipsmt7621) |
| 806 | Gemtek WVRTM-127ACN | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`gemtek_wvrtm-127acn`](devices.md#ramipsmt7621) |
| 807 | Gemtek WVRTM-130ACN | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`gemtek_wvrtm-130acn`](devices.md#ramipsmt7621) |
| 808 | Genexis Pulse EX400 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`genexis_pulse-ex400`](devices.md#ramipsmt7621) |
| 809 | GL.iNet GL-MT1300 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`glinet_gl-mt1300`](devices.md#ramipsmt7621) |
| 810 | GnuBee GB-PC1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`gnubee_gb-pc1`](devices.md#ramipsmt7621) |
| 811 | GnuBee GB-PC2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`gnubee_gb-pc2`](devices.md#ramipsmt7621) |
| 812 | H3C TX1800 Plus | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`h3c_tx1800-plus`](devices.md#ramipsmt7621) |
| 813 | H3C TX1801 Plus | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`h3c_tx1801-plus`](devices.md#ramipsmt7621) |
| 814 | H3C TX1806 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`h3c_tx1806`](devices.md#ramipsmt7621) |
| 815 | Haier HAR-20S2U1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`haier_har-20s2u1`](devices.md#ramipsmt7621) |
| 816 | Hanyang CJ-Hello HYC-G920 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`hanyang_hyc-g920`](devices.md#ramipsmt7621) |
| 817 | HiLink HLK-7621A evaluation board | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`hilink_hlk-7621a-evb`](devices.md#ramipsmt7621) |
| 818 | HiWiFi HC5962 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`hiwifi_hc5962`](devices.md#ramipsmt7621) |
| 819 | Huasifei WS1208V2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`huasifei_ws1208v2`](devices.md#ramipsmt7621) |
| 820 | HUMAX E10 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`humax_e10`](devices.md#ramipsmt7621) |
| 821 | I-O DATA WN-AX1167GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wn-ax1167gr`](devices.md#ramipsmt7621) |
| 822 | I-O DATA WN-AX1167GR2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wn-ax1167gr2`](devices.md#ramipsmt7621) |
| 823 | I-O DATA WN-AX2033GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wn-ax2033gr`](devices.md#ramipsmt7621) |
| 824 | I-O DATA WN-DEAX1800GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wn-deax1800gr`](devices.md#ramipsmt7621) |
| 825 | I-O DATA WN-DX1167R | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wn-dx1167r`](devices.md#ramipsmt7621) |
| 826 | I-O DATA WN-DX1200GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wn-dx1200gr`](devices.md#ramipsmt7621) |
| 827 | I-O DATA WN-DX2033GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wn-dx2033gr`](devices.md#ramipsmt7621) |
| 828 | I-O DATA WN-GX300GR | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wn-gx300gr`](devices.md#ramipsmt7621) |
| 829 | I-O DATA WNPR2600G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iodata_wnpr2600g`](devices.md#ramipsmt7621) |
| 830 | Inteno Pulse EX400 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`genexis_pulse-ex400`](devices.md#ramipsmt7621) |
| 831 | ipTIME A3002MESH | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_a3002mesh`](devices.md#ramipsmt7621) |
| 832 | ipTIME A3004NS-dual | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_a3004ns-dual`](devices.md#ramipsmt7621) |
| 833 | ipTIME A3004T | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_a3004t`](devices.md#ramipsmt7621) |
| 834 | ipTIME A6004NS-M | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_a6004ns-m`](devices.md#ramipsmt7621) |
| 835 | ipTIME A6ns-M | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_a6ns-m`](devices.md#ramipsmt7621) |
| 836 | ipTIME A8004T | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_a8004t`](devices.md#ramipsmt7621) |
| 837 | ipTIME AX2002MESH | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_ax2002m`](devices.md#ramipsmt7621) |
| 838 | ipTIME AX2004M | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_ax2004m`](devices.md#ramipsmt7621) |
| 839 | ipTIME T5004 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`iptime_t5004`](devices.md#ramipsmt7621) |
| 840 | JCG JHR-AC876M | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`jcg_jhr-ac876m`](devices.md#ramipsmt7621) |
| 841 | JCG Q20 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`jcg_q20`](devices.md#ramipsmt7621) |
| 842 | JCG Y2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`jcg_y2`](devices.md#ramipsmt7621) |
| 843 | JD-Cloud RE-CP-02 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`jdcloud_re-cp-02`](devices.md#ramipsmt7621) |
| 844 | JDCloud RE-SP-01B | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`jdcloud_re-sp-01b`](devices.md#ramipsmt7621) |
| 845 | Keenetic KN-1910 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`keenetic_kn-1910`](devices.md#ramipsmt7621) |
| 846 | Keenetic KN-3010 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`keenetic_kn-3010`](devices.md#ramipsmt7621) |
| 847 | Keenetic KN-3510 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`keenetic_kn-3510`](devices.md#ramipsmt7621) |
| 848 | KPN Experia WiFi | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`arcadyan_we420223-99`](devices.md#ramipsmt7621) |
| 849 | Lenovo Newifi D1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`lenovo_newifi-d1`](devices.md#ramipsmt7621) |
| 850 | Linksys E5600 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_e5600`](devices.md#ramipsmt7621) |
| 851 | Linksys E7350 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_e7350`](devices.md#ramipsmt7621) |
| 852 | Linksys EA6350 v4 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_ea6350-v4`](devices.md#ramipsmt7621) |
| 853 | Linksys EA7300 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_ea7300-v1`](devices.md#ramipsmt7621) |
| 854 | Linksys EA7300 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_ea7300-v2`](devices.md#ramipsmt7621) |
| 855 | Linksys EA7500 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_ea7500-v2`](devices.md#ramipsmt7621) |
| 856 | Linksys EA8100 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_ea8100-v1`](devices.md#ramipsmt7621) |
| 857 | Linksys EA8100 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_ea8100-v2`](devices.md#ramipsmt7621) |
| 858 | Linksys RE6500 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_re6500`](devices.md#ramipsmt7621) |
| 859 | Linksys RE7000 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`linksys_re7000`](devices.md#ramipsmt7621) |
| 860 | Maginon MC-1200AC | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`maginon_mc-1200ac`](devices.md#ramipsmt7621) |
| 861 | Mediatek AP-MT7621A-V60 EVB | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mediatek_ap-mt7621a-v60`](devices.md#ramipsmt7621) |
| 862 | MediaTek MT7621 EVB | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mediatek_mt7621-eval-board`](devices.md#ramipsmt7621) |
| 863 | MeiG SLT866 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`meig_slt866`](devices.md#ramipsmt7621) |
| 864 | MERCUSYS MR1800X | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mercusys_mr70x-v1`](devices.md#ramipsmt7621) |
| 865 | MERCUSYS MR70X v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mercusys_mr70x-v1`](devices.md#ramipsmt7621) |
| 866 | MikroTik LtAP-2HnD | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mikrotik_ltap-2hnd`](devices.md#ramipsmt7621) |
| 867 | MikroTik RouterBOARD M11G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mikrotik_routerboard-m11g`](devices.md#ramipsmt7621) |
| 868 | MikroTik RouterBOARD M33G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mikrotik_routerboard-m33g`](devices.md#ramipsmt7621) |
| 869 | MoFi Network MOFI5500-5GXeLTE | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`mofinetwork_mofi5500-5gxelte`](devices.md#ramipsmt7621) |
| 870 | MQmaker WiTi | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mqmaker_witi`](devices.md#ramipsmt7621) |
| 871 | MTC Wireless Router WR1201 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mtc_wr1201`](devices.md#ramipsmt7621) |
| 872 | MTS WG430223 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`mts_wg430223`](devices.md#ramipsmt7621) |
| 873 | NETGEAR EAX11 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_eax12`](devices.md#ramipsmt7621) |
| 874 | NETGEAR EAX12 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_eax12`](devices.md#ramipsmt7621) |
| 875 | NETGEAR EAX15 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_eax12`](devices.md#ramipsmt7621) |
| 876 | NETGEAR EX6150 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_ex6150`](devices.md#ramipsmt7621) |
| 877 | NETGEAR Nighthawk AC2100 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6700-v2`](devices.md#ramipsmt7621) |
| 878 | NETGEAR Nighthawk AC2400 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6700-v2`](devices.md#ramipsmt7621) |
| 879 | NETGEAR R6260 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6260`](devices.md#ramipsmt7621) |
| 880 | NETGEAR R6350 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6350`](devices.md#ramipsmt7621) |
| 881 | NETGEAR R6700 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6700-v2`](devices.md#ramipsmt7621) |
| 882 | NETGEAR R6850 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6850`](devices.md#ramipsmt7621) |
| 883 | NETGEAR R6900 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r6900-v2`](devices.md#ramipsmt7621) |
| 884 | NETGEAR R7200 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r7200`](devices.md#ramipsmt7621) |
| 885 | NETGEAR R7450 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_r7450`](devices.md#ramipsmt7621) |
| 886 | NETGEAR WAC104 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_wac104`](devices.md#ramipsmt7621) |
| 887 | NETGEAR WAC124 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_wac124`](devices.md#ramipsmt7621) |
| 888 | NETGEAR WAX202 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_wax202`](devices.md#ramipsmt7621) |
| 889 | NETGEAR WAX214v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_wax214v2`](devices.md#ramipsmt7621) |
| 890 | NETGEAR WNDR3700 v5 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netgear_wndr3700-v5`](devices.md#ramipsmt7621) |
| 891 | netis N6 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netis_n6`](devices.md#ramipsmt7621) |
| 892 | NETIS WF2881 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`netis_wf2881`](devices.md#ramipsmt7621) |
| 893 | Nokia A-040W-Q | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`raisecom_msg1500-x-00`](devices.md#ramipsmt7621) |
| 894 | OpenFi 5Pro | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`openfi_5pro`](devices.md#ramipsmt7621) |
| 895 | OrayBox X3A | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`oraybox_x3a`](devices.md#ramipsmt7621) |
| 896 | PandoraBox PBR-M1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`d-team_pbr-m1`](devices.md#ramipsmt7621) |
| 897 | Phicomm K2P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`phicomm_k2p`](devices.md#ramipsmt7621) |
| 898 | Phicomm KE 2P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`phicomm_k2p`](devices.md#ramipsmt7621) |
| 899 | Planex VR500 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`planex_vr500`](devices.md#ramipsmt7621) |
| 900 | Plasma Cloud PAX1800-Lite | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`plasmacloud_pax1800-lite`](devices.md#ramipsmt7621) |
| 901 | RAISECOM MSG1500 X.00 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`raisecom_msg1500-x-00`](devices.md#ramipsmt7621) |
| 902 | Renkforce WS-WN530HP3-A | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`renkforce_ws-wn530hp3-a`](devices.md#ramipsmt7621) |
| 903 | Rostelecom RT-FE-1A | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`rostelecom_rt-fe-1a`](devices.md#ramipsmt7621) |
| 904 | Rostelecom RT-SF-1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`rostelecom_rt-sf-1`](devices.md#ramipsmt7621) |
| 905 | Routerich AX1800 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`z-router_zr-2660`](devices.md#ramipsmt7621) |
| 906 | Ruijie RG-EW1200G PRO v1.1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ruijie_rg-ew1200g-pro-v1.1`](devices.md#ramipsmt7621) |
| 907 | SamKnows Whitebox 8 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`samknows_whitebox-v8`](devices.md#ramipsmt7621) |
| 908 | SERCOMM NA502 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`sercomm_na502`](devices.md#ramipsmt7621) |
| 909 | SERCOMM NA502S | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`sercomm_na502s`](devices.md#ramipsmt7621) |
| 910 | Sercomm RT-FE-1A | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`rostelecom_rt-fe-1a`](devices.md#ramipsmt7621) |
| 911 | Sercomm S1500 AWI | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`beeline_smartbox-pro`](devices.md#ramipsmt7621) |
| 912 | Sercomm S1500 BUC | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wifire_s1500-nbn`](devices.md#ramipsmt7621) |
| 913 | Sercomm S3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`etisalat_s3`](devices.md#ramipsmt7621) |
| 914 | SIM SIMAX1800T | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`sim_simax1800t`](devices.md#ramipsmt7621) |
| 915 | SIM SIMAX1800U | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`sim_simax1800u`](devices.md#ramipsmt7621) |
| 916 | SNR SNR-CPE-ME1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`snr_snr-cpe-me1`](devices.md#ramipsmt7621) |
| 917 | SNR SNR-CPE-ME2-Lite | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`snr_snr-cpe-me2-lite`](devices.md#ramipsmt7621) |
| 918 | SNR SNR-CPE-ME2-SFP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`snr_snr-cpe-me2-sfp`](devices.md#ramipsmt7621) |
| 919 | STORYLiNK SAP-G3200U3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`storylink_sap-g3200u3`](devices.md#ramipsmt7621) |
| 920 | Telco Electronics X1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`telco-electronics_x1`](devices.md#ramipsmt7621) |
| 921 | Tenbay T-MB5EU-V01 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tenbay_t-mb5eu-v01`](devices.md#ramipsmt7621) |
| 922 | Thunder Timecloud | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`thunder_timecloud`](devices.md#ramipsmt7621) |
| 923 | TOTOLINK A7000R | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`totolink_a7000r`](devices.md#ramipsmt7621) |
| 924 | TOTOLINK X5000R | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`totolink_x5000r`](devices.md#ramipsmt7621) |
| 925 | TOZED ZLT S12 PRO | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tozed_zlt-s12-pro`](devices.md#ramipsmt7621) |
| 926 | TP-Link Archer A6 V3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_archer-a6-v3`](devices.md#ramipsmt7621) |
| 927 | TP-Link Archer AX21 v4 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_archer-ax21-v4`](devices.md#ramipsmt7621) |
| 928 | TP-Link Archer C6 V3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_archer-c6-v3`](devices.md#ramipsmt7621) |
| 929 | TP-Link Archer C6U v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_archer-c6u-v1`](devices.md#ramipsmt7621) |
| 930 | TP-Link Archer C9ERT | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_ec330-g5u-v1`](devices.md#ramipsmt7621) |
| 931 | TP-Link Deco M4R v4 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_deco-m4r-v4`](devices.md#ramipsmt7621) |
| 932 | TP-Link EAP235-Wall v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5 | [IPK](#pkg-mipsel_24kc) | 🟡 | [`tplink_eap235-wall-v1`](devices.md#ramipsmt7621) |
| 933 | TP-Link EAP613 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_eap613-v1`](devices.md#ramipsmt7621) |
| 934 | TP-Link EAP615-Wall v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_eap615-wall-v1`](devices.md#ramipsmt7621) |
| 935 | TP-Link EC330-G5u v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_ec330-g5u-v1`](devices.md#ramipsmt7621) |
| 936 | TP-Link ER605 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_er605-v2`](devices.md#ramipsmt7621) |
| 937 | TP-Link EX220 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_ex220-v1`](devices.md#ramipsmt7621) |
| 938 | TP-Link EX220 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_ex220-v2`](devices.md#ramipsmt7621) |
| 939 | TP-Link FR205 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_er605-v2`](devices.md#ramipsmt7621) |
| 940 | TP-Link MR600 v2 (EU) | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_mr600-v2-eu`](devices.md#ramipsmt7621) |
| 941 | TP-Link RE350 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_re350-v1`](devices.md#ramipsmt7621) |
| 942 | TP-Link RE500 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_re500-v1`](devices.md#ramipsmt7621) |
| 943 | TP-Link RE650 v1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_re650-v1`](devices.md#ramipsmt7621) |
| 944 | TP-Link RE650 v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_re650-v2`](devices.md#ramipsmt7621) |
| 945 | TP-Link TL-WPA8631P v3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`tplink_tl-wpa8631p-v3`](devices.md#ramipsmt7621) |
| 946 | Ubiquiti EdgePoint R6 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ubnt_edgerouter-x-sfp`](devices.md#ramipsmt7621) |
| 947 | Ubiquiti EdgeRouter X SFP | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ubnt_edgerouter-x-sfp`](devices.md#ramipsmt7621) |
| 948 | Ubiquiti UniFi FlexHD | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ubnt_unifi-flexhd`](devices.md#ramipsmt7621) |
| 949 | Ubiquiti UniFi nanoHD | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ubnt_unifi-nanohd`](devices.md#ramipsmt7621) |
| 950 | Ubiquiti UniFi Switch Flex | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ubnt_usw-flex`](devices.md#ramipsmt7621) |
| 951 | Ubiquiti UniFi U6 Lite | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`ubnt_unifi-6-lite`](devices.md#ramipsmt7621) |
| 952 | UniElec U7621-01 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`unielec_u7621-01-16m`](devices.md#ramipsmt7621) |
| 953 | UniElec U7621-06 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`unielec_u7621-06-16m`](devices.md#ramipsmt7621)、[`unielec_u7621-06-32m`](devices.md#ramipsmt7621)、[`unielec_u7621-06-64m`](devices.md#ramipsmt7621) |
| 954 | Wavlink WL-WN531A6 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wavlink_wl-wn531a6`](devices.md#ramipsmt7621) |
| 955 | Wavlink WL-WN533A8 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wavlink_wl-wn533a8`](devices.md#ramipsmt7621) |
| 956 | Wavlink WL-WN573HX1 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wavlink_wl-wn573hx1`](devices.md#ramipsmt7621) |
| 957 | Wavlink WS-WN572HP3 4G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wavlink_ws-wn572hp3-4g`](devices.md#ramipsmt7621) |
| 958 | WeVO 11AC NAS Router | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wevo_11acnas`](devices.md#ramipsmt7621) |
| 959 | WeVO W2914NS v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wevo_w2914ns-v2`](devices.md#ramipsmt7621) |
| 960 | WiFire S1500.NBN | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wifire_s1500-nbn`](devices.md#ramipsmt7621) |
| 961 | Wiflyer WF3526-P | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-we1326`](devices.md#ramipsmt7621) |
| 962 | Winstars WS-WN536P3 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`winstars_ws-wn536p3`](devices.md#ramipsmt7621) |
| 963 | Winstars WS-WN583A6 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`winstars_ws-wn583a6`](devices.md#ramipsmt7621) |
| 964 | Wodesys WD-R1802U | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`wodesys_wd-r1802u`](devices.md#ramipsmt7621) |
| 965 | Xiaomi Mi Router 3 Pro | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-3-pro`](devices.md#ramipsmt7621) |
| 966 | Xiaomi Mi Router 3G | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-3g`](devices.md#ramipsmt7621) |
| 967 | Xiaomi Mi Router 3G v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-3g-v2`](devices.md#ramipsmt7621) |
| 968 | Xiaomi Mi Router 4 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-4`](devices.md#ramipsmt7621) |
| 969 | Xiaomi Mi Router 4A Gigabit Edition | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-4a-gigabit`](devices.md#ramipsmt7621) |
| 970 | Xiaomi Mi Router 4A Gigabit Edition v2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-4a-gigabit-v2`](devices.md#ramipsmt7621) |
| 971 | Xiaomi Mi Router AC2100 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-ac2100`](devices.md#ramipsmt7621) |
| 972 | Xiaomi Mi Router CR6606 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-cr6606`](devices.md#ramipsmt7621) |
| 973 | Xiaomi Mi Router CR6608 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-cr6608`](devices.md#ramipsmt7621) |
| 974 | Xiaomi Mi Router CR6609 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_mi-router-cr6609`](devices.md#ramipsmt7621) |
| 975 | Xiaomi Redmi Router AC2100 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaomi_redmi-router-ac2100`](devices.md#ramipsmt7621) |
| 976 | XiaoYu XY-C5 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`xiaoyu_xy-c5`](devices.md#ramipsmt7621) |
| 977 | YouHua WR1200JS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`youhua_wr1200js`](devices.md#ramipsmt7621) |
| 978 | Youku YK-L2 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`youku_yk-l2`](devices.md#ramipsmt7621) |
| 979 | YunCore AX820 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`yuncore_ax820`](devices.md#ramipsmt7621) |
| 980 | YunCore FAP640 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`yuncore_fap640`](devices.md#ramipsmt7621) |
| 981 | YunCore FAP690 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`yuncore_fap690`](devices.md#ramipsmt7621) |
| 982 | YunCore G720 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`yuncore_g720`](devices.md#ramipsmt7621) |
| 983 | Z-ROUTER ZR-2660 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`z-router_zr-2660`](devices.md#ramipsmt7621) |
| 984 | Zbtlink ZBT-WE1326 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-we1326`](devices.md#ramipsmt7621) |
| 985 | Zbtlink ZBT-WE3526 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-we3526`](devices.md#ramipsmt7621) |
| 986 | Zbtlink ZBT-WG108 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-wg108`](devices.md#ramipsmt7621) |
| 987 | Zbtlink ZBT-WG1602 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-wg1602-16m`](devices.md#ramipsmt7621) |
| 988 | Zbtlink ZBT-WG1602-V04 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-wg1602-v04-16m`](devices.md#ramipsmt7621)、[`zbtlink_zbt-wg1602-v04-32m`](devices.md#ramipsmt7621) |
| 989 | Zbtlink ZBT-WG1608 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-wg1608-16m`](devices.md#ramipsmt7621)、[`zbtlink_zbt-wg1608-32m`](devices.md#ramipsmt7621) |
| 990 | Zbtlink ZBT-WG2626 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-wg2626`](devices.md#ramipsmt7621) |
| 991 | Zbtlink ZBT-WG3526 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zbtlink_zbt-wg3526-16m`](devices.md#ramipsmt7621)、[`zbtlink_zbt-wg3526-32m`](devices.md#ramipsmt7621) |
| 992 | ZIO FREEZIO | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zio_freezio`](devices.md#ramipsmt7621) |
| 993 | Zyxel LTE3301-PLUS | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_lte3301-plus`](devices.md#ramipsmt7621) |
| 994 | Zyxel LTE5398-M904 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_lte5398-m904`](devices.md#ramipsmt7621) |
| 995 | Zyxel LTE7490-M904 | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_lte7490-m904`](devices.md#ramipsmt7621) |
| 996 | Zyxel NR7101 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_nr7101`](devices.md#ramipsmt7621) |
| 997 | Zyxel NWA50AX | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_nwa50ax`](devices.md#ramipsmt7621) |
| 998 | Zyxel NWA55AXE | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_nwa55axe`](devices.md#ramipsmt7621) |
| 999 | Zyxel NWA90AX | MIPS 小端 · `mipsel_24kc` | OpenWrt 25.12.0 | [APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_nwa50ax`](devices.md#ramipsmt7621) |
| 1000 | Zyxel WAP6805 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_wap6805`](devices.md#ramipsmt7621) |
| 1001 | Zyxel WSM20 | MIPS 小端 · `mipsel_24kc` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-mipsel_24kc) | 🟡 | [`zyxel_wsm20`](devices.md#ramipsmt7621) |

### 1002–1034　rockchip/armv8 · 33 个型号

| 序号 | 完整品牌与型号 | CPU 与架构 | 固件版本 | 下载入口 | 审核 | OpenWrt Profile ID |
|---:|---|---|---|---|---|---|
| 1002 | ArmSoM Sige7 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`armsom_sige7`](devices.md#rockchiparmv8) |
| 1003 | Bananapi BPi-M7 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`armsom_sige7`](devices.md#rockchiparmv8) |
| 1004 | Firefly ROC-RK3328-CC | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`firefly_roc-rk3328-cc`](devices.md#rockchiparmv8) |
| 1005 | FriendlyElec NanoPi R4S Enterprise Edition 4GB LPDDR4 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`friendlyarm_nanopi-r4s-enterprise`](devices.md#rockchiparmv8) |
| 1006 | Pine64 Rock64 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`pine64_rock64`](devices.md#rockchiparmv8) |
| 1007 | Pine64 RockPro64 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`pine64_rockpro64`](devices.md#rockchiparmv8) |
| 1008 | Radxa CM3 IO | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_cm3-io`](devices.md#rockchiparmv8) |
| 1009 | Radxa E25 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_e25`](devices.md#rockchiparmv8) |
| 1010 | Radxa ROCK 2A | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-2a`](devices.md#rockchiparmv8) |
| 1011 | Radxa ROCK 2F | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-2f`](devices.md#rockchiparmv8) |
| 1012 | Radxa ROCK 3A | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-3a`](devices.md#rockchiparmv8) |
| 1013 | Radxa ROCK 3B | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-3b`](devices.md#rockchiparmv8) |
| 1014 | Radxa ROCK 3C | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-3c`](devices.md#rockchiparmv8) |
| 1015 | Radxa ROCK 4C+ | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-4c-plus`](devices.md#rockchiparmv8) |
| 1016 | Radxa ROCK 4D | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-4d`](devices.md#rockchiparmv8) |
| 1017 | Radxa ROCK 4SE | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-4se`](devices.md#rockchiparmv8) |
| 1018 | Radxa ROCK 5 ITX | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-5-itx`](devices.md#rockchiparmv8) |
| 1019 | Radxa ROCK 5 ITX+ | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-5-itx`](devices.md#rockchiparmv8) |
| 1020 | Radxa ROCK 5A | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-5a`](devices.md#rockchiparmv8) |
| 1021 | Radxa ROCK 5B | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-5b`](devices.md#rockchiparmv8) |
| 1022 | Radxa ROCK 5B+ | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-5b-plus`](devices.md#rockchiparmv8) |
| 1023 | Radxa ROCK 5C | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-5c`](devices.md#rockchiparmv8) |
| 1024 | Radxa ROCK 5C Lite | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-5c`](devices.md#rockchiparmv8) |
| 1025 | Radxa ROCK 5T | ARM64 · `aarch64_generic` | OpenWrt 25.12.0 | [APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-5t`](devices.md#rockchiparmv8) |
| 1026 | Radxa ROCK Pi 4A | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-pi-4a`](devices.md#rockchiparmv8) |
| 1027 | Radxa ROCK Pi E | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-pi-e`](devices.md#rockchiparmv8) |
| 1028 | Radxa ROCK Pi E v3.0 | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-pi-e-v3`](devices.md#rockchiparmv8) |
| 1029 | Radxa ROCK Pi S | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_rock-pi-s`](devices.md#rockchiparmv8) |
| 1030 | Radxa ZERO 3E | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_zero-3e`](devices.md#rockchiparmv8) |
| 1031 | Radxa ZERO 3W | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`radxa_zero-3w`](devices.md#rockchiparmv8) |
| 1032 | Sinovoip Bananapi-R2 Pro | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`sinovoip_bpi-r2-pro`](devices.md#rockchiparmv8) |
| 1033 | Xunlong Orange Pi R1 Plus | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`xunlong_orangepi-r1-plus`](devices.md#rockchiparmv8) |
| 1034 | Xunlong Orange Pi R1 Plus LTS | ARM64 · `aarch64_generic` | OpenWrt 24.10.5、25.12.0 | [IPK · APK](#pkg-aarch64_generic) | 🟡 | [`xunlong_orangepi-r1-plus-lts`](devices.md#rockchiparmv8) |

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

候选系列包括 OpenWrt 21.02、22.03、23.05、24.10、25.12、SNAPSHOT 及兼容衍生固件。[OpenWrt x86/64 目录](devices.md#x8664)为通用镜像。硬件网卡、磁盘和启动方式需逐机验证。iStoreOS 可用 [x86_64 专用 .run](istore.md)。先执行 [SSH 预检](install.md)。

| CPU | 固件包架构 | opkg | apk-tools 3 | iStore 本地上传 |
|---|---|---|---|---|
| x86_64 | <a name="pkg-x86_64"></a>`x86_64` | [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield_0.1.0-r6_x86_64.ipk) | [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-x86_64-0.1.0-r6.apk) | [.run](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-istore-0.1.0-r6-x86_64.run) |

### 1035–1057　x86_64 · 23 个型号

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

<a name="ikuai"></a>

## 03. iKuai 爱快软路由

**iKuai 爱快独立部署** · 26 个旁路接入目标。爱快本机不安装 OpenWrt 包或 .run，也不运行上面的 SSH 命令。请核实路由器系统版本及 DNS 接入能力。路由器自身的 CPU 不决定旁路安装包。

<a name="external"></a>

### 独立 Linux 旁路下载

按外部 Linux 主机或虚拟机的架构选择 tar.gz，使用 systemd 管理。[x86_64](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-ikuai-external-0.1.0-r6-x86_64.tar.gz) · [aarch64](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-ikuai-external-0.1.0-r6-aarch64.tar.gz) · [隔离运行记录](compatibility.md)

根据[旁路指南](ikuai.md)校验并解包。在旁路主机的归档目录内运行以下命令，将两个示例地址依次换成旁路主机私网 IP 和独立上游 DNS。

```sh
sudo sh ./install.sh install 192.168.10.20 192.168.10.1
```

### 1058–1083　iKuai · 26 个型号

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

## 核对依据与计数方法

从 18 份 [OpenWrt 官方目录](devices.md)读取 1,049 条名称记录。保留 939 个具名固件配置，排除 x86/64 和 ARMv7 的两条通用镜像。同名多版本、闪存容量和引导布局合并。硬件修订和不同销售型号分别列出，即使共用同一个固件配置也需各自验证。树莓派 400、500、CM4、CM5 分开登记。未拆分区域后缀和无法确定的组合名称。原始标题与对应版本见[逐项记录](devices.md)。

厂商信息与固件目录均不能替代实机通电、安装、解析和回滚测试。厂商未公开的硬件架构或版本列为待核。查看 IPK、OpenWrt APK、.run、旁路和虚拟机的各自进度，请以[本版验证报告](compatibility.md)为准。

- [iStoreOS 设备索引](https://site.istoreos.com/device/)与[固件目录](https://site.istoreos.com/firmware/)提供型号和版本。[EasePi-ARS4 规格](https://doc.ddnsto.com/zh/guide/easepi-ars4/hardware.html)与[固件归档](https://fw.koolcenter.com/iStoreOS/ars4/)可交叉核对。[ZX3000 参数](https://www.koolcenter.com/t/topic/6576)列出处理器。
- [HinLink H66K/H68K/H69K](https://www.hinlink.cn/wp-content/uploads/2024/03/20240604094845067636.pdf)采用 RK3568 系列。[Firefly Station P2](https://en.t-firefly.com/product?series_id=36)和[莱因特 T68M](https://topstip.com/t68m-rk3568/)同样需要核实固件用户空间。HinLink-H28K 和 LinkStar H28K 共用目录项。
- [FriendlyElec NanoPi R4S](https://wiki.friendlyelec.com/wiki/index.php/NanoPi_R4S)配置指 4GB LPDDR4 版本。其 Enterprise Edition 与[带 eMMC 的 R4SE](https://wiki.friendlyelec.com/wiki/index.php/NanoPi_R4SE)分开列示。[R5C 规格](https://wiki.friendlyelec.com/wiki/index.php/NanoPi_R5C)仅作平台参考。x86_64 和爱快设备名称链接至对应产品或厂商目录。

## 复核与更新

参照[官方目录校验说明](devices.md#复核清单)准备本地 profiles.json。在仓库根目录运行 `python3 -B packaging/targets.py 目录路径 --check` 校验本文和首页安装专区。去掉 `--check` 重新生成，可以附加 `--sections /tmp/sections.md` 导出首页安装专区。

[目标数据](../packaging/targets.json)中 openwrt 每行依次为品牌、型号、iStoreOS 版本、CPU 和可选 Profile ID。additional_profiles 指定之前已列出的扩展型号，其他条目从固件目录自动归入对应板型。x86 和 ikuai 每行记录品牌、类型、官方链接、型号列表。verified 与 incompatible 按完整名称关联实机证据链接。缺少证据时保持待验证。下载地址取自 [SHA256SUMS](../SHA256SUMS)，生成器检查文件名，下载后仍须验证内容。
