# AdShield 升级前检查

本目录仅含独立验收工具。没有安装程序，不修改路由器配置。

## 本次实测

2026-12-16 在 Darwin ARM64、Python 3.9.6 上运行 inspect.sh，未找到 OpenWrt 发行信息、opkg、apk、dnsmasq 或 AdGuardHome 可执行文件。内存读取受限。unknown 表示无法确定，不能据此断言目标机器缺少组件。

运行 python3 -B -m unittest -v，4 组判定逻辑测试通过。测试输入是单元测试用例。另用两个本机回环端口执行失败路径检查，系统拒绝 dig 绑定套接字，28 项均返回 ERROR，程序退出码为 1。没有收到真实 DNS 应答，未验证成功路径。耗时字段包含 dig 进程启动时间，不能用作 DNS 性能基准。

尚未取得原项目。所有插件功能、平台构建、安装升级、回滚、性能与安全均未验证。

## 在隔离测试环境复验

在 OpenWrt 上用 sh inspect.sh 查看系统、架构、工具、内存及根分区信息。端口行只表示检测到绑定，不能判定进程归属。

在配有 Python 3 和 dig 的测试电脑上运行 verify.py。使用两个独立 DNS 服务，基准服务不做过滤，待测服务解析同一测试区。仅使用自管的静态测试区，避免 CDN 地址轮换和向公共服务器发送内部域名。确保 dig 用户配置未更改默认输出。

以 probe.test 为例，给下列七个名称分别配置固定的 A 和 AAAA 记录，地址均不得为全零。待测服务在隔离配置中应用下表规则，测试结束恢复原配置。

|相对名称|规则|预期|
|---|---|---|
|exact|精确黑名单|阻止|
|child.exact|无|放行|
|tree|黑名单，包含子域|阻止|
|child.tree|继承父域|阻止|
|safe.tree|精确白名单|放行|
|both|同时加入精确黑白名单|放行|
|other|无|放行|

以下示例假定基准和待测服务分别监听本机 5300 和 5301。按实际拒绝策略选用 nxdomain、nodata 或 zero。

```sh
python3 -B verify.py --reference 127.0.0.1 --reference-port 5300 --target 127.0.0.1 --target-port 5301 --zone probe.test --block nxdomain
```

每个名称分别检查 UDP 和 TCP 的 A、AAAA。PASS 仅表示应答符合所选策略。FAIL 表示与预期不符，INCONCLUSIVE 表示基准记录不合要求，ERROR 表示调用或解析异常。仅全部通过时退出码为 0。
