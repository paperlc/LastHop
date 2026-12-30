use anyhow::{Context, Result, ensure};
use serde_json::Value;

pub fn clean(source: &str) -> Result<&str> {
    let Some((base, tail)) = source.split_once("// ChainPanel v1 begin") else {
        ensure!(!source.contains("ChainPanel v1"), "脚本标记不完整");
        return Ok(source);
    };
    let body = tail.replace("\r\n", "\n");
    let (settings, code) = body
        .strip_prefix("\nconst chainSettings = ")
        .and_then(|v| v.split_once(";\n"))
        .context("无法识别出口配置")?;
    let expected = include_str!("../../core/chain.js").replace("\r\n", "\n");
    ensure!(
        !base.contains("ChainPanel v1")
            && code.trim_end() == format!("{}\n\n// ChainPanel v1 end", expected.trim_end()),
        "插件代码被修改或后面还有其他内容，已停止卸载"
    );
    let data: Value = serde_json::from_str(settings).context("出口设置格式异常")?;
    ensure!(
        data["on"].is_boolean() && data["host"].is_string(),
        "无法识别出口设置"
    );
    match data.get("separator") {
        None => Ok(base),
        Some(n) if n.as_u64() == Some(1) => base.strip_suffix('\n').context("脚本边界异常"),
        _ => anyhow::bail!("未知脚本版本"),
    }
}

#[test]
fn preserve_original_and_reject_edits() {
    for base in ["function main(){}", "\u{feff}function main(){}\r\n   \r\n"] {
        let block = format!(
            "// ChainPanel v1 begin\nconst chainSettings = {{\"host\":\"example.test\",\"on\":true,\"separator\":1}};\n{}\n// ChainPanel v1 end\n",
            include_str!("../../core/chain.js")
        );
        let full = format!("{base}\n{block}");
        assert_eq!(clean(&full).unwrap(), base);
        assert_eq!(
            clean(&full.replace(",\"separator\":1", "")).unwrap(),
            format!("{base}\n")
        );
        assert!(clean(&(full.clone() + "// custom")).is_err());
        assert!(clean(&full.replace("const s =", "let s =")).is_err());
        assert!(clean(&format!("{full}{block}")).is_err());
        assert_eq!(clean(base).unwrap(), base);
    }
}
