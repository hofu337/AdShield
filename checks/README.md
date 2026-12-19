# AdShield 验收与复验

[最初的环境检测记录](original-checks.md)仅记录取得源码前的情况。[历史验证摘要](../docs/validation.md)和独立报告包记录 r3 结果。以下命令在项目根目录执行。

[r4 测试报告](../docs/compatibility.md)和[设备清单](../docs/devices.md)记录当前验证范围。[r3 安装器验证](../docs/ssh-validation.md)作为历史记录保留。

### r4 安装器复验

使用以下命令复验所有公开附件。虚拟机测试需要准备单独的 r4 附件目录和只包含这一版对象的 API 数组，保留原始文件名。虚拟机不连接外网，下载在客机内用本地文件回放，注入错误之前会实际运行包管理器。镜像与 QEMU 准备方式见下文。

```sh
python3 -B checks/verify_release_assets.py --report /tmp/adshield-r4-assets.json
curl -q -fsS https://api.github.com/repos/hofu337/AdShield/releases/tags/v0.1.0-r4 | python3 -c 'import json, sys; print(json.dumps([json.load(sys.stdin)]))' > r4.json
python3 -B checks/installer_vm.py 24.10.5 amd64 ../assets-r4 r4.json --fetch wget
python3 -B checks/installer_vm.py 25.12.0 arm64 ../assets-r4 r4.json --fetch curl --upgrade-from ../r3/packages
python3 -B checks/installer_vm.py SNAPSHOT amd64 ../assets-r4 r4.json --fetch wget --no-luci
```

对 24.10.5 和 25.12.0，`arch` 还可选 `armv7`、`mips`、`mipsle`，对应环境变量 `QEMU_ARMV7`、`QEMU_MIPS`、`QEMU_MIPSLE`。分别使用 armsr/armv7、malta/be 和 malta/le 的内核与 ext4 根文件系统。Malta 的 IDE 数据盘使用临时写时复制层。客机验证无网络路由，仅允许回环和处于关闭状态的内核虚拟 hwsim0。

滚动快照可能已更新。需要对应 [VM-SHA256SUMS](VM-SHA256SUMS) 的镜像，请勿绕过摘要校验。

## 本机测试

需要 Go、Python 3、dig、Node.js 22 或兼容版本。竞态检测需要主机 C 编译器。默认测试不会下载新的订阅内容。查看输出中的 SKIP，跳过的项目不计作实测通过。

```sh
go mod verify
go vet ./...
ADSHIELD_DIG=1 go test -count=1 -race -v ./...
go test -run '^$' -bench=Lookup100K -benchmem ./engine
(cd checks && python3 -B -m unittest -v)
node --test web/_test.mjs checks/browser.test.mjs
```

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
# 升级测试额外指定一份旧版 packages 目录
python3 -B checks/isolated_vm.py 25.12.0 amd64 ../packages --fixtures /absolute/path/to/fixtures
```

- 每个软件包根目录须包含对应的 SHA256SUMS。程序只读取目标格式和架构的唯一包。旧版 APK 未签名。升级验证请使用上方 installer_vm.py 的 --upgrade-from 参数。旧版 [openwrt_vm.py](openwrt_vm.py) 保留用于简化的 x86_64 冒烟测试。
- `--fixtures` 指向含 awa.txt 和 hgz.txt 的目录，须与 [RULE-SHA256SUMS](RULE-SHA256SUMS) 和客户机内置摘要完全相符。规则源会变化，交付保留订阅设置和摘要，未再分发第三方清单。缺少快照时省略该选项，程序会明确跳过订阅自动黑名单检查。报告中的六组安装及四组升级均加载了两份快照。
- 标准测试要求输出 ADSHIELD_GUEST_OK 和 ADSHIELD_VM_OK。外部模式只验证 Linux 可执行文件，要求 ADSHIELD_EXTERNAL_BINARY_OK。不会在 OpenWrt 运行爱快配套的 systemd 安装脚本。

## 核对本次交付的日志

将三份归档解压到同一个父目录后，在 qingyu-dns 运行以下命令。它会重新计算包摘要，核对日志与包、版本及关键测试标记的对应关系，再从日志导出实测值。它不能证明日志来源，也不代替重跑测试。

```sh
python3 -B checks/audit.py ../packages ../reports > measurements.csv
cmp measurements.csv ../reports/measurements.csv
```

## r4 升级兼容性与查找基准

使用相同主机工具链分别从 r3、r4 源码根目录执行 `go build -trimpath -o /path/to/对应版本 .`。再在 r4 源码根目录运行 `python3 -B checks/upgrade_state.py /path/to/r3 /path/to/r4`。此测试在临时目录创建私有状态，验证修改后的密码、密钥、设置、订阅开关、手动规则和旧版备份恢复，不读取生产配置。

在已准备固定规则快照的环境执行 `ADSHIELD_LIST_DIR=/path/to/fixtures go test -run '^$' -bench='TwoFeeds|Lookup100K' -benchmem -count=3 ./engine`。TwoFeeds 每个子测试重复查询一个域名，主要衡量缓存已命中的决策开销。快照版本见 RULE-SHA256SUMS。订阅变化可能改变个别基准域名的预期结果。
