mod platform;
mod script;
#[cfg(test)]
mod tests;
use anyhow::{Context, Result, ensure};
use sha2::{Digest, Sha256};
use std::{
    fs,
    io::{self, Write},
    path::Path,
};
use tempfile::NamedTempFile;

const STATE: &str = ".clash-verge-exit";
const APP_ID: &str = "io.github.clash-verge-rev.clash-verge-rev";

fn digest(path: &Path) -> Result<String> {
    fn hash(path: &Path, h: &mut Sha256) -> Result<()> {
        let meta = path.symlink_metadata()?;
        ensure!(!meta.is_symlink(), "拒绝跟随符号链接");
        if meta.is_dir() {
            let mut entries = fs::read_dir(path)?.collect::<io::Result<Vec<_>>>()?;
            entries.sort_by_key(|e| e.file_name());
            h.update((entries.len() as u64).to_le_bytes());
            for entry in entries {
                h.update(entry.file_name().as_encoded_bytes());
                h.update([0]);
                h.update([entry.file_type()?.is_dir() as u8]);
                if entry.file_type()?.is_file() {
                    h.update(entry.metadata()?.len().to_le_bytes());
                }
                hash(&entry.path(), h)?;
            }
        } else {
            ensure!(meta.is_file(), "文件类型异常");
            io::copy(&mut fs::File::open(path)?, h)?;
        }
        Ok(())
    }
    let mut h = Sha256::new();
    hash(path, &mut h)?;
    Ok(format!("{:x}", h.finalize()))
}

fn install(app: &Path, candidate: &Path) -> Result<()> {
    let state = app.with_file_name(STATE);
    let original = state.join("original");
    let receipt = format!("{}\n{}\n", digest(app)?, digest(candidate)?);
    fs::create_dir(&state).context("已安装或无写入权限")?;
    let record = state.join("sha256");
    let result = (|| -> Result<()> {
        fs::write(&record, receipt)?;
        fs::rename(app, &original)?;
        if let Err(e) = fs::rename(candidate, app) {
            fs::rename(&original, app).context("恢复失败，请保留备份目录")?;
            return Err(e.into());
        }
        Ok(())
    })();
    if result.is_err() && !original.try_exists()? {
        let _ = fs::remove_file(record);
        let _ = fs::remove_dir(state);
    }
    result
}

fn remove(app: &Path, script: &Path) -> Result<()> {
    let state = app.with_file_name(STATE);
    let original = state.join("original");
    let record = state.join("sha256");
    ensure!(
        !state.is_symlink() && !record.is_symlink() && !script.is_symlink(),
        "目录异常"
    );
    let receipt = fs::read_to_string(&record)?;
    ensure!(
        receipt == format!("{}\n{}\n", digest(&original)?, digest(app)?),
        "应用或备份已改变，请保留备份并手动检查"
    );
    let mut prepared = None;
    if script.try_exists()? {
        let source = fs::read_to_string(script)?;
        let clean = script::clean(&source)?;
        if clean != source {
            let mut temp = NamedTempFile::new_in(script.parent().unwrap())?;
            temp.write_all(clean.as_bytes())?;
            temp.as_file().sync_all()?;
            prepared = Some((temp, source));
        }
    }
    let retired = state.join("retired");
    ensure!(!retired.try_exists()?, "检测到未完成操作");
    fs::rename(app, &retired)?;
    if let Err(e) = fs::rename(&original, app) {
        fs::rename(&retired, app)?;
        return Err(e.into());
    }
    if let Some((temp, source)) = prepared {
        let commit = (|| -> Result<()> {
            ensure!(fs::read_to_string(script)? == source, "脚本已改变");
            temp.persist(script)?;
            Ok(())
        })();
        if let Err(e) = commit {
            fs::rename(app, &original)?;
            fs::rename(&retired, app)?;
            return Err(e);
        }
    }
    if retired.is_dir() {
        fs::remove_dir_all(retired)?
    } else {
        fs::remove_file(retired)?
    }
    fs::remove_file(record)?;
    fs::remove_dir(state)?;
    Ok(())
}

fn run() -> Result<()> {
    let (app, profile) = platform::paths()?;
    let state = app.with_file_name(STATE);
    let installed = state.try_exists()?;
    println!("LastHop for Clash Verge 2.6.0\n{}", app.display());
    if installed {
        println!(
            "卸载将恢复原版，并永久清除当前用户全局脚本中的出口列表及密码。输入 REMOVE 确认。"
        );
    } else {
        println!("安装将保留原版，在原路径使用非官方集成版。输入 INSTALL 确认。");
    }
    let mut line = String::new();
    io::stdin().read_line(&mut line)?;
    if line.trim() != if installed { "REMOVE" } else { "INSTALL" } {
        println!("已取消");
        return Ok(());
    }
    platform::closed()?;
    ensure!(profile.is_dir(), "未找到标准配置目录，请先运行一次原版");
    let script = profile.join("profiles/Script.js");
    if installed {
        remove(&app, &script)?;
        println!("已恢复原版");
    } else {
        platform::validate(&app, true)?;
        let payload = std::env::current_exe()?.with_file_name("payload.bin");
        let work = tempfile::Builder::new()
            .prefix(".exit-")
            .tempdir_in(app.parent().unwrap())?;
        let staged = work.path().join("package");
        fs::copy(payload, &staged)?;
        ensure!(
            Some(digest(&staged)?.as_str()) == option_env!("EXIT_PAYLOAD_SHA256"),
            "安装包校验失败"
        );
        let candidate = platform::prepare(&staged, work.path())?;
        platform::validate(&candidate, false)?;
        platform::closed()?;
        install(&app, &candidate)?;
        println!("安装完成，请照常打开 Clash Verge");
    }
    Ok(())
}
fn main() -> std::process::ExitCode {
    let result = run();
    if let Err(e) = &result {
        eprintln!("操作失败，{e:#}");
    }
    println!("按回车退出");
    let _ = io::stdin().read_line(&mut String::new());
    if result.is_ok() {
        std::process::ExitCode::SUCCESS
    } else {
        std::process::ExitCode::FAILURE
    }
}
