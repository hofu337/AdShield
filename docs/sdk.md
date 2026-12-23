# 用 OpenWrt SDK 构建 AdShield

## 构建范围

程序是静态 Go ELF。交叉编译用 Go 工具链，关闭 cgo。SDK 负责目标架构、包格式、安装钩子、系统文件列表和封装。本工程没有内核模块。这里的 APK 是 OpenWrt 的 apk-tools 软件包。

每一行均分别使用 [OpenWrt 24.10.5](https://downloads.openwrt.org/releases/24.10.5/targets/) 和 [OpenWrt 25.12.0](https://downloads.openwrt.org/releases/25.12.0/targets/) 的目标 SDK。前者生成 IPK，后者生成 APK。

| 板级目标 | 包架构 | Go 目标 |
|---|---|---|
| x86/64 | x86_64 | amd64 v1 |
| rockchip/armv8 | aarch64_generic | arm64 v8.0 |
| mediatek/filogic | aarch64_cortex-a53 | arm64 v8.0 |
| bcm27xx/bcm2711 | aarch64_cortex-a72 | arm64 v8.0 |
| bcm27xx/bcm2712 | aarch64_cortex-a76 | arm64 v8.0 |
| ipq40xx/generic | arm_cortex-a7_neon-vfpv4 | arm v7 |
| armsr/armv7 | arm_cortex-a15_neon-vfpv4 | arm v7 |
| ath79/generic | mips_24kc | mips softfloat |
| ramips/mt7621 | mipsel_24kc | mipsle softfloat |

18 份 SDK 归档按上游摘要校验。[targets.tsv](../packaging/sdk/targets.tsv) 依次列出解包目录、版本、板级目标、包架构、文件名。对应摘要在 [SDK-SHA256SUMS](../packaging/sdk/SDK-SHA256SUMS)。两个版本的 rockchip/armv8 资料均包含 NanoPi R5S，实机仍需核实固件报告的包架构。21.02.7、22.03.7 和 23.05.6 仅在 x86_64 虚拟机复用 24.10.5 IPK。请区分编译、离线包验证和实际启动，详见[验证摘要](compatibility.md)。

## 已运行的跨主机构建

工作机为 macOS ARM64。执行 `packaging/sdk/build_sdk.py` 时，工具读取每个官方 SDK 的 `Config-build.in` 中的目标、子目标、包架构和默认包格式。Python 驱动先构建 Go 文件，检查 ELF 的架构、字节序、Go 编译设置及动态段，再执行 SDK 原版 `include/package-pack.mk` 的 `BuildTarget/ipkg`。24.10.5 使用 SDK 内的 `scripts/ipkg-build`。25.12.0 使用 SDK 生成的 apk mkpkg 命令和钩子，原生 apk-tools 3.0.5 执行封装。SDK 的 `default_prerm` 负责停止插件，避免重复删除同一服务。

Linux SDK 中预编译的 x86 主机程序不能在这台 Mac 上直接运行。此路径使用原生 Bash、GNU Make 4.4.1、GNU tar 1.35、GNU findutils 4.11、GNU sed 4.10 和原生 apk-tools。GNU 工具在 PATH 中需要分别叫 make、tar、find、xargs、sed。Mac 的 date 与 zcat 参数由驱动在临时目录转换，禁止将本机扩展属性写入软件包。SDK 的 Linux GCC、完整 Linux 顶层 make 流程都未参与这条路径。

在仓库根目录运行。需 Python 3.9+，Go 版本见 go.mod。推荐先运行 `go mod verify`。主机构建 opkg、apk 的说明见 [安装文档](install.md)。Linux 普通账号执行 APK 打包时使用 fakeroot。不要以 root 运行 SDK。下载包及校验清单应来自可信渠道。以下示例使用不含空格的绝对路径。将全部 SDK 归档按原名存入单独目录。可根据 targets.tsv 第 2、3 和 5 列，从 OpenWrt 下载站的 releases/版本/targets/板级目标/文件名 下载。解包需要支持 zstd 的 tar。

```sh
set -eu
src="$PWD"
cache=/absolute/path/to/archives
sdks=/absolute/path/to/fresh-sdks
(cd "$cache" && shasum -a 256 -c "$src/packaging/sdk/SDK-SHA256SUMS")
mkdir "$sdks"
while IFS="$(printf '\t')" read -r name version board arch file; do
    mkdir "$sdks/$name"
    tar -xf "$cache/$file" --strip-components=1 -C "$sdks/$name"
    test -f "$sdks/$name/Config-build.in"
done < packaging/sdk/targets.tsv
# 正式发布前由授权签名环境预设 APK_SIGN_KEY。未设置时仅构建和离线校验开发包。
python3 -B packaging/release.py --sdk-root "$sdks" --out dist-release
python3 -B packaging/release.py --out dist-release --verify
if [ -n "${APK_SIGN_KEY:-}" ]; then
    export MAKESELF_ARCHIVE="$cache/makeself.tgz"
    if [ ! -f "$MAKESELF_ARCHIVE" ]; then
        curl -q -fL --proto '=https' --proto-redir '=https' -o "$MAKESELF_ARCHIVE" https://codeload.github.com/megastep/makeself/tar.gz/refs/tags/release-2.5.0
    fi
    echo "705d0376db9109a8ef1d4f3876c9997ee6bed454a23619e1dbc03d25033e46ea  $MAKESELF_ARCHIVE" | shasum -a 256 -c -
    python3 -B packaging/assets.py dist-release dist-assets
    (cd dist-assets && shasum -a 256 -c SHA256SUMS)
    python3 -B checks/istore_vm.py dist-assets
fi
```

构建入口在临时目录交叉编译五种静态 ELF，完成各 SDK 的离线安装测试与外部服务封装。输出路径必须为空。校验入口会拒绝丢失、多余或内容变化的文件。请同时核验来源可信的外层清单。仅需个别目标时，以下示例选择 x86 和 Rockchip 四份 SDK。

```sh
python3 -B packaging/sdk/build_sdk.py \
  --ipk-sdk /path/to/24.10.5 /path/to/24.10.5-rockchip \
  --apk-sdk /path/to/25.12.0 /path/to/25.12.0-rockchip \
  --out dist --test-install
cp packaging/openwrt/manage.sh dist/openwrt/
(cd dist && find openwrt -type f -print | LC_ALL=C sort | xargs shasum -a 256 > SHA256SUMS)
```

只构建一种格式时可以去掉另一类参数。默认从当前源码编译。传入 `--binaries /path/to/bin` 可复用可信的 `linux-amd64/adshield` 与 `linux-arm64/adshield`，此时必须保证它们与当前源码对应。给已存在其他架构或爱快外部包的目录追加包后，应对整个发布目录重新生成摘要。

`--test-install` 在临时根中执行安装、字节和执行权限比对、卸载及配置保留验证。离线测试禁用目标脚本，另需隔离虚拟机或实机验证 procd、DNS 与回滚。驱动在主机上验证安装钩子及包内属主。

## r8 发布校验

生成发布附件时，[istore.py](../packaging/istore.py) 读取 `MAKESELF_ARCHIVE` 指向的 Makeself 2.5.0 官方源码归档并校验摘要。每个 `.run` 包含同一架构的已核验 IPK 和 APK、安装入口及许可材料。安装包 ZIP 的 `istore/` 目录收录相同的九份文件，`packages/` 目录保留 SDK 构建结果。上方复验命令检查包内容，实际上传测试见 [iStore 说明](istore.md#复验上传流程)。

1. r8 沿用 [adshield-r4.pem](../packaging/openwrt/adshield-r4.pem) 公钥。正式 APK 构建需要授权的签名环境。构建工具从 `APK_SIGN_KEY` 读取签名文件位置，未设置时只生成未签名开发包。请勿把私钥或签名环境配置提交到仓库。IPK 使用 SHA-256 校验。
2. [assets.py](../packaging/assets.py) 对照公钥检查安装器及 `manage.sh`，用临时信任目录逐个验签，拒绝未签名或不匹配的 APK。它生成 9 个 IPK、9 个 APK、9 个 iStore `.run`、2 个 Linux 旁路归档、管理脚本、安装包 ZIP、扩展 ZIP 和外层清单，共 33 个附件。构建过程不上传附件，也不会向系统信任库添加公钥。
3. `dist-release/SHA256SUMS` 仅覆盖安装包 ZIP 的 `packages/` 目录，`dist-assets/SHA256SUMS` 对应 GitHub 发布文件。复核官方 r8 附件时用 `cmp SHA256SUMS dist-assets/SHA256SUMS` 核对外层清单。发布新的修订前需要更新该版本清单及安装器内固定的清单摘要，再核对[安装文档](install.md)的脚本摘要。保留旧版清单校验与恢复路径。
4. [签名策略](install.md#签名策略更新与回退)与 APK 分别校验。策略只传送识别标签或 AI 批量限制。授权维护者在对应通道增加修订号后，用 [sign_policy.py](../packaging/sign_policy.py) 对该通道重新签名。只接受源码目录外、仅文件所有人可访问的签名文件。运行 `go test -count=1 -run '^TestPolicyChannels$' .` 验证两个通道和回退行为。自建发行版若更换公钥，需要同时处理安装脚本、编译时嵌入的公钥、策略签名和旧版回滚信任。

## 完整 Linux SDK 的另一种入口

另附 [Makefile](../packaging/sdk/Makefile)。该入口面向解包后的官方 Linux SDK，需 GNU Make 4.2+，没有在完整 Linux SDK 主机上执行。先在 AdShield 源码根目录设置 SDK 路径，使用独立 SDK 工作目录。包配方通过符号链接读取当前源树，建议编译前先清理该包的旧构建缓存。

```sh
set -eu
src=$PWD
sdk=/absolute/path/to/openwrt-sdk
mkdir "$sdk/package/adshield"
cp "$src/packaging/sdk/Makefile" "$sdk/package/adshield/"
ln -s "$src" "$sdk/package/adshield/source"
cd "$sdk"
make defconfig
make package/adshield/clean V=s
make package/adshield/compile V=s
find bin/packages -type f -name 'adshield*'
```

该命令只请求编译插件。不要把整个 SDK 放入 AdShield 源码目录，避免循环链接。遇到目标不在架构映射表中的情况，构建应停止，先核实对应的 Go 指令集和浮点 ABI。
