# 来源、许可与整合记录

本次完整下载并查看两个指定仓库的受版本控制源码。

| 项目 | 核对提交 | 内容与采用方式 |
| --- | --- | --- |
| Adguard-Home-For-Magisk-Mod | 15ac70fb457c220d1e1f074624b35121a8432e3b | 核对规则源、GOODBYEADS 与配套例外表。复用已有的双表完整验证逻辑，保留 MIT 作者声明。Android、Magisk、WiFi 和防火墙脚本仅作审查材料。 |
| AdGuardHome | e5cfd23606c70f368a4a1c8ed4674ee839b2db88 | 核对请求与响应过滤、CNAME、重写、规则临时文件及统计代码。现有 urlfilter 依赖承担后缀与例外匹配，新增设置、协议、统计及页面在 AdShield 内增量实现。 |

控制台使用独立盾牌与绿色卡片样式。原项目品牌、推广元素和安装流程未作为页面资源引入。接入指南中的 Android 表示客户端平台。

[Magisk 项目许可证](https://github.com/liuzq2002/Adguard-Home-For-Magisk-Mod/blob/main/LICENSE) 为 MIT。[AdGuardHome 许可证](https://github.com/AdguardTeam/AdGuardHome/blob/master/LICENSE.txt) 为 GPLv3。现有 urlfilter 按其固定版本的 GPLv3 许可分发。MIT 声明与 GPLv3 条款均保留，组合二进制采用 GPLv3 分发条件。

对应源码归档包含项目文件、构建安装脚本及 Go 模块供应目录。依赖版本与摘要由 go.mod、go.sum 和 vendor/modules.txt 记录。第三方许可保留于 licenses 或供应目录。Go 标准库版权与 PATENTS 保留于发行包许可目录。

[项目源码](https://github.com/hofu337/AdShield) · [urlfilter 源码](https://github.com/AdguardTeam/urlfilter) · [quic-go 源码](https://github.com/quic-go/quic-go)
