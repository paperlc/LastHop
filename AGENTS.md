# LastHop 协作约定

以 [GitHub Flow](https://docs.github.com/en/get-started/using-github/github-flow) 的短分支和 PR 为主，外部贡献参考 [Kubernetes 的 GitHub 工作流](https://github.com/kubernetes/community/blob/master/contributors/guide/github-workflow.md)。主分支随时应能构建。

## 从需求到合并

1. 搜索现有 Issue 和 PR。功能、缺陷、上游升级先建或认领 Issue，写明复现、验收、风险与回退。小型文档修正可直接开 PR。没有 GitHub 写权限时保留本地任务说明和分支，说明哪些远程动作还没完成。对外发帖和发布要有授权。
2. 维护者用仓库内分支。外部贡献者先 Fork，克隆自己的分叉，令 origin 指向分叉，upstream 指向 paperlc/LastHop。Clash Verge Rev 的源码放在独立目录，避免把它的历史合入插件。
3. 先检查工作区和远程。保留他人改动，工作区不干净时优先用独立 worktree。在下例中，维护者把 upstream 换成 origin。第一次使用分叉时才添加远程。

   ```sh
   git status -sb
   git remote -v
   git remote add upstream https://github.com/paperlc/LastHop.git
   git fetch --prune upstream
   git switch main
   git merge --ff-only upstream/main
   git switch -c feat/123-exit-setup
   ```

4. 一分支解决一个问题。名称用 feat、fix、docs 或 chore 加编号和短描述。小步提交，按文件暂存，检查 `git diff --cached --check` 及完整暂存差异。禁止提交个人代理、账号密码、订阅、真实配置、签名密钥、备份和编译产物。
5. 提交前再次 fetch。仅在未共享的个人分支上 rebase 最新主线，共享分支合入主线并解决冲突。冲突无法判断时保留双方工作并沟通。禁止强推 main 和共享分支。
6. `git push -u origin HEAD` 后向 paperlc 的 main 提 PR，关联 `Closes #123`，列出变更、测试、平台限制、脱敏截图和回滚步骤。跨仓库 PR 禁止在有写权限的任务中执行贡献者代码。
7. 处理审查意见并复测。CI 通过、讨论解决、维护者审查后 squash merge。独立维护时记录自查结果。禁止绕过保护规则。合并后 fetch 并快进本地 main，确认提交已合入，再删除已合并分支，核对 Issue 已关闭。生产回退用 revert PR。

## 验收和发布

- 按 README 执行 Node、Go 及 Rust 测试。验证出口关闭时原行为不变，开启时保留直连、拒绝、自动组、手选节点和订阅切换。不得为测试改动真实用户的网络开关。
- 仓库同时维护轻量版面板（LastHop Panel，位于 `panel/`）与重编译版侧栏集成（LastHop for Clash Verge，位于 `verge/` 与 `installer/`），两者共用 `core/chain.js` 和 `Script.js` 中的同一段配置区块（内部保留 `ChainPanel v1` 兼容标记）。轻量版只监听 `127.0.0.1` 并校验随机令牌，不得修改官方客户端；测试不得写入真实用户的 `Script.js`，一律使用临时目录。
- 轻量版界面在 `panel/ui/`（Vue 3 + TypeScript + Vite + Element Plus），产物内嵌进二进制。改动界面后必须通过 `npm --prefix panel/ui run build` 和 `go test ./...`；不得引入 CDN、远程字体或远程脚本，CSP 保持 `script-src 'self'`，不放开 `unsafe-inline` 或 `unsafe-eval`。不要提交 `panel/ui/dist` 与 `panel/ui/node_modules`。
- 轻量版默认用系统 WebView 弹出独立应用窗口（macOS WKWebView、Windows WebView2、Linux 运行时动态加载 GTK3 + WebKitGTK），点叉即退出并清理状态，再次启动聚焦已有窗口，`--browser` 保留浏览器兜底。不另起常驻服务。运行状态文件权限为 0600，只含进程号和本机链接，正常退出、关窗、Ctrl+C 和 SIGTERM 时都要清理；不得把访问令牌或出口凭据写入日志、仓库和打包产物。`panel/launcher/macos.sh` 的产物在 `dist/`，不提交。
- 重编译版的安装与卸载必须成对交付。在副本上测试重复安装、未知版本、应用和脚本被修改、失败恢复、原件摘要、签名和目录残留。只清理能确认属于本插件的内容。保留原应用、用户脚本、订阅和其他设置，不新增常驻服务。
- 固定经过验证的 Verge 提交。检测到稳定版更新时开独立兼容性 Issue 和 PR，重新检查路径、补丁、签名、卸载和双平台构建，不能自动追踪上游 main。
- 仅从审核通过的 main 提交打版本标签。使用 GitHub Releases 草稿，在同一个草稿中同时附上轻量版 `LastHop-Panel-*.zip` 与重编译版 `LastHop-Verge-*.zip`，以及对应源码、许可证、校验和、签名状态、已知问题和回退方法，并同步更新 `CHANGELOG.md`。macOS 与 Windows 都要实机验证后才可标为稳定版。未经授权不发布，不静默替换用户应用。
