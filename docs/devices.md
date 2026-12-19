# AdShield 路由器型号与 OpenWrt 构建目标

**本表仅列出上游固件的构建目标，不能据此认定某台设备已通过真机测试。** 请先看[兼容性与实测范围](compatibility.md)，再按[安装指南](install.md)检查本机环境。

清单覆盖 [SDK 目标表](../packaging/sdk/targets.tsv) 的 9 个板型，读取 18 份 OpenWrt 官方目录。按板型和 Profile ID 合并不同版本后，共 941 个固件配置、1049 条型号名称记录。别名、硬件修订、通用镜像和不同刷写布局分别列出，行数不能当作独立设备数。

搜索设备型号或 Profile ID。版本列填写该版本收录此名称时的精确包架构，“—”表示该名称和 ID 组合未列入对应目录。型号更名也会产生单独一行。

Kwrt、iStoreOS、SNAPSHOT 和其他定制固件可能使用不同的包管理器与架构。请以本机包数据库和安装器预检为准，避免仅凭型号选包。可用空间和内存也会限制安装。

## 按板型查找

| 板型 | 24.10.5 目录配置数 | 25.12.0 目录配置数 | 型号名称记录 |
|---|---:|---:|---:|
| [armsr/armv7](#armsrarmv7) | [1](https://downloads.openwrt.org/releases/24.10.5/targets/armsr/armv7/profiles.json) | [1](https://downloads.openwrt.org/releases/25.12.0/targets/armsr/armv7/profiles.json) | 1 |
| [ath79/generic](#ath79generic) | [372](https://downloads.openwrt.org/releases/24.10.5/targets/ath79/generic/profiles.json) | [378](https://downloads.openwrt.org/releases/25.12.0/targets/ath79/generic/profiles.json) | 409 |
| [bcm27xx/bcm2711](#bcm27xxbcm2711) | [1](https://downloads.openwrt.org/releases/24.10.5/targets/bcm27xx/bcm2711/profiles.json) | [1](https://downloads.openwrt.org/releases/25.12.0/targets/bcm27xx/bcm2711/profiles.json) | 1 |
| [bcm27xx/bcm2712](#bcm27xxbcm2712) | [1](https://downloads.openwrt.org/releases/24.10.5/targets/bcm27xx/bcm2712/profiles.json) | [1](https://downloads.openwrt.org/releases/25.12.0/targets/bcm27xx/bcm2712/profiles.json) | 1 |
| [ipq40xx/generic](#ipq40xxgeneric) | [67](https://downloads.openwrt.org/releases/24.10.5/targets/ipq40xx/generic/profiles.json) | [74](https://downloads.openwrt.org/releases/25.12.0/targets/ipq40xx/generic/profiles.json) | 81 |
| [mediatek/filogic](#mediatekfilogic) | [107](https://downloads.openwrt.org/releases/24.10.5/targets/mediatek/filogic/profiles.json) | [151](https://downloads.openwrt.org/releases/25.12.0/targets/mediatek/filogic/profiles.json) | 189 |
| [ramips/mt7621](#ramipsmt7621) | [271](https://downloads.openwrt.org/releases/24.10.5/targets/ramips/mt7621/profiles.json) | [285](https://downloads.openwrt.org/releases/25.12.0/targets/ramips/mt7621/profiles.json) | 317 |
| [rockchip/armv8](#rockchiparmv8) | [36](https://downloads.openwrt.org/releases/24.10.5/targets/rockchip/armv8/profiles.json) | [47](https://downloads.openwrt.org/releases/25.12.0/targets/rockchip/armv8/profiles.json) | 49 |
| [x86/64](#x8664) | [1](https://downloads.openwrt.org/releases/24.10.5/targets/x86/64/profiles.json) | [1](https://downloads.openwrt.org/releases/25.12.0/targets/x86/64/profiles.json) | 1 |
| 合计 | 857 | 939 | 1049 |

点击配置数打开对应版本的 OpenWrt 官方 `profiles.json`。

## armsr/armv7

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| Generic EFI Boot | `generic` | `arm_cortex-a15_neon-vfpv4` | `arm_cortex-a15_neon-vfpv4` |

## ath79/generic

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| 8devices Carambola2 | `8dev_carambola2` | `mips_24kc` | `mips_24kc` |
| 8devices Carambola3 | `8dev_carambola3` | `mips_24kc` | `mips_24kc` |
| 8devices Lima | `8dev_lima` | `mips_24kc` | `mips_24kc` |
| Adtran/Bluesocket BSAP-1800 v2 | `adtran_bsap1800-v2` | `mips_24kc` | `mips_24kc` |
| Adtran/Bluesocket BSAP-1840 | `adtran_bsap1840` | `mips_24kc` | `mips_24kc` |
| AirTight Networks C-75 | `airtight_c-75` | `mips_24kc` | `mips_24kc` |
| Alcatel HH40V | `alcatel_hh40v` | `mips_24kc` | `mips_24kc` |
| ALFA Network AP121F | `alfa-network_ap121f` | `mips_24kc` | `mips_24kc` |
| ALFA Network AP121FE | `alfa-network_ap121fe` | `mips_24kc` | `mips_24kc` |
| ALFA Network N2Q | `alfa-network_n2q` | `mips_24kc` | `mips_24kc` |
| ALFA Network N5Q | `alfa-network_n5q` | `mips_24kc` | `mips_24kc` |
| ALFA Network Pi-WiFi4 | `alfa-network_pi-wifi4` | `mips_24kc` | `mips_24kc` |
| ALFA Network R36A | `alfa-network_r36a` | `mips_24kc` | `mips_24kc` |
| ALFA Network Tube-2HQ | `alfa-network_tube-2hq` | `mips_24kc` | `mips_24kc` |
| ALFA Network WiFi CampPro Nano Duo | `alfa-network_wifi-camppro-nano-duo` | `mips_24kc` | `mips_24kc` |
| ALLNET ALL-WAP02860AC | `allnet_all-wap02860ac` | `mips_24kc` | `mips_24kc` |
| Araknis AN-300-AP-I-N | `araknis_an-300-ap-i-n` | `mips_24kc` | `mips_24kc` |
| Araknis AN-500-AP-I-AC | `araknis_an-500-ap-i-ac` | `mips_24kc` | `mips_24kc` |
| Araknis AN-700-AP-I-AC | `araknis_an-700-ap-i-ac` | `mips_24kc` | `mips_24kc` |
| Arduino Yun | `arduino_yun` | `mips_24kc` | `mips_24kc` |
| Aruba AP-105 | `aruba_ap-105` | `mips_24kc` | `mips_24kc` |
| Aruba AP-115 | `aruba_ap-115` | `mips_24kc` | `mips_24kc` |
| Aruba AP-175 | `aruba_ap-175` | `mips_24kc` | `mips_24kc` |
| ASUS PL-AC56 A1 | `asus_pl-ac56` | `mips_24kc` | `mips_24kc` |
| ASUS RP-AC51 | `asus_rp-ac51` | `mips_24kc` | `mips_24kc` |
| ASUS RP-AC66 | `asus_rp-ac66` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC1200GE | `asus_rt-ac59u` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC1300G PLUS v3 | `asus_rt-ac59u-v2` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC1500G PLUS | `asus_rt-ac59u` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC1500UHP | `asus_rt-ac59u` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC57U v2 | `asus_rt-ac59u` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC57U v3 | `asus_rt-ac59u-v2` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC58U v2 | `asus_rt-ac59u` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC58U v3 | `asus_rt-ac59u-v2` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC59U | `asus_rt-ac59u` | `mips_24kc` | `mips_24kc` |
| ASUS RT-AC59U v2 | `asus_rt-ac59u-v2` | `mips_24kc` | `mips_24kc` |
| ASUS RT-ACRH12 | `asus_rt-ac59u` | `mips_24kc` | `mips_24kc` |
| ASUS ZenWiFi CD6N | `asus_zenwifi-cd6n` | `mips_24kc` | `mips_24kc` |
| ASUS ZenWiFi CD6R | `asus_zenwifi-cd6r` | `mips_24kc` | `mips_24kc` |
| Atheros DB120 | `atheros_db120` | `mips_24kc` | `mips_24kc` |
| AVM FRITZ!Box 4020 | `avm_fritz4020` | `mips_24kc` | `mips_24kc` |
| AVM FRITZ!WLAN Repeater 1750E | `avm_fritz1750e` | `mips_24kc` | `mips_24kc` |
| AVM FRITZ!WLAN Repeater 300E | `avm_fritz300e` | `mips_24kc` | `mips_24kc` |
| AVM FRITZ!WLAN Repeater 450E | `avm_fritz450e` | `mips_24kc` | `mips_24kc` |
| AVM FRITZ!WLAN Repeater DVB-C | `avm_fritzdvbc` | `mips_24kc` | `mips_24kc` |
| Belkin F9J1108 v2 (AC1750 DB Wi-Fi) | `belkin_f9j1108-v2` | `mips_24kc` | `mips_24kc` |
| Belkin F9K1115 v2 (AC1750 DB Wi-Fi) | `belkin_f9k1115-v2` | `mips_24kc` | `mips_24kc` |
| Buffalo BHR-4GRV | `buffalo_bhr-4grv` | `mips_24kc` | `mips_24kc` |
| Buffalo BHR-4GRV2 | `buffalo_bhr-4grv2` | `mips_24kc` | `mips_24kc` |
| Buffalo WZR-450HP2 | `buffalo_wzr-450hp2` | `mips_24kc` | `mips_24kc` |
| Buffalo WZR-450HP2D | `buffalo_wzr-450hp2` | `mips_24kc` | `mips_24kc` |
| Buffalo WZR-600DHP | `buffalo_wzr-600dhp` | `mips_24kc` | `mips_24kc` |
| Buffalo WZR-HP-AG300H | `buffalo_wzr-hp-ag300h` | `mips_24kc` | `mips_24kc` |
| Buffalo WZR-HP-G300NH (RTL8366RB switch) | `buffalo_wzr-hp-g300nh-rb` | `mips_24kc` | `mips_24kc` |
| Buffalo WZR-HP-G300NH (RTL8366S switch) | `buffalo_wzr-hp-g300nh-s` | `mips_24kc` | `mips_24kc` |
| Buffalo WZR-HP-G302H A1A0 | `buffalo_wzr-hp-g302h-a1a0` | `mips_24kc` | `mips_24kc` |
| Buffalo WZR-HP-G450H/WZR-450HP | `buffalo_wzr-hp-g450h` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E110N v2 | `comfast_cf-e110n-v2` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E120A v3 | `comfast_cf-e120a-v3` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E130N v2 | `comfast_cf-e130n-v2` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E313AC | `comfast_cf-e313ac` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E314N v2 | `comfast_cf-e314n-v2` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E355AC v2 | `comfast_cf-e355ac-v2` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E375AC | `comfast_cf-e375ac` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E380AC v2 | `comfast_cf-e380ac-v2` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E5/E7 | `comfast_cf-e5` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-E560AC | `comfast_cf-e560ac` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-EW71 v2 | `comfast_cf-ew71-v2` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-EW72 | `comfast_cf-ew72` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-WR650AC v1 | `comfast_cf-wr650ac-v1` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-WR650AC v2 | `comfast_cf-wr650ac-v2` | `mips_24kc` | `mips_24kc` |
| COMFAST CF-WR752AC v1 | `comfast_cf-wr752ac-v1` | `mips_24kc` | `mips_24kc` |
| Compex WPJ344 16M | `compex_wpj344-16m` | `mips_24kc` | `mips_24kc` |
| Compex WPJ531 16M | `compex_wpj531-16m` | `mips_24kc` | `mips_24kc` |
| Compex WPJ558 16M | `compex_wpj558-16m` | `mips_24kc` | `mips_24kc` |
| Compex WPJ563 | `compex_wpj563` | `mips_24kc` | `mips_24kc` |
| D-Link COVR-C1200 A1 | `dlink_covr-c1200-a1` | `mips_24kc` | `mips_24kc` |
| D-Link COVR-P2500 A1 | `dlink_covr-p2500-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DAP-1330 A1 | `dlink_dap-1330-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DAP-1365 A1 | `dlink_dap-1365-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DAP-2230 A1 | `dlink_dap-2230-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DAP-2660 A1 | `dlink_dap-2660-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DAP-2680 A1 | `dlink_dap-2680-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DAP-2695 A1 | `dlink_dap-2695-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DAP-3320 A1 | `dlink_dap-3320-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DAP-3662 A1 | `dlink_dap-3662-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DCH-G020 A1 | `dlink_dch-g020-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DIR-505 | `dlink_dir-505` | `mips_24kc` | `mips_24kc` |
| D-Link DIR-629 A1 | `dlink_dir-629-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DIR-825 B1 | `dlink_dir-825-b1` | `mips_24kc` | `mips_24kc` |
| D-Link DIR-825 C1 | `dlink_dir-825-c1` | `mips_24kc` | `mips_24kc` |
| D-Link DIR-835 A1 | `dlink_dir-835-a1` | `mips_24kc` | `mips_24kc` |
| D-Link DIR-842 C1 | `dlink_dir-842-c1` | `mips_24kc` | `mips_24kc` |
| D-Link DIR-842 C2 | `dlink_dir-842-c2` | `mips_24kc` | `mips_24kc` |
| D-Link DIR-842 C3 | `dlink_dir-842-c3` | `mips_24kc` | `mips_24kc` |
| Dell SonicPoint ACe (APL26-0AE) | `dell_apl26-0ae` | `mips_24kc` | `mips_24kc` |
| Dell SonicPoint ACi (APL27-0B1) | `dell_apl27-0b1` | — | `mips_24kc` |
| devolo dLAN pro 1200+ WiFi ac | `devolo_dlan-pro-1200plus-ac` | `mips_24kc` | `mips_24kc` |
| devolo Magic 2 WiFi | `devolo_magic-2-wifi` | `mips_24kc` | `mips_24kc` |
| devolo WiFi pro 1200e | `devolo_dvl1200e` | `mips_24kc` | `mips_24kc` |
| devolo WiFi pro 1200i | `devolo_dvl1200i` | `mips_24kc` | `mips_24kc` |
| devolo WiFi pro 1750c | `devolo_dvl1750c` | `mips_24kc` | `mips_24kc` |
| devolo WiFi pro 1750e | `devolo_dvl1750e` | `mips_24kc` | `mips_24kc` |
| devolo WiFi pro 1750i | `devolo_dvl1750i` | `mips_24kc` | `mips_24kc` |
| devolo WiFi pro 1750x | `devolo_dvl1750x` | `mips_24kc` | `mips_24kc` |
| ELECOM WAB-I1750-PS | `elecom_wab-i1750-ps` | `mips_24kc` | `mips_24kc` |
| ELECOM WAB-S1167-PS | `elecom_wab-s1167-ps` | `mips_24kc` | `mips_24kc` |
| ELECOM WAB-S600-PS | `elecom_wab-s600-ps` | `mips_24kc` | `mips_24kc` |
| ELECOM WRC-1750GHBK2-I/C | `elecom_wrc-1750ghbk2-i` | `mips_24kc` | `mips_24kc` |
| ELECOM WRC-300GHBK2-I | `elecom_wrc-300ghbk2-i` | `mips_24kc` | `mips_24kc` |
| Embedded Wireless Balin | `embeddedwireless_balin` | `mips_24kc` | `mips_24kc` |
| Embedded Wireless Dorin | `embeddedwireless_dorin` | `mips_24kc` | `mips_24kc` |
| EnGenius EAP1200H | `engenius_eap1200h` | `mips_24kc` | `mips_24kc` |
| EnGenius EAP1750H | `engenius_eap1750h` | `mips_24kc` | `mips_24kc` |
| EnGenius EAP300 v2 | `engenius_eap300-v2` | `mips_24kc` | `mips_24kc` |
| EnGenius EAP600 | `engenius_eap600` | `mips_24kc` | `mips_24kc` |
| EnGenius ECB1200 | `engenius_ecb1200` | `mips_24kc` | `mips_24kc` |
| EnGenius ECB1750 | `engenius_ecb1750` | `mips_24kc` | `mips_24kc` |
| EnGenius ECB600 | `engenius_ecb600` | `mips_24kc` | `mips_24kc` |
| EnGenius ENS1750 | `engenius_ens1750` | `mips_24kc` | `mips_24kc` |
| EnGenius ENS202EXT v1 | `engenius_ens202ext-v1` | `mips_24kc` | `mips_24kc` |
| EnGenius EnStationAC v1 | `engenius_enstationac-v1` | `mips_24kc` | `mips_24kc` |
| EnGenius EPG5000 | `engenius_epg5000` | `mips_24kc` | `mips_24kc` |
| EnGenius ESR1200 | `engenius_esr1200` | `mips_24kc` | `mips_24kc` |
| EnGenius ESR1750 | `engenius_esr1750` | `mips_24kc` | `mips_24kc` |
| EnGenius ESR900 | `engenius_esr900` | `mips_24kc` | `mips_24kc` |
| EnGenius EWS511AP | `engenius_ews511ap` | `mips_24kc` | `mips_24kc` |
| EnGenius EWS660AP | `engenius_ews660ap` | `mips_24kc` | `mips_24kc` |
| Enterasys WS-AP3705i | `enterasys_ws-ap3705i` | `mips_24kc` | `mips_24kc` |
| eTactica EG200 | `etactica_eg200` | `mips_24kc` | `mips_24kc` |
| Extreme Networks WS-AP3805i | `extreme-networks_ws-ap3805i` | `mips_24kc` | `mips_24kc` |
| Fortinet FAP-220-B | `fortinet_fap-220-b` | `mips_24kc` | `mips_24kc` |
| Fortinet FAP-221-B | `fortinet_fap-221-b` | `mips_24kc` | `mips_24kc` |
| Fortinet FAP-221-C | `fortinet_fap-221-c` | — | `mips_24kc` |
| GL.iNet 6408 | `glinet_6408` | `mips_24kc` | `mips_24kc` |
| GL.iNet 6416 | `glinet_6416` | `mips_24kc` | `mips_24kc` |
| GL.iNet GL-AR150 | `glinet_gl-ar150` | `mips_24kc` | `mips_24kc` |
| GL.iNet GL-AR300M Lite | `glinet_gl-ar300m-lite` | `mips_24kc` | `mips_24kc` |
| GL.iNet GL-AR300M16 | `glinet_gl-ar300m16` | `mips_24kc` | `mips_24kc` |
| GL.iNet GL-AR750 | `glinet_gl-ar750` | `mips_24kc` | `mips_24kc` |
| GL.iNET GL-MiFi | `glinet_gl-mifi` | `mips_24kc` | `mips_24kc` |
| GL.iNET GL-USB150 | `glinet_gl-usb150` | `mips_24kc` | `mips_24kc` |
| GL.iNet GL-X300B | `glinet_gl-x300b` | `mips_24kc` | `mips_24kc` |
| GL.iNet GL-X750 | `glinet_gl-x750` | `mips_24kc` | `mips_24kc` |
| Hak5 LAN Turtle | `hak5_lan-turtle` | `mips_24kc` | `mips_24kc` |
| Hak5 Packet Squirrel | `hak5_packet-squirrel` | `mips_24kc` | `mips_24kc` |
| Hak5 WiFi Pineapple NANO | `hak5_wifi-pineapple-nano` | `mips_24kc` | `mips_24kc` |
| HiWiFi HC6361 | `hiwifi_hc6361` | `mips_24kc` | `mips_24kc` |
| Huawei AP5030DN | `huawei_ap5030dn` | `mips_24kc` | `mips_24kc` |
| Huawei AP6010DN | `huawei_ap6010dn` | `mips_24kc` | `mips_24kc` |
| I-O DATA ETG3-R | `iodata_etg3-r` | `mips_24kc` | `mips_24kc` |
| I-O DATA WN-AC1167DGR | `iodata_wn-ac1167dgr` | `mips_24kc` | `mips_24kc` |
| I-O DATA WN-AC1600DGR | `iodata_wn-ac1600dgr` | `mips_24kc` | `mips_24kc` |
| I-O DATA WN-AC1600DGR2/DGR3 | `iodata_wn-ac1600dgr2` | `mips_24kc` | `mips_24kc` |
| I-O DATA WN-AG300DGR | `iodata_wn-ag300dgr` | `mips_24kc` | `mips_24kc` |
| jjPlus JA76PF2 | `jjplus_ja76pf2` | `mips_24kc` | `mips_24kc` |
| jjPlus JWAP230 | `jjplus_jwap230` | `mips_24kc` | `mips_24kc` |
| Joy-IT JT-OR750i | `joyit_jt-or750i` | `mips_24kc` | `mips_24kc` |
| KuWFi C910 | `kuwfi_c910` | `mips_24kc` | `mips_24kc` |
| KuWfi CPE830(D) | `yuncore_cpe830` | — | `mips_24kc` |
| KuWFi N650 | `kuwfi_n650` | `mips_24kc` | `mips_24kc` |
| Letv LBA-047-CH | `letv_lba-047-ch` | `mips_24kc` | `mips_24kc` |
| Librerouter LibreRouter v1 | `librerouter_librerouter-v1` | `mips_24kc` | `mips_24kc` |
| LONGDATA APS256 | `longdata_aps256` | — | `mips_24kc` |
| Meraki MR12 | `meraki_mr12` | `mips_24kc` | `mips_24kc` |
| Meraki MR16 | `meraki_mr16` | `mips_24kc` | `mips_24kc` |
| Mercury MW4530R v1 | `mercury_mw4530r-v1` | `mips_24kc` | `mips_24kc` |
| Mojo Networks C-75 | `airtight_c-75` | `mips_24kc` | `mips_24kc` |
| MOXA AWK-1137C | `moxa_awk-1137c` | `mips_24kc` | `mips_24kc` |
| NEC Aterm WF1200CR | `nec_wf1200cr` | `mips_24kc` | `mips_24kc` |
| NEC Aterm WG1200CR | `nec_wg1200cr` | `mips_24kc` | `mips_24kc` |
| NEC Aterm WG1400HP | `nec_wg1400hp` | `mips_24kc` | `mips_24kc` |
| NEC Aterm WG1800HP | `nec_wg1800hp` | `mips_24kc` | `mips_24kc` |
| NEC Aterm WG1800HP2 | `nec_wg1800hp2` | `mips_24kc` | `mips_24kc` |
| NEC Aterm WG2200HP | `nec_wg2200hp` | — | `mips_24kc` |
| NEC Aterm WG800HP | `nec_wg800hp` | `mips_24kc` | `mips_24kc` |
| NETGEAR EX6250 | `netgear_ex7300-v2` | `mips_24kc` | `mips_24kc` |
| NETGEAR EX6400 | `netgear_ex7300` | `mips_24kc` | `mips_24kc` |
| NETGEAR EX6400 v2 | `netgear_ex7300-v2` | `mips_24kc` | `mips_24kc` |
| NETGEAR EX6410 | `netgear_ex7300-v2` | `mips_24kc` | `mips_24kc` |
| NETGEAR EX6420 | `netgear_ex7300-v2` | `mips_24kc` | `mips_24kc` |
| NETGEAR EX7300 | `netgear_ex7300` | `mips_24kc` | `mips_24kc` |
| NETGEAR EX7300 v2 | `netgear_ex7300-v2` | `mips_24kc` | `mips_24kc` |
| NETGEAR EX7320 | `netgear_ex7300-v2` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNDAP360 | `netgear_wndap360` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNDR3700 v1 | `netgear_wndr3700` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNDR3700 v2 | `netgear_wndr3700-v2` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNDR3800 | `netgear_wndr3800` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNDR3800CH | `netgear_wndr3800ch` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNDRMAC v1 | `netgear_wndrmac-v1` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNDRMAC v2 | `netgear_wndrmac-v2` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNR2200 16M | `netgear_wnr2200-16m` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNR2200 8M | `netgear_wnr2200-8m` | `mips_24kc` | `mips_24kc` |
| NETGEAR WNR2200 CN/RU | `netgear_wnr2200-16m` | `mips_24kc` | `mips_24kc` |
| Ocedo Koala | `ocedo_koala` | `mips_24kc` | `mips_24kc` |
| Ocedo Raccoon | `ocedo_raccoon` | `mips_24kc` | `mips_24kc` |
| Ocedo Ursus | `ocedo_ursus` | `mips_24kc` | `mips_24kc` |
| Onion Omega | `onion_omega` | `mips_24kc` | `mips_24kc` |
| OpenMesh A40 | `openmesh_a40` | `mips_24kc` | `mips_24kc` |
| OpenMesh A60 | `openmesh_a60` | `mips_24kc` | `mips_24kc` |
| OpenMesh MR1750 v1 | `openmesh_mr1750-v1` | `mips_24kc` | `mips_24kc` |
| OpenMesh MR1750 v2 | `openmesh_mr1750-v2` | `mips_24kc` | `mips_24kc` |
| OpenMesh MR600 v1 | `openmesh_mr600-v1` | `mips_24kc` | `mips_24kc` |
| OpenMesh MR600 v2 | `openmesh_mr600-v2` | `mips_24kc` | `mips_24kc` |
| OpenMesh MR900 v1 | `openmesh_mr900-v1` | `mips_24kc` | `mips_24kc` |
| OpenMesh MR900 v2 | `openmesh_mr900-v2` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM2P v1 | `openmesh_om2p-v1` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM2P v2 | `openmesh_om2p-v2` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM2P v4 | `openmesh_om2p-v4` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM2P-HS v1 | `openmesh_om2p-hs-v1` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM2P-HS v2 | `openmesh_om2p-hs-v2` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM2P-HS v3 | `openmesh_om2p-hs-v3` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM2P-HS v4 | `openmesh_om2p-hs-v4` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM2P-LC | `openmesh_om2p-lc` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM5P | `openmesh_om5p` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM5P-AC v1 | `openmesh_om5p-ac-v1` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM5P-AC v2 | `openmesh_om5p-ac-v2` | `mips_24kc` | `mips_24kc` |
| OpenMesh OM5P-AN | `openmesh_om5p-an` | `mips_24kc` | `mips_24kc` |
| Phicomm K2T | `phicomm_k2t` | `mips_24kc` | `mips_24kc` |
| PISEN Cloud Easy Power (WMM003N) | `pisen_wmm003n` | `mips_24kc` | `mips_24kc` |
| PISEN TS-D084 | `pisen_ts-d084` | `mips_24kc` | `mips_24kc` |
| PISEN WMB001N | `pisen_wmb001n` | `mips_24kc` | `mips_24kc` |
| Plasma Cloud PA300 | `plasmacloud_pa300` | `mips_24kc` | `mips_24kc` |
| Plasma Cloud PA300E | `plasmacloud_pa300e` | `mips_24kc` | `mips_24kc` |
| PowerCloud Systems CAP324 | `pcs_cap324` | `mips_24kc` | `mips_24kc` |
| PowerCloud Systems CR3000 | `pcs_cr3000` | `mips_24kc` | `mips_24kc` |
| PowerCloud Systems CR5000 | `pcs_cr5000` | `mips_24kc` | `mips_24kc` |
| Qihoo C301 | `qihoo_c301` | `mips_24kc` | `mips_24kc` |
| Qualcomm Atheros AP143 (16M) | `qca_ap143-16m` | `mips_24kc` | `mips_24kc` |
| Qualcomm Atheros AP143 (8M) | `qca_ap143-8m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E1700AC v2 (16M) | `qxwlan_e1700ac-v2-16m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E1700AC v2 (8M) | `qxwlan_e1700ac-v2-8m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E558 v2 (16M) | `qxwlan_e558-v2-16m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E558 v2 (8M) | `qxwlan_e558-v2-8m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E600G v2 (16M) | `qxwlan_e600g-v2-16m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E600G v2 (8M) | `qxwlan_e600g-v2-8m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E600GAC v2 (16M) | `qxwlan_e600gac-v2-16m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E600GAC v2 (8M) | `qxwlan_e600gac-v2-8m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E750A v4 (16M) | `qxwlan_e750a-v4-16m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E750A v4 (8M) | `qxwlan_e750a-v4-8m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E750G v8 (16M) | `qxwlan_e750g-v8-16m` | `mips_24kc` | `mips_24kc` |
| Qxwlan E750G v8 (8M) | `qxwlan_e750g-v8-8m` | `mips_24kc` | `mips_24kc` |
| Rosinson WR818 | `rosinson_wr818` | `mips_24kc` | `mips_24kc` |
| Ruckus R500 | `ruckus_r500` | — | `mips_24kc` |
| Ruckus ZoneFlex 7025 | `ruckus_zf7025` | `mips_24kc` | `mips_24kc` |
| Ruckus ZoneFlex 7321\[-U\] | `ruckus_zf7321` | `mips_24kc` | `mips_24kc` |
| Ruckus ZoneFlex 7341\[-U\] | `ruckus_zf7341` | `mips_24kc` | `mips_24kc` |
| Ruckus ZoneFlex 7343\[-U\] | `ruckus_zf7363` | `mips_24kc` | `mips_24kc` |
| Ruckus ZoneFlex 7351\[-U\] | `ruckus_zf7351` | `mips_24kc` | `mips_24kc` |
| Ruckus ZoneFlex 7352/7372\[-E/-U\] | `ruckus_zf7372` | `mips_24kc` | `mips_24kc` |
| Ruckus ZoneFlex 7363\[-U\] | `ruckus_zf7363` | `mips_24kc` | `mips_24kc` |
| Samsung WAM250 | `samsung_wam250` | `mips_24kc` | `mips_24kc` |
| Siemens WS-AP3610 | `siemens_ws-ap3610` | `mips_24kc` | `mips_24kc` |
| Sitecom WLR-7100 | `sitecom_wlr-7100` | `mips_24kc` | `mips_24kc` |
| Sitecom WLR-8100 | `sitecom_wlr-8100` | `mips_24kc` | `mips_24kc` |
| Sitecom X8 AC1750 | `sitecom_wlr-8100` | `mips_24kc` | `mips_24kc` |
| SonicWall SonicPoint ACe (APL26-0AE) | `dell_apl26-0ae` | `mips_24kc` | `mips_24kc` |
| SonicWall SonicPoint ACi (APL27-0B1) | `dell_apl27-0b1` | — | `mips_24kc` |
| Sophos AP100 | `sophos_ap100` | `mips_24kc` | `mips_24kc` |
| Sophos AP100C | `sophos_ap100c` | `mips_24kc` | `mips_24kc` |
| Sophos AP15 | `sophos_ap15` | `mips_24kc` | `mips_24kc` |
| Sophos AP15C | `sophos_ap15c` | `mips_24kc` | `mips_24kc` |
| Sophos AP55 | `sophos_ap55` | `mips_24kc` | `mips_24kc` |
| Sophos AP55C | `sophos_ap55c` | `mips_24kc` | `mips_24kc` |
| Telco T1 | `telco_t1` | `mips_24kc` | `mips_24kc` |
| Teltonika RUT230 v1 | `teltonika_rut230-v1` | `mips_24kc` | `mips_24kc` |
| Teltonika RUT240 v1 | `teltonika_rut230-v1` | — | `mips_24kc` |
| Teltonika RUT300 | `teltonika_rut300` | `mips_24kc` | `mips_24kc` |
| Teltonika RUT955 | `teltonika_rut955` | `mips_24kc` | `mips_24kc` |
| Teltonika RUT955 H7V3C0 | `teltonika_rut955-h7v3c0` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer A6 v2 (US/TW) | `tplink_archer-c6-v2-us` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer A7 v5 | `tplink_archer-a7-v5` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer A9 v6 | `tplink_archer-a9-v6` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C2 v3 | `tplink_archer-c2-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C25 v1 | `tplink_archer-c25-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C5 v1 | `tplink_archer-c5-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C58 v1 | `tplink_archer-c58-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C59 v1 | `tplink_archer-c59-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C59 v2 | `tplink_archer-c59-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C6 v2 (EU/RU/JP) | `tplink_archer-c6-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C6 v2 (US) | `tplink_archer-c6-v2-us` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C60 v1 | `tplink_archer-c60-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C60 v2 | `tplink_archer-c60-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C60 v3 | `tplink_archer-c60-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C7 v1 | `tplink_archer-c7-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C7 v2 | `tplink_archer-c7-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C7 v4 | `tplink_archer-c7-v4` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer C7 v5 | `tplink_archer-c7-v5` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer D50 v1 | `tplink_archer-d50-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer D7 v1 | `tplink_archer-d7-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Archer D7b v1 | `tplink_archer-d7b-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE210 v1 | `tplink_cpe210-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE210 v2 | `tplink_cpe210-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE210 v3 | `tplink_cpe210-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE220 v2 | `tplink_cpe220-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE220 v3 | `tplink_cpe220-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE510 v1 | `tplink_cpe510-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE510 v2 | `tplink_cpe510-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE510 v3 | `tplink_cpe510-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE605 v1 | `tplink_cpe605-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE610 v1 | `tplink_cpe610-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE610 v2 | `tplink_cpe610-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE710 v1 | `tplink_cpe710-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link CPE710 v2 | `tplink_cpe710-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link Deco M4R v1 | `tplink_deco-m4r-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link Deco S4 v2 | `tplink_deco-s4-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP225 v1 | `tplink_eap225-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP225 v3 | `tplink_eap225-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP225 v4 | `tplink_eap225-v4` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP225-Outdoor v1 | `tplink_eap225-outdoor-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP225-Outdoor v3 | `tplink_eap225-outdoor-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP225-Wall v2 | `tplink_eap225-wall-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP245 v1 | `tplink_eap245-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP245 v3 | `tplink_eap245-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link EAP265 HD v1 | `tplink_eap245-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link RE350K v1 | `tplink_re350k-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link RE450 v3 | `tplink_re450-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link RE455 v1 | `tplink_re455-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-MR6400 v1 | `tplink_tl-mr6400-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WA1201 v2 | `tplink_tl-wa1201-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WDR3500 v1 | `tplink_tl-wdr3500-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WDR3600 v1 | `tplink_tl-wdr3600-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WDR4300 v1 | `tplink_tl-wdr4300-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WDR4300 v1 (IL) | `tplink_tl-wdr4300-v1-il` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WDR4310 v1 | `tplink_tl-wdr4310-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WDR4900 v2 | `tplink_tl-wdr4900-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WDR6500 v2 | `tplink_tl-wdr6500-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WDR7500 v3 | `tplink_tl-wdr7500-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WPA8630 v1 | `tplink_tl-wpa8630-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR1043N v5 | `tplink_tl-wr1043n-v5` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR1043N/ND v2 | `tplink_tl-wr1043nd-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR1043N/ND v3 | `tplink_tl-wr1043nd-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR1043N/ND v4 | `tplink_tl-wr1043nd-v4` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR1045ND v2 | `tplink_tl-wr1045nd-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR2543N/ND v1 | `tplink_tl-wr2543-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR810N v1 | `tplink_tl-wr810n-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR841HP v2 | `tplink_tl-wr841hp-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR841HP v3 | `tplink_tl-wr841hp-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR842N v3 | `tplink_tl-wr842n-v3` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR902AC v1 | `tplink_tl-wr902ac-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link TL-WR941HP v1 | `tplink_tl-wr941hp-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link WBS210 v1 | `tplink_wbs210-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link WBS210 v2 | `tplink_wbs210-v2` | `mips_24kc` | `mips_24kc` |
| TP-Link WBS510 v1 | `tplink_wbs510-v1` | `mips_24kc` | `mips_24kc` |
| TP-Link WBS510 v2 | `tplink_wbs510-v2` | `mips_24kc` | `mips_24kc` |
| Trendnet TEW-673GRU v1.0R | `trendnet_tew-673gru` | `mips_24kc` | `mips_24kc` |
| Trendnet TEW-823DRU v1.0R | `trendnet_tew-823dru` | `mips_24kc` | `mips_24kc` |
| Ubiquiti airCube AC | `ubnt_aircube-ac` | `mips_24kc` | `mips_24kc` |
| Ubiquiti airCube ISP | `ubnt_aircube-isp` | `mips_24kc` | `mips_24kc` |
| Ubiquiti AirGrid M5 HP XW | `ubnt_nanostation-loco-m-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti AmpliFi Router HD | `ubnt_amplifi-router-hd` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Bullet AC | `ubnt_bullet-ac` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Bullet M XW | `ubnt_bullet-m-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti EdgeSwitch 5XP | `ubnt_edgeswitch-5xp` | `mips_24kc` | `mips_24kc` |
| Ubiquiti EdgeSwitch 8XP | `ubnt_edgeswitch-8xp` | `mips_24kc` | `mips_24kc` |
| Ubiquiti LiteAP ac (LAP-120) | `ubnt_lap-120` | `mips_24kc` | `mips_24kc` |
| Ubiquiti LiteBeam AC Gen2 | `ubnt_litebeam-ac-gen2` | `mips_24kc` | `mips_24kc` |
| Ubiquiti LiteBeam M5 XW | `ubnt_litebeam-m5-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti NanoBeam AC Gen1 | `ubnt_nanobeam-ac` | `mips_24kc` | `mips_24kc` |
| Ubiquiti NanoBeam AC Gen1 (XC) | `ubnt_nanobeam-ac-xc` | `mips_24kc` | `mips_24kc` |
| Ubiquiti NanoBeam AC Gen2 | `ubnt_nanobeam-ac-gen2` | `mips_24kc` | `mips_24kc` |
| Ubiquiti NanoBeam M5 XW | `ubnt_nanostation-loco-m-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Nanostation AC | `ubnt_nanostation-ac` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Nanostation AC loco | `ubnt_nanostation-ac-loco` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Nanostation Loco M XW | `ubnt_nanostation-loco-m-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Nanostation M XW | `ubnt_nanostation-m-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti PowerBeam 5AC 500 | `ubnt_powerbeam-5ac-500` | `mips_24kc` | `mips_24kc` |
| Ubiquiti PowerBeam 5AC Gen2 | `ubnt_powerbeam-5ac-gen2` | `mips_24kc` | `mips_24kc` |
| Ubiquiti PowerBeam M2 XW | `ubnt_powerbeam-m2-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti PowerBeam M5 300 XW | `ubnt_nanostation-loco-m-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti PowerBeam M5 XW | `ubnt_powerbeam-m5-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti PowerBridge M XM | `ubnt_powerbridge-m` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Rocket 5AC Lite | `ubnt_rocket-5ac-lite` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Rocket M XM | `ubnt_rocket-m` | `mips_24kc` | `mips_24kc` |
| Ubiquiti Rocket M XW | `ubnt_bullet-m-xw` | `mips_24kc` | `mips_24kc` |
| Ubiquiti RouterStation | `ubnt_routerstation` | `mips_24kc` | `mips_24kc` |
| Ubiquiti RouterStation Pro | `ubnt_routerstation-pro` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AC Lite | `ubnt_unifiac-lite` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AC LR | `ubnt_unifiac-lr` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AC Mesh | `ubnt_unifiac-mesh` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AC Mesh Pro | `ubnt_unifiac-mesh-pro` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AC Pro | `ubnt_unifiac-pro` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AP | `ubnt_unifi-ap` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AP LR | `ubnt_unifi-ap-lr` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AP Outdoor+ | `ubnt_unifi-ap-outdoor-plus` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi AP Pro | `ubnt_unifi-ap-pro` | `mips_24kc` | `mips_24kc` |
| Ubiquiti UniFi Swiss Army Knife Ultra | `ubnt_uk-ultra` | `mips_24kc` | `mips_24kc` |
| Wallys DR531 | `wallys_dr531` | `mips_24kc` | `mips_24kc` |
| WatchGuard AP100 | `watchguard_ap100` | `mips_24kc` | `mips_24kc` |
| WatchGuard AP200 | `watchguard_ap200` | `mips_24kc` | `mips_24kc` |
| WatchGuard AP300 | `watchguard_ap300` | `mips_24kc` | `mips_24kc` |
| WatchGuard AP320 | `airtight_c-75` | `mips_24kc` | `mips_24kc` |
| Western Digital My Net N600 | `wd_mynet-n600` | `mips_24kc` | `mips_24kc` |
| Western Digital My Net N750 | `wd_mynet-n750` | `mips_24kc` | `mips_24kc` |
| Winchannel WB2000 | `winchannel_wb2000` | `mips_24kc` | `mips_24kc` |
| Xiaomi AIoT AC2350 | `xiaomi_aiot-ac2350` | `mips_24kc` | `mips_24kc` |
| Xiaomi Mi Router 4Q | `xiaomi_mi-router-4q` | `mips_24kc` | `mips_24kc` |
| YunCore A770 | `yuncore_a770` | `mips_24kc` | `mips_24kc` |
| YunCore A782 | `yuncore_a782` | `mips_24kc` | `mips_24kc` |
| YunCore A930 | `yuncore_a930` | `mips_24kc` | `mips_24kc` |
| YunCore CPE830(D) | `yuncore_cpe830` | — | `mips_24kc` |
| YunCore XD3200 | `yuncore_xd3200` | `mips_24kc` | `mips_24kc` |
| YunCore XD4200 | `yuncore_xd4200` | `mips_24kc` | `mips_24kc` |
| ZBT WD323 | `zbtlink_zbt-wd323` | `mips_24kc` | `mips_24kc` |
| Zyxel NBG6616 | `zyxel_nbg6616` | `mips_24kc` | `mips_24kc` |
| Zyxel NWA1100 NH | `zyxel_nwa1100-nh` | `mips_24kc` | `mips_24kc` |
| Zyxel NWA1121 NI | `zyxel_nwa1121-ni` | `mips_24kc` | `mips_24kc` |
| Zyxel NWA1123 AC | `zyxel_nwa1123-ac` | `mips_24kc` | `mips_24kc` |
| Zyxel NWA1123 NI | `zyxel_nwa1123-ni` | `mips_24kc` | `mips_24kc` |

## bcm27xx/bcm2711

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| Raspberry Pi 4B/400/CM4 (64bit) | `rpi-4` | `aarch64_cortex-a72` | `aarch64_cortex-a72` |

## bcm27xx/bcm2712

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| Raspberry Pi 5/500/CM5 | `rpi-5` | `aarch64_cortex-a76` | `aarch64_cortex-a76` |

## ipq40xx/generic

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| 8devices Habanero DVK | `8dev_habanero-dvk` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| 8devices Jalapeno | `8dev_jalapeno` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ALFA Network AP120C-AC | `alfa-network_ap120c-ac` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Aruba AP-303 | `aruba_ap-303` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Aruba AP-303H | `aruba_ap-303h` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Aruba AP-365 | `aruba_ap-365` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ASUS Lyra (MAP-AC2200) | `asus_map-ac2200` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ASUS Lyra Mini (MAP-AC1300) | `asus_map-ac1300` | — | `arm_cortex-a7_neon-vfpv4` |
| ASUS RT-AC2200 | `asus_rt-ac42u` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ASUS RT-AC42U | `asus_rt-ac42u` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ASUS RT-AC58U | `asus_rt-ac58u` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ASUS RT-ACRH13 | `asus_rt-ac58u` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ASUS RT-ACRH17 | `asus_rt-ac42u` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| AVM FRITZ!Box 4040 | `avm_fritzbox-4040` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| AVM FRITZ!Box 7520 | `avm_fritzbox-7530` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| AVM FRITZ!Box 7530 | `avm_fritzbox-7530` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| AVM FRITZ!Repeater 1200 | `avm_fritzrepeater-1200` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| AVM FRITZ!Repeater 3000 | `avm_fritzrepeater-3000` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Buffalo WTR-M2133HP | `buffalo_wtr-m2133hp` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Cell C RTL30VW | `cellc_rtl30vw` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Cisco Meraki GX20 | `meraki_gx20` | — | `arm_cortex-a7_neon-vfpv4` |
| Cisco Meraki MR30H | `meraki_mr30h` | — | `arm_cortex-a7_neon-vfpv4` |
| Cisco Meraki MR33 | `meraki_mr33` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Cisco Meraki MR74 | `meraki_mr74` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Cisco Meraki Z3 | `meraki_z3` | — | `arm_cortex-a7_neon-vfpv4` |
| D-Link DAP-2610 | `dlink_dap-2610` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Edgecore ECW5211 | `edgecore_ecw5211` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| EnGenius EAP1300 | `engenius_eap1300` | `arm_cortex-a7_neon-vfpv4` | — |
| EnGenius EAP1300EXT | `engenius_eap1300` | `arm_cortex-a7_neon-vfpv4` | — |
| Extreme Networks WS-AP3915i | `extreme-networks_ws-ap3915i` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Extreme Networks WS-AP391x | `extreme-networks_ws-ap391x` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| EZVIZ CS-W3-WD1200G EUP | `ezviz_cs-w3-wd1200g-eup` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| GL.iNet GL-A1300 | `glinet_gl-a1300` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| GL.iNet GL-AP1300 | `glinet_gl-ap1300` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| GL.iNet GL-B1300 | `glinet_gl-b1300` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| GL.iNet GL-B2200 | `glinet_gl-b2200` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| GL.iNet GL-S1300 | `glinet_gl-s1300` | — | `arm_cortex-a7_neon-vfpv4` |
| Linksys EA6350 v3 | `linksys_ea6350v3` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Linksys EA8300 | `linksys_ea8300` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Linksys MR6350 | `linksys_mr6350` | — | `arm_cortex-a7_neon-vfpv4` |
| Linksys MR8300 | `linksys_mr8300` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Linksys VLP01 | `linksys_whw01` | — | `arm_cortex-a7_neon-vfpv4` |
| Linksys WHW01 | `linksys_whw01` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Linksys WHW03 | `linksys_whw03` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Linksys WHW03 V2 | `linksys_whw03v2` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Luma Home WRTQ-329ACN | `luma_wrtq-329acn` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| MobiPromo CM520-79F | `mobipromo_cm520-79f` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR EX6100 v2 | `netgear_ex6100v2` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR EX6150 v2 | `netgear_ex6150v2` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR LBR20 | `netgear_lbr20` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR RBR20 | `netgear_rbr20` | — | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR RBR40 v1 | `netgear_rbr40` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR RBR50 v1 | `netgear_rbr50` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR RBS20 | `netgear_rbs20` | — | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR RBS40 v1 | `netgear_rbs40` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR RBS50 v1 | `netgear_rbs50` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR SRR60 | `netgear_srr60` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| NETGEAR SRS60 | `netgear_srs60` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Netgear WAC510 | `netgear_wac510` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| OpenMesh A42 | `openmesh_a42` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| OpenMesh A62 | `openmesh_a62` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| P&amp;W R619AC 128M NAND | `p2w_r619ac-128m` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| P&amp;W R619AC 64M NAND | `p2w_r619ac-64m` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Pakedge WR-1 | `pakedge_wr-1` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Plasma Cloud PA1200 | `plasmacloud_pa1200` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Plasma Cloud PA2200 | `plasmacloud_pa2200` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Qxwlan E2600AC C1 | `qxwlan_e2600ac-c1` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Qxwlan E2600AC C2 | `qxwlan_e2600ac-c2` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| SKSpruce WIA3300-20 | `skspruce_wia3300-20` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Sony NCP-HG100/Cellular | `sony_ncp-hg100-cellular` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Teltonika RUTX50 | `teltonika_rutx50` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Wallys DR40X9 | `wallys_dr40x9` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| YYeTs LE1 | `yyets_le1` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ZTE MF18A | `zte_mf18a` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ZTE MF282Plus | `zte_mf282plus` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ZTE MF286D | `zte_mf286d` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ZTE MF287 | `zte_mf287` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ZTE MF287Plus | `zte_mf287plus` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ZTE MF287Pro | `zte_mf287pro` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| ZTE MF289F | `zte_mf289f` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |
| Zyxel NBG6617 | `zyxel_nbg6617` | `arm_cortex-a7_neon-vfpv4` | `arm_cortex-a7_neon-vfpv4` |

## mediatek/filogic

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| 7Links WLR-1300 | `wavlink_wl-wn573hx3` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| ABT ASR3000 | `abt_asr3000` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Acelink EW-7886CAX | `acelink_ew-7886cax` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Acer Connect Vero W6m | `acer_vero-w6m` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Acer Predator Connect W6 | `acer_predator-w6` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Acer Predator Connect W6d | `acer_predator-w6d` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Acer Predator Connect W6x (OpenWrt U-Boot Layout) | `acer_predator-w6x-ubootmod` | — | `aarch64_cortex-a53` |
| Acer Predator Connect W6x (Stock Layout) | `acer_predator-w6x-stock` | — | `aarch64_cortex-a53` |
| Adtran SDG-8612 | `smartrg_sdg-8612` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Adtran SDG-8614 | `smartrg_sdg-8614` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Adtran SDG-8622 | `smartrg_sdg-8622` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Adtran SDG-8632 | `smartrg_sdg-8632` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Adtran SDG-8733 | `smartrg_sdg-8733` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Adtran SDG-8733A | `smartrg_sdg-8733a` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Adtran SDG-8734 | `smartrg_sdg-8734` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Airpi AP3000M | `airpi_ap3000m` | — | `aarch64_cortex-a53` |
| Arcadyan Mozart | `arcadyan_mozart` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| AsiaRF AP7986 003 | `asiarf_ap7986-003` | — | `aarch64_cortex-a53` |
| ASUS RT-AX1800HP V2 | `asus_rt-ax57m` | — | `aarch64_cortex-a53` |
| ASUS RT-AX1800S V2 | `asus_rt-ax57m` | — | `aarch64_cortex-a53` |
| ASUS RT-AX3000S | `asus_rt-ax57m` | — | `aarch64_cortex-a53` |
| ASUS RT-AX52 | `asus_rt-ax52` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| ASUS RT-AX54HP V2 | `asus_rt-ax57m` | — | `aarch64_cortex-a53` |
| ASUS RT-AX57M | `asus_rt-ax57m` | — | `aarch64_cortex-a53` |
| ASUS RT-AX59U | `asus_rt-ax59u` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| ASUS TUF-AX4200 | `asus_tuf-ax4200` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| ASUS TUF-AX4200Q | `asus_tuf-ax4200q` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| ASUS TUF-AX6000 | `asus_tuf-ax6000` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| ASUS ZenWiFi BT8 | `asus_zenwifi-bt8` | — | `aarch64_cortex-a53` |
| ASUS ZenWiFi BT8 U-Boot mod | `asus_zenwifi-bt8-ubootmod` | — | `aarch64_cortex-a53` |
| Bananapi BPi-R3 | `bananapi_bpi-r3` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Bananapi BPi-R3 Mini | `bananapi_bpi-r3-mini` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Bananapi BPi-R4 | `bananapi_bpi-r4` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Bananapi BPi-R4 2.5GE | `bananapi_bpi-r4-poe` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Bananapi BPi-R4 Lite | `bananapi_bpi-r4-lite` | — | `aarch64_cortex-a53` |
| Bazis AX3000WM | `bazis_ax3000wm` | — | `aarch64_cortex-a53` |
| Buffalo WSR-6000AX8 | `buffalo_wsr-6000ax8` | — | `aarch64_cortex-a53` |
| Buffalo WSR-6000AX8P | `buffalo_wsr-6000ax8` | — | `aarch64_cortex-a53` |
| Cetron CT3003 | `cetron_ct3003` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| CMCC A10 (OpenWrt U-Boot layout) | `cmcc_a10-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| CMCC A10 (stock layout) | `cmcc_a10-stock` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| CMCC RAX3000M | `cmcc_rax3000m` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| CMCC RAX3000Me | `cmcc_rax3000m` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| COMFAST CF-E393AX | `comfast_cf-e393ax` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| COMFAST CF-E395AX | `comfast_cf-e393ax` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| COMFAST CF-WR632AX | `comfast_cf-wr632ax` | — | `aarch64_cortex-a53` |
| COMFAST CF-WR632AX (OpenWrt U-Boot layout) | `comfast_cf-wr632ax-ubootmod` | — | `aarch64_cortex-a53` |
| Confiabits MT7981 | `confiabits_mt7981` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| CreatLentem CLT-R30B1 | `creatlentem_clt-r30b1` | — | `aarch64_cortex-a53` |
| CreatLentem CLT-R30B1 112M | `creatlentem_clt-r30b1-112m` | — | `aarch64_cortex-a53` |
| Cudy AP3000 Outdoor v1 | `cudy_ap3000outdoor-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy AP3000 v1 | `cudy_ap3000-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy AP3000 Wall v1 | `cudy_ap3000wall-v1` | — | `aarch64_cortex-a53` |
| Cudy M3000 v1 | `cudy_m3000-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy RE3000 v1 | `cudy_re3000-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy TR3000 256mb v1 | `cudy_tr3000-256mb-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy TR3000 v1 | `cudy_tr3000-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy TR3000 v1 (OpenWrt U-Boot layout) | `cudy_tr3000-v1-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy WBR3000UAX v1 | `cudy_wbr3000uax-v1` | — | `aarch64_cortex-a53` |
| Cudy WBR3000UAX v1 (OpenWrt U-Boot layout) | `cudy_wbr3000uax-v1-ubootmod` | — | `aarch64_cortex-a53` |
| Cudy WR3000 v1 | `cudy_wr3000-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy WR3000E v1 | `cudy_wr3000e-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy WR3000H v1 | `cudy_wr3000h-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy WR3000P v1 | `cudy_wr3000p-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Cudy WR3000S v1 | `cudy_wr3000s-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| D-Link AQUILA PRO AI M30 A1 | `dlink_aquila-pro-ai-m30-a1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| D-Link AQUILA PRO AI M60 A1 | `dlink_aquila-pro-ai-m60-a1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Dragonglass DGX21 | `creatlentem_clt-r30b1` | — | `aarch64_cortex-a53` |
| Dragonglass DGX21 112M | `creatlentem_clt-r30b1-112m` | — | `aarch64_cortex-a53` |
| E-Life ETR631-T | `konka_komi-a31` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| E-Life ETR635-U | `konka_komi-a31` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Edgecore EAP111 | `edgecore_eap111` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| EDUP RT2980 | `creatlentem_clt-r30b1` | — | `aarch64_cortex-a53` |
| EDUP RT2980 112M | `creatlentem_clt-r30b1-112m` | — | `aarch64_cortex-a53` |
| ELECOM WRC-X3000GS3 | `elecom_wrc-x3000gs3` | — | `aarch64_cortex-a53` |
| GatoNetworks gdsp | `gatonetworks_gdsp` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| GL.iNet GL-MT2500 Airoha PHY | `glinet_gl-mt2500-airoha` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| GL.iNet GL-MT2500 MaxLinear PHY | `glinet_gl-mt2500` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| GL.iNet GL-MT3000 | `glinet_gl-mt3000` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| GL.iNet GL-MT6000 | `glinet_gl-mt6000` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| GL.iNet GL-X3000 | `glinet_gl-x3000` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| GL.iNet GL-XE3000 | `glinet_gl-xe3000` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| GLC W7 | `netis_nx30v2` | — | `aarch64_cortex-a53` |
| GWBN GW3001 | `netis_nx30v2` | — | `aarch64_cortex-a53` |
| H3C Magic NX30 Pro | `h3c_magic-nx30-pro` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Huasifei WH3000 | `huasifei_wh3000` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Huasifei WH3000 Pro | `huasifei_wh3000-pro` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Imou HX21 | `imou_hx21` | — | `aarch64_cortex-a53` |
| ipTIME AX3000M | `iptime_ax3000m` | — | `aarch64_cortex-a53` |
| ipTIME AX3000Q | `iptime_ax3000q` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| ipTIME AX3000SE | `iptime_ax3000se` | — | `aarch64_cortex-a53` |
| ipTIME AX3000SM | `iptime_ax3000sm` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| ipTIME AX7800M-6E | `iptime_ax7800m-6e` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| JCG Q30 PRO | `jcg_q30-pro` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| JDCloud RE-CP-03 | `jdcloud_re-cp-03` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Kebidumei AX3000-U22 | `kebidumei_ax3000-u22` | — | `aarch64_cortex-a53` |
| Keenetic KN-1812 | `keenetic_kn-1812` | — | `aarch64_cortex-a53` |
| Keenetic KN-3711 | `keenetic_kn-3711` | — | `aarch64_cortex-a53` |
| Keenetic KN-3811 | `keenetic_kn-3811` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Keenetic KN-3911 | `keenetic_kn-3911` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Konka KOMI A31 | `konka_komi-a31` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Livinet Li228 | `creatlentem_clt-r30b1` | — | `aarch64_cortex-a53` |
| Livinet Li228 112M | `creatlentem_clt-r30b1-112m` | — | `aarch64_cortex-a53` |
| MediaTek MT7981 rfb | `mediatek_mt7981-rfb` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| MediaTek MT7986 rfba AP (NAND) | `mediatek_mt7986a-rfb-nand` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| MediaTek MT7987A rfb | `mediatek_mt7987a-rfb` | — | `aarch64_cortex-a53` |
| MediaTek MT7988A rfb | `mediatek_mt7988a-rfb` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| MediaTek MTK7986 rfbb AP | `mediatek_mt7986b-rfb` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| MERCUSYS MR80X v3 | `mercusys_mr80x-v3` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| MERCUSYS MR85X | `mercusys_mr85x` | — | `aarch64_cortex-a53` |
| MERCUSYS MR90X v1 | `mercusys_mr90x-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| MERCUSYS MR90X v1 (UBI) | `mercusys_mr90x-v1-ubi` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Netcore N30PRO | `netis_nx30v2` | — | `aarch64_cortex-a53` |
| Netcore N60 | `netcore_n60` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Netcore N60 Pro | `netcore_n60-pro` | — | `aarch64_cortex-a53` |
| Netcore POWER30AX | `netis_nx30v2` | — | `aarch64_cortex-a53` |
| Netcraze NC-1812 | `netcraze_nc-1812` | — | `aarch64_cortex-a53` |
| NETGEAR EAX11 v3 | `netgear_eax17` | — | `aarch64_cortex-a53` |
| NETGEAR EAX12 v2 | `netgear_eax17` | — | `aarch64_cortex-a53` |
| NETGEAR EAX14 v3 | `netgear_eax17` | — | `aarch64_cortex-a53` |
| NETGEAR EAX15 v3 | `netgear_eax17` | — | `aarch64_cortex-a53` |
| NETGEAR EAX16 | `netgear_eax17` | — | `aarch64_cortex-a53` |
| NETGEAR EAX17 | `netgear_eax17` | — | `aarch64_cortex-a53` |
| NETGEAR EAX19 | `netgear_eax17` | — | `aarch64_cortex-a53` |
| NETGEAR WAX220 | `netgear_wax220` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Netis NX30V2 | `netis_nx30v2` | — | `aarch64_cortex-a53` |
| netis NX31 | `netis_nx31` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| netis NX32U | `netis_nx32u` | — | `aarch64_cortex-a53` |
| Nokia EA0326GMP | `nokia_ea0326gmp` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| NRadio C8-668GL | `nradio_c8-668gl` | — | `aarch64_cortex-a53` |
| OpenEmbed SOM7981 | `openembed_som7981` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| OpenFi 6C | `openfi_6c` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| OpenWrt One | `openwrt_one` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Qihoo 360T7 | `qihoo_360t7` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Routerich AX3000 | `routerich_ax3000` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Routerich AX3000 (OpenWrt U-Boot layout) | `routerich_ax3000-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Routerich AX3000 v1 | `routerich_ax3000-v1` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Routerich BE7200 | `routerich_be7200` | — | `aarch64_cortex-a53` |
| Ruijie RG-X60 Pro | `ruijie_rg-x60-pro` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| SNR SNR-CPE-AX2 | `snr_snr-cpe-ax2` | — | `aarch64_cortex-a53` |
| SuperElectron ZN-M5 (OpenWrt U-Boot layout) | `cmcc_a10-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| SuperElectron ZN-M5 (stock layout) | `cmcc_a10-stock` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| SuperElectron ZN-M8 (OpenWrt U-Boot layout) | `cmcc_a10-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| SuperElectron ZN-M8 (stock layout) | `cmcc_a10-stock` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Teltonika RUTC50 | `teltonika_rutc50` | — | `aarch64_cortex-a53` |
| Tenbay WR3000K | `tenbay_wr3000k` | — | `aarch64_cortex-a53` |
| TOTOLINK X6000R | `totolink_x6000r` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| TP-Link Archer AX80 v1 | `tplink_archer-ax80-v1` | — | `aarch64_cortex-a53` |
| TP-Link Archer AX80 v1 (EU) | `tplink_archer-ax80-v1-eu` | — | `aarch64_cortex-a53` |
| TP-Link Archer AX80V1 | `tplink_archer-ax80-v1` | `aarch64_cortex-a53` | — |
| TP-Link BE450 | `tplink_be450` | — | `aarch64_cortex-a53` |
| TP-Link EAP683-LR | `tplink_eap683-lr` | — | `aarch64_cortex-a53` |
| TP-Link EAP683-UR | `tplink_eap683-lr` | — | `aarch64_cortex-a53` |
| TP-Link FR365 v1 | `tplink_fr365-v1` | — | `aarch64_cortex-a53` |
| TP-Link RE6000XD | `tplink_re6000xd` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| TP-Link TL-XDR4288 | `tplink_tl-xdr4288` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| TP-Link TL-XDR6086 | `tplink_tl-xdr6086` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| TP-Link TL-XDR6088 | `tplink_tl-xdr6088` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| TP-Link TL-XTR8488 | `tplink_tl-xtr8488` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Ubiquiti UniFi U6+ | `ubnt_unifi-6-plus` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| UeeVii UAP200 | `widelantech_wap430x` | — | `aarch64_cortex-a53` |
| Unielec U7981-01 (EMMC) | `unielec_u7981-01-emmc` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Unielec U7981-01 (NAND) | `unielec_u7981-01-nand` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| WAVLINK WL-WN536AX6 Rev a | `wavlink_wl-wn536ax6-a` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| WAVLINK WL-WN551X3 | `wavlink_wl-wn551x3` | — | `aarch64_cortex-a53` |
| WAVLINK WL-WN573HX3 | `wavlink_wl-wn573hx3` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| WAVLINK WL-WN586X3 | `wavlink_wl-wn586x3` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| WAVLINK WL-WN586X3B | `wavlink_wl-wn586x3b` | — | `aarch64_cortex-a53` |
| Widelantech WAP430X | `widelantech_wap430x` | — | `aarch64_cortex-a53` |
| Xiaomi Mi Router AX3000T | `xiaomi_mi-router-ax3000t` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Xiaomi Mi Router AX3000T (OpenWrt U-Boot layout) | `xiaomi_mi-router-ax3000t-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Xiaomi Mi Router WR30U (OpenWrt U-Boot layout) | `xiaomi_mi-router-wr30u-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Xiaomi Mi Router WR30U (stock layout) | `xiaomi_mi-router-wr30u-stock` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Xiaomi Redmi Router AX6000 (OpenWrt U-Boot layout) | `xiaomi_redmi-router-ax6000-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Xiaomi Redmi Router AX6000 (stock layout) | `xiaomi_redmi-router-ax6000-stock` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| YunCore AX835 | `yuncore_ax835` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zbtlink ZBT-Z8102AX | `zbtlink_zbt-z8102ax` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zbtlink ZBT-Z8102AX-V2 | `zbtlink_zbt-z8102ax-v2` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zbtlink ZBT-Z8103AX | `zbtlink_zbt-z8103ax` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zbtlink ZBT-Z8103AX-C | `zbtlink_zbt-z8103ax-c` | — | `aarch64_cortex-a53` |
| Zyxel EX5601-T0 (OpenWrt U-Boot layout) | `zyxel_ex5601-t0-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zyxel EX5601-T0 (stock layout) | `zyxel_ex5601-t0-stock` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zyxel EX5601-T1 | `zyxel_ex5601-t0-stock` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zyxel EX5601-T1 | `zyxel_ex5601-t0-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zyxel EX5700 (Telenor) | `zyxel_ex5700-telenor` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zyxel NWA50AX Pro | `zyxel_nwa50ax-pro` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zyxel NWA90AX Pro | `zyxel_nwa50ax-pro` | — | `aarch64_cortex-a53` |
| Zyxel T-56 | `zyxel_ex5601-t0-stock` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |
| Zyxel T-56 | `zyxel_ex5601-t0-ubootmod` | `aarch64_cortex-a53` | `aarch64_cortex-a53` |

## ramips/mt7621

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| ADSLR G7 | `adslr_g7` | `mipsel_24kc` | `mipsel_24kc` |
| AFOUNDRY EW1200 | `afoundry_ew1200` | `mipsel_24kc` | `mipsel_24kc` |
| ALFA Network AX1800RM | `alfa-network_ax1800rm` | `mipsel_24kc` | `mipsel_24kc` |
| ALFA Network Quad-E4G | `alfa-network_quad-e4g` | `mipsel_24kc` | `mipsel_24kc` |
| Amped Wireless ALLY-00X19K | `ampedwireless_ally-00x19k` | `mipsel_24kc` | `mipsel_24kc` |
| Amped Wireless ALLY-R1900K | `ampedwireless_ally-r1900k` | `mipsel_24kc` | `mipsel_24kc` |
| Arcadyan WE410443 | `arcadyan_we410443` | `mipsel_24kc` | `mipsel_24kc` |
| Arcadyan WE420223-99 | `arcadyan_we420223-99` | `mipsel_24kc` | `mipsel_24kc` |
| AsiaRF AP7621-001 | `asiarf_ap7621-001` | `mipsel_24kc` | `mipsel_24kc` |
| AsiaRF AP7621-004 v3 | `asiarf_ap7621-004-v3` | — | `mipsel_24kc` |
| AsiaRF AP7621-NV1 | `asiarf_ap7621-nv1` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS 4G-AX56 | `asus_4g-ax56` | — | `mipsel_24kc` |
| ASUS RP-AC56 | `asus_rp-ac56` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RP-AC87 | `asus_rp-ac87` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AC1200GU | `asus_rt-ac57u-v1` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AC57U v1 | `asus_rt-ac57u-v1` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AC65P | `asus_rt-ac65p` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AC85P | `asus_rt-ac85p` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AX1800HP | `asus_rt-ax54` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AX1800S | `asus_rt-ax54` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AX1800U | `asus_rt-ax53u` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AX53U | `asus_rt-ax53u` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AX54 | `asus_rt-ax54` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-AX54HP | `asus_rt-ax54` | `mipsel_24kc` | `mipsel_24kc` |
| ASUS RT-N56U B1 | `asus_rt-n56u-b1` | `mipsel_24kc` | `mipsel_24kc` |
| Beeline SmartBox Flash | `beeline_smartbox-flash` | `mipsel_24kc` | `mipsel_24kc` |
| Beeline SmartBox GIGA | `beeline_smartbox-giga` | `mipsel_24kc` | `mipsel_24kc` |
| Beeline SmartBox PRO | `beeline_smartbox-pro` | `mipsel_24kc` | `mipsel_24kc` |
| Beeline SmartBox TURBO | `beeline_smartbox-turbo` | `mipsel_24kc` | `mipsel_24kc` |
| Beeline SmartBox TURBO+ | `beeline_smartbox-turbo-plus` | `mipsel_24kc` | `mipsel_24kc` |
| Belkin RT1800 | `belkin_rt1800` | `mipsel_24kc` | `mipsel_24kc` |
| BOLT Arion | `bolt_arion` | `mipsel_24kc` | `mipsel_24kc` |
| Buffalo WSR-1166DHP | `buffalo_wsr-1166dhp` | `mipsel_24kc` | `mipsel_24kc` |
| Buffalo WSR-2533DHP | `buffalo_wsr-2533dhpl` | `mipsel_24kc` | `mipsel_24kc` |
| Buffalo WSR-2533DHPL | `buffalo_wsr-2533dhpl` | `mipsel_24kc` | `mipsel_24kc` |
| Buffalo WSR-2533DHPL2 | `buffalo_wsr-2533dhpl2` | `mipsel_24kc` | `mipsel_24kc` |
| Buffalo WSR-2533DHPLS | `buffalo_wsr-2533dhpls` | `mipsel_24kc` | `mipsel_24kc` |
| Buffalo WSR-600DHP | `buffalo_wsr-600dhp` | `mipsel_24kc` | `mipsel_24kc` |
| COMFAST CF-E390AX | `comfast_cf-e390ax` | `mipsel_24kc` | `mipsel_24kc` |
| COMFAST CF-EW72 V2 | `comfast_cf-ew72-v2` | `mipsel_24kc` | `mipsel_24kc` |
| Confiabits MT7621 v1 | `confiabits_mt7621-v1` | `mipsel_24kc` | `mipsel_24kc` |
| CreativeBox v1 | `xzwifi_creativebox-v1` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy AP1300 Outdoor v1 | `cudy_ap1300-outdoor-v1` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy C200P | `cudy_c200p` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy M1300 v2 | `cudy_m1300-v2` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy M1800 | `cudy_m1800` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy R700 | `cudy_r700` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy WR1300 v1 | `cudy_wr1300-v1` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy WR1300 v2 | `cudy_wr1300-v2` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy WR1300 v3 | `cudy_wr1300-v3` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy WR2100 | `cudy_wr2100` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy X6 v1 | `cudy_x6-v1` | `mipsel_24kc` | `mipsel_24kc` |
| Cudy X6 v2 | `cudy_x6-v2` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link COVR-X1860 A1 | `dlink_covr-x1860-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DAP-1620 B1 | `dlink_dap-1620-b1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DAP-X1860 A1 | `dlink_dap-x1860-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-1360 A1 | `dlink_dir-1360-a1` | — | `mipsel_24kc` |
| D-Link DIR-1935 A1 | `dlink_dir-1935-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-1960 A1 | `dlink_dir-1960-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-2055 A1 | `dlink_dir-2055-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-2150 A1 | `dlink_dir-2150-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-2150 R1 | `dlink_dir-2150-r1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-2640 A1 | `dlink_dir-2640-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-2660 A1 | `dlink_dir-2660-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-2660 A2 | `dlink_dir-2660-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-3040 A1 | `dlink_dir-3040-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-3060 A1 | `dlink_dir-3060-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-853 A1 | `dlink_dir-853-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-853 A3 | `dlink_dir-853-a3` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-853 R1 | `dlink_dir-853-r1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-860L B1 | `dlink_dir-860l-b1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-867 A1 | `dlink_dir-867-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-878 A1 | `dlink_dir-878-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-878 R1 | `dlink_dir-878-r1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-882 A1 | `dlink_dir-882-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-882 R1 | `dlink_dir-882-r1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Link DIR-X1550 A1 | `dlink_dir-x1860-b1` | — | `mipsel_24kc` |
| D-Link DIR-X1860 B1 | `dlink_dir-x1860-b1` | — | `mipsel_24kc` |
| D-Link DRA-1360 A1 | `dlink_dra-1360-a1` | `mipsel_24kc` | `mipsel_24kc` |
| D-Team Newifi D2 | `d-team_newifi-d2` | `mipsel_24kc` | `mipsel_24kc` |
| DNA Valokuitu Plus EX400 | `dna_valokuitu-plus-ex400` | `mipsel_24kc` | `mipsel_24kc` |
| Dual-Q H721 | `dual-q_h721` | `mipsel_24kc` | `mipsel_24kc` |
| Edimax Gemini AC2600 RG21S | `edimax_rg21s` | `mipsel_24kc` | `mipsel_24kc` |
| Edimax Gemini RA21S | `edimax_ra21s` | `mipsel_24kc` | `mipsel_24kc` |
| Edimax Gemini RE23S | `edimax_re23s` | `mipsel_24kc` | `mipsel_24kc` |
| Edimax RA21S | `edimax_ra21s` | `mipsel_24kc` | `mipsel_24kc` |
| Edimax RE23S | `edimax_re23s` | `mipsel_24kc` | `mipsel_24kc` |
| EDUP EP-RT2960S | `edup_ep-rt2960s` | — | `mipsel_24kc` |
| ELECOM WMC-M1267GST2 | `elecom_wmc-m1267gst2` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WMC-S1267GS2 | `elecom_wmc-s1267gs2` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WMC-X1800GST | `elecom_wmc-x1800gst` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-1167GHBK2-S | `elecom_wrc-1167ghbk2-s` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-1167GS2-B | `elecom_wrc-1167gs2-b` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-1167GST2 | `elecom_wrc-1167gst2` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-1750GS | `elecom_wrc-1750gs` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-1750GST2 | `elecom_wrc-1750gst2` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-1750GSV | `elecom_wrc-1750gsv` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-1900GST | `elecom_wrc-1900gst` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-2533GHBK-I | `elecom_wrc-2533ghbk-i` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-2533GHBK2-T | `elecom_wrc-2533ghbk2-t` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-2533GS2 | `elecom_wrc-2533gs2` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-2533GST | `elecom_wrc-2533gst` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-2533GST2 | `elecom_wrc-2533gst2` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WRC-X1800GS | `elecom_wrc-x1800gs` | `mipsel_24kc` | `mipsel_24kc` |
| ELECOM WSC-X1800GS | `elecom_wsc-x1800gs` | `mipsel_24kc` | `mipsel_24kc` |
| Etisalat S3 | `etisalat_s3` | `mipsel_24kc` | `mipsel_24kc` |
| Firefly FireWRT | `firefly_firewrt` | `mipsel_24kc` | `mipsel_24kc` |
| GeHua GHL-R-001 | `gehua_ghl-r-001` | `mipsel_24kc` | `mipsel_24kc` |
| Gemeita AC2100 | `winstars_ws-wn583a6` | `mipsel_24kc` | `mipsel_24kc` |
| Gemtek WVRTM-127ACN | `gemtek_wvrtm-127acn` | `mipsel_24kc` | `mipsel_24kc` |
| Gemtek WVRTM-130ACN | `gemtek_wvrtm-130acn` | `mipsel_24kc` | `mipsel_24kc` |
| Genexis Pulse EX400 | `genexis_pulse-ex400` | `mipsel_24kc` | `mipsel_24kc` |
| GL.iNet GL-MT1300 | `glinet_gl-mt1300` | `mipsel_24kc` | `mipsel_24kc` |
| GnuBee GB-PC1 | `gnubee_gb-pc1` | `mipsel_24kc` | `mipsel_24kc` |
| GnuBee GB-PC2 | `gnubee_gb-pc2` | `mipsel_24kc` | `mipsel_24kc` |
| H3C TX1800 Plus | `h3c_tx1800-plus` | `mipsel_24kc` | `mipsel_24kc` |
| H3C TX1801 Plus | `h3c_tx1801-plus` | `mipsel_24kc` | `mipsel_24kc` |
| H3C TX1806 | `h3c_tx1806` | `mipsel_24kc` | `mipsel_24kc` |
| Haier HAR-20S2U1 | `haier_har-20s2u1` | `mipsel_24kc` | `mipsel_24kc` |
| Hanyang CJ-Hello HYC-G920 | `hanyang_hyc-g920` | `mipsel_24kc` | `mipsel_24kc` |
| HiLink HLK-7621A evaluation board | `hilink_hlk-7621a-evb` | `mipsel_24kc` | `mipsel_24kc` |
| HiWiFi HC5962 | `hiwifi_hc5962` | `mipsel_24kc` | `mipsel_24kc` |
| Huasifei WS1208V2 | `huasifei_ws1208v2` | `mipsel_24kc` | `mipsel_24kc` |
| HUMAX E10 | `humax_e10` | `mipsel_24kc` | `mipsel_24kc` |
| HUMAX QUANTUM E10 | `humax_e10` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WN-AX1167GR | `iodata_wn-ax1167gr` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WN-AX1167GR2 | `iodata_wn-ax1167gr2` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WN-AX2033GR | `iodata_wn-ax2033gr` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WN-DEAX1800GR | `iodata_wn-deax1800gr` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WN-DX1167R | `iodata_wn-dx1167r` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WN-DX1200GR | `iodata_wn-dx1200gr` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WN-DX2033GR | `iodata_wn-dx2033gr` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WN-GX300GR | `iodata_wn-gx300gr` | `mipsel_24kc` | `mipsel_24kc` |
| I-O DATA WNPR2600G | `iodata_wnpr2600g` | `mipsel_24kc` | `mipsel_24kc` |
| Inteno Pulse EX400 | `genexis_pulse-ex400` | `mipsel_24kc` | `mipsel_24kc` |
| ipTIME A3002MESH | `iptime_a3002mesh` | `mipsel_24kc` | `mipsel_24kc` |
| ipTIME A3004NS-dual | `iptime_a3004ns-dual` | `mipsel_24kc` | `mipsel_24kc` |
| ipTIME A3004T | `iptime_a3004t` | `mipsel_24kc` | `mipsel_24kc` |
| ipTIME A6004NS-M | `iptime_a6004ns-m` | `mipsel_24kc` | `mipsel_24kc` |
| ipTIME A6ns-M | `iptime_a6ns-m` | `mipsel_24kc` | `mipsel_24kc` |
| ipTIME A8004T | `iptime_a8004t` | `mipsel_24kc` | `mipsel_24kc` |
| ipTIME AX2002MESH | `iptime_ax2002m` | — | `mipsel_24kc` |
| ipTIME AX2004M | `iptime_ax2004m` | `mipsel_24kc` | `mipsel_24kc` |
| ipTIME T5004 | `iptime_t5004` | `mipsel_24kc` | `mipsel_24kc` |
| JCG JHR-AC876M | `jcg_jhr-ac876m` | `mipsel_24kc` | `mipsel_24kc` |
| JCG Q20 | `jcg_q20` | `mipsel_24kc` | `mipsel_24kc` |
| JCG Y2 | `jcg_y2` | `mipsel_24kc` | `mipsel_24kc` |
| JD-Cloud RE-CP-02 | `jdcloud_re-cp-02` | `mipsel_24kc` | `mipsel_24kc` |
| JDCloud RE-SP-01B | `jdcloud_re-sp-01b` | — | `mipsel_24kc` |
| Keenetic KN-1910 | `keenetic_kn-1910` | — | `mipsel_24kc` |
| Keenetic KN-3010 | `keenetic_kn-3010` | `mipsel_24kc` | `mipsel_24kc` |
| Keenetic KN-3510 | `keenetic_kn-3510` | `mipsel_24kc` | `mipsel_24kc` |
| KPN Experia WiFi | `arcadyan_we420223-99` | `mipsel_24kc` | `mipsel_24kc` |
| Lenovo Newifi D1 | `lenovo_newifi-d1` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys E5600 | `linksys_e5600` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys E7350 | `linksys_e7350` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys EA6350 v4 | `linksys_ea6350-v4` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys EA7300 v1 | `linksys_ea7300-v1` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys EA7300 v2 | `linksys_ea7300-v2` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys EA7500 v2 | `linksys_ea7500-v2` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys EA8100 v1 | `linksys_ea8100-v1` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys EA8100 v2 | `linksys_ea8100-v2` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys RE6500 | `linksys_re6500` | `mipsel_24kc` | `mipsel_24kc` |
| Linksys RE7000 | `linksys_re7000` | `mipsel_24kc` | `mipsel_24kc` |
| Maginon MC-1200AC | `maginon_mc-1200ac` | — | `mipsel_24kc` |
| Mediatek AP-MT7621A-V60 EVB | `mediatek_ap-mt7621a-v60` | `mipsel_24kc` | `mipsel_24kc` |
| MediaTek MT7621 EVB | `mediatek_mt7621-eval-board` | `mipsel_24kc` | `mipsel_24kc` |
| MeiG SLT866 | `meig_slt866` | `mipsel_24kc` | `mipsel_24kc` |
| MERCUSYS MR1800X | `mercusys_mr70x-v1` | `mipsel_24kc` | `mipsel_24kc` |
| MERCUSYS MR70X v1 | `mercusys_mr70x-v1` | `mipsel_24kc` | `mipsel_24kc` |
| MikroTik LtAP-2HnD | `mikrotik_ltap-2hnd` | `mipsel_24kc` | `mipsel_24kc` |
| MikroTik RouterBOARD 750Gr3 | `mikrotik_routerboard-750gr3` | `mipsel_24kc` | `mipsel_24kc` |
| MikroTik RouterBOARD 760iGS | `mikrotik_routerboard-760igs` | `mipsel_24kc` | `mipsel_24kc` |
| MikroTik RouterBOARD M11G | `mikrotik_routerboard-m11g` | `mipsel_24kc` | `mipsel_24kc` |
| MikroTik RouterBOARD M33G | `mikrotik_routerboard-m33g` | `mipsel_24kc` | `mipsel_24kc` |
| MoFi Network MOFI5500-5GXeLTE | `mofinetwork_mofi5500-5gxelte` | — | `mipsel_24kc` |
| MQmaker WiTi | `mqmaker_witi` | `mipsel_24kc` | `mipsel_24kc` |
| MTC Wireless Router WR1201 | `mtc_wr1201` | `mipsel_24kc` | `mipsel_24kc` |
| MTS WG430223 | `mts_wg430223` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR EAX11 v2 | `netgear_eax12` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR EAX12 | `netgear_eax12` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR EAX15 v2 | `netgear_eax12` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR EX6150 | `netgear_ex6150` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR Nighthawk AC2100 v1 | `netgear_r6700-v2` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR Nighthawk AC2400 v1 | `netgear_r6700-v2` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R6220 | `netgear_r6220` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R6260 | `netgear_r6260` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R6350 | `netgear_r6350` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R6700 v2 | `netgear_r6700-v2` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R6800 | `netgear_r6800` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R6850 | `netgear_r6850` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R6900 v2 | `netgear_r6900-v2` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R7200 | `netgear_r7200` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR R7450 | `netgear_r7450` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR WAC104 | `netgear_wac104` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR WAC124 | `netgear_wac124` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR WAX202 | `netgear_wax202` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR WAX214v2 | `netgear_wax214v2` | `mipsel_24kc` | `mipsel_24kc` |
| NETGEAR WNDR3700 v5 | `netgear_wndr3700-v5` | `mipsel_24kc` | `mipsel_24kc` |
| netis N6 | `netis_n6` | `mipsel_24kc` | `mipsel_24kc` |
| NETIS WF2881 | `netis_wf2881` | `mipsel_24kc` | `mipsel_24kc` |
| Nokia A-040W-Q | `raisecom_msg1500-x-00` | `mipsel_24kc` | `mipsel_24kc` |
| OpenFi 5Pro | `openfi_5pro` | `mipsel_24kc` | `mipsel_24kc` |
| OrayBox X3A | `oraybox_x3a` | `mipsel_24kc` | `mipsel_24kc` |
| PandoraBox PBR-M1 | `d-team_pbr-m1` | `mipsel_24kc` | `mipsel_24kc` |
| Phicomm K2P | `phicomm_k2p` | `mipsel_24kc` | `mipsel_24kc` |
| Phicomm KE 2P | `phicomm_k2p` | `mipsel_24kc` | `mipsel_24kc` |
| Planex VR500 | `planex_vr500` | `mipsel_24kc` | `mipsel_24kc` |
| Plasma Cloud PAX1800-Lite | `plasmacloud_pax1800-lite` | — | `mipsel_24kc` |
| RAISECOM MSG1500 X.00 | `raisecom_msg1500-x-00` | `mipsel_24kc` | `mipsel_24kc` |
| Renkforce WS-WN530HP3-A | `renkforce_ws-wn530hp3-a` | `mipsel_24kc` | `mipsel_24kc` |
| Rostelecom RT-FE-1A | `rostelecom_rt-fe-1a` | `mipsel_24kc` | `mipsel_24kc` |
| Rostelecom RT-SF-1 | `rostelecom_rt-sf-1` | `mipsel_24kc` | `mipsel_24kc` |
| Routerich AX1800 | `z-router_zr-2660` | `mipsel_24kc` | `mipsel_24kc` |
| Ruijie RG-EW1200G PRO v1.1 | `ruijie_rg-ew1200g-pro-v1.1` | `mipsel_24kc` | `mipsel_24kc` |
| SamKnows Whitebox 8 | `samknows_whitebox-v8` | `mipsel_24kc` | `mipsel_24kc` |
| SERCOMM NA502 | `sercomm_na502` | `mipsel_24kc` | `mipsel_24kc` |
| SERCOMM NA502S | `sercomm_na502s` | `mipsel_24kc` | `mipsel_24kc` |
| Sercomm RT-FE-1A | `rostelecom_rt-fe-1a` | `mipsel_24kc` | `mipsel_24kc` |
| Sercomm S1500 AWI | `beeline_smartbox-pro` | `mipsel_24kc` | `mipsel_24kc` |
| Sercomm S1500 BUC | `wifire_s1500-nbn` | `mipsel_24kc` | `mipsel_24kc` |
| Sercomm S3 | `etisalat_s3` | `mipsel_24kc` | `mipsel_24kc` |
| SIM SIMAX1800T | `sim_simax1800t` | `mipsel_24kc` | `mipsel_24kc` |
| SIM SIMAX1800U | `sim_simax1800u` | — | `mipsel_24kc` |
| SNR SNR-CPE-ME1 | `snr_snr-cpe-me1` | `mipsel_24kc` | `mipsel_24kc` |
| SNR SNR-CPE-ME2-Lite | `snr_snr-cpe-me2-lite` | `mipsel_24kc` | `mipsel_24kc` |
| SNR SNR-CPE-ME2-SFP | `snr_snr-cpe-me2-sfp` | `mipsel_24kc` | `mipsel_24kc` |
| STORYLiNK SAP-G3200U3 | `storylink_sap-g3200u3` | `mipsel_24kc` | `mipsel_24kc` |
| Telco Electronics X1 | `telco-electronics_x1` | `mipsel_24kc` | `mipsel_24kc` |
| Tenbay T-MB5EU-V01 | `tenbay_t-mb5eu-v01` | `mipsel_24kc` | `mipsel_24kc` |
| Thunder Timecloud | `thunder_timecloud` | `mipsel_24kc` | `mipsel_24kc` |
| TOTOLINK A7000R | `totolink_a7000r` | `mipsel_24kc` | `mipsel_24kc` |
| TOTOLINK X5000R | `totolink_x5000r` | `mipsel_24kc` | `mipsel_24kc` |
| TOZED ZLT S12 PRO | `tozed_zlt-s12-pro` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link Archer A6 V3 | `tplink_archer-a6-v3` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link Archer AX21 v4 | `tplink_archer-ax21-v4` | — | `mipsel_24kc` |
| TP-Link Archer AX23 v1 | `tplink_archer-ax23-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link Archer C6 V3 | `tplink_archer-c6-v3` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link Archer C6U v1 | `tplink_archer-c6u-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link Archer C9ERT | `tplink_ec330-g5u-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link Deco M4R v4 | `tplink_deco-m4r-v4` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link EAP235-Wall v1 | `tplink_eap235-wall-v1` | `mipsel_24kc` | — |
| TP-Link EAP613 v1 | `tplink_eap613-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link EAP615-Wall v1 | `tplink_eap615-wall-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link EC330-G5u v1 | `tplink_ec330-g5u-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link ER605 v2 | `tplink_er605-v2` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link EX220 v1 | `tplink_ex220-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link EX220 v2 | `tplink_ex220-v2` | — | `mipsel_24kc` |
| TP-Link FR205 v1 | `tplink_er605-v2` | — | `mipsel_24kc` |
| TP-Link MR600 v2 (EU) | `tplink_mr600-v2-eu` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link RE350 v1 | `tplink_re350-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link RE500 v1 | `tplink_re500-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link RE650 v1 | `tplink_re650-v1` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link RE650 v2 | `tplink_re650-v2` | `mipsel_24kc` | `mipsel_24kc` |
| TP-Link TL-WPA8631P v3 | `tplink_tl-wpa8631p-v3` | `mipsel_24kc` | `mipsel_24kc` |
| Ubiquiti EdgePoint R6 | `ubnt_edgerouter-x-sfp` | `mipsel_24kc` | `mipsel_24kc` |
| Ubiquiti EdgeRouter X | `ubnt_edgerouter-x` | `mipsel_24kc` | `mipsel_24kc` |
| Ubiquiti EdgeRouter X SFP | `ubnt_edgerouter-x-sfp` | `mipsel_24kc` | `mipsel_24kc` |
| Ubiquiti UniFi FlexHD | `ubnt_unifi-flexhd` | `mipsel_24kc` | `mipsel_24kc` |
| Ubiquiti UniFi nanoHD | `ubnt_unifi-nanohd` | `mipsel_24kc` | `mipsel_24kc` |
| Ubiquiti UniFi Switch Flex | `ubnt_usw-flex` | `mipsel_24kc` | `mipsel_24kc` |
| Ubiquiti UniFi U6 Lite | `ubnt_unifi-6-lite` | `mipsel_24kc` | `mipsel_24kc` |
| UniElec U7621-01 16M | `unielec_u7621-01-16m` | `mipsel_24kc` | `mipsel_24kc` |
| UniElec U7621-06 16M | `unielec_u7621-06-16m` | `mipsel_24kc` | `mipsel_24kc` |
| UniElec U7621-06 32M | `unielec_u7621-06-32m` | `mipsel_24kc` | `mipsel_24kc` |
| UniElec U7621-06 64M | `unielec_u7621-06-64m` | `mipsel_24kc` | `mipsel_24kc` |
| Wavlink WL-WN531A6 | `wavlink_wl-wn531a6` | `mipsel_24kc` | `mipsel_24kc` |
| Wavlink WL-WN533A8 | `wavlink_wl-wn533a8` | `mipsel_24kc` | `mipsel_24kc` |
| Wavlink WL-WN573HX1 | `wavlink_wl-wn573hx1` | `mipsel_24kc` | `mipsel_24kc` |
| Wavlink WS-WN572HP3 4G | `wavlink_ws-wn572hp3-4g` | `mipsel_24kc` | `mipsel_24kc` |
| WeVO 11AC NAS Router | `wevo_11acnas` | `mipsel_24kc` | `mipsel_24kc` |
| WeVO W2914NS v2 | `wevo_w2914ns-v2` | `mipsel_24kc` | `mipsel_24kc` |
| WiFire S1500.NBN | `wifire_s1500-nbn` | `mipsel_24kc` | `mipsel_24kc` |
| Wiflyer WF3526-P | `zbtlink_zbt-we1326` | `mipsel_24kc` | `mipsel_24kc` |
| Winstars WS-WN536P3 | `winstars_ws-wn536p3` | `mipsel_24kc` | `mipsel_24kc` |
| Winstars WS-WN583A6 | `winstars_ws-wn583a6` | `mipsel_24kc` | `mipsel_24kc` |
| Wodesys WD-R1802U | `wodesys_wd-r1802u` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router 3 Pro | `xiaomi_mi-router-3-pro` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router 3G | `xiaomi_mi-router-3g` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router 3G v2 | `xiaomi_mi-router-3g-v2` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router 4 | `xiaomi_mi-router-4` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router 4A Gigabit Edition | `xiaomi_mi-router-4a-gigabit` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router 4A Gigabit Edition v2 | `xiaomi_mi-router-4a-gigabit-v2` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router AC2100 | `xiaomi_mi-router-ac2100` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router CR6606 | `xiaomi_mi-router-cr6606` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router CR6608 | `xiaomi_mi-router-cr6608` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Mi Router CR6609 | `xiaomi_mi-router-cr6609` | `mipsel_24kc` | `mipsel_24kc` |
| Xiaomi Redmi Router AC2100 | `xiaomi_redmi-router-ac2100` | `mipsel_24kc` | `mipsel_24kc` |
| XiaoYu XY-C5 | `xiaoyu_xy-c5` | `mipsel_24kc` | `mipsel_24kc` |
| YouHua WR1200JS | `youhua_wr1200js` | `mipsel_24kc` | `mipsel_24kc` |
| Youku YK-L2 | `youku_yk-l2` | `mipsel_24kc` | `mipsel_24kc` |
| YunCore AX820 | `yuncore_ax820` | `mipsel_24kc` | `mipsel_24kc` |
| YunCore FAP640 | `yuncore_fap640` | `mipsel_24kc` | `mipsel_24kc` |
| YunCore FAP690 | `yuncore_fap690` | `mipsel_24kc` | `mipsel_24kc` |
| YunCore G720 | `yuncore_g720` | `mipsel_24kc` | `mipsel_24kc` |
| Z-ROUTER ZR-2660 | `z-router_zr-2660` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WE1326 | `zbtlink_zbt-we1326` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WE3526 | `zbtlink_zbt-we3526` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG108 | `zbtlink_zbt-wg108` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG1602 16M | `zbtlink_zbt-wg1602-16m` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG1602-V04 16M | `zbtlink_zbt-wg1602-v04-16m` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG1602-V04 32M | `zbtlink_zbt-wg1602-v04-32m` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG1608 16M | `zbtlink_zbt-wg1608-16m` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG1608 32M | `zbtlink_zbt-wg1608-32m` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG2626 | `zbtlink_zbt-wg2626` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG3526 16M | `zbtlink_zbt-wg3526-16m` | `mipsel_24kc` | `mipsel_24kc` |
| Zbtlink ZBT-WG3526 32M | `zbtlink_zbt-wg3526-32m` | `mipsel_24kc` | `mipsel_24kc` |
| ZIO FREEZIO | `zio_freezio` | `mipsel_24kc` | `mipsel_24kc` |
| Zyxel LTE3301-PLUS | `zyxel_lte3301-plus` | `mipsel_24kc` | `mipsel_24kc` |
| Zyxel LTE5398-M904 | `zyxel_lte5398-m904` | `mipsel_24kc` | `mipsel_24kc` |
| Zyxel LTE7490-M904 | `zyxel_lte7490-m904` | — | `mipsel_24kc` |
| Zyxel NR7101 | `zyxel_nr7101` | `mipsel_24kc` | `mipsel_24kc` |
| Zyxel NWA50AX | `zyxel_nwa50ax` | `mipsel_24kc` | `mipsel_24kc` |
| Zyxel NWA55AXE | `zyxel_nwa55axe` | `mipsel_24kc` | `mipsel_24kc` |
| Zyxel NWA90AX | `zyxel_nwa50ax` | — | `mipsel_24kc` |
| Zyxel WAP6805 | `zyxel_wap6805` | `mipsel_24kc` | `mipsel_24kc` |
| Zyxel WSM20 | `zyxel_wsm20` | `mipsel_24kc` | `mipsel_24kc` |

## rockchip/armv8

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| ArmSoM Sige7 | `armsom_sige7` | `aarch64_generic` | `aarch64_generic` |
| Bananapi BPi-M7 | `armsom_sige7` | `aarch64_generic` | `aarch64_generic` |
| Firefly ROC-RK3328-CC | `firefly_roc-rk3328-cc` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPC T4 | `friendlyarm_nanopc-t4` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPC T6 | `friendlyarm_nanopc-t6` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R2C | `friendlyarm_nanopi-r2c` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R2C Plus | `friendlyarm_nanopi-r2c-plus` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R2S | `friendlyarm_nanopi-r2s` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R3S | `friendlyarm_nanopi-r3s` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R4S 4GB LPDDR4 | `friendlyarm_nanopi-r4s` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R4S Enterprise Edition 4GB LPDDR4 | `friendlyarm_nanopi-r4s-enterprise` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R5C | `friendlyarm_nanopi-r5c` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R5S | `friendlyarm_nanopi-r5s` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R6C | `friendlyarm_nanopi-r6c` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R6S | `friendlyarm_nanopi-r6s` | `aarch64_generic` | `aarch64_generic` |
| FriendlyARM NanoPi R76S | `friendlyarm_nanopi-r76s` | — | `aarch64_generic` |
| HINLINK H28K | `hinlink_h28k` | — | `aarch64_generic` |
| LinkEase EasePi R1 | `linkease_easepi-r1` | `aarch64_generic` | `aarch64_generic` |
| LinkStar H28K | `hinlink_h28k` | — | `aarch64_generic` |
| Lunzn FastRhino R66S | `lunzn_fastrhino-r66s` | `aarch64_generic` | `aarch64_generic` |
| Pine64 Rock64 | `pine64_rock64` | `aarch64_generic` | `aarch64_generic` |
| Pine64 RockPro64 | `pine64_rockpro64` | `aarch64_generic` | `aarch64_generic` |
| Radxa CM3 IO | `radxa_cm3-io` | `aarch64_generic` | `aarch64_generic` |
| Radxa E20C | `radxa_e20c` | — | `aarch64_generic` |
| Radxa E25 | `radxa_e25` | `aarch64_generic` | `aarch64_generic` |
| Radxa E52C | `radxa_e52c` | — | `aarch64_generic` |
| Radxa ROCK 2A | `radxa_rock-2a` | — | `aarch64_generic` |
| Radxa ROCK 2F | `radxa_rock-2f` | — | `aarch64_generic` |
| Radxa ROCK 3A | `radxa_rock-3a` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK 3B | `radxa_rock-3b` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK 3C | `radxa_rock-3c` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK 4C+ | `radxa_rock-4c-plus` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK 4D | `radxa_rock-4d` | — | `aarch64_generic` |
| Radxa ROCK 4SE | `radxa_rock-4se` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK 5 ITX/ITX+ | `radxa_rock-5-itx` | — | `aarch64_generic` |
| Radxa ROCK 5A | `radxa_rock-5a` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK 5B | `radxa_rock-5b` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK 5B+ | `radxa_rock-5b-plus` | — | `aarch64_generic` |
| Radxa ROCK 5C/5C Lite | `radxa_rock-5c` | — | `aarch64_generic` |
| Radxa ROCK 5T | `radxa_rock-5t` | — | `aarch64_generic` |
| Radxa ROCK Pi 4A | `radxa_rock-pi-4a` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK Pi E | `radxa_rock-pi-e` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK Pi E v3.0 | `radxa_rock-pi-e-v3` | `aarch64_generic` | `aarch64_generic` |
| Radxa ROCK Pi S | `radxa_rock-pi-s` | `aarch64_generic` | `aarch64_generic` |
| Radxa ZERO 3E | `radxa_zero-3e` | `aarch64_generic` | `aarch64_generic` |
| Radxa ZERO 3W | `radxa_zero-3w` | `aarch64_generic` | `aarch64_generic` |
| Sinovoip Bananapi-R2 Pro | `sinovoip_bpi-r2-pro` | `aarch64_generic` | `aarch64_generic` |
| Xunlong Orange Pi R1 Plus | `xunlong_orangepi-r1-plus` | `aarch64_generic` | `aarch64_generic` |
| Xunlong Orange Pi R1 Plus LTS | `xunlong_orangepi-r1-plus-lts` | `aarch64_generic` | `aarch64_generic` |

## x86/64

| 厂商与型号 | Profile ID | 24.10.5 | 25.12.0 |
|---|---|---|---|
| Generic x86/64 | `generic` | `x86_64` | `x86_64` |

## 复核清单

按上表链接下载各板型的 `profiles.json`，按下表保存到同一目录并核对摘要。在仓库根目录执行 `python3 -B packaging/devices.py 目录路径 --check`。去掉 `--check` 可重新生成本文。脚本只读取本地元数据。

| 本地文件名 | SHA-256 |
|---|---|
| `24.10.5-armsr-armv7.json` | [`85e2398f78ca6152302891b21e5be647609475bccd4be21e1a8bf427f841121b`](https://downloads.openwrt.org/releases/24.10.5/targets/armsr/armv7/sha256sums) |
| `25.12.0-armsr-armv7.json` | [`b5f573a5793d70a367929eec54ec56c97f0ff37b9fa73e2aa11b7c89ff896a35`](https://downloads.openwrt.org/releases/25.12.0/targets/armsr/armv7/sha256sums) |
| `24.10.5-ath79-generic.json` | [`f6b2557f06c23b20d9b9fc3bb57f8d6eec57a75fc9952de36db8412346de81b5`](https://downloads.openwrt.org/releases/24.10.5/targets/ath79/generic/sha256sums) |
| `25.12.0-ath79-generic.json` | [`e361d16c24427eda0c887b7a3d78b028b0ebc368cccf1917f66990088167aa66`](https://downloads.openwrt.org/releases/25.12.0/targets/ath79/generic/sha256sums) |
| `24.10.5-bcm27xx-bcm2711.json` | [`f63544acca6b3fa93ced762facef7e5ae060b541c601d08a151414b6ce33d34c`](https://downloads.openwrt.org/releases/24.10.5/targets/bcm27xx/bcm2711/sha256sums) |
| `25.12.0-bcm27xx-bcm2711.json` | [`722e82d6020607b3c525d42d3e4e6f5b053fbd6810d60398792e8f394f9e9003`](https://downloads.openwrt.org/releases/25.12.0/targets/bcm27xx/bcm2711/sha256sums) |
| `24.10.5-bcm27xx-bcm2712.json` | [`04d337f633cf65c972e2a7579bdbe595679060a600e2c921bd526215927612fa`](https://downloads.openwrt.org/releases/24.10.5/targets/bcm27xx/bcm2712/sha256sums) |
| `25.12.0-bcm27xx-bcm2712.json` | [`343413b3805c1536890ba92fbfdc9e01c2f1a31f7d2aa43244d6351fa60adf91`](https://downloads.openwrt.org/releases/25.12.0/targets/bcm27xx/bcm2712/sha256sums) |
| `24.10.5-ipq40xx-generic.json` | [`adff7babc87dc9066e1c559930c50b44f0ea5a6da4ef47b297a0893785b462d9`](https://downloads.openwrt.org/releases/24.10.5/targets/ipq40xx/generic/sha256sums) |
| `25.12.0-ipq40xx-generic.json` | [`12289ce2183bd67a28cf419ce58382cb50261f216cb84027dd39bf32cacd220c`](https://downloads.openwrt.org/releases/25.12.0/targets/ipq40xx/generic/sha256sums) |
| `24.10.5-mediatek-filogic.json` | [`77ed10435b9882e92107b425960dfd224c4c78321f6b94615042cb6927b711a3`](https://downloads.openwrt.org/releases/24.10.5/targets/mediatek/filogic/sha256sums) |
| `25.12.0-mediatek-filogic.json` | [`f04cbc928fd71eeab4d10aa4fcf2667bbd793ccd1bbb6f6672abc772dcecfb8a`](https://downloads.openwrt.org/releases/25.12.0/targets/mediatek/filogic/sha256sums) |
| `24.10.5-ramips-mt7621.json` | [`58a3866c1df88c9a15b5dfe525ba7057bdf7857c9817b643ef4ef429e4ee5f58`](https://downloads.openwrt.org/releases/24.10.5/targets/ramips/mt7621/sha256sums) |
| `25.12.0-ramips-mt7621.json` | [`b7d5633d8a1fcc5f7c59b0e89beb5550aebf2c6822d2ee9a98ac16fe472cbf95`](https://downloads.openwrt.org/releases/25.12.0/targets/ramips/mt7621/sha256sums) |
| `24.10.5-rockchip.json` | [`e22209549753d8dd9aa802c072c773a5b23937f4294eab050b133ec7a980776f`](https://downloads.openwrt.org/releases/24.10.5/targets/rockchip/armv8/sha256sums) |
| `25.12.0-rockchip.json` | [`deaf8f754fea8cdce01894a558df10a0b4f007a0b0f83978258462322417ca6d`](https://downloads.openwrt.org/releases/25.12.0/targets/rockchip/armv8/sha256sums) |
| `24.10.5.json` | [`0302a799d3ff6ad35e545d5c62de2a79d02a528dcfca2c1415df72005c9205cf`](https://downloads.openwrt.org/releases/24.10.5/targets/x86/64/sha256sums) |
| `25.12.0.json` | [`914d678ed7bca2bf05e5e41d00e7ddec5a56c2f8405a6a03e4332da08128654b`](https://downloads.openwrt.org/releases/25.12.0/targets/x86/64/sha256sums) |
