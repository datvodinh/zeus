//! Which broker the shell opens: the address the person chose, kept in `broker.json` in the app's config folder.

use std::fs;
use std::io;
use std::path::Path;
use std::time::Duration;

const FILE: &str = "broker.json";

/// The broker's origin from what the person typed: `https://` when no scheme is given, never a path.
pub fn normalize(input: &str) -> Result<String, String> {
    let s = input.trim();
    if s.is_empty() {
        return Err("Enter the broker's address.".into());
    }
    let s = if s.contains("://") {
        s.to_owned()
    } else {
        format!("https://{s}")
    };
    let u = url::Url::parse(&s).map_err(|_| format!("{} is not an address.", input.trim()))?;
    if u.scheme() != "https" && u.scheme() != "http" {
        return Err("The address starts with https://.".into());
    }
    let host = u
        .host_str()
        .filter(|h| !h.is_empty())
        .ok_or_else(|| format!("{} has no host.", input.trim()))?;
    Ok(match u.port() {
        Some(p) => format!("{}://{host}:{p}", u.scheme()),
        None => format!("{}://{host}", u.scheme()),
    })
}

/// The stored broker, if there is one that reads.
pub fn read(dir: &Path) -> Option<String> {
    let b = fs::read(dir.join(FILE)).ok()?;
    let v: serde_json::Value = serde_json::from_slice(&b).ok()?;
    normalize(v.get("url")?.as_str()?).ok()
}

pub fn write(dir: &Path, url: &str) -> io::Result<()> {
    fs::create_dir_all(dir)?;
    fs::write(
        dir.join(FILE),
        serde_json::json!({ "url": url }).to_string(),
    )
}

/// Use Another Broker: the file goes, so the next start shows Server too.
pub fn forget(dir: &Path) -> io::Result<()> {
    match fs::remove_file(dir.join(FILE)) {
        Err(e) if e.kind() != io::ErrorKind::NotFound => Err(e),
        _ => Ok(()),
    }
}

/// `GET /v1/health`: the broker answers, or the Server page shows why not.
pub fn check(url: &str) -> Result<(), String> {
    let agent = ureq::Agent::config_builder()
        .timeout_global(Some(Duration::from_secs(10)))
        .http_status_as_error(false)
        .build()
        .new_agent();
    match agent.get(&format!("{url}/v1/health")).call() {
        Ok(r) if r.status().is_success() => Ok(()),
        Ok(r) => Err(format!(
            "{url} answered {}: it is not a broker.",
            r.status().as_u16()
        )),
        Err(_) => Err(format!("{url} did not answer.")),
    }
}

/// Continue on the Server page: an address that answers is stored and returned; one that does not is not stored.
pub fn choose(
    dir: &Path,
    input: &str,
    check: impl Fn(&str) -> Result<(), String>,
) -> Result<String, String> {
    let url = normalize(input)?;
    check(&url)?;
    write(dir, &url).map_err(|e| format!("The address could not be kept: {e}"))?;
    Ok(url)
}

/// At start: the stored broker if it answers; otherwise none, with the reason when there was one.
pub fn start(
    dir: &Path,
    check: impl Fn(&str) -> Result<(), String>,
) -> Result<Option<String>, (String, String)> {
    let Some(url) = read(dir) else {
        return Ok(None);
    };
    match check(&url) {
        Ok(()) => Ok(Some(url)),
        Err(e) => Err((url, e)),
    }
}

#[cfg(test)]
#[path = "broker_test.rs"]
mod tests;
