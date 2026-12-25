# iStore 手动上传安装

[下载 v0.1.0-r9](https://github.com/hofu337/AdShield/releases/tag/v0.1.0-r9) · [设备与架构清单](targets.md) · [SSH 安装、更新与卸载](install.md)

选择与设备**完整软件包架构**同名的 `adshield-istore-0.1.0-r9-架构.run`。每份文件只包含该架构的一份 IPK 和一份 OpenWrt APK。合集 ZIP 的 `istore/` 下有相同文件。爱快设备请按[旁路部署说明](ikuai.md)操作。

## 选择和校验

1. 登录路由器 SSH 终端，运行 `grep '^DISTRIB_ARCH=' /etc/openwrt_release`。用 `opkg status libc` 或 `apk --no-network list --installed libc` 复核。不能仅凭 CPU 品牌、64 位、ARM64 或系统版本号选包。找不到完全匹配的架构时，请改用 [SSH 预检](install.md)。
2. 先备份配置，保留可用的管理员会话。确认 iStore 的“手动安装”页面允许上传 `.run`，设备具备可用的 LuCI、procd、CA 和足够的临时空间。安装期间上传文件、解包目录、待装包和必要的回滚备份会同时占用空间。
3. 在可信设备下载对应文件，确认整个 `.run` 的 SHA-256 与版本标签内的 [SHA256SUMS](../SHA256SUMS) 一致。它会以管理员权限执行，校验失败不要上传。以下示例在 Mac 下载目录校验 x86_64 包，其他架构请换成相应文件名。

```sh
(
  set -eu
  file=adshield-istore-0.1.0-r9-x86_64.run
  sums=$(mktemp)
  trap 'rm -f "$sums"' EXIT
  curl -q -fL --proto '=https' --proto-redir '=https' -o "$sums" https://raw.githubusercontent.com/hofu337/AdShield/v0.1.0-r9/SHA256SUMS
  expected=$(awk -v name="$file" 'NF==2 && $2==name {n++; value=$1} END{if(n!=1) exit 1; print value}' "$sums")
  printf '%s  %s\n' "$expected" "$file" | shasum -a 256 -c -
)
```

## 安装和更新

打开 iStore，进入“手动安装”，选择已校验的 `.run`，等待后台安装任务完成。收到上传成功响应后，再核对任务日志、服务状态和版本。首次安装不从 GitHub 下载内层包。系统依赖不齐或存在架构冲突会停止安装。升级已有版本时仍需联网准备并校验旧版回滚包，无法取得旧包会在替换前停止。

程序复用 [SSH 安装器](../install.sh) 的平台检测、内存和空间检查、LuCI 接入、快照、服务健康检查及失败恢复。活动包数据库、libc 和架构必须匹配，APK 还会使用发布公钥验证签名。不会自动修改 DNS、DHCP、默认网关或防火墙配置。

```sh
/usr/sbin/adshield -version
/etc/init.d/adshield status
nslookup localhost 127.0.0.1:5354
```

刷新 LuCI，选择“服务 → 广告卫士 AdShield”。首次登录后请立即更改密码。AdShield 默认只接收发往本机 5354 的查询，现有 dnsmasq 继续监听 53。卸载请用 [SSH 保留配置卸载](install.md)，以便同时移除受管理的 LuCI 入口。

## 构建与来源

按照 [iStoreOS 官方离线包制作说明](https://github.com/istoreos/istoreos/wiki) 使用 [Makeself 2.5.0](https://github.com/megastep/makeself/tree/release-2.5.0) 生成自解包程序。上传协议参考 [LinkEase iStore API](https://github.com/linkease/istore/blob/main/luci/luci-app-store/API.md)，执行路径可查 [is-opkg dotrun](https://github.com/linkease/istore/blob/main/luci/luci-app-store/root/bin/is-opkg)。Makeself 版权归 Stephane Peter，GPL-2.0-or-later。每份归档内含构建程序、原始模板和 COPYING，校验入口的改动见 [istore.py](../packaging/istore.py)。内层软件包保留各自的许可。

先按 [SDK 说明](sdk.md) 构建并验证带签名的 `dist-release`，准备 GNU tar 和 SHA-256 工具，使用空的输出目录。已有同一版本的上游归档可直接设置 `MAKESELF_ARCHIVE` 并复用。

```sh
(
  set -eu
  export MAKESELF_ARCHIVE="${MAKESELF_ARCHIVE:-$PWD/makeself-release-2.5.0.tar.gz}"
  if [ ! -f "$MAKESELF_ARCHIVE" ]; then
    curl -q -fL --proto '=https' --proto-redir '=https' -o "$MAKESELF_ARCHIVE" https://codeload.github.com/megastep/makeself/tar.gz/refs/tags/release-2.5.0
  fi
  echo "705d0376db9109a8ef1d4f3876c9997ee6bed454a23619e1dbc03d25033e46ea  $MAKESELF_ARCHIVE" | shasum -a 256 -c -
  python3 -B packaging/assets.py dist-release dist-assets
  (cd dist-assets && shasum -a 256 -c SHA256SUMS)
)
```

## 复验上传流程

本版九份 `.run` 均已核对内层包并再次构建，前后字节一致。iStoreOS 25.12.6 x86_64 虚拟机使用 luci-app-store 0.2.1-r1 的上传接口，完成新装、运行和卸载。OpenWrt 24.10.5 的 x86_64 和 aarch64_generic 虚拟机另行验证了直接执行 `.run` 经 opkg 安装、运行和卸载。这两组不计入 iStore 上传验证。其他架构的 iStore 上传和实体设备均待测。

使用仓库当前版本的完整公开附件目录。下面第一条命令只读取文件，核对发布清单、每份自解包载荷 SHA-256、内层两种格式的原包字节和许可材料。

```sh
python3 -B checks/istore_vm.py dist-assets
```

要实测 iStore 上传，请准备 [iStoreOS x86_64 镜像](https://fw.koolcenter.com/iStoreOS/x86_64/)和 QEMU。测试脚本只接受[指定 SHA-256](sources.md) 的 25.12.6 修订 2026112721 镜像，在临时目录展开独立可写盘，禁用网卡。仅在这张一次性测试盘内生成临时管理员密码，通过来宾回环登录 LuCI，取得会话令牌，向 iStore 原生上传接口提交安装包。测试结束时停止该临时实例并删除测试盘，原镜像不变。

```sh
python3 -B checks/istore_vm.py dist-assets --image /path/to/istoreos-25.12.6-2026112721-x86-64-squashfs-combined.img.gz
```

脚本会先检查损坏文件和错误架构应被拒绝，再核实上传返回值、iStore 安装记录、实际服务版本、开机启动、LuCI 文件、控制台、DNS 查询及卸载后的配置保留。只在整套检查通过时输出 `ADSHIELD_ISTORE_VM_OK`。直接执行 `.run` 的命令行测试与 iStore 上传测试分开记录，详见[版本验证报告](compatibility.md)。
