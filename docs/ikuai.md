# 爱快 iKuai · 独立 Linux 旁路安装

**爱快路由器不运行本仓库根目录的 `install.sh`。** 这套服务部署在局域网中另一台 Linux 主机或虚拟机上，使用 systemd 管理。不要在爱快上安装 OpenWrt 的 IPK、APK、iStore 的 `.run` 或 LuCI 组件。本文不会自动更改爱快的 DHCP、DNS、网关和防火墙。

## 准备旁路主机

需要支持 DynamicUser 和 StateDirectory 的 systemd、iproute2、tar、sha256sum、install 和 curl。选择已分配给旁路主机的固定私网 IPv4 地址，确保该地址的 TCP/UDP 53 和 TCP 8088 可用。不要停止其他解析服务来强行腾出端口。请先限制管理界面仅允许可信设备访问。

| `uname -m` | r6 旁路服务 |
|---|---|
| x86_64 | [下载 x86_64 归档](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-ikuai-external-0.1.0-r6-x86_64.tar.gz) |
| aarch64 | [下载 ARM64 归档](https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/adshield-ikuai-external-0.1.0-r6-aarch64.tar.gz) |

## 下载、校验和解包

在旁路主机的空目录内运行。命令按架构选择已核验的 r6 归档，校验失败会停止。

```sh
(
  set -eu
  test ! -e /etc/openwrt_release && test -d /run/systemd/system || exit 1
  arch=$(uname -m)
  case "$arch" in
    x86_64) expected=3cc88e6b9b4dd8a5b79c5396c79f0e513d5db93bcc77939ee75cf015378d91fa ;;
    aarch64) expected=6621f6b759aeb3785cd15f9e2001d8bdd5512ca99c22735ceded5cf6f75a3e32 ;;
    *) echo "不支持的架构 $arch"; exit 1 ;;
  esac
  pkg="adshield-ikuai-external-0.1.0-r6-$arch.tar.gz"
  curl -q -fL --proto '=https' --proto-redir '=https' -o "$pkg" "https://github.com/hofu337/AdShield/releases/download/v0.1.0-r6/$pkg"
  echo "$expected  $pkg" | sha256sum -c -
  tar -xzf "$pkg"
)
```

## 安装与验证

进入刚解包的目录。先将示例地址换成实际地址。第一个是该 Linux 主机的私网 IP，第二个是独立 DNS 上游。上游不得指回旁路服务。

```sh
cd "adshield-ikuai-external-0.1.0-r6-$(uname -m)"
sudo sh ./install.sh install 192.168.10.20 192.168.10.1
systemctl status adshield.service
journalctl -u adshield.service
```

用一台受控设备测试 `dig @192.168.10.20 example.org` 和 `dig +tcp @192.168.10.20 example.org`。访问 `http://192.168.10.20:8088/`，全新安装的默认用户为 `root`，初始密码为 `password`，请立即改密。确认放行和拦截行为符合预期后，再手动为需要过滤的设备指定该地址作为 DNS。

## 从 r5 升级到 r6

在原旁路主机上备份现有配置和私有数据，保留 [r5 归档及校验清单](https://github.com/hofu337/AdShield/releases/tag/v0.1.0-r5)。先让客户端使用其他可用 DNS。按上文下载、校验并解包同架构 r6 归档后，从解包位置执行以下命令。已安装的主机跳过首次安装命令。

```sh
(
  set -eu
  cd "adshield-ikuai-external-0.1.0-r6-$(uname -m)"
  sudo sh ./install.sh upgrade
  /opt/adshield/adshield -version
  systemctl is-active adshield.service
)
```

归档内的安装器先核验 `FILES.sha256`、主机架构及安装标记，随后把旧程序、服务单元、配置和已有私有数据备份到 `/var/backups/adshield/snapshot.*`。升级沿用原地址及账号。请记录本次快照位置，核实版本、管理登录、UDP 和 TCP 查询均正常后再让客户端使用这台旁路主机。

## 故障恢复和卸载

若升级部署阶段失败，脚本尝试恢复旧程序及服务单元并重新启动。它不会自动恢复数据快照。若服务仍异常，请保持备用 DNS，查看 `journalctl -u adshield.service` 和本次快照。需恢复旧数据时，先停服务并另存当前状态，由管理员核验快照中的 `data.tar.gz`、服务单元与配置，按旧版恢复原目录的内容和权限。systemd 的 DynamicUser 可能使用私有状态目录，保留原有目录映射。

卸载之前先将客户端 DNS 恢复为可用的原地址，再在归档目录执行 `sudo sh ./install.sh remove`。保留状态目录 `/var/lib/adshield`、`/etc/adshield-external.conf`、备份及许可证。重新安装前请先核对和迁移保留文件。

旁路部署不使用 OpenWrt 的升级脚本、计划任务和数据目录。[验证范围](compatibility.md)按版本区分。

- **r6** 在隔离虚拟机中验证了 x86_64 和 ARM64 的独立 Linux 旁路程序。Debian 12 ARM64 和 Debian 13 x86_64 隔离虚拟机还验证了 systemd 新装、从 r5 升级、状态与旧程序备份、服务启动、TCP/UDP 53 监听、管理页访问和保留配置卸载。
- **r5 历史记录** 在 Debian 12 x86_64 虚拟机通过了 systemd 新装、从 r4 升级、状态备份和卸载保留配置检查。

上述测试没有连接爱快设备。爱快实机、生产局域网和客户端接入仍待验证。
