# 参与贡献 · Contributing

感谢你对 **LastHop** 的关注！本项目遵循 [GitHub Flow](https://docs.github.com/en/get-started/using-github/github-flow) 短分支与 PR 协作模式，主分支 `main` 应始终保持可构建、可测试。

## 开始之前

1. 先搜索已有 [Issues](https://github.com/paperlc/change_your_exit_node/issues) 和 [Pull Requests](https://github.com/paperlc/change_your_exit_node/pulls)，避免重复工作。
2. 新功能、缺陷修复或上游 Clash Verge Rev 版本兼容升级，请先提交或认领 Issue，写明复现步骤、验收标准与回退方式；小型文档或拼写修正可直接发起 PR。
3. 外部贡献者请先 Fork 仓库，配置 `upstream` 指向 `paperlc/change_your_exit_node`，并在独立短分支上开发（分支命名：`feat/<id>-<slug>`、`fix/<id>-<slug>`、`docs/<id>-<slug>`、`chore/<id>-<slug>`）。
4. 如需本地联调重编译版，请将 Clash Verge Rev 源码克隆到本仓库**外部的独立目录**（如 `../verge`），切勿将其提交历史合入本仓库。

## 目录分工

- `core/`：两版共用的链式出口注入脚本（`chain.js`）、单元测试与 Go 内嵌桥接。
- `panel/`：轻量版 **LastHop Panel**（Go 本地服务、`panel/ui/` 前端与 `panel/launcher/` macOS 启动器）。
- `verge/`：重编译版 **LastHop for Clash Verge** 侧栏集成源码、补丁脚本与测试。
- `installer/`：重编译版 Rust 可逆安装与卸载器（`lasthop-setup`）。

## 开发与自检要求

提交 PR 前请在仓库根目录运行对应模块的测试：

```sh
# 1. 核心脚本与视图测试
node --test core/chain.test.mjs verge/view.test.mjs

# 2. 轻量版前端构建与 Go 测试
npm --prefix panel/ui ci && npm --prefix panel/ui run build
go test ./...
go vet ./...

# 3. Rust 安装器测试与静态检查
cargo test --locked --manifest-path installer/Cargo.toml
cargo clippy --locked --manifest-path installer/Cargo.toml --all-targets -- -D warnings
```

如需验证 `verge/install.mjs` 的安装与卸载幂等性，可指定本地上游源码目录：

```sh
VERGE_SOURCE=../verge node --test verge/install.test.mjs
```

## 安全与提交红线

- **禁止提交敏感信息或构建产物**：个人代理地址、账号密码、订阅链接、真实 `Script.js`、备份文件（`*.chain-backup`）、签名密钥、`lasthop-panel` 二进制、`dist/`、`panel/ui/dist/`、`node_modules/` 与 `installer/target/`。
- **不破坏用户环境**：测试一律使用临时目录，不得修改真实用户的 Clash Verge 配置或系统网络开关。
- **严格离线与 CSP**：`panel/ui/` 不得引入任何 CDN、远程字体或远程脚本；`panel/main.go` 中的 CSP 保持 `script-src 'self'; style-src 'self'`，不得放宽为 `unsafe-inline` 或 `unsafe-eval`。
- **可逆性与兼容性保证**：保留 `Script.js` 内的 `// ChainPanel v1 begin` 区块格式以向后兼容；重编译版的安装与卸载必须成对验证，只清理明确属于本插件的文件与配置区块，完整保留用户原有脚本、订阅与设置。

更多维护者发布与协作细节见 [AGENTS.md](AGENTS.md)。
