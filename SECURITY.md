# 安全策略 · Security Policy

## 安全模型与边界

**LastHop** 涉及本地代理配置与静态出口凭据，在设计上遵守以下约束：

1. **仅监听本机回环**：轻量版 LastHop Panel 只绑定 `127.0.0.1` 随机端口，启动时生成随机访问令牌并通过 `X-Panel` 请求头及 `Origin` / `Host` 严格校验，不提供任何远程访问入口；原生窗口模式下关闭窗口即退出，浏览器模式（`--browser` 或系统缺少 WebView 时）空闲 30 分钟后自动退出。
2. **严格离线前端与 CSP**：LastHop Panel 界面全部内嵌在单个二进制中，不请求任何外部 CDN、字体或脚本；HTTP 响应头强制 `Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self'; ...` 与 `X-Content-Type-Options: nosniff`。
3. **私密运行状态文件**：单实例锁文件 `panel.state` 仅写入进程号与本机链接，文件权限为 `0600`，在正常退出（关闭窗口或点击退出）、Ctrl+C 与 SIGTERM 时自动清理。
4. **安装器完整性校验**：重编译版安装器 `lasthop-setup` 拒绝跟随符号链接，在安装与卸载前后对原应用与载荷做 SHA-256 摘要校验，检测到外部篡改即停止操作并保留备份。

## 已知隐私与使用注意事项

- 静态出口代理的账号与密码以**明文**保存在本机 Clash Verge 的 `profiles/Script.js`、生成配置以及保存前生成的 `Script.js.chain-backup` 中，请勿公开分享这些文件或将其提交到 Git 仓库。轻量版移除配置时可选择同时删除该备份；未选择时仍会保留。
- 普通 HTTP 与 SOCKS5 协议本身不提供到静态出口节点的 TLS 加密传输。
- 本插件仅作用于 Clash Verge 显式代理节点，不提供内核级强制防泄漏（Kill Switch）保证；绕开 Clash 的流量、已有长连接或手动选择的内部节点可能绕过静态出口。

## 报告安全漏洞

如果你发现了安全漏洞（例如本机令牌绕过、路径遍历、命令注入、CSP 绕过或安装器提权/误删风险），**请勿直接公开提交包含利用细节的 Issue**：

- 请优先通过 GitHub 仓库的 **Security → Advisories → Report a vulnerability**（Private Vulnerability Reporting）提交报告；
- 如该入口暂未开启，可先创建不包含利用细节的 Issue 注明「安全问题联系」，由维护者提供私密沟通渠道。

提交报告时请尽量附上复现环境（系统/架构/版本）、影响范围与最小复现步骤，切勿附带真实代理凭据或个人订阅。
