# AdShield 验收与复验

[最初的环境检测记录](original-checks.md)仅记录取得源码前的情况。[历史验证摘要](../docs/validation.md)和独立报告包记录 r3 结果。以下命令在项目根目录执行。

[r9 测试报告](../docs/compatibility.md)和[设备清单](../docs/targets.md)记录当前验证范围。[OpenWrt 目录](../docs/devices.md)说明各型号对应的上游构建目标。[r3 安装器验证](../docs/ssh-validation.md)作为历史记录保留。

[开发与复验](../docs/development.md) · [SDK 构建](../docs/sdk.md)

## r9 附件与安装器复验

公开发布后可用以下命令逐个下载 33 个附件（含 9 份 iStore `.run` 和校验清单），核对文件名、长度、GitHub 摘要和仓库 [SHA256SUMS](../SHA256SUMS)。工具只保存校验报告，不保存附件。第二条命令生成仅含 r9 的 GitHub API 数组供虚拟机回放。

```sh
python3 -B checks/verify_release_assets.py --tag v0.1.0-r9 --report ../adshield-r9-assets.json
curl -q -fsS https://api.github.com/repos/hofu337/AdShield/releases/tags/v0.1.0-r9 | python3 -c 'import json, sys; print(json.dumps([json.load(sys.stdin)]))' > ../r9.json
```

将原名的 r9 安装包和外层 SHA256SUMS 放在同一目录 `../assets-r9`。升级测试使用解压后的 r8 安装包 ZIP 目录 `../r8/packages`，保留内部层级和清单。按下文准备镜像与 QEMU。以下命令使用无网络的临时虚拟机，wget 和 curl 回放本地文件，实际执行客机包管理器。回放不验证公网下载。

```sh
export VM_IMAGES=/absolute/path/to/images
python3 -B checks/installer_vm.py 21.02.7 amd64 ../assets-r9 ../r9.json --fetch wget
python3 -B checks/installer_vm.py 24.10.5 amd64 ../assets-r9 ../r9.json --fetch wget
python3 -B checks/installer_vm.py 25.12.0 arm64 ../assets-r9 ../r9.json --fetch wget --upgrade-from ../r8/packages
python3 -B checks/installer_vm.py 24.10.5 amd64 ../assets-r9 ../r9.json --fetch curl --upgrade-from ../r8/packages
python3 -B checks/installer_vm.py SNAPSHOT amd64 ../assets-r9 ../r9.json --fetch wget --no-luci
```

检查最后的 `ADSHIELD_INSTALLER_VM_OK`。脚本先注入损坏文件确认在安装前拒绝，再注入包管理器安装后的故障，核实回滚。正常路径检查服务、DNS、同版本更新、计划任务不重启、卸载保留配置及 dnsmasq 进程和网络配置不变。升级时通过 `--rollback-package` 提供旧包。r4、r8 和 r9 的 APK 使用 [adshield-r4.pem](../packaging/openwrt/adshield-r4.pem) 验签。r2、r3 旧 APK 仅用于历史版本恢复测试。

对 24.10.5 和 25.12.0，`arch` 还可选 `armv7`、`mips`、`mipsle`，对应环境变量 `QEMU_ARMV7`、`QEMU_MIPS`、`QEMU_MIPSLE`。分别使用 armsr/armv7、malta/be 和 malta/le 的内核与 ext4 根文件系统。Malta 的 IDE 数据盘使用临时写时复制层。客机验证无网络路由，仅允许回环和处于关闭状态的内核虚拟 hwsim0。

滚动快照可能已更新。需要对应 [VM-SHA256SUMS](VM-SHA256SUMS) 的镜像，请勿绕过摘要校验。

## iStore 上传复验

在包含全部 33 个文件的发布目录上运行以下命令。第一条逐个检查 9 份 `.run`、内部包和许可证。第二条还会启动临时 x86_64 虚拟机，测试 iStore 的上传与安装流程。镜像版本、校验和及验收条件见 [iStore 说明](../docs/istore.md#复验上传流程)。其他架构的归档检查不能证明上传安装成功。

```sh
python3 -B checks/istore_vm.py ../assets-r9
python3 -B checks/istore_vm.py ../assets-r9 --image /path/to/istoreos-25.12.6-2026112721-x86-64-squashfs-combined.img.gz
```

## 本机测试

需要 Go、Python 3、dig、Node.js 22 或兼容版本。竞态检测需要主机 C 编译器。默认测试不会下载新的订阅内容。查看输出中的 SKIP，跳过的项目不计作实测通过。

```sh
go mod verify
go vet ./...
ADSHIELD_DIG=1 go test -count=1 -race -v ./...
go test -count=1 -run '^TestPolicyChannels$' .
go test -run '^$' -bench=Lookup100K -benchmem ./engine
(cd checks && python3 -B -m unittest -v)
node --test web/_test.mjs checks/browser.test.mjs
```

[policy_test.go](../policy_test.go) 使用仓库内的两份签名文件验证识别和 AI 通道，覆盖重复安装、内容损坏、通道不匹配、保留原文件与回退到内置默认值。联网获取和定时任务应在隔离环境另行验证，见[更新与回退](../docs/install.md#签名策略更新与回退)。

[acceptance_test.go](../acceptance_test.go) 自动建立本机临时 DNS 基准和过滤服务，然后调用 [verify.py](verify.py)。七个 probe.test 子域分别检查 UDP、TCP 的 A 与 AAAA。判断标准为精确黑名单、父域继承、例外、同时命中、正常放行以及零地址拦截。手工复验参数见[初始说明](original-checks.md)，本插件使用 `--block zero`。

[inspect.sh](inspect.sh) 只读检查目标系统、架构、可用工具、内存、根分区及部分端口。unknown 表示未能判定。可选的规则源实时下载、离线逐域查找及目录约定见[引擎文档](../docs/engine.md)。上游原始解析器测试需在 esp32-c3-adblock 指定提交的 tools 目录执行 `python3 -B -m unittest -v test_build_blocklist`。

### 前端

在一个新的回环实例运行 `go run . -data /私有空目录 -web 127.0.0.1:18090 -dns 127.0.0.1:15359 -upstream 127.0.0.1:15358`。可通过隔离环境阻止出站订阅更新。另一个终端执行 `npm ci --prefix checks` 和 `node checks/ui.cjs 18090`。脚本仅用于可丢弃的测试账号，检查登录、语言同步、导航、设置、改密页面与退出。结束后停止该实例。

[content-dom.js](content-dom.js) 接受实际扩展的 content.js 文本，在一个全新的 about:blank 页面验证元素过滤。可在提供 Playwright 和 Chromium 的开发环境中运行以下 Node.js 脚本。仅 Chrome 消息接口由测试代码提供。扩展的授权、工作线程和浏览器网络过滤 API 未包含在这项测试中。

```js
const {chromium} = require('playwright')
const fs = require('node:fs')
async function test() {
  const browser = await chromium.launch()
  try {
    const page = await browser.newPage()
    const load = p => fs.readFileSync(p, 'utf8')
    const result = await page.evaluate('(' + load('checks/content-dom.js') + ')(' +
      JSON.stringify(load('extension/content.js')) + ')')
    console.log(result)
  } finally {
    await browser.close()
  }
}
test().catch(e => { console.error(e); process.exitCode = 1 })
```

## 隔离 OpenWrt 虚拟机

使用 [isolated_vm.py](isolated_vm.py)，需要 Python 3.9+、Go 和 QEMU 系统模拟器。脚本自动交叉编译客户机测试程序，使用 TCG、两个虚拟 CPU、384 MiB 内存、串口及 `-nic none`。内核和根文件系统来源为 [OpenWrt 发布目录](https://downloads.openwrt.org/releases/) 中各版本的 targets/x86/64 或 targets/armsr/armv8。把 [VM-SHA256SUMS](VM-SHA256SUMS) 中对应的一对原名文件放在 VM_IMAGES。检查配置只作用于临时磁盘副本。请勿将 [guest](guest/main.go) 或 [external](external/main_linux.go) 测试程序放在真实路由器上执行。

```sh
export VM_IMAGES=/absolute/path/to/images
# 可用 QEMU_X86 和 QEMU_ARM 覆盖 QEMU 可执行文件路径
python3 -B checks/isolated_vm.py 24.10.5 amd64 ../packages
python3 -B checks/isolated_vm.py 25.12.0 arm64 ../packages
python3 -B checks/isolated_vm.py 24.10.5 arm64 ../packages --external
# 复验含自动黑名单的测试需要准备下述两份已校验的规则快照
python3 -B checks/isolated_vm.py 24.10.5 amd64 ../packages --fixtures /absolute/path/to/fixtures
python3 -B checks/isolated_vm.py 25.12.0 amd64 ../packages --fixtures /absolute/path/to/fixtures
```

- `../packages` 是 r9 安装包 ZIP 解压后的目录，须包含内部 SHA256SUMS。程序只读取目标格式和架构的唯一包。升级与失败回滚验证请使用上方 installer_vm.py 的 `--upgrade-from` 参数。旧版 [openwrt_vm.py](openwrt_vm.py) 保留用于简化的 x86_64 冒烟测试。
- `--fixtures` 指向含 awa.txt 和 hgz.txt 的目录，须与 [RULE-SHA256SUMS](RULE-SHA256SUMS) 和客户机内置摘要完全相符。规则源会变化，交付保留订阅设置和摘要，未再分发第三方清单。缺少快照时省略该选项，程序会明确跳过订阅自动黑名单检查。
- 标准测试要求输出 ADSHIELD_GUEST_OK 和 ADSHIELD_VM_OK。外部模式只验证 Linux 可执行文件，要求 ADSHIELD_EXTERNAL_BINARY_OK。不会在 OpenWrt 运行爱快配套的 systemd 安装脚本。

## 历史 r3 日志核对

仅在 r3 源码根目录使用配套的 r3 软件包和报告归档执行。此历史工具按 r3 的文件布局、版本及日志标记检查，不能用于验收 r9。

```sh
python3 -B checks/audit.py ../packages ../reports > measurements.csv
cmp measurements.csv ../reports/measurements.csv
```

## r8 升级至 r9 的状态兼容性与查找基准

使用相同主机工具链分别从 r8、r9 源码根目录执行 `go build -trimpath -o /path/to/对应版本 .`。再在 r9 源码根目录运行 `python3 -B checks/upgrade_state.py /path/to/r8 /path/to/r9`。此测试在临时目录创建私有状态，验证修改后的密码、密钥、设置、订阅开关、自动观察、手动规则和旧版备份恢复，不读取生产配置。

在已准备固定规则快照的环境执行 `ADSHIELD_LIST_DIR=/path/to/fixtures go test -run '^$' -bench='TwoFeeds|Lookup100K' -benchmem -count=3 ./engine`。TwoFeeds 每个子测试重复查询一个域名，主要衡量缓存已命中的决策开销。快照版本见 RULE-SHA256SUMS。订阅变化可能改变个别基准域名的预期结果。

## 单设备 DNS 接入复验

`lan_vm.py` 通过本机 socketpair 连接两台临时 OpenWrt 客机，使用原始安装包。没有桥接网卡或生产网络入口。准备好 VM_IMAGES、QEMU_X86、QEMU_ARM 和 Go 工具链后，从仓库根目录执行。

```sh
python3 -B checks/lan_vm.py ../assets-r9/adshield_0.1.0-r9_x86_64.ipk
python3 -B checks/lan_vm.py ../assets-r9/adshield-aarch64_generic-0.1.0-r9.apk
```

客户端使用 OpenWrt 24.10.5 x86_64，路由器按文件名选择 24.10.5 IPK 或 25.12.0 APK。脚本只在临时客机内设置测试域名与地址。核对选中与未选中的来源、私网监听访问限制、UDP/TCP、白名单优先、退出接入以及配置文件校验。外部 DNS 地址使用隔离的文档示例地址。

## dnsmasq 双栈接入复验

沿用上面的双客机环境。用各架构实际文件替换示例路径。额外的上游变化测试使用 x86_64 IPK。

```sh
python3 -B checks/lan_vm.py ../assets-r9/adshield_0.1.0-r9_x86_64.ipk --dns-link --loss
python3 -B checks/lan_vm.py ../assets-r9/adshield-aarch64_generic-0.1.0-r9.apk --dns-link
```

检查接入前后计数、双栈 UDP/TCP 查询、白名单、异常拒绝、撤销和配置文件校验。双机结果不代表实际手机 App 或电脑浏览器。
