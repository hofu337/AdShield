# 爱快 iKuai · 独立 Linux 旁路安装

**爱快路由器不运行本仓库根目录的 `install.sh`。** 这套服务部署在局域网中另一台 Linux 主机或虚拟机上，使用 systemd 管理。不要在爱快上安装 OpenWrt 的 IPK、APK 或 LuCI 组件。本文不会自动更改爱快的 DHCP、DNS、网关和防火墙。

## 准备旁路主机

需要支持 DynamicUser 和 StateDirectory 的 systemd、iproute2、tar、sha256sum、install 和 curl。选择已分配给旁路主机的固定私网 IPv4 地址，确保该地址的 TCP/UDP 53 和 TCP 8088 可用。不要停止其他解析服务来强行腾出端口。请先限制管理界面仅允许可信设备访问。

| `uname -m` | r3 旁路服务 |
|---|---|
| x86_64 | [下载 x86_64 归档](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r3/adshield-ikuai-external-0.1.0-r3-x86_64.tar.gz) |
| aarch64 | [下载 ARM64 归档](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r3/adshield-ikuai-external-0.1.0-r3-aarch64.tar.gz) |

## 下载、校验和解包

在旁路主机的空目录内运行。命令按架构选择已核验的 r3 归档，校验失败会停止。

```sh
(
  set -eu
  test ! -e /etc/openwrt_release && test -d /run/systemd/system || exit 1
  arch=$(uname -m)
  case "$arch" in
    x86_64) expected=b0353a0b88e34cb7a1ec44d0e321b22590dca2aa8c467b143a105cee0d7b07ee ;;
    aarch64) expected=412ed489a367915cae1a7b45b99e5e351da6bea7f4e0b74eb663137e148ebe94 ;;
    *) echo "不支持的架构 $arch"; exit 1 ;;
  esac
  pkg="adshield-ikuai-external-0.1.0-r3-$arch.tar.gz"
  curl -q -fL --proto '=https' --proto-redir '=https' -o "$pkg" "https://github.com/hofu337/AdShield/releases/download/v0.1.0-r3/$pkg"
  echo "$expected  $pkg" | sha256sum -c -
  tar -xzf "$pkg"
)
```

## 安装与验证

进入刚解包的目录。先将示例地址换成实际地址。第一个是该 Linux 主机的私网 IP，第二个是独立 DNS 上游。上游不得指回旁路服务。

```sh
cd "adshield-ikuai-external-0.1.0-r3-$(uname -m)"
sudo sh ./install.sh install 192.168.10.20 192.168.10.1
systemctl status adshield.service
journalctl -u adshield.service
```

用一台受控设备测试 `dig @192.168.10.20 example.org` 和 `dig +tcp @192.168.10.20 example.org`。访问 `http://192.168.10.20:8088/`，全新安装的默认用户为 `root`，初始密码为 `password`，请立即改密。确认放行和拦截行为符合预期后，再手动为需要过滤的设备指定该地址作为 DNS。

## 升级与卸载

从核验过的下一版旁路归档目录执行 `sudo sh ./install.sh upgrade`。升级前会把旧程序、服务单元、配置和已有私有数据备份到 `/var/backups/adshield`，服务启动失败时尝试恢复旧程序和服务单元。系统服务的启动检查不能替代 DNS 查询验证。

卸载之前先将客户端 DNS 恢复为可用的原地址，再在归档目录执行 `sudo sh ./install.sh remove`。保留状态目录 `/var/lib/adshield`、`/etc/adshield-external.conf`、备份及许可证。重新安装前请先核对和迁移保留文件。

爱快实机和生产局域网尚未验证。
