//! The typed kinds every app draws natively (docs/product/artifacts.md, Kinds): the core reads a version's entry
//! once into the view the apps draw, with each part's anchor and label for comments. The project's computer
//! checked the entry against its schema; a field the core does not know is skipped, so an older app draws the rest.

mod chart;
mod deck;
mod diagram;
mod doc;
mod layout;
mod media;
mod table;

use serde_json::{Map, Value};

use crate::view::ArtifactBodyVm;

/// The view of a version's entry: kind and entry as the artifact names them, text the entry's bytes.
pub fn artifact_body(kind: &str, entry: &str, text: &str) -> ArtifactBodyVm {
    let mut out = ArtifactBodyVm {
        kind: kind.to_owned(),
        ..ArtifactBodyVm::default()
    };
    if kind == "doc" {
        out.sections = doc::sections(text);
        return out;
    }
    if kind == "table" && entry.to_lowercase().ends_with(".csv") {
        match table::from_csv(text) {
            Ok(t) => out.table = Some(t),
            Err(e) => out.error = e,
        }
        return out;
    }
    if kind == "media" && entry != "media.json" {
        out.items = vec![media::lone(entry)];
        return out;
    }
    let root = match serde_json::from_str::<Value>(text) {
        Ok(Value::Object(m)) => m,
        Ok(_) => return failed(out, format!("{entry} is not a JSON object")),
        Err(e) => return failed(out, format!("{entry} is not JSON: {e}")),
    };
    out.title = text_of(&root, "title");
    out.caption = text_of(&root, "caption");
    match kind {
        "deck" => out.slides = deck::slides(&root),
        "table" => out.table = Some(table::from_json(&root)),
        "chart" => out.chart = Some(chart::chart(&root)),
        "diagram" => out.diagram = Some(diagram::diagram(&root)),
        "media" => out.items = media::items(&root),
        _ => return failed(out, format!("this app does not draw {kind} yet")),
    }
    out
}

fn failed(mut out: ArtifactBodyVm, why: String) -> ArtifactBodyVm {
    out.error = why;
    out
}

/// A string field, or "" when it is missing or not a string.
fn text_of(m: &Map<String, Value>, key: &str) -> String {
    m.get(key)
        .and_then(Value::as_str)
        .unwrap_or_default()
        .to_owned()
}

/// An array field's items, none when it is missing.
fn list<'a>(m: &'a Map<String, Value>, key: &str) -> &'a [Value] {
    m.get(key)
        .and_then(Value::as_array)
        .map_or(&[], Vec::as_slice)
}

/// The first characters of s, on one line, for a label.
fn short(s: &str, most: usize) -> String {
    let one = s.split_whitespace().collect::<Vec<_>>().join(" ");
    if one.chars().count() <= most {
        return one;
    }
    let cut: String = one.chars().take(most.saturating_sub(1)).collect();
    format!("{}…", cut.trim_end())
}

#[cfg(test)]
#[path = "kinds_test.rs"]
mod tests;
