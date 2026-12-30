# Third-Party Notices

**LastHop** is licensed under the [MIT License](LICENSE). The distributed artifacts bundle or integrate with the following open-source projects:

## LastHop Panel (Lightweight Edition)

- **Vue 3** — MIT License (<https://github.com/vuejs/core>)
- **Element Plus** — MIT License (<https://github.com/element-plus/element-plus>), full license text included at [licenses/LICENSE-element-plus](licenses/LICENSE-element-plus)
- **@element-plus/icons-vue** — MIT License (<https://github.com/element-plus/element-plus-icons>)
- **Vite** (build toolchain) — MIT License (<https://github.com/vitejs/vite>)
- **go-webview2** (Windows 原生窗口) — MIT License (<https://github.com/jchv/go-webview2>), license text at [licenses/LICENSE-webview2](licenses/LICENSE-webview2)
- **go-winloader** (内嵌加载 WebView2Loader) — ISC License (<https://github.com/jchv/go-winloader>), license text at [licenses/LICENSE-go-winloader](licenses/LICENSE-go-winloader)
- **Microsoft Edge WebView2 SDK** (内嵌 WebView2Loader.dll) — BSD-3-Clause (<https://learn.microsoft.com/microsoft-edge/webview2/>), license text at [licenses/LICENSE-webview2-sdk](licenses/LICENSE-webview2-sdk)
- **golang.org/x/sys** — BSD-3-Clause (<https://pkg.go.dev/golang.org/x/sys>), license text at [licenses/LICENSE-x-sys](licenses/LICENSE-x-sys)

macOS 与 Linux 原生窗口直接使用操作系统自带的 WebKit（WKWebView / WebKitGTK），不打包额外网页引擎。

## LastHop for Clash Verge (Recompiled Sidebar Edition)

- **Clash Verge Rev** — GNU General Public License v3.0 (<https://github.com/clash-verge-rev/clash-verge-rev>)
  - Prebuilt `LastHop-Verge-*.zip` packages contain a modified build of Clash Verge Rev and must be redistributed in compliance with the GNU GPL v3.0, including its license notice and corresponding source code.
- **Rust Installer (`installer/`) Dependencies** — `anyhow`, `sha2`, `serde_json`, `tempfile` (dual-licensed MIT / Apache-2.0).
