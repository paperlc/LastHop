use super::APP_ID;
use anyhow::{Result, ensure};
use std::{
    env,
    path::{Path, PathBuf},
    process::Command,
};

#[cfg(target_os = "macos")]
pub fn paths() -> Result<(PathBuf, PathBuf)> {
    Ok((
        "/Applications/Clash Verge.app".into(),
        PathBuf::from(env::var("HOME")?)
            .join("Library/Application Support")
            .join(APP_ID),
    ))
}
#[cfg(target_os = "macos")]
pub fn closed() -> Result<()> {
    ensure!(
        Command::new("/usr/bin/pgrep")
            .args(["-x", "clash-verge"])
            .output()?
            .status
            .code()
            == Some(1),
        "请从托盘完全退出所有 Clash Verge 客户端"
    );
    Ok(())
}
#[cfg(target_os = "macos")]
pub fn validate(path: &Path, official: bool) -> Result<()> {
    let plist = path.join("Contents/Info.plist");
    for (key, value) in [
        ("CFBundleIdentifier", APP_ID),
        ("CFBundleShortVersionString", "2.6.0"),
        ("CFBundleExecutable", "clash-verge"),
    ] {
        let output = Command::new("/usr/bin/plutil")
            .args(["-extract", key, "raw"])
            .arg(&plist)
            .output()?;
        ensure!(
            output.status.success() && String::from_utf8(output.stdout)?.trim() == value,
            "需要标准版 Clash Verge Rev 2.6.0"
        );
    }
    let mut verify = Command::new("/usr/bin/codesign");
    verify.args(["--verify", "--deep", "--strict"]);
    if official {
        verify.args([
            "-R",
            "=anchor apple generic and certificate leaf[subject.OU] = \"JPH3Z7PPBB\"",
        ]);
    }
    ensure!(verify.arg(path).status()?.success(), "应用签名验证失败");
    Ok(())
}
#[cfg(target_os = "macos")]
pub fn prepare(payload: &Path, work: &Path) -> Result<PathBuf> {
    ensure!(
        Command::new("/usr/bin/ditto")
            .args(["-x", "-k"])
            .arg(payload)
            .arg(work)
            .status()?
            .success(),
        "解压失败"
    );
    Ok(work.join("Clash Verge.app"))
}

#[cfg(windows)]
pub fn paths() -> Result<(PathBuf, PathBuf)> {
    Ok((
        PathBuf::from(env::var("ProgramFiles")?).join("Clash Verge/clash-verge.exe"),
        PathBuf::from(env::var("APPDATA")?).join(APP_ID),
    ))
}
#[cfg(windows)]
fn powershell() -> Command {
    let mut ps = Command::new(r"C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe");
    ps.args(["-NoProfile", "-NonInteractive", "-Command"]);
    ps
}
#[cfg(windows)]
pub fn closed() -> Result<()> {
    ensure!(powershell().arg("if (Get-Process -Name clash-verge -ErrorAction SilentlyContinue) {exit 1} else {exit 0}").status()?.success(),"请退出 Clash Verge");
    Ok(())
}
#[cfg(windows)]
pub fn validate(path: &Path, _official: bool) -> Result<()> {
    ensure!(powershell().env("EXIT_CHECK_FILE",path).arg(r"$v = (Get-Item -LiteralPath $env:EXIT_CHECK_FILE).VersionInfo; if ($v.ProductName -ne 'Clash Verge' -or $v.ProductVersion -notmatch '^2\.6\.0(\.0)?$') {exit 1}").status()?.success(),"需要标准版 Clash Verge Rev 2.6.0");
    Ok(())
}
#[cfg(windows)]
pub fn prepare(payload: &Path, work: &Path) -> Result<PathBuf> {
    let out = work.join("clash-verge.exe");
    std::fs::rename(payload, &out)?;
    Ok(out)
}
