# 路由器及爱快旁路部署

本版为候选构建。安装前保留路由器管理通道和先前软件包。默认账号为 `root`、密码为 `password`，仅属于 AdShield。请在受信任、隔离的局域网进行首次配置并尽快改密。默认 HTTP 不加密，不应直接暴露在访客网络或广域网。可通过管理隧道访问，或在手动启动时指定 `-tls-cert` 和 `-tls-key`。

## OpenWrt 与 Kwrt

把[只读检测脚本](../checks/inspect.sh)传到设备，进入脚本目录后运行 `sh inspect.sh`，核实实际包管理器与架构。检查剩余空间至少能容纳解压后的二进制、两代规则和私有数据。小闪存设备优先选用外部 DNS 方案。对照 [OpenWrt 24.10.5 的 rockchip 软件包](https://downloads.openwrt.org/releases/24.10.5/targets/rockchip/armv8/packages/) 和 [25.12 架构目录](https://downloads.openwrt.org/releases/25.12.0/packages/) 选择构建。以设备实际架构输出为准。

| 设备环境 | 检查 | 应用包 |
|---|---|---|
| 22.03、23.05、24.10 系列或使用 opkg 的 Kwrt | `opkg print-architecture` | `packages/openwrt/<架构>/adshield_0.1.0-r3_<架构>.ipk` |
| 25.12 或使用 apk-tools v3 的兼容系统 | `apk --print-arch` | `packages/openwrt/<架构>/adshield-0.1.0-r3.apk` |
| 爱快 iKuai | 在另一台 Linux 机器运行 `uname -m` | 仅用 `packages/ikuai/` 下的外部服务 |

本版打包目标为 x86_64、aarch64_generic、aarch64_cortex-a53、aarch64_cortex-a72、aarch64_cortex-a76、arm_cortex-a7_neon-vfpv4、mips_24kc 和 mipsel_24kc。NanoPi R5S 常用的 rockchip/armv8 镜像请先检查是否报告 aarch64_generic。不可强制跨架构安装。ARM64 使用同一份 arm64 v8.0 静态程序和不同的包架构字段。MIPS 使用软浮点。无内核模块，无 Android 或飞牛适配。

### 安装与升级

表中的相对路径适用于完整安装包 ZIP。单独下载的 APK 在文件名中加了架构，安装时使用实际下载的文件名。相同架构的单独下载文件和 ZIP 内原文件内容完全相同。

在可信机器上核对交付的 SHA-256 清单。把对应的一个包及 `packages/openwrt/manage.sh` 传到路由器的私有临时目录。不要从未经核实的镜像同时取得包与校验值。下例变量必须换成实际包和来自可信清单的完整摘要。

```sh
cd /tmp/adshield-install
pkg=./adshield_0.1.0-r3_x86_64.ipk
sum='038e22094e5a8bc660710bacfe0a18006dc2c36d0f420ba3a6d995ec5892d2f3'
sh manage.sh install "$pkg" "$sum"
# 以后升级使用 sh manage.sh upgrade "$pkg" "$sum"
/etc/init.d/adshield status
logread -e adshield
```

脚本需要设备管理员权限。升级前在 /tmp 生成带随机后缀的私有备份，含密码哈希、扩展令牌和模型密钥材料，应在重启前安全转存。未使用发布者签名的 APK 在校验通过后只对本次本地安装传入 `--allow-untrusted`，不会更改软件源或持久信任配置。IPK 使用本机 opkg。需要签名的部署请自行设置 `APK_SIGN_KEY` 后重新构建，并独立管理公钥。

安装脚本创建无交互登录的专用账号 adshield、0700 数据目录 /etc/adshield 和 procd 服务。首次启动尝试获取逻辑接口 lan 的私有 IPv4。无法获取时仅在 127.0.0.1:8088 监听。正常情况下访问 `http://路由器局域网地址:8088/`。初始 DNS 监听为 127.0.0.1:5354，转发到现有本地 dnsmasq 的 127.0.0.1:53，默认不接管任何客户端。缺少 dnsmasq、证书信任库或系统时间异常时先补齐对应环境；订阅需要 CA 证书及正确时间。

- 单机验证可先在路由器上查询 127.0.0.1 的 5354 端口。若要从另一台电脑测试，在系统设置明确确认后选择本机私网 IP 和未占用的高端口，并限定试用设备 IP，重启插件后运行 `dig @路由器局域网地址 -p 5354 example.org`。用 `+tcp` 再测试一次。普通系统 DNS 设置常常不支持高端口，不能仅填写路由器 IP 就认定已通过本插件。
- 本服务以普通用户运行，不应抢占系统的 53 端口。没有程序主动修改 dnsmasq、DHCP、网关、防火墙或系统 DNS。对接 AdGuard Home 时应指定现有 DNS 监听地址，避免上游再转发回插件造成环路。
- 管理员可运行 `/etc/init.d/adshield restart`、`stop`、`disable`、`enable`。启停前检查依赖该服务的客户端。监听参数只用于初始化，后续配置从数据目录读取。
- 没有设备管理员权限时，可以把已校验、解包后的 `usr/sbin/adshield` 放到同架构且允许执行的 Linux 工作目录。用 `./adshield -data ./private -web 127.0.0.1:8088 -dns 127.0.0.1:5354 -upstream 127.0.0.1:53` 前台试运行。不会注册服务。
- 卸载前先将试用客户端恢复到原 DNS，再运行 `sh /usr/share/adshield/manage.sh remove`。仅卸载包本身，保留专用账号和 /etc/adshield。需要回退整包时先停服务、保存现状，卸载后使用已核验的旧包并在停服状态恢复对应版本私有目录。备份只应恢复到原设备，先核对归属和权限。

## 爱快独立外部服务

本方案在单独的 Linux x86_64 或 aarch64 机器上运行，不在爱快设备安装软件。需要带 DynamicUser 和 StateDirectory 支持的 systemd、iproute2、tar、sha256sum、install。预先规划固定私网 IP 和可信上游，确保本机该地址的 TCP/UDP 53 及 TCP 8088 可用。仅允许受信设备访问，若主机允许不可信网络路由到此地址，先按本地安全策略隔离主机。脚本不修改网络。

```sh
# 在可信目录核实外层归档 SHA-256，然后按机器架构解包。以下地址仅说明参数位置。
tar -xzf adshield-ikuai-external-0.1.0-r3-x86_64.tar.gz
cd adshield-ikuai-external-0.1.0-r3-x86_64
sudo sh install.sh install 192.168.10.20 192.168.10.1
systemctl status adshield.service
journalctl -u adshield.service
```

第一个地址必须已分配给外部 Linux 主机，第二个是独立上游 IPv4。请确认上游不会将查询转发回来。先在单一客户端测试 `dig @192.168.10.20 example.org`，管理员确认后才可让该设备使用此 DNS。上游地址与本机地址相同会被拒绝。

systemd 使用动态账号和 CAP_NET_BIND_SERVICE，配置位于 /var/lib/adshield。新版本在相应归档目录执行 `sudo sh install.sh upgrade`。升级在 /var/backups/adshield 备份旧程序和私有状态，若启动检查失败尝试回退程序和服务单元。该检查只验证进程状态，不等价于端到端 DNS 验收。退出前恢复测试设备 DNS，执行 `sudo sh install.sh remove`。状态、配置和备份会保留，彻底重装前请人工核实和迁移这些私有文件。

## 构建与验收边界

本次 r3 候选包由[16 份官方 SDK 的构建流程](sdk.md)生成。22.03.7 和 23.05.6 的 x86_64 虚拟机复用了 24.10.5 SDK 的 IPK。安装、升级和内存测试汇总见[验证摘要](validation.md)。以下是无需解包 SDK 的通用打包器用法，适用于开发调试。

项目根目录执行以下命令，需要 Go（版本参见 go.mod）、Python 3.9+、apk-tools 3.x，离线安装验证还需要 OpenWrt opkg 主机工具。Linux 普通用户运行 apk mkpkg 时使用 fakeroot 确保包属主为 root。构建脚本会拒绝错误的架构、权限和元数据。

```sh
python3 packaging/build.py --formats ipk external
# 全量构建，OPKG 可指向 opkg-cl 的绝对路径
fakeroot python3 packaging/build.py --test-install
```

可通过 `--arches amd64 arm64` 限定目标，或用 `--binaries 路径` 复用 `linux-GOARCH/adshield`。输出默认在 dist。构建在临时目录中逐一比较安装后字节、执行位、卸载以及未归属包的测试数据保留情况。opkg 采用 offline-root，apk 采用独立 root 且禁用安装脚本。此方式不会运行目标架构二进制、修改路由器或验证真实 procd 与 systemd。对外部署前仍需验证目标固件、账户创建、监听冲突、实际联网、升级恢复和长期性能。

### 在 Apple Silicon 上重建主机工具

如 Mac 缺少 apk-tools 与 opkg，可先安装 Xcode Command Line Tools、Go 和 Python 3.9+，再在项目根目录执行下列命令。目录必须尚不存在且路径不含空格。此步骤下载源码并校验 tar.gz 的 SHA-256，主机编译工具仅供本项目打包，不要作为系统包管理器使用。

```sh
sh packaging/build-tools-macos.sh ./local-tools
PATH="$PWD/local-tools/bin:$PATH" python3 packaging/build.py --test-install
```

该脚本采用 [apk-tools 3.0.5](https://github.com/alpinelinux/apk-tools/tree/v3.0.5)，将 mkpkg 生成的属主和组限定为 root，并禁用包内 macOS 扩展属性。打包参数参照 [OpenWrt 25.12 的 package-pack.mk](https://github.com/openwrt/openwrt/blob/openwrt-25.12/include/package-pack.mk)。[opkg-lede](https://github.com/openwrt/opkg-lede/tree/38eccbb1fd694d4798ac1baf88f9ba83d1eac616) 及 [libubox](https://github.com/openwrt/libubox/tree/49056d178f42da98048a5d4c23f83a6f6bc6dd80) 使用 OpenWrt 24.10 分支记录的源码版本。主机工具不打入路由器交付包。可用 ARCHIVE_CACHE 指向预先保存的四份源代码归档目录，BUILD_TOOLS_PREINSTALLED=1 表示直接使用现有 Meson、Ninja 与 CMake 3.x。
