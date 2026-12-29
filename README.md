# Change Your Exit Node

给 Clash Verge Rev 增加可切换的静态出口。规则模式下，原规则继续决定直连、拒绝或使用哪条代理。选择出口后，每个显式代理节点都会在原线路后接上同一个 SOCKS5、HTTP 或 HTTPS 出口。

```text
DIRECT                 → 直连
REJECT                 → 拒绝
视频 → 自动选择 → 节点 A → 静态出口 → 目标站点
工作 → 手动选择 → 节点 B → 静态出口 → 目标站点
```

## 两种用法

**独立面板**适用于已有的 Clash Verge Rev 默认安装。启动 ChainPanel 后，浏览器打开仅监听本机的控制页。选择「添加出口」或整行导入 `地址:端口:账号:密码`，核对协议并保存。macOS 可自动重启 Clash，Windows 需要重新加载配置或重启客户端。面板空闲 30 分钟后退出。建议使用规则模式，在客户端将常用主分组设为自动选择。每份订阅保留自己的分组选择。

**原生侧边栏**是面向 Clash Verge Rev v2.6.0 的源码扩展。编译后「代理」下方出现「出口」。添加地址后点击列表项即可启用，关闭开关会保留列表。通过 Clash 自带的 Script 保存接口校验并重载。官方安装包不会因为写入全局脚本而增加菜单。

## 构建

独立面板需要 Go 1.24 或更新版本。脚本测试需要 Node.js 22 或更新版本。在仓库根目录运行以下命令。

```sh
go test ./...
node --test chain.test.mjs
go build -trimpath -o chainpanel .
```

在 Windows 上可执行 `go build -trimpath -ldflags="-H=windowsgui" -o ChainPanel.exe .`。面板沿用 Clash 默认应用数据目录。便携版与自定义目录暂不支持。

原生页面按上游的开发环境要求安装 Rust、平台工具、Node.js 和 pnpm 后构建。请在干净的源码副本运行安装脚本。保留上游许可证及相关声明。

```sh
git clone --depth 1 --branch v2.6.0 https://github.com/clash-verge-rev/clash-verge-rev.git ../verge
node verge/install.mjs ../verge
cd ../verge
pnpm install --frozen-lockfile
pnpm i18n:types
pnpm prebuild
pnpm web:build
pnpm build
```

## 工作方式和边界

- 两个界面共用 `chain.js` 和本地全局脚本末尾的配置。保留原始 main 函数，先执行用户脚本，再对显式代理节点进行变换。原节点改名为带前置标记的内部节点，出口继承原名，并用 `dialer-proxy` 连接对应的前置。规则、策略组引用和顺序保持不变。
- 只覆盖经过 Clash 规则匹配的 TCP 代理连接。直连、拒绝、绕过系统代理的应用和已建立的连接不会改道。切换后使用新连接验证。全局模式和手动选取带前置标记的内部节点可能绕过出口。
- 支持显式节点列表。动态 proxy-providers、include-all 类配置或内部名称冲突会触发脚本报错。客户端可能保留旧配置或跳过扩展，务必验证出口。不要将此工具用作防泄漏开关。
- 自动选择会检测整条链路，节点较多时可能触发出口并发限制。首次启动请等测速完成。检测按钮通过本地 mixed-port 请求 ipify 或 AWS Check IP。
- 凭据以明文保存在 Clash 的本地 Script.js、备份及生成配置中。不要分享这些文件或未脱敏的日志。HTTP 和普通 SOCKS5 本身不提供到出口的 TLS 加密。面板只在本机运行，程序未内置任何真实账户。
- 独立面板保存前备份旧文件为 `Script.js.chain-backup`。关闭只停用链式代理，移除配置会删除工具管理的脚本片段。备份可能仍含凭据。出现异常时可在退出 Clash 后恢复备份。

面板图标来自 Lucide，许可见 LICENSE-Lucide。
