# Changelog

All notable changes to **LastHop** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed
- 出口 IP 检测不再只读 `mixed-port`：按 `mixed-port` → `port` → `socks-port` 顺序选择本地代理端口，自定义脚本路径时也尝试默认配置目录中的 `clash-verge.yaml`。

### Security
- 面板标准输出只打印本机地址（`http://127.0.0.1:<端口>/`），不再打印带随机访问令牌的完整链接。

### Added
- 面板偏好持久化：手动选择的主题与侧栏折叠状态记入 localStorage，重启后保留；未手动选择主题时仍跟随系统。
- 保存且启用链式代理后自动检测出口 IP（请求重启客户端时延迟 5 秒，否则 2 秒），无需再手动点击「检测」。
- 支持 `--script <路径>` 参数或 `LASTHOP_SCRIPT` 环境变量指定非默认位置的 `Script.js`（便携/自定义目录安装）；「规则与维护」页显示当前接管脚本路径。
- 有未保存更改时，关闭/刷新浏览器标签页、macOS 原生窗口点叉或按 Cmd+Q 会先弹确认，避免误丢编辑内容（Windows WebView2 窗口关闭钩子暂不支持）。
- 「规则与维护」页新增「复制诊断信息」，一键复制运行模式、脚本路径、出口 IP 与最近状态（不含令牌、密码与账号）。
- macOS 原生窗口记住上次的窗口尺寸与位置；Windows 原生窗口启动时清理 WebView2 网络/GPU 缓存目录，避免用户数据目录持续膨胀。
- 前端新增 Vitest 单元测试（出口整行解析、密码保留规则、地址与端口校验、API 请求封装），CI 增加 `npm test`。

### Changed
- 面板界面改为按需加载 Element Plus 组件与样式：JS 从 1017 kB 降到 350 kB，CSS 从 384 kB 降到 105 kB，交互与外观不变。
- 内嵌界面资源改为预压缩 gzip 存储，服务端按 `Accept-Encoding` 直接返回压缩内容（不支持的客户端自动解压）：内嵌资源从约 1.4 MB 降到 134 kB，macOS 与 Windows 可执行文件各减小约 1.25 MB。
- 前端 API 请求封装与出口解析/校验逻辑从 `App.vue` 拆分为独立模块，行为不变。
- 「未保存更改」状态改为按当前表单与已保存值的差异实时计算，切换出口或取消新建后不再残留过期标记。
- 出口列表与「规则与维护」视图从 `App.vue` 拆分为 `ExitList.vue`、`ManagePanel.vue` 独立组件。
- 保存后的自动出口检测支持定时器清理（重新保存/加载/卸载时取消旧任务）并在首次未连通时 3 秒后自动重试一次。

## [0.4.2] - 2027-01-01

### Fixed
- 修复 Windows 上界面发糊：面板进程此前未声明 DPI 感知，Windows 会对整个窗口做位图拉伸。现在创建窗口前声明 Per-Monitor V2（旧系统逐级回退），并按系统 DPI 换算窗口与最小尺寸、限制在工作区内，避免小屏或高缩放下窗口被挤出屏幕。
- 修复原生窗口四周留白：界面此前固定为 1040×630 的居中卡片，窗口放大后只有中间一块可操作。现在原生窗口模式下界面铺满整个窗口，浏览器模式（`--browser`）仍保留卡片样式。

## [0.4.1] - 2026-12-30

### Fixed
- 修复遗留的 `panel.state` 进程号在 macOS 上被误判为仍在运行的问题：`os.Process.Signal(0)` 对已结束进程返回 `os.ErrProcessDone` 而非 `ESRCH`，会导致启动时无法弹出窗口、转而用浏览器打开失效链接并退出。现在会正确清理失效状态并正常打开窗口，补充了回归测试。

## [0.4.0] - 2026-12-30

### Added
- LastHop Panel 默认改为独立应用窗口：macOS 使用系统 WKWebView，Windows 使用 WebView2，Linux 运行时动态加载 GTK3 + WebKitGTK；界面仍为原有离线 Vue 页面。
- 新增统一应用图标（青色渐变圆角方块 + 双节点连接标志，矢量源文件位于 `panel/launcher/icon.svg`）：macOS 打包 `AppIcon.icns`，Windows 内嵌 `.ico` 资源并设为窗口图标，Linux 内嵌 PNG 并设为 GTK 窗口图标。
- 关闭窗口即完全退出进程并清理 `panel.state`；再次启动时若面板已在运行，会通过 `/activate` 把已有窗口提到前台。
- 保留 `--browser` 参数回退默认浏览器；无图形环境或缺少 WebView 运行库时也会自动回退。

### Changed
- 原生窗口模式下生命周期跟随窗口，不再使用 30 分钟空闲自动退出；浏览器模式保持原行为，界面文案区分「退出应用 / 退出面板」。
- CI 与发布工作流按平台启用 cgo（macOS / Linux）或纯 Go WebView2（Windows），并补充 go-webview2、go-winloader、WebView2 SDK 与 golang.org/x/sys 许可声明。

## [0.3.1] - 2026-12-30

### Fixed
- Sequenced `verge-sidebar` after `panel-macos` in `.github/workflows/build.yml` so macOS runner concurrency never cancels queued builds at 15 minutes.
- Split Release publication into two stages: all 5 `LastHop-Panel` binaries (macOS arm64/amd64, Windows amd64/arm64, Linux amd64) are published within ~2 minutes, and `LastHop-Verge` sidebar packages are attached automatically upon Tauri build completion.

## [0.3.0] - 2026-12-30

### Added
- Pre-assembled, ad-hoc signed `LastHop.app` directly bundled inside `LastHop-Panel-macos-arm64.zip` and `LastHop-Panel-macos-amd64.zip` for double-click launch without running shell scripts.
- Added `LastHop-Panel-windows-arm64.zip` release artifact alongside `windows-amd64` and `linux-amd64`.
- Automated formal GitHub Releases with direct per-platform download tables, Gatekeeper/SmartScreen guidance, and SHA-256 verification commands.

### Fixed
- Fixed Windows CRLF line-ending mismatch in `verge/install.mjs` that broke the Windows Clash Verge sidebar build (`LastHop-Verge-windows-x64.zip`), with a dedicated CRLF unit test in `verge/install.test.mjs`.
- Updated `.github/workflows/ci.yml` to run the Rust installer tests and Clippy on a `macos-latest` + `windows-latest` matrix matching supported platforms.

## [0.2.0] - 2026-12-30

### Changed
- **Project renamed to LastHop** (`Static Exit Node Chaining for Clash Verge Rev`):
  - Lightweight edition renamed to **LastHop Panel** (`lasthop-panel` / `LastHop.app` / `LastHop-Panel-<os>-<arch>.zip`).
  - Recompiled sidebar edition renamed to **LastHop for Clash Verge** (`lasthop-setup` / `LastHop-Verge-<target>.zip`).
  - Preserved internal `Script.js` block markers (`// ChainPanel v1 begin` / `end`), `.clash-verge-exit` backup state directory, and `Script.js.chain-backup` naming for seamless backward compatibility.
- Upgraded GitHub Releases pipeline with structured bilingual release notes, versioned source archives, and `.github/release.yml` category definitions.

## [0.1.0] - 2026-12-30

### Added
- **Lightweight standalone edition (`panel/`)**: Go local loopback server (`127.0.0.1` + random token + strict CSP) with embedded offline Vue 3 + TypeScript + Element Plus horizontal-vertical master-detail UI, collapsible sidebar, collapsible credentials/import panels, exit IP verification, and macOS `.app` launcher.
- **Recompiled sidebar edition (`verge/` & `installer/`)**: Clash Verge Rev `v2.6.0` sidebar integration and Rust reversible installer/uninstaller with SHA-256 integrity checks.
- **Shared core (`core/chain.js`)**: Rule-preserving exit node chaining keeping `DIRECT`, `REJECT`, manual selectors, and `url-test` auto groups intact.
- **Open-source scaffolding**: MIT `LICENSE`, `THIRD_PARTY_NOTICES.md`, `CONTRIBUTING.md`, `SECURITY.md`, GitHub Issue Forms, and automated PR/push CI workflow.
