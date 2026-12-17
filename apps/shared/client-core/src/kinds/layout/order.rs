use super::Graph;

/// Rounds of reordering, down and up in turn; the order with the fewest crossings wins.
const SWEEPS: usize = 24;

pub(super) fn order(g: &mut Graph) {
    g.ranks = first_order(g);
    let mut pos = positions(g);
    let mut best = g.ranks.clone();
    let mut fewest = crossings(g, &pos);
    for i in 0..SWEEPS {
        if fewest == 0 {
            break;
        }
        sweep(g, &mut pos, i % 2 == 0);
        transpose(g, &mut pos);
        let c = crossings(g, &pos);
        if c < fewest {
            fewest = c;
            best.clone_from(&g.ranks);
        }
    }
    g.ranks = best;
}

/// Each node's place in its rank.
pub(super) fn positions(g: &Graph) -> Vec<usize> {
    let mut pos = vec![0; g.rank.len()];
    for rank in &g.ranks {
        for (i, &v) in rank.iter().enumerate() {
            pos[v] = i;
        }
    }
    pos
}

/// Ranks filled in the order a depth-first walk down from the boxes nothing points at meets them, which keeps each
/// branch together and the boxes in the order they were written.
fn first_order(g: &Graph) -> Vec<Vec<usize>> {
    let count = g.rank.iter().max().map_or(0, |r| r + 1);
    let mut ranks = vec![Vec::new(); count];
    let mut seen = vec![false; g.rank.len()];
    let starts = (0..g.boxes)
        .filter(|&v| g.above[v].is_empty())
        .chain(0..g.rank.len());
    for start in starts {
        let mut stack = vec![start];
        while let Some(v) = stack.pop() {
            if seen[v] {
                continue;
            }
            seen[v] = true;
            ranks[g.rank[v]].push(v);
            stack.extend(g.below[v].iter().rev().map(|&s| g.segs[s].lower));
        }
    }
    ranks
}

/// One rank after another, each node moves to the average place of its neighbours in the rank before; a node with
/// none there keeps its place.
#[allow(
    clippy::cast_precision_loss,
    reason = "places in a rank are small counts"
)]
fn sweep(g: &mut Graph, pos: &mut [usize], down: bool) {
    let count = g.ranks.len();
    let ranks: Vec<usize> = if down {
        (1..count).collect()
    } else {
        (0..count.saturating_sub(1)).rev().collect()
    };
    for r in ranks {
        let mut moving: Vec<(f64, usize)> = Vec::new();
        let mut kept = vec![None; g.ranks[r].len()];
        for (i, &v) in g.ranks[r].iter().enumerate() {
            let segs = if down { &g.above[v] } else { &g.below[v] };
            if segs.is_empty() {
                kept[i] = Some(v);
                continue;
            }
            let sum: usize = segs
                .iter()
                .map(|&s| {
                    pos[if down {
                        g.segs[s].upper
                    } else {
                        g.segs[s].lower
                    }]
                })
                .sum();
            moving.push((sum as f64 / segs.len() as f64, v));
        }
        moving.sort_by(|a, b| a.0.total_cmp(&b.0));
        let mut moving = moving.into_iter().map(|(_, v)| v);
        g.ranks[r] = kept
            .into_iter()
            .map(|k| k.or_else(|| moving.next()).unwrap_or_default())
            .collect();
        for (i, &v) in g.ranks[r].iter().enumerate() {
            pos[v] = i;
        }
    }
}

/// Swaps neighbours in a rank while that crosses fewer arrows.
fn transpose(g: &mut Graph, pos: &mut [usize]) {
    for _ in 0..8 {
        let mut better = false;
        for r in 0..g.ranks.len() {
            for i in 0..g.ranks[r].len().saturating_sub(1) {
                let (v, w) = (g.ranks[r][i], g.ranks[r][i + 1]);
                if pair_crossings(g, pos, w, v) < pair_crossings(g, pos, v, w) {
                    g.ranks[r].swap(i, i + 1);
                    pos[v] = i + 1;
                    pos[w] = i;
                    better = true;
                }
            }
        }
        if !better {
            break;
        }
    }
}

/// How many of v's segments cross w's when v is left of w.
fn pair_crossings(g: &Graph, pos: &[usize], v: usize, w: usize) -> usize {
    let mut count = 0;
    for &a in &g.above[v] {
        count += g.above[w]
            .iter()
            .filter(|&&b| pos[g.segs[a].upper] > pos[g.segs[b].upper])
            .count();
    }
    for &a in &g.below[v] {
        count += g.below[w]
            .iter()
            .filter(|&&b| pos[g.segs[a].lower] > pos[g.segs[b].lower])
            .count();
    }
    count
}

/// How many pairs of segments cross, rank by rank.
pub(super) fn crossings(g: &Graph, pos: &[usize]) -> usize {
    let mut pairs: Vec<Vec<(usize, usize)>> = vec![Vec::new(); g.ranks.len()];
    for s in &g.segs {
        pairs[g.rank[s.upper]].push((pos[s.upper], pos[s.lower]));
    }
    pairs.iter_mut().map(|p| inversions(p)).sum()
}

/// Pairs out of order by their lower ends once sorted by their upper ones, counted with a Fenwick tree.
fn inversions(pairs: &mut [(usize, usize)]) -> usize {
    pairs.sort_unstable();
    let size = pairs.iter().map(|p| p.1).max().map_or(0, |m| m + 1);
    let mut tree = vec![0usize; size + 1];
    let mut total = 0;
    for (seen, &(_, lower)) in pairs.iter().enumerate() {
        let (mut i, mut at_most) = (lower + 1, 0);
        while i > 0 {
            at_most += tree[i];
            i &= i - 1;
        }
        total += seen - at_most;
        let mut i = lower + 1;
        while i <= size {
            tree[i] += 1;
            i += i.isolate_lowest_one();
        }
    }
    total
}
