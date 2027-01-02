# 广告卫士 AdShield

面向 Linux ARM64 的独立 DNS 过滤服务，包含控制台、规则订阅、全局黑白名单、查询日志和确认式在线升级。

**当前版本为 4.0.1。** 下载时请核对发行版名称、架构和 SHA-256。

[正式发行版与安装包](https://github.com/hofu337/AdShield/releases) · [接入说明](docs/network.md) · [验证记录与限制](docs/verification.md) · [源码与第三方许可](docs/sources.md)

## 安装

ARM64 OpenWrt / iStoreOS 使用独立 .run 安装包，需要 SSH 管理员权限及兼容的 procd 环境。安装只部署 AdShield 程序、独立配置、服务账号和启动项。设备需要有效根证书，下载工具、sha256sum、ubus、jsonfilter 及基础服务工具应已可用。

从正式发行版下载对应的 .run 和 SHA256SUMS。下面命令用于 4.0.1。

    version=4.0.1
    base="https://github.com/hofu337/AdShield/releases/download/$version"
    pkg="AdShield-$version-linux-arm64.run"
    wget -O "$pkg" "$base/$pkg"
    wget -O SHA256SUMS "$base/SHA256SUMS"
    awk -v p="$pkg" '$2==p' SHA256SUMS > selected.sha256
    test "$(wc -l < selected.sha256 | tr -d ' ')" = 1
    sha256sum -c selected.sha256 &&
    sh "$pkg" check &&
    sh "$pkg" install

也可使用 curl -fL -o 文件名 下载地址。普通 Linux ARM64 使用独立归档，校验后解压，将 config 目录作为 -data 参数启动 ./adshield，由管理员选择守护方式。实际控制台地址可通过 adshield -console 查看。

## 首次使用

控制台默认免密直连。系统设置保留密码登录开关、账号密码、软件更新和语言设置。免密模式适合受信网络。

默认仅启用 HaGeZi，按照内存预算选择等级。国内、自定义、安全浏览和家长控制规则分别管理。启动后请核对有效规则数与更新时间，失败时页面显示原因、下次重试时间及保留的规则数量。

上游由管理员填写。留空时，命中的域名可拦截，其他查询返回解析失败。只有到达 AdShield 监听地址的查询会被处理。设置指南显示实际监听地址与私网接口，接入前请核对转发器、其他代理及加密 DNS 配置。

## 过滤与设置

全局白名单和例外优先，保留完整域名验证、40 位哈希筛选、请求及响应 CNAME 复查。自定义规则支持域名、hosts、明确子树与例外语法。DNS 重写为完整域名到 IP 或 CNAME，服务拦截按选中的域名清单执行。

安全浏览与家长控制使用独立 HaGeZi 分类订阅，实际保护取决于规则加载状态。安全搜索使用搜索服务的限制域名。普通 DNS、DoH、DoT、DoQ 查询共用过滤引擎。启用加密监听前，请在 state 中放置有效 tls.crt 与 tls.key，限制为私网或回环地址。私钥应仅允许服务账号读取。

客户端排行依赖实际来源。转发器隐藏终端身份时，页面只能统计转发器。暂停功能依赖可靠的来源身份。

DHCP 页面检测本机监听并导出 Kea DHCPv4 配置。Kea 是独立依赖，部署和启停由管理员核对现有 DHCP 服务后完成。

统计使用实际完成的请求，解析错误单独计数。接口接收速率和 DNS 耗时缺少样本时显示暂无数据。分时统计及查询日志存于内存，重启清空排行，累计计数单独保存。高基数达到内存限额后，缺少完整数据的排行显示暂无数据。日志条数上限和保留时间同时生效，运行与审计日志另按大小轮替压缩。

## 升级与回滚

4.0.0 用户可在顶部软件更新或系统设置检查正式版，确认后才会安装。更新校验 SHA-256、备份程序及配置，重启检查健康状态，失败自动回滚。

命令行升级使用正式版独立归档及对应校验文件。

已安装的 OpenWrt 实例应先停用服务，使用服务账号模式升级，再启动并等待最终进程健康。

    /etc/init.d/adshield stop
    upgrade_result=0
    adshield -service -upgrade 4.0.1 -archive ./adshield-4.0.1-linux-arm64.tar.gz -sums ./SHA256SUMS || upgrade_result=$?
    /etc/init.d/adshield start
    for attempt in $(seq 1 60); do
        adshield -health && break
        sleep 2
    done
    adshield -health
    test "$upgrade_result" -eq 0

普通 Linux 的独立目录实例使用对应的数据目录参数及管理员自己的守护方式。

升级前请保留整个配置目录与已有 .bak。升级保留配置、订阅选择、黑白名单和密码。控制台备份用于服务偏好及过滤策略，证书、私钥和其他配置文件应随整个配置目录另行备份。

多代理环境请先停用准备替换的 DNS 服务，核对监听与残留转发规则，再启用新服务。国内外广告规则可统一在 AdShield 管理，代理侧重复拦截由管理员按实际链路调整。

## 卸载

使用同一正式版安装包卸载独立服务，默认保留配置及名单。

    sh ./AdShield-4.0.1-linux-arm64.run uninstall

自行部署的普通 Linux 服务应先停止进程，再移除程序与对应启动项。删除配置或历史备份前，请先核对目录和清单。

## 开源许可

AdShield 原有代码保留 MIT 声明。链接 GPLv3 的 urlfilter 后，组合程序按 GPLv3 分发。正式附件同时提供对应源码、构建脚本、依赖清单及许可。引用代码的原作者声明保留于源码和 licenses，详见来源记录。
