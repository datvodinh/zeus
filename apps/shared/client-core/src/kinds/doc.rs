use std::collections::HashMap;

use super::short;
use crate::view::DocSectionVm;

/// A doc in parts, one a heading outside code, each with the anchor its comments pin to: the heading's slug,
/// with -2, -3 for a heading that repeats. The part before the first heading pins to the whole doc.
pub(super) fn sections(text: &str) -> Vec<DocSectionVm> {
    let mut out: Vec<DocSectionVm> = Vec::new();
    let mut seen: HashMap<String, usize> = HashMap::new();
    let mut fence: Option<String> = None;
    let mut cur = DocSectionVm::default();
    for line in text.split_inclusive('\n') {
        let t = line.trim_start();
        if let Some(f) = &fence {
            if t.starts_with(f.as_str()) {
                fence = None;
            }
        } else if t.starts_with("```") || t.starts_with("~~~") {
            fence = Some(t[..3].to_owned());
        } else if let Some(heading) = heading(line) {
            if !cur.markdown.trim().is_empty() || !cur.anchor.is_empty() {
                out.push(std::mem::take(&mut cur));
            }
            let base = slug(&heading);
            let n = seen.entry(base.clone()).or_insert(0);
            *n += 1;
            let slug = if *n == 1 { base } else { format!("{base}-{n}") };
            cur = DocSectionVm {
                anchor: format!("section:{slug}"),
                label: short(&heading, 60),
                markdown: String::new(),
            };
        }
        cur.markdown.push_str(line);
    }
    if !cur.markdown.trim().is_empty() || !cur.anchor.is_empty() {
        out.push(cur);
    }
    out
}

/// The text of an ATX heading line (# to ######, up to three spaces in), without its closing hashes.
fn heading(line: &str) -> Option<String> {
    let indent = line.len() - line.trim_start_matches(' ').len();
    if indent > 3 {
        return None;
    }
    let t = line.trim();
    let hashes = t.chars().take_while(|c| *c == '#').count();
    if hashes == 0 || hashes > 6 {
        return None;
    }
    let rest = &t[hashes..];
    if !rest.is_empty() && !rest.starts_with(' ') && !rest.starts_with('\t') {
        return None;
    }
    let words = rest.trim().trim_end_matches('#').trim();
    (!words.is_empty()).then(|| words.to_owned())
}

/// A heading's slug: lowercase letters and digits, words joined by dashes.
pub(super) fn slug(s: &str) -> String {
    let mut out = String::new();
    let mut dash = false;
    for c in s.chars().flat_map(char::to_lowercase) {
        if c.is_alphanumeric() {
            out.push(c);
            dash = false;
        } else if (c.is_whitespace() || c == '-' || c == '_') && !dash && !out.is_empty() {
            out.push('-');
            dash = true;
        }
    }
    let out = out.trim_end_matches('-');
    if out.is_empty() {
        "part".to_owned()
    } else {
        out.chars().take(80).collect()
    }
}
