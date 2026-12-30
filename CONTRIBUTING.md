# 参与贡献 · Contributing

感谢你对 **LastHop** 的关注！本项目遵循 [GitHub Flow](https://docs.github.com/en/get-started/using-github/github-flow) 短分支与 PR 协作模式，主分支 `main` 应始终保持可构建、可测试。

## 开始之前

1. 先搜索已有 [Issues](https://github.com/paperlc/LastHop/issues) 和 [Pull Requests](https://github.com/paperlc/LastHop/pulls)，避免重复工作。
2. 新功能、缺陷修复或上游 Clash Verge Rev 版本兼容升级，请先提交或认领 Issue，写明复现步骤、验收标准与回退方式；小型文档或拼写修正可直接发起 PR。
3. 外部贡献者请先 Fork 仓库，配置 `upstream` 指向 `paperlc/LastHop`，并在独立短分支上开发（分支命名：`feat/<id>-<slug>`、`fix/<id>-<slug>`、`docs/<id>-<slug>`、`chore/<id>-<slug>`）。
4. 如需本地联调重编译版，请将 Clash Verge Rev 源码克隆到本仓库**外部的独立目录**（如 `../verge`），切勿将其提交历史合入本仓库。

## 仓库目录结构

- `core/`：两版共用的链式出口注入脚本（`chain.js`）、单元测试与 Go 内嵌桥接（`embed.go`）。
- `panel/`：轻量版 **LastHop Panel**（Go 本地服务、`panel/ui/` 离线前端、`panel/window_*.go/.m/.c` 系统 WebView 窗口外壳与 `panel/launcher/` macOS 打包脚本）。
- `verge/`：重编译版 **LastHop for Clash Verge** 侧栏集成源码、补丁脚本与测试。
- `installer/`：重编译版 Rust 可逆安装与卸载器（`lasthop-setup`）。
- `docs/images/`：README 使用的脱敏界面截图。
- `licenses/`：第三方完整许可文本。

## 本地构建与测试

### 轻量版（LastHop Panel）

环境要求：Go 1.24+、Node.js 24+；macOS 需要 Xcode Command Line Tools（clang 编译 WKWebView 外壳），Linux 需要 gcc（编译 dlopen 外壳，运行时再加载 GTK3 / WebKitGTK），Windows 构建为纯 Go（WebView2）。

```sh
# 1. 构建离线前端（产物位于 panel/ui/dist，不提交）
npm --prefix panel/ui ci
npm --prefix panel/ui run build

# 2. 运行 Go 与 Node 测试
go vet ./...
go test ./...
node --test core/chain.test.mjs verge/view.test.mjs verge/install.test.mjs

# 3. 编译当前平台二进制（默认弹出系统 WebView 独立窗口；加 --browser 可回退浏览器）
go build -trimpath -o lasthop-panel ./panel
# Windows 隐藏控制台：go build -trimpath -ldflags="-s -w -H=windowsgui" -o lasthop-panel.exe ./panel
# 关闭 cgo 时（CGO_ENABLED=0）自动回退浏览器模式

# 4. 仅 macOS：组装 dist/LastHop.app
sh panel/launcher/macos.sh
```

### 重编译版（LastHop for Clash Verge + Rust 安装器）

基线固定为 Clash Verge Rev `v2.6.0`（提交 `a5f58a7f5a95eb59cba5e6b7bbe3bb858185c8fd`），需安装 Node.js 24、pnpm 12.29.0、Rust 1.100.1 及 Tauri 平台构建依赖：

```sh
git clone --branch v2.6.0 --depth 1 https://github.com/clash-verge-rev/clash-verge-rev.git ../verge
plugin_dir="$PWD"
node verge/install.mjs ../verge
cd ../verge
pnpm install --frozen-lockfile --ignore-scripts
pnpm run i18n:types
pnpm run prebuild
pnpm exec tauri build --config "$plugin_dir/verge/bundle.json"
```

卸载上游补丁可运行 `node verge/install.mjs ../verge --remove`。完整本地校验：

```sh
VERGE_SOURCE=../verge node --test core/chain.test.mjs verge/*.test.mjs
cargo test --locked --manifest-path installer/Cargo.toml
cargo clippy --locked --manifest-path installer/Cargo.toml --all-targets -- -D warnings
```

构建发布用 `lasthop-setup` 时需传入 `EXIT_PAYLOAD_SHA256`（`payload.bin` 的 SHA-256 十六进制值）。完整流水线见 [.github/workflows/build.yml](.github/workflows/build.yml)。

## 安全与提交红线

- **禁止提交敏感信息或构建产物**：个人代理地址、账号密码、订阅链接、真实 `Script.js`、备份文件（`*.chain-backup`）、签名密钥、`lasthop-panel` 二进制、`dist/`、`panel/ui/dist/`、`node_modules/` 与 `installer/target/`。
- **不破坏用户环境**：测试一律使用临时目录，不得修改真实用户的 Clash Verge 配置或系统网络开关。
- **严格离线与 CSP**：`panel/ui/` 不得引入任何 CDN、远程字体或远程脚本；`panel/main.go` 中的 CSP 保持 `script-src 'self'; style-src 'self'`，不得放宽为 `unsafe-inline` 或 `unsafe-eval`。
- **可逆性与兼容性保证**：保留 `Script.js` 内的 `// ChainPanel v1 begin` 区块格式与 `.clash-verge-exit` 状态目录以向后兼容；重编译版的安装与卸载必须成对验证，完整保留用户原有脚本、订阅与设置。

更多维护者发布与协作细节见 [AGENTS.md](AGENTS.md)。
