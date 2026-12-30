use super::*;

#[test]
fn round_trip_and_protect_changes() -> Result<()> {
    let dir = tempfile::tempdir()?;
    let app = dir.path().join("app");
    let payload = dir.path().join("plugin");
    let profile = dir.path().join("Script.js");
    let backup = dir.path().join(STATE).join("original");
    fs::write(&app, "official")?;
    fs::write(&payload, "plugin")?;
    install(&app, &payload)?;
    assert!(install(&app, &backup).is_err());
    fs::write(&app, "updated")?;
    assert!(remove(&app, &profile).is_err());
    fs::write(&app, "plugin")?;
    fs::write(&backup, "broken")?;
    assert!(remove(&app, &profile).is_err());
    fs::write(&backup, "official")?;
    fs::write(&profile, "// ChainPanel v1 begin\n// custom")?;
    assert!(remove(&app, &profile).is_err());
    assert_eq!(fs::read_to_string(&app)?, "plugin");
    let original = "function main(c){return c}\r\n";
    fs::write(
        &profile,
        format!(
            "{original}\n// ChainPanel v1 begin\nconst chainSettings = {{\"host\":\"example.test\",\"on\":true,\"separator\":1}};\n{}\n// ChainPanel v1 end\n",
            include_str!("../../core/chain.js")
        ),
    )?;
    remove(&app, &profile)?;
    assert_eq!(fs::read_to_string(&profile)?, original);
    assert_eq!(fs::read_to_string(&app)?, "official");
    assert_eq!(fs::read_dir(dir.path())?.count(), 2);
    Ok(())
}

#[cfg(target_os = "macos")]
#[test]
#[ignore = "uses an installed official macOS app and a local test package"]
fn real_bundle() -> Result<()> {
    let work = tempfile::tempdir()?;
    let app = work.path().join("official.app");
    let original = platform::paths()?.0;
    assert!(
        std::process::Command::new("/usr/bin/ditto")
            .arg(&original)
            .arg(&app)
            .status()?
            .success()
    );
    platform::validate(&app, true)?;
    let payload = std::env::var("EXIT_TEST_PAYLOAD")?;
    let candidate = platform::prepare(Path::new(&payload), work.path())?;
    platform::validate(&candidate, false)?;
    install(&app, &candidate)?;
    platform::validate(&app, false)?;
    remove(&app, &work.path().join("Script.js"))?;
    platform::validate(&app, true)?;
    assert_eq!(digest(&app)?, digest(&original)?);
    assert_eq!(fs::read_dir(work.path())?.count(), 1);
    Ok(())
}
