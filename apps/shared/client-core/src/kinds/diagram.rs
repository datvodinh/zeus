use std::collections::HashMap;

use serde_json::{Map, Value};

use super::layout::{self, Edge, Node, Shape};
use super::{list, text_of};
use crate::view::{DiagramEdgeVm, DiagramNodeVm, DiagramVm, PointVm};

/// The text every app draws in a box (13 points, semibold) and on an arrow (12 points), measured wide enough for
/// the widest common letters, so the boxes fit their words on every app.
const CHAR_W: f64 = 7.4;
const LINE_H: f64 = 18.0;
const LABEL_CHAR_W: f64 = 6.4;
const LABEL_H: f64 = 18.0;
/// Characters a line holds before it wraps, in a box and in a diamond.
const BOX_LINE: usize = 28;
const DIAMOND_LINE: usize = 16;

/// A diagram from diagram.json, laid out once here so every app draws the same picture.
pub(super) fn diagram(root: &Map<String, Value>) -> DiagramVm {
    let right = text_of(root, "direction") == "right";
    let mut index: HashMap<String, usize> = HashMap::new();
    let mut boxes: Vec<(String, String, Vec<String>, Shape)> = Vec::new();
    for n in list(root, "nodes").iter().filter_map(Value::as_object) {
        let id = text_of(n, "id");
        if id.is_empty() || index.contains_key(&id) {
            continue;
        }
        index.insert(id.clone(), boxes.len());
        let label = text_of(n, "label");
        let shape = match text_of(n, "shape").as_str() {
            "round" => Shape::Round,
            "diamond" => Shape::Diamond,
            _ => Shape::Box,
        };
        let lines = wrap(
            &label,
            if shape == Shape::Diamond {
                DIAMOND_LINE
            } else {
                BOX_LINE
            },
        );
        boxes.push((id, label, lines, shape));
    }
    let arrows: Vec<(usize, usize, String)> = list(root, "edges")
        .iter()
        .filter_map(Value::as_object)
        .filter_map(|e| {
            let from = *index.get(&text_of(e, "from"))?;
            let to = *index.get(&text_of(e, "to"))?;
            (from != to).then(|| (from, to, text_of(e, "label")))
        })
        .collect();
    let nodes: Vec<Node> = boxes
        .iter()
        .map(|(_, _, lines, shape)| {
            let (w, h) = size(*shape, lines);
            Node {
                w,
                h,
                shape: *shape,
            }
        })
        .collect();
    let edges: Vec<Edge> = arrows
        .iter()
        .map(|(from, to, label)| {
            let (label_w, label_h) = label_size(label);
            Edge {
                from: *from,
                to: *to,
                label_w,
                label_h,
            }
        })
        .collect();
    let placed = layout::layout(&nodes, &edges, right);
    let ids: Vec<String> = boxes.iter().map(|b| b.0.clone()).collect();
    let point = |(x, y): (f64, f64)| PointVm {
        x: round(x),
        y: round(y),
    };
    DiagramVm {
        width: round(placed.width),
        height: round(placed.height),
        nodes: boxes
            .into_iter()
            .zip(&nodes)
            .zip(&placed.corners)
            .map(
                |(((id, label, lines, shape), node), &(x, y))| DiagramNodeVm {
                    anchor: format!("node:{id}"),
                    id,
                    label,
                    lines,
                    shape: match shape {
                        Shape::Box => "box",
                        Shape::Round => "round",
                        Shape::Diamond => "diamond",
                    }
                    .to_owned(),
                    x: round(x),
                    y: round(y),
                    w: node.w,
                    h: node.h,
                    radius: layout::radius(shape, node.w, node.h),
                },
            )
            .collect(),
        edges: arrows
            .into_iter()
            .zip(placed.lines.into_iter().zip(placed.labels))
            .map(|((from, to, label), (line, label_at))| DiagramEdgeVm {
                from: ids[from].clone(),
                to: ids[to].clone(),
                label,
                points: line.into_iter().map(point).collect(),
                label_at: label_at.map(point),
            })
            .collect(),
    }
}

fn round(v: f64) -> f64 {
    (v * 2.0).round() / 2.0
}

/// A box's size from its lines. A diamond is sized so its lines fit inside its slanted sides.
#[allow(clippy::cast_precision_loss, reason = "a box holds a few short lines")]
fn size(shape: Shape, lines: &[String]) -> (f64, f64) {
    let chars = lines.iter().map(|l| l.chars().count()).max().unwrap_or(0) as f64;
    let (text_w, text_h) = (chars * CHAR_W, lines.len() as f64 * LINE_H);
    match shape {
        Shape::Diamond => {
            let (pad_w, pad_h) = (text_w + 16.0, text_h + 8.0);
            let h = (2.0 * pad_h).max(72.0);
            let w = (pad_w / (1.0 - pad_h / h)).clamp(120.0, 320.0);
            (w.round(), h.round())
        }
        Shape::Round => (
            (text_w + 40.0).clamp(96.0, 260.0).round(),
            (text_h + 22.0).max(44.0).round(),
        ),
        Shape::Box => (
            (text_w + 28.0).clamp(96.0, 240.0).round(),
            (text_h + 22.0).max(44.0).round(),
        ),
    }
}

#[allow(
    clippy::cast_precision_loss,
    reason = "a label is at most 40 characters"
)]
fn label_size(label: &str) -> (f64, f64) {
    let chars = label.chars().count();
    if chars == 0 {
        return (0.0, 0.0);
    }
    ((chars as f64 * LABEL_CHAR_W + 12.0).round(), LABEL_H)
}

/// The label in lines of at most `most` characters, as even as the same number of lines allows, so a box is not
/// one long line over a short one.
pub(super) fn wrap(text: &str, most: usize) -> Vec<String> {
    let lines = greedy(text, most);
    let mut width = most;
    while width > 1 && greedy(text, width - 1).len() == lines.len() {
        width -= 1;
    }
    greedy(text, width)
}

fn greedy(text: &str, most: usize) -> Vec<String> {
    let mut lines: Vec<String> = Vec::new();
    let mut line = String::new();
    for word in text.split_whitespace() {
        let mut chars: Vec<char> = word.chars().collect();
        while chars.len() > most {
            if !line.is_empty() {
                lines.push(std::mem::take(&mut line));
            }
            lines.push(chars[..most].iter().collect());
            chars.drain(..most);
        }
        let word: String = chars.into_iter().collect();
        if line.is_empty() {
            line = word;
        } else if line.chars().count() + 1 + word.chars().count() <= most {
            line.push(' ');
            line.push_str(&word);
        } else {
            lines.push(std::mem::replace(&mut line, word));
        }
    }
    if !line.is_empty() || lines.is_empty() {
        lines.push(line);
    }
    lines
}
