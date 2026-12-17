use serde_json::{Map, Value};

use super::{chart, list, short, text_of};
use crate::view::{SlideColumnVm, SlideVm};

/// A deck's slides, each with its anchor and a label that names it by its place and words.
pub(super) fn slides(root: &Map<String, Value>) -> Vec<SlideVm> {
    list(root, "slides")
        .iter()
        .filter_map(Value::as_object)
        .enumerate()
        .map(|(i, s)| {
            let id = text_of(s, "id");
            let mut slide = SlideVm {
                anchor: format!("slide:{id}"),
                id,
                eyebrow: text_of(s, "eyebrow"),
                title: text_of(s, "title"),
                subtitle: text_of(s, "subtitle"),
                text: text_of(s, "text"),
                points: list(s, "points")
                    .iter()
                    .filter_map(Value::as_str)
                    .map(str::to_owned)
                    .collect(),
                columns: list(s, "columns")
                    .iter()
                    .filter_map(Value::as_object)
                    .map(|c| SlideColumnVm {
                        title: text_of(c, "title"),
                        value: text_of(c, "value"),
                        text: text_of(c, "text"),
                    })
                    .collect(),
                chart: s.get("chart").and_then(Value::as_object).map(chart::chart),
                image: text_of(s, "image"),
                ..SlideVm::default()
            };
            let words = [&slide.title, &slide.eyebrow, &slide.subtitle, &slide.text]
                .into_iter()
                .find(|w| !w.is_empty())
                .cloned()
                .or_else(|| slide.points.first().cloned())
                .unwrap_or_default();
            slide.label = if words.is_empty() {
                format!("Slide {}", i + 1)
            } else {
                format!("Slide {} · {}", i + 1, short(&words, 40))
            };
            slide
        })
        .collect()
}
