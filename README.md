# LastHop

**Static Exit Node Chaining for [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev)**

[![License: MIT](https://img.shields.io/badge/License-MIT-0d9488.svg)](LICENSE)
[![Clash Verge Rev](https://img.shields.io/badge/Clash%20Verge%20Rev-v2.6.0-blue.svg)](https://github.com/clash-verge-rev/clash-verge-rev)
[![CI](https://github.com/paperlc/change_your_exit_node/actions/workflows/ci.yml/badge.svg)](https://github.com/paperlc/change_your_exit_node/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/paperlc/change_your_exit_node?include_prereleases&label=Release)](https://github.com/paperlc/change_your_exit_node/releases)

在 Clash Verge Rev 中自由切换前置线路，同时将**最后一跳**固定到指定的静态出口 IP（SOCKS5 / HTTP / HTTPS）。换节点、用自动测速组或更新订阅时，无需重新填写出口，原有分流规则完整保留。

| 流量类型 | 关闭链式出口 | 开启链式出口 |
| --- | --- | --- |
| 直连 (`DIRECT`) / 拒绝 (`REJECT`) | 沿用原规则 | 沿用原规则 |
| 手动选择节点 A | `A → 目标` | `A → 静态出口 → 目标` |
| 自动测速组选中节点 B | `B → 目标` | `B → 静态出口 → 目标` |

---

## 目录

- [版本对比](#版本对比)
- [快速开始：轻量版 LastHop Panel（推荐）](#快速开始轻量版-lasthop-panel推荐)
- [快速开始：重编译版 LastHop for Clash Verge（测试版）](#快速开始重编译版-lasthop-for-clash-verge测试版)
- [仓库目录结构](#仓库目录结构)
- [开发者指南](#开发者指南)
- [限制与安全隐私](#限制与安全隐私)
- [变更日志与参与贡献](#变更日志与参与贡献)
- [许可证与致谢](#许可证与致谢)

---

## 版本对比

LastHop 同时提供两种形态，**共用 `core/chain.js` 以及 `profiles/Script.js` 中的同一段配置区块**（内部保留 `ChainPanel v1` 兼容标记），功能完全一致，可互换使用（同一时间请只用一种界面保存配置）：

| 版本 | 配置入口 | 是否改动官方客户端 | 支持平台 | Releases 产物 |
| --- | --- | --- | --- | --- |
| **轻量版 · LastHop Panel**（推荐） | 独立本机网页面板（单二进制，完全离线） | **否**，配合官方 Clash Verge Rev 使用 | macOS / Windows / Linux | `LastHop-Panel-<os>-<arch>.zip`（macOS 内含 `LastHop.app`） |
| **重编译版 · LastHop for Clash Verge** | 客户端侧栏内置「出口」页面 | **是**，通过可逆安装器替换并保留原件 | macOS arm64 / Windows x64（实验） | `LastHop-Verge-<os>-<arch>.zip` |

> 优先从 [GitHub Releases](https://github.com/paperlc/change_your_exit_node/releases) 下载并核对 `SHA256SUMS`。也可以 Fork 后在 **Actions → Build LastHop Release → Run workflow** 手动触发构建。

---

## 快速开始：轻量版 LastHop Panel（推荐）

不改动官方客户端，无需 Verge 源码或 Rust 环境。单个可执行文件内嵌 Vue 3 + Element Plus 离线界面，不访问任何远程静态资源。

1. 先正常运行过一次官方 Clash Verge Rev 并加载订阅，确认存在 `profiles/Script.js`。
2. 从 [Releases](https://github.com/paperlc/change_your_exit_node/releases/latest) 下载对应平台的 `LastHop-Panel-<os>-<arch>.zip` 并解压：
   - **macOS**：直接双击压缩包内的 **`LastHop.app`**（首次打开如遇未公证提示，在终端运行 `xattr -cr LastHop.app` 后重试）；
   - **Windows**：直接双击 **`lasthop-panel.exe`**（无控制台黑框；如遇 SmartScreen 提示点「更多信息 → 仍要运行」）；
   - **Linux**：运行 `./lasthop-panel`。
3. 浏览器会自动打开仅监听 `127.0.0.1`、带随机令牌的本地配置页（空闲 30 分钟后自动退出；终端也会打印访问链接）。
4. 在「静态出口」中点击「添加」，手动填写或使用「整行导入」（支持 `地址:端口:账号:密码`），核对 `SOCKS5 / HTTP / HTTPS` 协议后点击「保存配置」。
   - macOS 可勾选「保存后重启 Clash」自动生效；
   - Windows / Linux 请在客户端重新加载订阅或重启 Clash Verge。
5. 回到 Clash Verge「代理」页选择任意节点或自动测速组（规则模式可保留原分流），在左侧栏点击「检测」经本机 `mixed-port` 验证实际出口 IP。
6. 关闭「链式代理」开关会保留已存出口列表；在「规则与维护 → 移除配置」可彻底清除插件脚本区块并恢复原脚本。保存前会自动生成同目录备份 `Script.js.chain-backup`。

### macOS 图形启动器（`LastHop.app`）

Release 压缩包 `LastHop-Panel-macos-*.zip` 已直接附带预组装且 ad-hoc 签名的 **`LastHop.app`**。如需从源码自行组装，在仓库根目录执行：

```sh
sh panel/launcher/macos.sh
```

会在 `dist/` 下生成 `LastHop.app`：

- 未运行时双击弹出「启动 LastHop 面板？」系统对话框，确认后自动打开配置页；
- 已运行时双击弹出操作菜单，支持「打开配置页」或「停止面板」，不会重复启动第二个实例。

运行状态文件位于 `~/Library/Application Support/lasthop/panel.state`（权限 `0600`，仅含 PID 与本机链接，退出或收到终止信号时自动删除）。

---

## 快速开始：重编译版 LastHop for Clash Verge（测试版）

在 Clash Verge Rev 侧栏「代理」和「订阅」之间增加原生「出口」页面。安装器 `lasthop-setup` 在替换前自动备份原应用并记录 SHA-256 摘要，卸载时按摘要完整还原。

> 当前仅支持单用户标准路径：macOS Apple Silicon 官方签名的 `/Applications/Clash Verge.app`，以及 Windows x64 实验支持的 `%ProgramFiles%\Clash Verge\clash-verge.exe`（尚未实机验证）。便携版、自定义数据目录和多人共用安装暂不支持。

1. **前置准备**：先运行过官方版并备份重要配置；完全退出所有 Clash Verge 进程后解压 `LastHop-Verge-<target>.zip`（测试包无开发者签名/公证，系统可能拦截运行）。
2. **安装**：运行 `lasthop-setup`（Windows 为 `lasthop-setup.exe`），核对路径后输入 `INSTALL`。请保留安装包，**不要移动应用旁的 `.clash-verge-exit` 备份目录**。
3. **配置**：照常启动 Clash Verge，在侧栏「出口」添加并启用静态出口，随后回到「代理」选择前置线路。
4. **卸载与升级**：完全退出客户端，再次运行安装器并输入 `REMOVE`，即可永久清除插件脚本区块、恢复官方原版并清理备份目录。**升级官方 Clash Verge 前请务必先卸载插件**，避免触发完整性保护。

---

## 仓库目录结构

```text
.
├── core/                       # 两版共享的核心链式代理注入脚本
│   ├── chain.js                # 改写 proxies（前置节点 + dialer-proxy），保留分流与策略组
│   ├── chain.test.mjs          # Node.js 单元测试
│   └── embed.go                # 供 Go 模块编译期嵌入 chain.js
├── panel/                      # 轻量版：LastHop Panel
│   ├── main.go                 # 本地 HTTP 服务、令牌校验、CSP、单实例与重启逻辑
│   ├── config.go               # Script.js 区块解析、校验、备份与原子写入
│   ├── main_test.go            # HTTP 接口、安全头与启动器测试
│   ├── config_test.go          # 出口列表与开关状态测试
│   ├── ui/                     # Vue 3 + TypeScript + Vite + Element Plus 离线前端
│   └── launcher/               # macOS LastHop.app 组装脚本与 Info.plist
├── verge/                      # 重编译版：LastHop for Clash Verge 侧栏集成
│   ├── exit.tsx                # 侧栏「出口」页面组件
│   ├── exit-view.ts            # 节点列表视图适配（还原原协议显示、保留端到端延迟）
│   ├── install.mjs             # 上游源码幂等补丁 / 移除脚本
│   ├── bundle.json             # Tauri 打包配置覆盖
│   └── *.test.mjs              # 补丁与视图单元测试
├── installer/                  # 重编译版：Rust 可逆安装 / 卸载器 (lasthop-setup)
│   ├── Cargo.toml
│   └── src/
├── licenses/                   # 第三方完整许可文本（如 Element Plus）
├── .github/                    # CI、Release 构建、上游版本监测、Issue 表单与 PR 模板
├── go.mod                      # Go 根模块定义 (module lasthop)
├── LICENSE                     # MIT 开源许可证
├── THIRD_PARTY_NOTICES.md      # 第三方开源组件声明
├── CHANGELOG.md                # 版本变更记录
├── CONTRIBUTING.md             # 贡献指南
├── SECURITY.md                 # 安全模型与漏洞报告策略
└── AGENTS.md                   # 维护者与 AI 协作约定
```

---

## 开发者指南

### 构建与测试轻量版（LastHop Panel）

环境要求：Go 1.24+、Node.js 24+。

```sh
# 安装并构建离线前端（产物输出至 panel/ui/dist，不提交）
npm --prefix panel/ui ci
npm --prefix panel/ui run build

# 运行 Go 与核心脚本测试
go vet ./...
go test ./...
node --test core/chain.test.mjs verge/view.test.mjs

# 编译当前平台二进制
go build -trimpath -o lasthop-panel ./panel

# 仅 macOS：组装 dist/LastHop.app 图形启动器
sh panel/launcher/macos.sh
```

Windows 隐藏控制台窗口构建命令：

```sh
go build -trimpath -ldflags="-s -w -H=windowsgui" -o lasthop-panel.exe ./panel
```

### 构建与测试重编译版（LastHop for Clash Verge + Rust 安装器）

基线固定为 Clash Verge Rev `v2.6.0`（提交 `a5f58a7f5a95eb59cba5e6b7bbe3bb858185c8fd`）。需安装 Git、Node.js 24、pnpm 12.29.0、Rust 1.100.1 及 Tauri 平台构建依赖：

```sh
# 在独立目录克隆上游源码（切勿放进本仓库）
git clone --branch v2.6.0 --depth 1 https://github.com/clash-verge-rev/clash-verge-rev.git ../verge

plugin_dir="$PWD"
node verge/install.mjs ../verge
cd ../verge
pnpm install --frozen-lockfile --ignore-scripts
pnpm run i18n:types
pnpm run prebuild
pnpm exec tauri build --config "$plugin_dir/verge/bundle.json"
```

卸载上游源码补丁可运行 `node verge/install.mjs ../verge --remove`。完整本地测试命令：

```sh
VERGE_SOURCE=../verge node --test core/chain.test.mjs verge/*.test.mjs
cargo test --locked --manifest-path installer/Cargo.toml
cargo clippy --locked --manifest-path installer/Cargo.toml --all-targets -- -D warnings
```

构建 `lasthop-setup` 发布包时需将 `payload.bin` 的 SHA-256 十六进制值传入环境变量 `EXIT_PAYLOAD_SHA256`。完整双平台流水线见 [.github/workflows/build.yml](.github/workflows/build.yml)。

---

## 限制与安全隐私

- **协议与节点范围**：当前仅验证显式节点列表与 TCP。动态 `proxy-providers`、`include-all`、UDP 以及已存在的复杂代理链不在支持范围内。
- **本机隔离与离线 CSP**：LastHop Panel 仅监听 `127.0.0.1`，要求每次启动生成的随机令牌并校验 `Host` / `Origin`，响应头启用严格 CSP（`script-src 'self'; style-src 'self'`），前端资源全部内嵌，无任何外链请求。
- **明文凭据提醒**：静态出口账号密码以明文存储在本地 `Script.js`、生成配置与 `Script.js.chain-backup` 中，请勿公开分享；普通 HTTP / SOCKS5 协议本身不提供到出口节点的 TLS 加密。
- **无强制防泄漏保证**：手动选择内部前置节点、绕过 Clash 的进程或既有连接可能不经过静态出口。

详细安全模型与漏洞反馈方式请参阅 [SECURITY.md](SECURITY.md)。

---

## 变更日志与参与贡献

- 版本演进见 [CHANGELOG.md](CHANGELOG.md)。
- 欢迎提交 Issue 或 Pull Request！请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 了解分支规范、测试清单与提交红线。

---

## 许可证与致谢

- 本插件仓库源码采用 [MIT License](LICENSE) 开源。
- 第三方依赖许可及重编译版所涉上游 [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev)（GNU GPL v3.0）的再分发合规说明详见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
