<div align="center">

# LastHop

**为 [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) 固定最后一跳静态出口 IP**

换前置节点、开自动测速、更新订阅时，最终出口 IP 始终保持不变，原有分流规则完整保留。

[![License: MIT](https://img.shields.io/badge/License-MIT-0d9488.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/paperlc/LastHop?label=Release&color=0d9488)](https://github.com/paperlc/LastHop/releases/latest)
[![CI](https://github.com/paperlc/LastHop/actions/workflows/ci.yml/badge.svg)](https://github.com/paperlc/LastHop/actions/workflows/ci.yml)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Windows%20%7C%20Linux-555.svg)](https://github.com/paperlc/LastHop/releases/latest)

[下载安装](#快速开始) · [为什么用 LastHop](#为什么需要-lasthop) · [技术路线](#技术路线) · [常见问题](#常见问题) · [参与贡献](CONTRIBUTING.md)

<br />

<img src="docs/images/panel-light.png" alt="LastHop Panel 主界面预览" width="880" />

</div>

---

## 为什么需要 LastHop？

日常使用 Clash Verge Rev 时，你经常需要一边借助高速前置节点保证连通与速度，一边为 AI 服务、账号安全或跨境业务保持一个**固定、纯净的静态住宅/机房出口 IP**。

传统做法是在配置文件里手动维护 `dialer-proxy`：每次换节点、切换自动测速组，或者更新机场订阅，链式配置都会被覆盖或失效，还容易误伤原本的直连（`DIRECT`）与广告拦截（`REJECT`）规则。

**LastHop 将「前置加速线路」与「最终落地出口」彻底解耦**：

| 流量类型 | 关闭 LastHop | 开启 LastHop |
| --- | --- | --- |
| 直连 (`DIRECT`) / 拒绝 (`REJECT`) | 按原规则直连或拦截 | **完全不变** |
| 手动选择任意节点 A | `A → 目标` | `A → 静态出口 → 目标` |
| 自动测速组选中节点 B | `B → 目标` | `B → 静态出口 → 目标` |

你只需要在 LastHop 中配置好静态出口（支持 `SOCKS5` / `HTTP` / `HTTPS`），之后在 Clash Verge 中照常切换节点、使用自动测速或更新订阅，无需再反复改动配置。

---

## 核心特性

- **分流无损**：规则及规则目标名称保持不变，原有直连与拒绝规则不受影响；全局模式保留原策略组结构，局部模式仅重写选中的组。
- **按组局部启用**：可让 AI、电商等指定策略组单独经过静态出口，其他代理流量继续使用原线路。
- **一次配置，长期沿用**：切换前置节点、自动测速组或更新订阅时，只要节点或局部组名仍存在，静态出口就会自动跟随生效。
- **多出口高效管理**：支持保存多个静态出口一键切换、整行粘贴 `地址:端口:账号:密码` 自动拆分、保留已存密码、实时检测当前实际出口 IP。
- **双形态可选**：
  - **LastHop Panel（推荐）**：独立轻量桌面面板，默认用系统 WebView 弹出自己的应用窗口（关闭窗口即退出），**不修改官方 Clash Verge 客户端**，支持 macOS、Windows 与 Linux。
  - **LastHop for Clash Verge（进阶）**：直接在客户端侧栏内置「出口」页面，附带可逆安装与卸载工具。
- **纯本地、可回退**：所有界面与逻辑完全离线，不请求任何外部资源；修改配置前自动备份原脚本，随时可一键移除并还原。

---

## 快速开始

> 使用前请先安装并运行过一次官方 **Clash Verge Rev**，且至少加载过一次订阅。

### 方式一：轻量版 LastHop Panel（推荐）

不改动官方客户端，开箱即用。前往 **[Releases 页面](https://github.com/paperlc/LastHop/releases/latest)** 下载对应平台压缩包并解压：

| 平台 | 下载文件 | 启动方式 |
| --- | --- | --- |
| **macOS (Apple Silicon / Intel)** | `LastHop-Panel-macos-arm64.zip` / `amd64.zip` | 直接双击压缩包内的 **`LastHop.app`**，弹出独立应用窗口 |
| **Windows (64 位 / ARM64)** | `LastHop-Panel-windows-amd64.zip` / `arm64.zip` | 直接双击 **`lasthop-panel.exe`**，弹出独立应用窗口（系统 WebView2，无控制台黑框） |
| **Linux (64 位)** | `LastHop-Panel-linux-amd64.zip` | 终端运行 `./lasthop-panel`，弹出独立窗口（需 GTK3 + WebKitGTK，缺失时自动回退浏览器） |

> 如需改用默认浏览器打开，可附加参数 `--browser`（例如远程或无图形环境）。应用窗口点左上角叉号即完全退出进程，再次双击图标可重新打开；窗口已开着时重复双击只会把已有窗口提到前台。

**四步上手：**

1. 启动 LastHop 后会自动弹出独立应用窗口（不再占用浏览器标签页）；
2. 点击「添加」，逐项填写或使用「整行导入」（`地址:端口:账号:密码`），确认协议（SOCKS5 / HTTP / HTTPS）；
3. 选择「全部代理节点」，或选择「仅指定策略组」并每行填写一个准确组名，再点击「保存配置」（macOS 可勾选「保存后重启 Clash」自动生效；Windows / Linux 重新加载订阅或重启客户端即可）；
4. 全局模式照常选节点或自动测速；局部模式在对应的 `⟦前置⟧` 组中选择原线路，然后点击左侧栏「检测」确认实际出口 IP。

### 方式二：重编译版 LastHop for Clash Verge（侧栏内置）

适合希望直接在 Clash Verge 侧栏操作出口的用户（当前基线为 Clash Verge Rev `v2.6.0`，提供 macOS Apple Silicon 与 Windows x64 实验包）：

1. 完全退出所有 Clash Verge 进程，解压对应平台的 `LastHop-Verge-*.zip`；
2. 运行 `lasthop-setup`（Windows 为 `lasthop-setup.exe`），核对路径后输入 `INSTALL`（安装器会自动备份原官方应用）；
3. 照常打开 Clash Verge，在侧栏「出口」页面管理静态出口；
4. 需要还原或**升级官方 Clash Verge 前**，完全退出客户端，再次运行 `lasthop-setup` 输入 `REMOVE` 即可恢复原版。

---

## 技术路线

LastHop 由三个解耦模块组成，轻量版与侧栏版共用同一套核心链路脚本与配置格式，可无缝切换：

```mermaid
flowchart LR
    U["用户应用流量"] --> R{"Clash Verge 规则分流"}
    R -- "DIRECT / REJECT" --> D["按原规则直连或拦截"]
    R -- "代理策略组 / 自动测速" --> H["前置加速节点"]
    H -- "dialer-proxy 链式转发" --> E["LastHop 静态出口"]
    E --> T["目标网站（看到固定出口 IP）"]
```

- **共享核心（`core/`）**：利用 Clash Verge 的全局扩展脚本机制，全局模式将原显式节点重命名为内部前置跳点，并以原节点名建立静态出口；局部模式只为选中组建立前置副本，再用原组名指向绑定该前置组的静态出口。两种模式都不改分流规则或用户原脚本。
- **轻量面板（`panel/`）**：Go 编写的单文件本机服务，内嵌 Vue 3 + TypeScript + Element Plus 构建的离线前端；默认通过系统 WebView（macOS WKWebView、Windows WebView2、Linux WebKitGTK）弹出独立应用窗口，关闭窗口即退出进程，传 `--browser` 可回退默认浏览器；仅监听 `127.0.0.1` 并校验启动随机令牌与严格 CSP，无常驻后台。
- **侧栏集成与安装器（`verge/`、`installer/`）**：面向固定上游版本的轻量 UI 补丁，配合 Rust 编写的可逆安装器，在替换与卸载前后全程校验文件摘要与脚本完整性，避免误改用户数据。

---

## 常见问题

<details>
<summary><strong>macOS 首次打开提示「无法验证开发者」或「已损坏」？</strong></summary>

开源发布包暂未购买商业 Apple 开发者公证。解压后在终端对 `LastHop.app` 执行一次：

```sh
xattr -cr LastHop.app
```

随后再次双击打开即可（或在「系统设置 → 隐私与安全性」中点击「仍要打开」）。Windows 首次运行如遇 SmartScreen 提示，点击「更多信息 → 仍要运行」。

</details>

<details>
<summary><strong>切换节点、自动测速或更新订阅后需要重新配置吗？</strong></summary>

出口配置保存在 Clash Verge 的全局扩展脚本中，换节点、自动测速组切换或更新订阅时会自动沿用当前启用的静态出口。局部模式要求所选策略组名称仍存在；订阅删除或改名这些组后，需要在面板中同步修改。

</details>

<details>
<summary><strong>为什么开启后节点延迟显示变高了？</strong></summary>

开启链式出口后，测速走的是「前置节点 → 静态出口 → 目标」的完整链路延迟，客户端显示的延迟会反映真实端到端耗时。

</details>

<details>
<summary><strong>为什么启动后弹出了浏览器而不是应用窗口？</strong></summary>

以下情况会自动回退到默认浏览器打开，功能不受影响：

- 启动时传入了 `--browser` 参数；
- Windows 缺少 WebView2 运行时（安装 Microsoft Edge WebView2 Runtime 即可）；
- Linux 缺少 GTK3 / WebKitGTK（安装 `libgtk-3-0` 与 `webkit2gtk` 4.0 / 4.1 运行库即可）；
- 当前系统为无图形环境或构建时关闭了 cgo。

</details>

<details>
<summary><strong>如何临时关闭或彻底卸载还原？</strong></summary>

- **临时停用**：关闭左侧栏「链式代理」开关并保存，原有出口列表会保留，流量立即恢复走原订阅。
- **彻底移除**：在「规则与维护」中点击「移除配置并恢复原脚本」，即可清除 LastHop 区块并恢复你原本的全局脚本。

</details>

<details>
<summary><strong>有哪些使用范围与隐私限制？</strong></summary>

- 当前验证范围为显式节点列表与 TCP 流量；动态 `proxy-providers`、`include-all` 与 UDP 暂不在支持范围内。
- 局部模式需手动填写准确策略组名，不支持同时选择相互嵌套的组；引用选中组的上层策略也会经过静态出口。
- 出口代理凭据保存在本机 Clash Verge 配置脚本及自动备份中，请勿公开分享这些文件；普通 HTTP / SOCKS5 协议本身不提供到出口的 TLS 加密。
- 更多安全设计边界与漏洞报告方式见 [SECURITY.md](SECURITY.md)。

</details>

---

## 开发与参与贡献

欢迎通过 [Issues](https://github.com/paperlc/LastHop/issues) 反馈问题、提出建议或提交 Pull Request。

- **本地构建轻量版**：需 Go 1.24+ 与 Node.js 24+，运行 `npm --prefix panel/ui ci && npm --prefix panel/ui run build`、`go test ./...` 及 `go build -trimpath -o lasthop-panel ./panel`（默认启用 cgo 编译系统 WebView 窗口；Linux 构建只需 gcc 与 libdl，GTK/WebKitGTK 在运行时动态加载；`CGO_ENABLED=0` 构建自动回退浏览器模式）。
- **完整构建流程、重编译版环境与协作规范**：请参阅 [CONTRIBUTING.md](CONTRIBUTING.md) 与 [CHANGELOG.md](CHANGELOG.md)。

---

## 许可证与致谢

- 本项目源码基于 [MIT License](LICENSE) 开源。
- 第三方开源组件许可及重编译版所涉上游 [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev)（GPL-3.0）合规声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
