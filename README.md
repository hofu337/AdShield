# AdShield 独立 DNS 过滤服务

AdShield 只处理发到自身监听地址的 DNS 查询。随包提供本地黑白名单，支持 UDP、TCP、A 和 AAAA 查询。程序不修改系统解析器、DHCP 或防火墙，不重启其他服务，也不自动下载规则。

## 安装

面向带 procd 的 Linux ARM64（aarch64）环境。将可信来源的 `.run` 和配套 `SHA256SUMS` 放在同一目录，使用 root 执行以下命令。

```sh
sha256sum -c SHA256SUMS && sh ./AdShield-0.3.0-linux-arm64.run
```

安装器离线校验后部署程序和初始配置，创建或复用低权限服务账号，启用开机启动并立即运行。命令末尾加 `check` 可只检查包与配置，不占用端口。旧插件、非托管配置目录或已安装的服务会阻止覆盖。请保留旧版备份，此包不迁移旧版配置，也不会撤销设备上已有的网络设置。

## 手动配置

配置文件为 `/etc/adshield/adshield.conf`，以下是出厂内容。

```ini
listen=127.0.0.1:5354
upstream=
```

- **默认只在本机监听。** 可选一个回环或私网 IP，端口范围为 1024 至 65535。UDP 和 TCP 同时绑定此地址。更改监听地址后仅重启 AdShield。
- **上游默认为空。** 此时黑名单仍生效，其余请求（包括白名单）返回 `SERVFAIL` 并记录 `NO_UPSTREAM`。需解析普通域名时，由管理员在等号后填入一个可用的 `IP:端口` 或 `[IPv6]:端口`。保留两行配置，避免上游直接或间接转回本服务。
- 在 `/etc/adshield/allow.txt` 和 `/etc/adshield/block.txt` 中每行写一个域名。白名单优先，两份名单均匹配子域名，支持 hosts 格式与 `||example.org^`。每份至少一条有效规则。初始黑名单只含一个测试域名和三个广告域名，可按需扩充。
- 保存时保留文件属主、组与权限（`root:adshield`、`0640`），建议在同一目录写好临时文件再改名替换。上游与两份名单一起重载，校验失败时进程继续使用上一份有效配置。重启前请修正磁盘上的错误。

```sh
adshield -check && /etc/init.d/adshield reload_rules
/etc/init.d/adshield stats
logread -e adshield | tail -10
```

如已安装 dig，可在本机直接验证黑名单，无需设置上游。

```sh
dig @127.0.0.1 -p 5354 ads.example.com A +short
dig @127.0.0.1 -p 5354 ads.example.com AAAA +tcp +short
```

预期分别为 `0.0.0.0` 与 `::`。服务只统计本进程收到的有效请求，重启后清零。`requests` 是请求数，`total` 是拦截数，`allowed` 是白名单放行数，`unmatched` 是未命中数，失败另计入 `dnsErrors`。请求数为零时先确认测试是否发到监听地址。超时记为 `TIMEOUT`，上游拒绝记为 `REFUSED`。

直连设备、使用其他解析器或加密 DNS 的应用可能不会向本服务发送请求。DNS 过滤也无法按页面元素区分同一域名下的内容。

## 管理与卸载

```sh
/etc/init.d/adshield status
/etc/init.d/adshield restart
sh ./AdShield-0.3.0-linux-arm64.run uninstall
```

卸载仅移除本安装器托管的程序和启动项，保留配置、名单及服务账号，供重新安装时使用。

## 构建与许可

使用 go.mod 指定的 Go 工具链和 Python 3，执行 `go test -race ./...` 和 `python3 build.py`。构建脚本仅生成 Linux ARM64 静态程序的单文件安装包和配套校验清单，输出到 `dist/`。

[MIT 许可](LICENSE) · [第三方许可](licenses/) · [上游 esp32-c3-adblock](https://github.com/M-Abozaid/esp32-c3-adblock) · [原始版权声明](engine/LICENSE.esp32-c3-adblock)
