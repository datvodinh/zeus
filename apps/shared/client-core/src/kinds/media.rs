use serde_json::{Map, Value};

use super::{list, short, text_of};
use crate::view::MediaItemVm;

/// media.json's items; an item with no id takes its file's name, as the project's computer does.
pub(super) fn items(root: &Map<String, Value>) -> Vec<MediaItemVm> {
    list(root, "items")
        .iter()
        .filter_map(Value::as_object)
        .map(|it| {
            let file = text_of(it, "file");
            let id = Some(text_of(it, "id"))
                .filter(|s| !s.is_empty())
                .unwrap_or_else(|| item_id(&file));
            item(id, file, text_of(it, "caption"))
        })
        .collect()
}

/// A media artifact that is one file.
pub(super) fn lone(file: &str) -> MediaItemVm {
    item(item_id(file), file.to_owned(), String::new())
}

fn item(id: String, file: String, caption: String) -> MediaItemVm {
    let name = file.rsplit('/').next().unwrap_or_default();
    MediaItemVm {
        anchor: format!("item:{id}"),
        label: if caption.is_empty() {
            short(name, 40)
        } else {
            short(&caption, 40)
        },
        media: media_of(&file).to_owned(),
        id,
        file,
        caption,
    }
}

/// picture, video or sound, from the file's extension.
fn media_of(file: &str) -> &'static str {
    let ext = file
        .rsplit_once('.')
        .map_or_default(|(_, e)| e.to_ascii_lowercase());
    match ext.as_str() {
        "mp4" => "video",
        "mp3" | "m4a" | "wav" => "sound",
        _ => "picture",
    }
}

/// An item's id from its file's name: the name without its extension, other characters as dashes, at most 48
/// (`artifact.ItemID` on the project's computer).
pub(super) fn item_id(file: &str) -> String {
    let base = file.rsplit('/').next().unwrap_or_default();
    let stem = match base.rfind('.') {
        Some(i) if i > 0 => &base[..i],
        _ => base,
    };
    let mut out = String::new();
    for c in stem.chars() {
        if out.len() >= 48 {
            break;
        }
        out.push(if c.is_ascii_alphanumeric() || c == '-' || c == '_' {
            c
        } else {
            '-'
        });
    }
    out
}
