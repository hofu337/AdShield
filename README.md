<p align="center"><img src="web/logo.svg" width="72" alt="广告卫士盾牌标志"></p>
<h1 align="center">广告卫士 AdShield</h1>
<p align="center">项目署名 · 卢克　｜　v0.1.0-r5　｜　OpenWrt · DNS 广告过滤</p>
<p align="center"><a href="https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/AdShield-0.1.0-r5-packages.zip"><b>下载全部安装包</b></a>　·　<a href="docs/install.md">安装与升级</a>　·　<a href="docs/ui.md">使用指南</a>　·　<a href="https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/SHA256SUMS">SHA-256 校验</a></p>

<!-- BEGIN packaging/targets.py -->

| 部署范围 | 目标型号 | 真机通过 | 待验证 | 已证实不兼容 |
|---|---:|---:|---:|---:|
| [01. OpenWrt 开源路由器](#openwrt) | 64 | 0 | 64 | 0 |
| [02. x86_64 软路由](#x86) | 18 | 0 | 18 | 0 |
| [03. iKuai 爱快软路由](#ikuai) | 15 | 0 | 15 | 0 |
| 合计 | 97 | 0 | 97 | 0 |

每个型号只计一次。固件版本、别名、通用镜像与虚拟机不另计。仅有编译或虚拟机记录的型号仍列为待验证。

[v0.1.0-r5 安装包](https://github.com/hofu337/AdShield/releases/tag/v0.1.0-r5) · [SSH 预检、升级与卸载](docs/install.md) · [编译与虚拟机测试范围](docs/compatibility.md)

<a name="openwrt"></a>

## 01. OpenWrt 开源路由器

**OpenWrt SSH一键安装** · 64 个目标。以 **root** 登录路由器，备份配置并保留管理通道。无 LuCI 的精简固件在命令末尾的 `install` 后加 `--no-luci`。**爱快请用[独立旁路部署](#ikuai)**。

**安装 · wget**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

**安装 · curl**　与上面任选一条。

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

OpenWrt、Kwrt、iStoreOS、ImmortalWrt 和 FriendlyWrt 可先执行 [SSH 预检](docs/install.md)。安装器识别 21.02、22.03、23.05、24.10、25.12 及 SNAPSHOT，按本机软件包数据库与 libc 选择 opkg/IPK 或 apk/APK。

42 个型号关联了 OpenWrt 官方构建目录。ARM、ARM64、MIPS 大小端的 IPK 和 APK 已通过离线安装与卸载测试。虚拟机仅测试部分镜像和固件用户空间，详见[编译和测试记录](docs/compatibility.md)。

[按架构下载 IPK 或 APK](docs/targets.md#路由器安装包) · [逐机核对固件和包架构](docs/targets.md#openwrt)

<details><summary>查看全部 64 个型号、资料来源与真机状态</summary>

[iStoreOS 安装索引](https://doc.istoreos.com/zh/guide/istoreos/install.html) · [iStoreOS 固件目录](https://site.istoreos.com/firmware/) · [OpenWrt 官方目录与全部名称](docs/devices.md) · [测试记录](docs/compatibility.md)

iStoreOS 栏按官方目录选取一个可查版本，“—”表示未收录。OpenWrt 包架构只对应所列官方版本。装有定制固件时请执行 `check`，不要根据 SoC 名称猜测安装包。

EasePi-ARS4 尚无精确来源。[电犀牛安装页](https://doc.istoreos.com/zh/guide/istoreos/install_r6xs.html)使用 R66S，保留电犀牛R66 待核对。EasePi-ARS2、ZX3000、GL-MT3000 的 iStoreOS 21.02 固件仍须逐机验证。

FriendlyARM 与 FriendlyElec 合并展示，H28K 的 LinkStar 别名不单列。莱因特T68M 也写作莱茵特 T68M。NanoPi-R4S 的官方记录为 4GB LPDDR4。树莓派只引用 64 位构建。[EasePi-ARS2 硬件资料](https://doc.istoreos.com/zh/guide/easepi-ars2/)。

| 序号 | 品牌 | 型号 | CPU 或 SoC | iStoreOS 目录版本 | OpenWrt 目录版本与 Profile ID | OpenWrt 包架构 | 真机 |
|---:|---|---|---|---|---|---|---|
| 01 | LinkEase | EasePi-R2 | RK3588 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 02 | LinkEase | EasePi-A2 | RK3568 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 03 | LinkEase | EasePi-R1 | RK3568 | 25.12.6 | 24.10.5、25.12.0 [`linkease_easepi-r1`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 04 | LinkEase | EasePi-ARS2 | RTD1296 | 21.02.3 | 待核对 | 待预检 | 待验证 |
| 05 | EasePi | EasePi-ARS4 | 未核实 | 待核对 | 待核对 | 待预检 | 待验证 |
| 06 | ZX | ZX3000 | MT7981BA | 21.02.7 | 待核对 | 待预检 | 待验证 |
| 07 | HinLink | HinLink-H88K | RK3588 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 08 | HinLink | HinLink-H66K | ARM | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 09 | HinLink | HinLink-H68K | ARM | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 10 | HinLink | HinLink-H69K | ARM | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 11 | HinLink | HinLink-H28K | RK3528A | 25.12.6 | 25.12.0 [`hinlink_h28k`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 12 | FriendlyElec | NanoPi-R76S | RK3576 | 25.12.6 | 25.12.0 [`friendlyarm_nanopi-r76s`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 13 | FriendlyElec | NanoPi-R6S | ARM64 | 25.12.6 | 24.10.5、25.12.0 [`friendlyarm_nanopi-r6s`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 14 | FriendlyElec | NanoPi-R6C | ARM64 | 25.12.6 | 24.10.5、25.12.0 [`friendlyarm_nanopi-r6c`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 15 | FriendlyElec | NanoPi-R5S | ARM64 | 25.12.6 | 24.10.5、25.12.0 [`friendlyarm_nanopi-r5s`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 16 | FriendlyElec | NanoPi-R5C | ARM64 | 25.12.6 | 24.10.5、25.12.0 [`friendlyarm_nanopi-r5c`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 17 | FriendlyElec | NanoPi-R4S | ARM64 | 25.12.6 | 24.10.5、25.12.0 [`friendlyarm_nanopi-r4s`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 18 | FriendlyElec | NanoPi-R4SE | RK3399 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 19 | FriendlyElec | NanoPi-R3S | RK3566 | 25.12.6 | 24.10.5、25.12.0 [`friendlyarm_nanopi-r3s`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 20 | FriendlyElec | NanoPi-R2S | RK3328 | 25.12.6 | 24.10.5、25.12.0 [`friendlyarm_nanopi-r2s`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 21 | FriendlyElec | NanoPi-R2C | RK3328 | 25.12.6 | 24.10.5、25.12.0 [`friendlyarm_nanopi-r2c`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 22 | 电犀牛 | 电犀牛R66 | 型号待核 | 待核对 | 待核对 | 待预检 | 待验证 |
| 23 | 电犀牛 | 电犀牛R68S | RK3568 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 24 | 莱茵特 | 莱因特T68M | ARM | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 25 | Station | Station-P2 | ARM | 22.03.7 | 待核对 | 待预检 | 待验证 |
| 26 | Raspberry Pi | Raspberry Pi 5（树莓派5） | ARM64 | 25.12.6 | 24.10.5、25.12.0 [`rpi-5`](docs/devices.md#bcm27xxbcm2712) | `aarch64_cortex-a76` | 待验证 |
| 27 | Raspberry Pi | Raspberry Pi 4（树莓派4） | ARM64 | 25.12.6 | 24.10.5、25.12.0 [`rpi-4`](docs/devices.md#bcm27xxbcm2711) | `aarch64_cortex-a72` | 待验证 |
| 28 | Radxa | Radxa-E54C | RK3582 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 29 | Radxa | Radxa-E52C | RK3582 | 25.12.6 | 25.12.0 [`radxa_e52c`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 30 | Radxa | Radxa-E24C | RK3528A | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 31 | Radxa | Radxa-E20C | RK3528A | 25.12.6 | 25.12.0 [`radxa_e20c`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 32 | BeeconMini | SEED-AC1 | MT7981 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 33 | BeeconMini | SEED-AC2 | MT7981 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 34 | BeeconMini | SEED-AC3 | MT7986 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 35 | BeeconMini | SEED-AC5 | MT7987 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 36 | BeeconMini | SEED-AC5S | MT7987 | 25.12.6 | 待核对 | 待预检 | 待验证 |
| 37 | GL.iNet | GL-BE3600 | ARM | 23.05.3 | 待核对 | 待预检 | 待验证 |
| 38 | GL.iNet | GL-MT3000 | MT7981B | 21.02.4 | 24.10.5、25.12.0 [`glinet_gl-mt3000`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 39 | FriendlyElec | NanoPC T4 | `aarch64_generic` | — | 24.10.5、25.12.0 [`friendlyarm_nanopc-t4`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 40 | FriendlyElec | NanoPC T6 | `aarch64_generic` | — | 24.10.5、25.12.0 [`friendlyarm_nanopc-t6`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 41 | FriendlyElec | NanoPi R2C Plus | `aarch64_generic` | — | 24.10.5、25.12.0 [`friendlyarm_nanopi-r2c-plus`](docs/devices.md#rockchiparmv8) | `aarch64_generic` | 待验证 |
| 42 | OpenWrt | One | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`openwrt_one`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 43 | Bananapi | BPi-R3 | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`bananapi_bpi-r3`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 44 | Bananapi | BPi-R3 Mini | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`bananapi_bpi-r3-mini`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 45 | Bananapi | BPi-R4 | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`bananapi_bpi-r4`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 46 | GL.iNet | GL-MT6000 | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`glinet_gl-mt6000`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 47 | GL.iNet | GL-X3000 | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`glinet_gl-x3000`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 48 | GL.iNet | GL-XE3000 | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`glinet_gl-xe3000`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 49 | ASUS | RT-AX52 | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`asus_rt-ax52`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 50 | ASUS | RT-AX59U | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`asus_rt-ax59u`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 51 | Cudy | WR3000 v1 | `aarch64_cortex-a53` | — | 24.10.5、25.12.0 [`cudy_wr3000-v1`](docs/devices.md#mediatekfilogic) | `aarch64_cortex-a53` | 待验证 |
| 52 | GL.iNet | GL-A1300 | `arm_cortex-a7_neon-vfpv4` | — | 24.10.5、25.12.0 [`glinet_gl-a1300`](docs/devices.md#ipq40xxgeneric) | `arm_cortex-a7_neon-vfpv4` | 待验证 |
| 53 | GL.iNet | GL-AP1300 | `arm_cortex-a7_neon-vfpv4` | — | 24.10.5、25.12.0 [`glinet_gl-ap1300`](docs/devices.md#ipq40xxgeneric) | `arm_cortex-a7_neon-vfpv4` | 待验证 |
| 54 | GL.iNet | GL-B1300 | `arm_cortex-a7_neon-vfpv4` | — | 24.10.5、25.12.0 [`glinet_gl-b1300`](docs/devices.md#ipq40xxgeneric) | `arm_cortex-a7_neon-vfpv4` | 待验证 |
| 55 | Linksys | EA8300 | `arm_cortex-a7_neon-vfpv4` | — | 24.10.5、25.12.0 [`linksys_ea8300`](docs/devices.md#ipq40xxgeneric) | `arm_cortex-a7_neon-vfpv4` | 待验证 |
| 56 | Linksys | EA6350 v3 | `arm_cortex-a7_neon-vfpv4` | — | 24.10.5、25.12.0 [`linksys_ea6350v3`](docs/devices.md#ipq40xxgeneric) | `arm_cortex-a7_neon-vfpv4` | 待验证 |
| 57 | TP-Link | Archer C7 v5 | `mips_24kc` | — | 24.10.5、25.12.0 [`tplink_archer-c7-v5`](docs/devices.md#ath79generic) | `mips_24kc` | 待验证 |
| 58 | GL.iNet | GL-AR750 | `mips_24kc` | — | 24.10.5、25.12.0 [`glinet_gl-ar750`](docs/devices.md#ath79generic) | `mips_24kc` | 待验证 |
| 59 | Ubiquiti | EdgeRouter X | `mipsel_24kc` | — | 24.10.5、25.12.0 [`ubnt_edgerouter-x`](docs/devices.md#ramipsmt7621) | `mipsel_24kc` | 待验证 |
| 60 | NETGEAR | R6800 | `mipsel_24kc` | — | 24.10.5、25.12.0 [`netgear_r6800`](docs/devices.md#ramipsmt7621) | `mipsel_24kc` | 待验证 |
| 61 | MikroTik | RouterBOARD 750Gr3 | `mipsel_24kc` | — | 24.10.5、25.12.0 [`mikrotik_routerboard-750gr3`](docs/devices.md#ramipsmt7621) | `mipsel_24kc` | 待验证 |
| 62 | MikroTik | RouterBOARD 760iGS | `mipsel_24kc` | — | 24.10.5、25.12.0 [`mikrotik_routerboard-760igs`](docs/devices.md#ramipsmt7621) | `mipsel_24kc` | 待验证 |
| 63 | NETGEAR | R6220 | `mipsel_24kc` | — | 24.10.5、25.12.0 [`netgear_r6220`](docs/devices.md#ramipsmt7621) | `mipsel_24kc` | 待验证 |
| 64 | TP-Link | Archer AX23 v1 | `mipsel_24kc` | — | 24.10.5、25.12.0 [`tplink_archer-ax23-v1`](docs/devices.md#ramipsmt7621) | `mipsel_24kc` | 待验证 |

</details>

<a name="x86"></a>

## 02. x86_64 软路由

**x86_64 SSH一键安装** · 18 个目标。在运行兼容 OpenWrt 系固件的 x86_64 主机或虚拟机内以 **root** 执行。无 LuCI 时在 `install` 后加 `--no-luci`。爱快系统请跳至[独立旁路部署](#ikuai)。

**安装 · wget**

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && wget -O "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

**安装 · curl**　与上面任选一条。

```sh
(s=$(mktemp) && trap 'rm -f "$s"' EXIT && curl -q -fL --proto '=https' --proto-redir '=https' -o "$s" https://raw.githubusercontent.com/hofu337/AdShield/main/install.sh && sh "$s" install)
```

x86_64 的 IPK 和 APK 已通过离线安装与卸载测试。OpenWrt 21.02.7、22.03.7、23.05.6、24.10.5、25.12.0、SNAPSHOT，Kwrt 25.12-SNAPSHOT 和 iStoreOS 25.12.6 有[虚拟机记录](docs/compatibility.md)。实机网卡和存储驱动仍须单独核实。

[OpenWrt x86/64](docs/devices.md#x8664) · x86_64 构建，按 opkg/IPK 或 apk/APK 选择 · [IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_x86_64.ipk) · [APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-x86_64-0.1.0-r5.apk)

<details><summary>查看全部 18 个型号、资料来源与真机状态</summary>

| 品牌与厂商资料 | 处理器或类型 | 完整型号 | 数量 | 真机 |
|---|---|---|---:|---|
| [PC Engines](https://www.pcengines.ch/apu2.htm) | AMD GX-412TC | apu2e0、apu2e2、apu2e4、apu3d2、apu3d4、apu4d2、apu4d4、apu6b4 | 8 | 待验证 |
| [Protectli](https://kb.protectli.com/kb/vp2400-series-hardware-overview/) | Intel Celeron | Vault Pro VP2410、Vault Pro VP2420 | 2 | 待验证 |
| [Protectli](https://kb.protectli.com/kb/vp4600-hardware-overview/) | Intel Core | Vault Pro VP4630、Vault Pro VP4650、Vault Pro VP4670 | 3 | 待验证 |
| [Seeed Studio](https://wiki.seeedstudio.com/ODYSSEY-X86J4105/) | Intel Celeron | ODYSSEY X86J4105、ODYSSEY X86J4125、ODYSSEY X86J4125 V2 | 3 | 待验证 |
| [Advantech](https://www.advantech.com/emt/products/1-2jkbyz/ark-1124u/mod_e4faa6eb-0cd1-4c55-b2d9-0dea6c8cbdff) | Intel Celeron | ARK-1124U | 1 | 待验证 |
| [ASUS](https://www.asus.com/displays-desktops/nucs/nuc-mini-pcs/asus-nuc-14-pro/techspec/?id=NUC14RVKI3) | Intel Core | NUC 14 Pro NUC14RVKI3 | 1 | 待验证 |

</details>

<a name="ikuai"></a>

## 03. iKuai 爱快软路由

**iKuai 爱快独立部署** · 15 个旁路接入目标。爱快的固件版本、CPU 和 DNS 接入能力均待逐机核实。爱快本机不安装软件包，不运行上面的 SSH 命令。

在独立 Linux 主机或虚拟机上使用 systemd 和 tar.gz，按旁路主机架构选择 [x86_64](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-ikuai-external-0.1.0-r5-x86_64.tar.gz) · [aarch64](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-ikuai-external-0.1.0-r5-aarch64.tar.gz)。两个架构均已构建。请查看[隔离运行记录](docs/compatibility.md)确认测试范围。

按[旁路指南](docs/ikuai.md)校验并解包后，在归档目录内执行以下命令。将示例地址换成旁路主机私网 IP 和独立上游 DNS。

```sh
sudo sh ./install.sh install 192.168.10.20 192.168.10.1
```

<details><summary>查看全部 15 个型号、资料来源与真机状态</summary>

| 品牌与厂商资料 | 处理器或类型 | 完整型号 | 数量 | 真机 |
|---|---|---|---:|---|
| [爱快 iKuai](https://m.ikuai8.com/product/hardware/gateway.html) | 企业网关 | IK-MEG100、IK-MEG200、IK-M360X、IK-A220PRO、IK-R300、IK-R400、IK-R1200、IK-MSG100、IK-MSG200、IK-MSG260、IK-MSG300、IK-MSG400 | 12 | 待验证 |
| [爱快 iKuai](https://www.ikuai8.com/file/2024/08/30/6db5ff4d56b0bfc8.pdf) | 无线路由 | IK-Q3 | 1 | 待验证 |
| [爱快 iKuai](https://www.ikuai8.com/file/2024/08/30/a027863b05f917b1.pdf) | 无线路由 | IK-Q3S | 1 | 待验证 |
| [爱快 iKuai](https://www.ikuai8.com/file/2024/12/26/4ba30619ae131900.pdf) | 无线路由 | IK-Q6000 | 1 | 待验证 |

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

先用 `grep '^DISTRIB_ARCH=' /etc/openwrt_release` 查看固件的软件包架构，再用 `opkg print-architecture` 或 `apk --no-network list --installed libc` 核对。仅看 `apk --print-arch` 可能只能得到 `aarch64` 等处理器类型。只下载与固件匹配的一份包和 [manage.sh](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/manage.sh)。OpenWrt APK 适用于 apk-tools。NanoPi R5S 请先确认固件是否报告 `aarch64_generic`。

| 软件包架构 | opkg · IPK | apk-tools 3 · APK |
|---|---|---|
| `x86_64` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_x86_64.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-x86_64-0.1.0-r5.apk) |
| `aarch64_generic` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_aarch64_generic.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-aarch64_generic-0.1.0-r5.apk) |
| `aarch64_cortex-a53` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_aarch64_cortex-a53.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-aarch64_cortex-a53-0.1.0-r5.apk) |
| `aarch64_cortex-a72` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_aarch64_cortex-a72.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-aarch64_cortex-a72-0.1.0-r5.apk) |
| `aarch64_cortex-a76` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_aarch64_cortex-a76.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-aarch64_cortex-a76-0.1.0-r5.apk) |
| `arm_cortex-a7_neon-vfpv4` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_arm_cortex-a7_neon-vfpv4.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-arm_cortex-a7_neon-vfpv4-0.1.0-r5.apk) |
| `arm_cortex-a15_neon-vfpv4` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_arm_cortex-a15_neon-vfpv4.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-arm_cortex-a15_neon-vfpv4-0.1.0-r5.apk) |
| `mips_24kc` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_mips_24kc.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-mips_24kc-0.1.0-r5.apk) |
| `mipsel_24kc` | [下载 IPK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield_0.1.0-r5_mipsel_24kc.ipk) | [下载 APK](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/adshield-mipsel_24kc-0.1.0-r5.apk) |

**可选浏览器扩展**　[下载 Chromium 扩展](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r5/AdShield-0.1.0-r5-browser-extension.zip) · [配置说明](docs/browser.md)

## 安装后如何验证

1. 对照 [SHA256SUMS](SHA256SUMS) 检查安装包和管理脚本。OpenWrt APK 还会校验发布签名。IPK 通过 SHA-256 核对。按[安装说明](docs/install.md)安装，保留原有管理通道。
2. 登录后查看规则订阅的更新时间及有效条数。获取不到局域网私有 IP 时，管理服务只监听 `127.0.0.1:8088`。
3. 默认 DNS 链路为 `127.0.0.1:5354` → `127.0.0.1:53` 上的 dnsmasq。只过滤主动发往 5354 的请求。请先用一台设备试运行，避免把上游再指回广告卫士。

## 版本与适用范围

- [v0.1.0-r5 更新与测试记录](docs/compatibility.md)涵盖 OpenWrt、Kwrt、iStoreOS、ImmortalWrt 和 FriendlyWrt 的虚拟机安装与回滚。安装器根据活动包数据库和 libc 判断包格式，支持正式版和 SNAPSHOT。Kwrt 25.12-SNAPSHOT 使用 opkg 时应匹配 IPK。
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
