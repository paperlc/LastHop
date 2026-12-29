# Clash Verge Exit · 出口插件

在 Clash Verge Rev 的「代理」和「订阅」之间增加「出口」页面。你在「代理」中选线路，在「出口」中固定最终 IP。换前置节点、换订阅或自动测速时，无需重新填写出口。

| 流量 | 关闭出口 | 开启出口 |
| --- | --- | --- |
| 直连、拒绝 | 沿用原规则 | 沿用原规则 |
| 手动选节点 A | A → 目标 | A → 静态出口 → 目标 |
| 自动选节点 B | B → 目标 | B → 静态出口 → 目标 |

## 使用

这是为 **Clash Verge Rev 2.6.0** 编写的非官方源码插件。它随客户端编译，原版客户端无法直接导入。只需运行集成版客户端，无需额外服务或浏览器。

1. 备份 Clash Verge 配置并完全退出已有客户端。集成版沿用原应用的数据目录，请勿同时运行两个版本。
2. 打开集成版，在侧边栏选择「出口」→「添加出口」。可整行粘贴 `地址:端口:账号:密码`，也可逐项输入。核对 SOCKS5、HTTP 或 HTTPS 协议后保存。
3. 单击列表里的出口启用。回到「代理」，手动选节点或选择自动测速组。使用规则模式可保留原分流，切换后用新连接验证出口。
4. 关闭「链式代理」即可恢复原路径，列表会保留。删除最后一个出口会移除全局脚本中的插件配置。换回原版前先关闭开关，避免已安装的脚本继续工作。

## 获取客户端

在 GitHub 上 Fork 本项目，进入 **Actions → Build Clash Verge with Exit → Run workflow**。构建成功后，在运行页面的 Artifacts 区下载对应平台的文件并解压。工作流使用固定的上游提交，生成 macOS Apple Silicon 和 Windows x64 测试包，不需要配置发布密钥。构建可能消耗 GitHub Actions 配额。测试包没有开发者证书签名与公证，系统可能阻止运行。

## 给开发者

安装 Git、Node.js 24、pnpm 12.29.0、Rust 1.100.1 以及 Tauri 所需的平台构建工具。在本项目根目录执行以下命令。

```sh
git clone --branch v2.6.0 --depth 1 https://github.com/clash-verge-rev/clash-verge-rev.git ../verge
plugin_dir="$PWD"
node verge/install.mjs ../verge
cd ../verge
pnpm install --frozen-lockfile
pnpm run i18n:types
pnpm run prebuild
pnpm exec tauri build --config "$plugin_dir/verge/bundle.json"
```

多次运行安装命令不会重复注册导航项。卸载源码扩展时，从插件仓库运行 `node verge/install.mjs ../verge --remove`，再到上游目录运行 `pnpm run i18n:types` 并重新编译。已修改的插件文件会触发保护检查。

```sh
VERGE_SOURCE=../verge node --test chain.test.mjs verge/*.test.mjs
```

## 限制和隐私

- 目前支持显式节点列表与 TCP。动态 proxy-providers、include-all、UDP 和已有复杂代理链不在验证范围内。配置不兼容时，客户端可能跳过脚本或保留旧配置，请检查日志和实际出口。
- `chain.js` 在用户原有脚本之后执行。原节点成为带内部前缀的前置节点，出口继承原名并使用 dialer-proxy 连接该前置。规则和分组引用保持不变。客户端显示原线路协议，延迟来自完整链路。自动测速可能触及出口并发限制。
- 手动使用控制器选择内部节点、绕开 Clash 的应用及原有连接都可能绕过出口。本插件不提供强制防泄漏保证。
- 凭据以明文保存在本机全局脚本、生成配置和可能的备份中。不要公开这些文件。普通 HTTP 和 SOCKS5 本身不提供到出口的 TLS 加密。
- 更新回官方客户端后，自定义页面会消失。重新分发集成版时请遵守上游许可证并提供对应源码。
