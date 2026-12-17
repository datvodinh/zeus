//! The diagram layout's rule, over generated diagrams up to the schema's limits (cycles, repeated arrows, labels,
//! both directions): it never fails, no two boxes overlap, every arrow runs in right angles from the edge of its
//! first box to the edge of its second and through no box, and every label sits on its arrow, clear of the boxes.

use client_core::artifact_body;
use client_core::view::{DiagramNodeVm, DiagramVm, PointVm};
use serde_json::{Value, json};

/// A small seeded generator, so every case can be run again from its seed.
struct Rng(u64);

impl Rng {
    const fn next(&mut self) -> u64 {
        self.0 ^= self.0 << 13;
        self.0 ^= self.0 >> 7;
        self.0 ^= self.0 << 17;
        self.0
    }
    fn below(&mut self, n: usize) -> usize {
        usize::try_from(self.next() % u64::try_from(n.max(1)).unwrap_or(1)).unwrap_or_default()
    }
}

const WORDS: [&str; 12] = [
    "Check",
    "the",
    "order",
    "refund",
    "Approved?",
    "Send",
    "an",
    "email",
    "to",
    "finance",
    "WAREHOUSE",
    "x",
];

fn words(rng: &mut Rng, most: usize) -> String {
    let mut out = String::new();
    for _ in 0..rng.below(12) {
        let word = WORDS[rng.below(WORDS.len())];
        if out.len() + word.len() + 1 > most {
            break;
        }
        if !out.is_empty() {
            out.push(' ');
        }
        out.push_str(word);
    }
    out
}

fn diagram(rng: &mut Rng) -> Value {
    let count = 1 + rng.below(60);
    let nodes: Vec<Value> = (0..count)
        .map(|i| {
            let shape = ["box", "box", "round", "diamond"][rng.below(4)];
            let id = if i > 0 && rng.below(20) == 0 {
                format!("n{}", i - 1)
            } else {
                format!("n{i}")
            };
            json!({"id": id, "label": words(rng, 80), "shape": shape})
        })
        .collect();
    let edges: Vec<Value> = (0..rng.below(121))
        .map(|_| {
            let from = format!("n{}", rng.below(count + 1));
            let to = if rng.below(10) == 0 { from.clone() } else { format!("n{}", rng.below(count)) };
            json!({"from": from, "to": to, "label": if rng.below(3) == 0 { words(rng, 40) } else { String::new() }})
        })
        .collect();
    let direction = if rng.below(4) == 0 { "right" } else { "down" };
    json!({"title": "Generated", "direction": direction, "nodes": nodes, "edges": edges})
}

/// Places on the layout's half-point grid are equal or apart.
fn same(a: f64, b: f64) -> bool {
    (a - b).abs() < 1e-9
}

/// How far inside a box a point is: below 1 is inside, 1 is on its edge.
fn depth(n: &DiagramNodeVm, p: PointVm) -> f64 {
    let (a, b) = (n.w / 2.0, n.h / 2.0);
    let (dx, dy) = ((p.x - n.x - a).abs() / a, (p.y - n.y - b).abs() / b);
    if n.shape == "diamond" {
        dx + dy
    } else {
        dx.max(dy)
    }
}

fn on_edge(n: &DiagramNodeVm, p: PointVm) -> bool {
    (depth(n, p) - 1.0).abs() < 0.06
}

/// Whether the straight piece from p to q passes through a box's inside.
fn crosses(n: &DiagramNodeVm, p: PointVm, q: PointVm) -> bool {
    (0..=40).any(|i| {
        let t = f64::from(i) / 40.0;
        depth(
            n,
            PointVm {
                x: p.x + (q.x - p.x) * t,
                y: p.y + (q.y - p.y) * t,
            },
        ) < 0.94
    })
}

fn check(d: &DiagramVm, seed: u64, valid_edges: usize) {
    assert!(
        d.width.is_finite() && d.height.is_finite(),
        "seed {seed}: a size that is not a number"
    );
    assert_eq!(
        d.edges.len(),
        valid_edges,
        "seed {seed}: arrows dropped or invented"
    );
    for (i, a) in d.nodes.iter().enumerate() {
        assert!(
            a.x >= 0.0 && a.y >= 0.0,
            "seed {seed}: {} starts outside the drawing",
            a.id
        );
        assert!(
            a.x + a.w <= d.width + 0.5 && a.y + a.h <= d.height + 0.5,
            "seed {seed}: {} ends outside",
            a.id
        );
        for b in &d.nodes[i + 1..] {
            let apart = a.x + a.w <= b.x + 0.5
                || b.x + b.w <= a.x + 0.5
                || a.y + a.h <= b.y + 0.5
                || b.y + b.h <= a.y + 0.5;
            assert!(apart, "seed {seed}: {} and {} overlap", a.id, b.id);
        }
    }
    let node = |id: &str| d.nodes.iter().find(|n| n.id == id).expect("an arrow's box");
    for e in &d.edges {
        let at = format!("seed {seed}: the arrow {} to {}", e.from, e.to);
        let pts = &e.points;
        assert!(pts.len() >= 2, "{at} has no line");
        assert!(
            on_edge(node(&e.from), pts[0]),
            "{at} does not leave its first box's edge: {:?}",
            pts[0]
        );
        assert!(
            on_edge(node(&e.to), pts[pts.len() - 1]),
            "{at} does not reach its second box's edge"
        );
        for w in pts.windows(2) {
            assert!(
                same(w[0].x, w[1].x) || same(w[0].y, w[1].y),
                "{at} turns at an angle: {:?} to {:?}",
                w[0],
                w[1]
            );
            for n in &d.nodes {
                assert!(
                    !crosses(n, w[0], w[1]),
                    "{at} passes through {}: {:?} to {:?}",
                    n.id,
                    w[0],
                    w[1]
                );
            }
            assert!(
                w.iter()
                    .all(|p| p.x >= 0.0 && p.y >= 0.0 && p.x <= d.width && p.y <= d.height),
                "{at} leaves"
            );
        }
        let Some(label) = e.label_at else {
            assert!(e.label.is_empty(), "{at} lost its label");
            continue;
        };
        let on_line = pts.windows(2).any(|w| {
            let (lo_x, hi_x) = (w[0].x.min(w[1].x), w[0].x.max(w[1].x));
            let (lo_y, hi_y) = (w[0].y.min(w[1].y), w[0].y.max(w[1].y));
            label.x >= lo_x - 1.0
                && label.x <= hi_x + 1.0
                && label.y >= lo_y - 1.0
                && label.y <= hi_y + 1.0
        });
        assert!(on_line, "{at}: its label is not on its line");
        #[allow(
            clippy::cast_precision_loss,
            reason = "a label is at most 40 characters"
        )]
        let half_w = e.label.chars().count() as f64 * 3.2 + 6.0;
        for n in &d.nodes {
            let apart = label.x + half_w <= n.x + 0.5
                || n.x + n.w <= label.x - half_w + 0.5
                || label.y + 9.0 <= n.y + 0.5
                || n.y + n.h <= label.y - 9.0 + 0.5;
            assert!(apart, "{at}: its label covers {}", n.id);
        }
    }
}

#[test]
fn any_diagram_lays_out_with_boxes_apart_and_arrows_around_them() {
    for seed in 1..=300_u64 {
        let mut rng = Rng(seed.wrapping_mul(0x9E37_79B9_7F4A_7C15) | 1);
        let doc = diagram(&mut rng);
        let ids: Vec<&str> = doc["nodes"]
            .as_array()
            .into_iter()
            .flatten()
            .filter_map(|n| n["id"].as_str())
            .collect();
        let valid = doc["edges"]
            .as_array()
            .into_iter()
            .flatten()
            .filter(|e| {
                let (from, to) = (
                    e["from"].as_str().unwrap_or_default(),
                    e["to"].as_str().unwrap_or_default(),
                );
                from != to && ids.contains(&from) && ids.contains(&to)
            })
            .count();
        let body = artifact_body("diagram", "diagram.json", &doc.to_string());
        assert!(body.error.is_empty(), "seed {seed}: {}", body.error);
        check(&body.diagram.expect("a diagram"), seed, valid);
    }
}
