# 开发与复验

在项目根目录执行以下命令，Go 版本见 [go.mod](../go.mod)。订阅启用时运行程序会请求默认 HTTPS 规则源。请使用单独的空数据目录和可用的回环端口。

```sh
go mod download
go mod verify
go test -race ./...
go build -trimpath -o adshield .
./adshield -data ./private -web 127.0.0.1:8088 -dns 127.0.0.1:5354 -upstream 127.0.0.1:53
```

- [测试入口与隔离 VM](../checks/README.md)介绍可选的实时下载、DNS 验收、浏览器及外部模式测试。
- [SDK 完整构建](sdk.md)使用 [release.py](../packaging/release.py)生成 20 个部署归档、管理脚本和清单。
- [开源来源与许可清单](sources.md) · [工作区清理报告](cleanup.md)
- [项目许可证](../LICENSE)、[第三方许可](../licenses/)、[上游原始版权](../engine/LICENSE.esp32-c3-adblock)和[原仓库说明](original-README.md)均保留。移植来源为 [M-Abozaid/esp32-c3-adblock](https://github.com/M-Abozaid/esp32-c3-adblock/tree/263a907386bedfe6cdbb834227dbc0ce42c6c50c)。源码包不携带 ESP32 固件、路由器内核、SDK 归档、生产凭据或第三方动态订阅正文。
