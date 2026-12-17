//! A layered layout (Sugiyama): cycles are broken, boxes go into layers, the layers are ordered to cross few arrows,
//! everything is placed across, and each arrow is routed in right angles through the gaps. It works on a main axis
//! (down the page, or across it for "right") and a cross axis, and turns the result at the end.

mod order;
mod place;
mod route;

use std::collections::VecDeque;

/// Room around the drawing.
const MARGIN: f64 = 16.0;
/// A box's corner radius, and the most a round box's can be.
const BOX_RADIUS: f64 = 10.0;
const ROUND_RADIUS: f64 = 22.0;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(super) enum Shape {
    Box,
    Round,
    Diamond,
}

/// A box to place, with its size as drawn.
pub(super) struct Node {
    pub w: f64,
    pub h: f64,
    pub shape: Shape,
}

/// An arrow between two boxes, by their index, with its label's size (0 by 0 for none).
pub(super) struct Edge {
    pub from: usize,
    pub to: usize,
    pub label_w: f64,
    pub label_h: f64,
}

/// Where everything went: each box's top-left corner, each arrow's line from its first box to its second (empty for
/// one that cannot be drawn), and its label's center.
pub(super) struct Placed {
    pub width: f64,
    pub height: f64,
    pub corners: Vec<(f64, f64)>,
    pub lines: Vec<Vec<(f64, f64)>>,
    pub labels: Vec<Option<(f64, f64)>>,
}

/// A box's corner radius as every app draws it.
pub(super) fn radius(shape: Shape, w: f64, h: f64) -> f64 {
    match shape {
        Shape::Box => BOX_RADIUS,
        Shape::Round => ROUND_RADIUS.min(w.min(h) / 2.0),
        Shape::Diamond => 0.0,
    }
}

pub(super) fn layout(nodes: &[Node], edges: &[Edge], right: bool) -> Placed {
    let mut g = Graph::build(nodes, edges, right);
    order::order(&mut g);
    route::spread_ports(&mut g);
    let mut across = place::place(&g);
    place::runs(&g, &mut across);
    place::straighten(&g, &mut across);
    for at in &mut across {
        *at = (*at * 2.0).round() / 2.0;
    }
    let routed = route::route(&g, &across);
    let turn = |(c, m): (f64, f64)| {
        if right {
            (m + MARGIN, c + MARGIN)
        } else {
            (c + MARGIN, m)
        }
    };
    let cross_extent = (0..g.rank.len())
        .map(|v| across[v] + g.cross[v] / 2.0)
        .fold(0.0, f64::max)
        + 2.0 * MARGIN;
    let (width, height) = if right {
        (routed.extent, cross_extent)
    } else {
        (cross_extent, routed.extent)
    };
    Placed {
        width,
        height,
        corners: nodes
            .iter()
            .enumerate()
            .map(|(v, n)| {
                let (x, y) = turn((across[v], routed.mid[v]));
                (x - n.w / 2.0, y - n.h / 2.0)
            })
            .collect(),
        lines: routed
            .lines
            .into_iter()
            .map(|l| l.into_iter().map(turn).collect())
            .collect(),
        labels: routed.labels.into_iter().map(|l| l.map(turn)).collect(),
    }
}

/// The graph as it is laid out: the boxes, then one point in each rank an arrow passes. Boxes sit in even ranks;
/// the odd rank between two layers holds the arrows' labels.
struct Graph {
    /// Each node's size along the main axis and across it.
    main: Vec<f64>,
    cross: Vec<f64>,
    /// A box's shape; none for a point an arrow passes.
    shape: Vec<Option<Shape>>,
    boxes: usize,
    rank: Vec<usize>,
    /// Each rank's nodes in their order across.
    ranks: Vec<Vec<usize>>,
    segs: Vec<Seg>,
    /// For each node, the segments that reach it from above and those that leave it below.
    above: Vec<Vec<usize>>,
    below: Vec<Vec<usize>>,
    /// For each arrow, its segments from top to bottom, whether it was turned over to break a cycle, and the point
    /// that carries its label.
    paths: Vec<Vec<usize>>,
    turned: Vec<bool>,
    label_at: Vec<Option<usize>>,
}

/// A piece of an arrow between a node and one in the next rank, with where it meets each, as an offset from the
/// node's middle, and how hard placement pulls the two into line.
struct Seg {
    upper: usize,
    lower: usize,
    edge: usize,
    weight: f64,
    off_upper: f64,
    off_lower: f64,
}

impl Graph {
    fn build(nodes: &[Node], edges: &[Edge], right: bool) -> Self {
        let along = |w: f64, h: f64| if right { (w, h) } else { (h, w) };
        let count = nodes.len();
        let valid: Vec<bool> = edges
            .iter()
            .map(|edge| edge.from < count && edge.to < count && edge.from != edge.to)
            .collect();
        let turned = turned_over(count, edges, &valid);
        let ends: Vec<(usize, usize)> = edges
            .iter()
            .zip(&turned)
            .map(|(edge, &over)| {
                if over {
                    (edge.to, edge.from)
                } else {
                    (edge.from, edge.to)
                }
            })
            .collect();
        let layer = layers(count, &ends, &valid);
        let mut g = Self {
            main: Vec::new(),
            cross: Vec::new(),
            shape: Vec::new(),
            boxes: count,
            rank: Vec::new(),
            ranks: Vec::new(),
            segs: Vec::new(),
            above: Vec::new(),
            below: Vec::new(),
            paths: Vec::new(),
            turned,
            label_at: Vec::new(),
        };
        for (v, node) in nodes.iter().enumerate() {
            let (main, cross) = along(node.w, node.h);
            g.add(main, cross, Some(node.shape), 2 * layer[v]);
        }
        let (mut outs, mut ins) = (vec![0u32; count], vec![0u32; count]);
        for (&(from, to), _) in ends.iter().zip(&valid).filter(|(_, ok)| **ok) {
            outs[from] += 1;
            ins[to] += 1;
        }
        for (i, edge) in edges.iter().enumerate() {
            if !valid[i] {
                g.paths.push(Vec::new());
                g.label_at.push(None);
                continue;
            }
            let (from, to) = ends[i];
            let (top, bottom) = (g.rank[from], g.rank[to]);
            let label_rank = if g.turned[i] { bottom - 1 } else { top + 1 };
            let (mut prev, mut path, mut label) = (from, Vec::new(), None);
            for rank in top + 1..bottom {
                let carries = rank == label_rank && edge.label_w > 0.0;
                let (main, cross) = if carries {
                    along(edge.label_w, edge.label_h)
                } else {
                    (0.0, 0.0)
                };
                let point = g.add(main, cross, None, rank);
                if carries {
                    label = Some(point);
                }
                let weight = if prev == from {
                    2.0 / f64::from(outs[from])
                } else {
                    8.0
                };
                path.push(g.link(prev, point, i, weight));
                prev = point;
            }
            path.push(g.link(prev, to, i, 2.02 / f64::from(ins[to])));
            g.paths.push(path);
            g.label_at.push(label);
        }
        g
    }

    fn add(&mut self, main: f64, cross: f64, shape: Option<Shape>, rank: usize) -> usize {
        self.main.push(main);
        self.cross.push(cross);
        self.shape.push(shape);
        self.rank.push(rank);
        self.above.push(Vec::new());
        self.below.push(Vec::new());
        self.rank.len() - 1
    }

    fn link(&mut self, upper: usize, lower: usize, edge: usize, weight: f64) -> usize {
        self.segs.push(Seg {
            upper,
            lower,
            edge,
            weight,
            off_upper: 0.0,
            off_lower: 0.0,
        });
        let s = self.segs.len() - 1;
        self.below[upper].push(s);
        self.above[lower].push(s);
        s
    }

    const fn is_box(&self, v: usize) -> bool {
        v < self.boxes
    }
}

/// The arrows to turn over so none goes round in a cycle: those a depth-first walk from the boxes nothing points
/// at finds pointing back up its own path.
fn turned_over(n: usize, edges: &[Edge], valid: &[bool]) -> Vec<bool> {
    let mut out = vec![Vec::new(); n];
    let mut pointed = vec![false; n];
    for (i, e) in edges.iter().enumerate().filter(|(i, _)| valid[*i]) {
        out[e.from].push(i);
        pointed[e.to] = true;
    }
    let mut state = vec![0u8; n];
    let mut turned = vec![false; edges.len()];
    let starts = (0..n).filter(|&v| !pointed[v]).chain(0..n);
    for start in starts {
        if state[start] != 0 {
            continue;
        }
        state[start] = 1;
        let mut stack = vec![(start, 0usize)];
        while let Some((v, next)) = stack.last_mut() {
            let v = *v;
            if let Some(&i) = out[v].get(*next) {
                *next += 1;
                let w = edges[i].to;
                match state[w] {
                    0 => {
                        state[w] = 1;
                        stack.push((w, 0));
                    }
                    1 => turned[i] = true,
                    _ => {}
                }
            } else {
                state[v] = 2;
                stack.pop();
            }
        }
    }
    turned
}

/// Each box's layer: one below the lowest box pointing at it, then a box nothing points at moves down to just above
/// the nearest box it points at, so its arrows stay short.
fn layers(n: usize, ends: &[(usize, usize)], valid: &[bool]) -> Vec<usize> {
    let (mut outs, mut ins) = (vec![Vec::new(); n], vec![Vec::new(); n]);
    for (&(u, v), _) in ends.iter().zip(valid).filter(|(_, ok)| **ok) {
        outs[u].push(v);
        ins[v].push(u);
    }
    let mut waiting: Vec<usize> = ins.iter().map(Vec::len).collect();
    let mut queue: VecDeque<usize> = (0..n).filter(|&v| waiting[v] == 0).collect();
    let mut sorted = Vec::with_capacity(n);
    while let Some(v) = queue.pop_front() {
        sorted.push(v);
        for &w in &outs[v] {
            waiting[w] -= 1;
            if waiting[w] == 0 {
                queue.push_back(w);
            }
        }
    }
    let mut layer = vec![0usize; n];
    for &v in &sorted {
        for &w in &outs[v] {
            layer[w] = layer[w].max(layer[v] + 1);
        }
    }
    for &v in sorted.iter().rev() {
        if ins[v].is_empty()
            && let Some(nearest) = outs[v].iter().map(|&w| layer[w]).min()
        {
            layer[v] = nearest - 1;
        }
    }
    layer
}

#[cfg(test)]
#[path = "layout_test.rs"]
mod tests;
