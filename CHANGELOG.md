# Changelog

All notable changes to **LastHop** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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
