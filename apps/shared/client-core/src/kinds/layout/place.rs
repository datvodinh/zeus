use super::order::positions;
use super::route::reach;
use super::{Graph, Shape};

/// Rounds of placement, down and up in turn, until nothing moves.
const SWEEPS: usize = 40;
/// Room across between two boxes, a box and an arrow, and two arrows.
const BOX_GAP: f64 = 32.0;
const EDGE_GAP: f64 = 16.0;
const LINE_GAP: f64 = 12.0;

/// Places every node across, keeping each rank's order and room, so the arrows' pieces are as short as they can be
/// in sum (weighted, so long arrows run straight). Each rank in turn is solved exactly with its neighbours held.
pub(super) fn place(g: &Graph) -> Vec<f64> {
    let mut x = vec![0.0; g.rank.len()];
    for rank in &g.ranks {
        let mut at = 0.0;
        for (i, &v) in rank.iter().enumerate() {
            if i > 0 {
                at += gap(g, rank[i - 1], v);
            }
            x[v] = at;
        }
        for &v in rank {
            x[v] -= at / 2.0;
        }
    }
    let pos = positions(g);
    for i in 0..SWEEPS {
        let ranks: Vec<usize> = if i % 2 == 0 {
            (0..g.ranks.len()).collect()
        } else {
            (0..g.ranks.len()).rev().collect()
        };
        let moved = ranks
            .into_iter()
            .map(|r| solve(g, &mut x, r))
            .fold(0.0, f64::max);
        if moved.max(move_arrows(g, &mut x, &pos)) < 0.25 {
            break;
        }
    }
    let left = (0..x.len())
        .map(|v| x[v] - g.cross[v] / 2.0)
        .fold(f64::INFINITY, f64::min);
    if left.is_finite() {
        for v in &mut x {
            *v -= left;
        }
    }
    x
}

/// Moves each arrow that would turn twice, at both ends, into line with one end when the room in its ranks allows,
/// so it turns once: the arrow's points move together, to the nearest place in reach of either end's side. A
/// diamond's branches are always in reach, by a lower side or a side corner.
pub(super) fn straighten(g: &Graph, x: &mut [f64]) {
    let pos = positions(g);
    for path in g.paths.iter().filter(|p| p.len() > 1) {
        let points: Vec<usize> = path[1..].iter().map(|&s| g.segs[s].upper).collect();
        let at = x[points[0]];
        let (from, to) = (g.segs[path[0]].upper, g.segs[path[path.len() - 1]].lower);
        if points.iter().any(|&p| (x[p] - at).abs() > 0.5) || g.shape[from] == Some(Shape::Diamond)
        {
            continue;
        }
        let ends = [
            (x[from], reach(g, from, true)),
            (x[to], reach(g, to, false)),
        ];
        if ends
            .iter()
            .any(|&(mid, reach)| (at - mid).abs() <= reach + 0.5)
        {
            continue;
        }
        let (lo, hi) = room(g, x, &pos, &points);
        let best = ends
            .iter()
            .filter_map(|&(mid, reach)| {
                let (a, b) = (lo.max(mid - reach), hi.min(mid + reach));
                (a <= b).then(|| at.clamp(a, b))
            })
            .min_by(|a, b| (a - at).abs().total_cmp(&(b - at).abs()));
        if let Some(best) = best {
            for &p in &points {
                x[p] = best;
            }
        }
    }
}

/// Straightens each long arrow: its points split into the fewest runs that each fit one place across in every rank
/// they pass, so it steps aside only where a rank leaves it no room. The first run lines up with where the arrow
/// leaves its box and the last with where it arrives, when they fit; a run between keeps its points' middle place.
pub(super) fn runs(g: &Graph, x: &mut [f64]) {
    let pos = positions(g);
    for path in g.paths.iter().filter(|p| p.len() > 2) {
        let points: Vec<usize> = path[1..].iter().map(|&s| g.segs[s].upper).collect();
        let (first, last) = (&g.segs[path[0]], &g.segs[path[path.len() - 1]]);
        let leaves = x[first.upper] + first.off_upper;
        let arrives = x[last.lower] + last.off_lower;
        let mut start = 0;
        while start < points.len() {
            let (mut lo, mut hi) = room(g, x, &pos, &points[start..=start]);
            let mut end = start + 1;
            while end < points.len() {
                let (l, h) = room(g, x, &pos, &points[end..=end]);
                if lo.max(l) > hi.min(h) {
                    break;
                }
                (lo, hi) = (lo.max(l), hi.min(h));
                end += 1;
            }
            if lo > hi {
                start = end;
                continue;
            }
            let mut now: Vec<f64> = points[start..end].iter().map(|&p| x[p]).collect();
            now.sort_by(f64::total_cmp);
            let fits = |at: f64| (lo..=hi).contains(&at);
            let at = if start == 0 && end == points.len() && fits(arrives) && fits(leaves) {
                if last.weight >= first.weight {
                    arrives
                } else {
                    leaves
                }
            } else if end == points.len() && fits(arrives) {
                arrives
            } else if start == 0 && fits(leaves) {
                leaves
            } else {
                now[now.len() / 2].clamp(lo, hi)
            };
            for &p in &points[start..end] {
                x[p] = at;
            }
            start = end;
        }
    }
}

/// Moves each long arrow's points together, which placing one rank at a time cannot: to where its two ends want
/// it, as far as the room in its ranks allows, when that shortens it. Answers how far the furthest moved.
fn move_arrows(g: &Graph, x: &mut [f64], pos: &[usize]) -> f64 {
    let mut moved: f64 = 0.0;
    for path in g.paths.iter().filter(|p| p.len() > 2) {
        let points: Vec<usize> = path[1..].iter().map(|&s| g.segs[s].upper).collect();
        let (first, last) = (&g.segs[path[0]], &g.segs[path[path.len() - 1]]);
        let mut wants = vec![
            (
                x[first.upper] + first.off_upper - first.off_lower,
                first.weight,
            ),
            (x[last.lower] + last.off_lower - last.off_upper, last.weight),
        ];
        let (lo, hi) = room(g, x, pos, &points);
        if lo > hi {
            continue;
        }
        let to = median(&mut wants).clamp(lo, hi);
        let length = |x: &[f64]| -> f64 {
            path.iter()
                .map(|&s| {
                    let s = &g.segs[s];
                    s.weight * (x[s.upper] + s.off_upper - x[s.lower] - s.off_lower).abs()
                })
                .sum()
        };
        let before = length(x);
        let was: Vec<f64> = points.iter().map(|&p| x[p]).collect();
        for &p in &points {
            x[p] = to;
        }
        if length(x) < before - 1e-6 {
            moved = was.iter().map(|w| (w - to).abs()).fold(moved, f64::max);
        } else {
            for (&p, &w) in points.iter().zip(&was) {
                x[p] = w;
            }
        }
    }
    moved
}

/// The places across where all of an arrow's points fit in their ranks beside their neighbours.
fn room(g: &Graph, x: &[f64], pos: &[usize], points: &[usize]) -> (f64, f64) {
    let (mut lo, mut hi) = (f64::NEG_INFINITY, f64::INFINITY);
    for &p in points {
        let rank = &g.ranks[g.rank[p]];
        if let Some(&left) = pos[p].checked_sub(1).and_then(|i| rank.get(i)) {
            lo = lo.max(x[left] + gap(g, left, p));
        }
        if let Some(&right) = rank.get(pos[p] + 1) {
            hi = hi.min(x[right] - gap(g, p, right));
        }
    }
    (lo, hi)
}

/// The least distance between the middles of two neighbours in a rank.
pub(super) fn gap(g: &Graph, a: usize, b: usize) -> f64 {
    let room = match (g.shape[a].is_some(), g.shape[b].is_some()) {
        (true, true) => BOX_GAP,
        (false, false) => LINE_GAP,
        _ => EDGE_GAP,
    };
    f64::midpoint(g.cross[a], g.cross[b]) + room
}

/// Nodes of a rank pooled into one block because the room between them holds them together.
struct Block {
    first: usize,
    at: f64,
    wants: Vec<(f64, f64)>,
}

/// One rank placed with the rest held: each node wants to sit in line with its neighbours (a weighted median), and
/// neighbours that would overlap are pooled (pool adjacent violators, shifted by the room before each node).
/// Answers how far the furthest node moved.
fn solve(g: &Graph, x: &mut [f64], r: usize) -> f64 {
    let rank = &g.ranks[r];
    let mut blocks: Vec<Block> = Vec::with_capacity(rank.len());
    let mut room = Vec::with_capacity(rank.len());
    let mut sum = 0.0;
    for (i, &v) in rank.iter().enumerate() {
        if i > 0 {
            sum += gap(g, rank[i - 1], v);
        }
        room.push(sum);
        let mut wants = wants(g, x, v);
        for w in &mut wants {
            w.0 -= sum;
        }
        let mut block = Block {
            first: i,
            at: median(&mut wants),
            wants,
        };
        while blocks.last().is_some_and(|b| b.at > block.at) {
            let Some(mut prev) = blocks.pop() else { break };
            prev.wants.append(&mut block.wants);
            block = Block {
                first: prev.first,
                at: median(&mut prev.wants),
                wants: prev.wants,
            };
        }
        blocks.push(block);
    }
    let mut moved: f64 = 0.0;
    for (k, b) in blocks.iter().enumerate() {
        let end = blocks.get(k + 1).map_or(rank.len(), |next| next.first);
        for i in b.first..end {
            let new = b.at + room[i];
            moved = moved.max((new - x[rank[i]]).abs());
            x[rank[i]] = new;
        }
    }
    moved
}

/// Where v's neighbours want it, each with the weight of its pull; a node with none wants to stay.
fn wants(g: &Graph, x: &[f64], v: usize) -> Vec<(f64, f64)> {
    let up = g.above[v].iter().map(|&s| {
        let s = &g.segs[s];
        (x[s.upper] + s.off_upper - s.off_lower, s.weight)
    });
    let down = g.below[v].iter().map(|&s| {
        let s = &g.segs[s];
        (x[s.lower] + s.off_lower - s.off_upper, s.weight)
    });
    let mut wants: Vec<(f64, f64)> = up.chain(down).collect();
    if wants.is_empty() {
        wants.push((x[v], 1.0));
    }
    wants
}

/// The weighted median; when it falls between two wants, the middle of them, so a node sits centred over two.
fn median(wants: &mut [(f64, f64)]) -> f64 {
    wants.sort_by(|a, b| a.0.total_cmp(&b.0));
    let half = wants.iter().map(|w| w.1).sum::<f64>() / 2.0;
    let mut sum = 0.0;
    for (i, w) in wants.iter().enumerate() {
        sum += w.1;
        if (sum - half).abs() < 1e-9 {
            return wants
                .get(i + 1)
                .map_or(w.0, |next| f64::midpoint(w.0, next.0));
        }
        if sum > half {
            return w.0;
        }
    }
    wants.last().map_or(0.0, |w| w.0)
}
