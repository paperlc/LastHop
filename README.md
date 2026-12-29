# Clash Verge Exit · 出口插件

在 Clash Verge Rev 的「代理」和「订阅」之间增加「出口」页面。你在「代理」中选线路，在「出口」中固定最终 IP。换前置节点、换订阅或自动测速时，无需重新填写出口。

| 流量 | 关闭出口 | 开启出口 |
| --- | --- | --- |
| 直连、拒绝 | 沿用原规则 | 沿用原规则 |
| 手动选节点 A | A → 目标 | A → 静态出口 → 目标 |
| 自动选节点 B | B → 目标 | B → 静态出口 → 目标 |

## 使用

这是 **Clash Verge Rev 2.6.0** 的非官方插件。侧栏编译在客户端内，安装器保留原件，将预编译集成版安装到同一路径。日常只开原来的 Clash Verge 图标，侧栏常驻，开关沿用上次的选择。无需 Rust、Node、浏览器或额外服务。

## 安装和卸载（测试版）

仅针对标准路径、单用户环境。macOS Apple Silicon 需要官方签名的 `/Applications/Clash Verge.app`。Windows x64 实验支持 `%ProgramFiles%\Clash Verge\clash-verge.exe`，只替换主程序，需要同一用户的写权限和匹配的原版资源，尚未实机验证。便携版、自定义数据目录、多人共用安装和其他版本暂不支持。

1. 先运行过一次官方版。备份重要配置，完全退出所有 Clash Verge 客户端，解压整个安装包。测试包没有开发者签名或公证，系统可能阻止运行。
2. 打开 `exit-setup`（Windows 为 `exit-setup.exe`），核对路径后输入 `INSTALL`。请保留安装包。安装器检查版本和内置的载荷摘要，在应用旁的 `.clash-verge-exit` 保留原件与摘要。不要移动该目录。
3. 照常打开 Clash Verge。未设置过出口时默认关闭。若之前装过独立测试版，请保持它退出，避免同时打开两个客户端。
4. 卸载时完全退出客户端，再次打开同一个安装器，输入 `REMOVE`。这会永久移除当前用户标准全局脚本中的插件区块及出口列表，恢复原应用并移除备份目录。重新打开官方版确认分流。仅需临时停用时请使用侧栏开关。

卸载保护用户脚本、订阅和其他设置，不会清理 Clash 自建的历史备份、日志、生成缓存或其他用户的配置。旧版编辑器已整理的末尾空白无法找回。应用、原件或插件区块遭到修改时会停止操作。若安装中途断电，保留备份目录，核对 sha256 文件第一行对应的 original，确认后再恢复到原路径。不要直接删除备份目录。

## 配置出口

1. 备份 Clash Verge 配置并完全退出已有客户端。集成版沿用原应用的数据目录，请勿同时运行两个版本。
2. 打开集成版，在侧边栏选择「出口」→「添加出口」。可整行粘贴 `地址:端口:账号:密码`，也可逐项输入。核对 SOCKS5、HTTP 或 HTTPS 协议后保存。
3. 单击列表里的出口启用。回到「代理」，手动选节点或选择自动测速组。使用规则模式可保留原分流，切换后用新连接验证出口。
4. 关闭「链式代理」即可恢复原路径，列表会保留。删除最后一个出口会移除全局脚本中的插件配置。换回原版前先关闭开关，避免已安装的脚本继续工作。

## 获取客户端

优先从 [Releases](https://github.com/paperlc/change_your_exit_node/releases) 获取匹配版本并核对 SHA256SUMS。没有发布时可 Fork 后在 **Actions → Build Clash Verge with Exit → Run workflow** 构建，下载并解压 Artifacts。打包任务以 Verge 提交 `a5f58a7f5a95eb59cba5e6b7bbe3bb858185c8fd` 为基线。推送版本标签可生成待审查的预发布草稿。

默认分支上的每周任务检查上游稳定版，版本不同时提醒维护者。客户端仍有官方更新入口，直接升级会覆盖插件并触发卸载保护。请先卸载插件，再升级原版，等待与新版匹配的安装包。插件没有静默更新功能。

## 给开发者

安装 Git、Node.js 24、pnpm 12.29.0、Rust 1.100.1 以及 Tauri 所需的平台构建工具。在本项目根目录执行以下命令。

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

多次运行安装命令不会重复注册导航项。卸载源码扩展时，从插件仓库运行 `node verge/install.mjs ../verge --remove`，再到上游目录运行 `pnpm run i18n:types` 并重新编译。已修改的插件文件会触发保护检查。

```sh
VERGE_SOURCE=../verge node --test chain.test.mjs verge/*.test.mjs
cargo test --locked --manifest-path installer/Cargo.toml
cargo clippy --locked --manifest-path installer/Cargo.toml --all-targets -- -D warnings
```

完整预编译包步骤见 [.github/workflows/build.yml](.github/workflows/build.yml)。构建安装器时必须将 payload.bin 的 SHA256 十六进制值传给环境变量 EXIT_PAYLOAD_SHA256。macOS 本机另可设置 EXIT_TEST_PAYLOAD 为载荷绝对路径并在 cargo test 后追加 `-- --include-ignored`，使用官方版副本检查安装与恢复。协作流程见 [AGENTS.md](AGENTS.md)。

## 限制和隐私

- 目前支持显式节点列表与 TCP。动态 proxy-providers、include-all、UDP 和已有复杂代理链不在验证范围内。配置不兼容时，客户端可能跳过脚本或保留旧配置，请检查日志和实际出口。
- `chain.js` 在用户原有脚本之后执行。原节点成为带内部前缀的前置节点，出口继承原名并使用 dialer-proxy 连接该前置。规则和分组引用保持不变。客户端显示原线路协议，延迟来自完整链路。自动测速可能触及出口并发限制。
- 手动使用控制器选择内部节点、绕开 Clash 的应用及原有连接都可能绕过出口。本插件不提供强制防泄漏保证。
- 凭据以明文保存在本机全局脚本、生成配置和可能的备份中。不要公开这些文件。普通 HTTP 和 SOCKS5 本身不提供到出口的 TLS 加密。
- 更新回官方客户端后，自定义页面会消失。重新分发集成版时请遵守上游许可证并提供对应源码。
