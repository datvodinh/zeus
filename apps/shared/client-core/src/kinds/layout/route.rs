use super::order::positions;
use super::{Graph, MARGIN, Shape, radius};

/// Arrows along one side of a box: at most this far apart when spread, at least this far apart, and clear of its
/// corners by this much.
const PORT_GAP: f64 = 40.0;
const PORT_MIN: f64 = 10.0;
const CORNER_ROOM: f64 = 4.0;
/// A half gap with no turn in it; the room above and below the turns; between two turns.
const GAP: f64 = 12.0;
const TURN_PAD: f64 = 14.0;
const TRACK_GAP: f64 = 10.0;
/// Room around a label along its arrow.
const LABEL_PAD: f64 = 4.0;
/// Closer than this across, an arrow's end on a box moves into line with the rest of it; closer than a hair, two
/// places are one line.
const SAME: f64 = 0.5;
const HAIR: f64 = 0.01;

pub(super) struct Routed {
    /// Each node's middle along the main axis.
    pub mid: Vec<f64>,
    /// Each arrow's line and label center, as (across, along).
    pub lines: Vec<Vec<(f64, f64)>>,
    pub labels: Vec<Option<(f64, f64)>>,
    /// The drawing's length along the main axis, margins included.
    pub extent: f64,
}

/// Spreads the arrows along each side of a box in the order of the nodes they go to, for placement to line up.
pub(super) fn spread_ports(g: &mut Graph) {
    let pos = positions(g);
    for v in 0..g.boxes {
        let mut below = g.below[v].clone();
        below.sort_by_key(|&s| pos[g.segs[s].lower]);
        for (&s, off) in below.iter().zip(spread(g, v, below.len(), true)) {
            g.segs[s].off_upper = off;
        }
        let mut above = g.above[v].clone();
        above.sort_by_key(|&s| pos[g.segs[s].upper]);
        for (&s, off) in above.iter().zip(spread(g, v, above.len(), false)) {
            g.segs[s].off_lower = off;
        }
    }
}

/// A diamond's arrows leave by its corners and lower sides as routing decides, so placement aims them at its middle.
#[allow(clippy::cast_precision_loss, reason = "a side holds few arrows")]
fn spread(g: &Graph, v: usize, k: usize, below: bool) -> Vec<f64> {
    if k < 2 || (below && g.shape[v] == Some(Shape::Diamond)) {
        return vec![0.0; k];
    }
    let step = (2.0 * reach(g, v, below) / (k - 1) as f64).min(PORT_GAP);
    (0..k)
        .map(|i| (i as f64 - (k - 1) as f64 / 2.0) * step)
        .collect()
}

/// How far from v's middle across an arrow can meet its lower side (below) or upper side and run straight: a box's
/// side short of its corners; a diamond's lower sides, and its upper sides only when more than one arrow comes in,
/// else its top corner.
pub(super) fn reach(g: &Graph, v: usize, below: bool) -> f64 {
    let half = g.cross[v] / 2.0;
    match g.shape[v] {
        Some(Shape::Diamond) if below => half - 2.0,
        Some(Shape::Diamond) if g.above[v].len() > 1 => half / 2.0,
        Some(shape @ (Shape::Box | Shape::Round)) => {
            (half - radius(shape, g.cross[v], g.main[v]) - CORNER_ROOM).max(0.0)
        }
        _ => 0.0,
    }
}

/// Every arrow's line: where it leaves and reaches each box, a track for each turn, then the ranks' places along
/// the main axis from the room their labels and turns take.
#[allow(clippy::cast_precision_loss, reason = "a gap holds few tracks")]
pub(super) fn route(g: &Graph, x: &[f64]) -> Routed {
    let pos = positions(g);
    let mut ends = Ends {
        up: g.segs.iter().map(|seg| x[seg.upper]).collect(),
        down: g.segs.iter().map(|seg| x[seg.lower]).collect(),
        side: vec![None; g.segs.len()],
    };
    for v in 0..g.boxes {
        leave(g, x, &pos, v, &mut ends);
        arrive(g, x, &pos, v, &mut ends);
    }
    for (s, seg) in g.segs.iter().enumerate() {
        if (ends.up[s] - ends.down[s]).abs() < SAME {
            if g.is_box(seg.upper) && ends.side[s].is_none() {
                ends.up[s] = ends.down[s];
            } else if g.is_box(seg.lower) {
                ends.down[s] = ends.up[s];
            }
        }
    }
    let (track, count) = tracks(g, &ends);
    let size: Vec<f64> = g
        .ranks
        .iter()
        .map(|rank| {
            let along = |v: usize| {
                if g.is_box(v) || g.main[v] == 0.0 {
                    g.main[v]
                } else {
                    g.main[v] + LABEL_PAD
                }
            };
            rank.iter().map(|&v| along(v)).fold(0.0, f64::max)
        })
        .collect();
    let mut top = Vec::with_capacity(size.len());
    let mut at = MARGIN;
    for (rank, room) in size.iter().enumerate() {
        top.push(at);
        at += room;
        if rank + 1 < size.len() {
            at += if count[rank] == 0 {
                GAP
            } else {
                2.0 * TURN_PAD + (count[rank] - 1) as f64 * TRACK_GAP
            };
        }
    }
    let mid: Vec<f64> = g
        .rank
        .iter()
        .map(|&rank| top[rank] + size[rank] / 2.0)
        .collect();
    let plan = Plan {
        g,
        x,
        ends,
        track,
        top,
        size,
        mid,
    };
    let lines = (0..g.paths.len()).map(|edge| plan.line(edge)).collect();
    let labels = g
        .label_at
        .iter()
        .map(|point| point.map(|p| (x[p], plan.mid[p])))
        .collect();
    Routed {
        mid: plan.mid,
        lines,
        labels,
        extent: at + MARGIN,
    }
}

/// Everything an arrow's line is drawn from.
struct Plan<'a> {
    g: &'a Graph,
    x: &'a [f64],
    ends: Ends,
    track: Vec<usize>,
    /// Each rank's start along the main axis and its length.
    top: Vec<f64>,
    size: Vec<f64>,
    mid: Vec<f64>,
}

impl Plan<'_> {
    /// One arrow's line from its first box to its second: out of the first box's side (or across from a diamond's
    /// corner), a turn on its track in each gap where the two ends differ, straight through each rank it passes.
    #[allow(clippy::cast_precision_loss, reason = "a gap holds few tracks")]
    fn line(&self, edge: usize) -> Vec<(f64, f64)> {
        let (g, ends) = (self.g, &self.ends);
        let Some(&first) = g.paths[edge].first() else {
            return Vec::new();
        };
        let from = g.segs[first].upper;
        let mut pts = Vec::new();
        if let Some(corner) = ends.side[first] {
            pts.push((corner, self.mid[from]));
            pts.push((ends.up[first], self.mid[from]));
        } else {
            pts.push((ends.up[first], self.side_at(from, ends.up[first], 1.0)));
        }
        for &s in &g.paths[edge] {
            let (rank, lower) = (g.rank[g.segs[s].upper], g.segs[s].lower);
            if (ends.up[s] - ends.down[s]).abs() >= HAIR {
                let turn =
                    self.top[rank] + self.size[rank] + TURN_PAD + self.track[s] as f64 * TRACK_GAP;
                pts.push((ends.up[s], turn));
                pts.push((ends.down[s], turn));
            }
            if g.is_box(lower) {
                pts.push((ends.down[s], self.side_at(lower, ends.down[s], -1.0)));
            } else {
                pts.push((ends.down[s], self.top[rank + 1]));
                pts.push((ends.down[s], self.top[rank + 1] + self.size[rank + 1]));
            }
        }
        let mut pts = simplify(pts);
        if g.turned[edge] {
            pts.reverse();
        }
        pts
    }

    /// Where a line at `at` across meets v's lower side (dir 1) or upper side (dir -1), along the main axis.
    fn side_at(&self, v: usize, at: f64, dir: f64) -> f64 {
        let (g, half) = (self.g, self.g.main[v] / 2.0);
        if g.shape[v] == Some(Shape::Diamond) {
            let t = ((at - self.x[v]).abs() / (g.cross[v] / 2.0)).min(1.0);
            return self.mid[v] + dir * half * (1.0 - t);
        }
        self.mid[v] + dir * half
    }
}

/// Where each segment leaves its upper node and reaches its lower one, across; and for an arrow that leaves a
/// diamond by a side corner, that corner.
struct Ends {
    up: Vec<f64>,
    down: Vec<f64>,
    side: Vec<Option<f64>>,
}

/// Where v's arrows leave it. A box's run straight down when the node below is in reach of its side. A diamond's
/// drop from its lower sides when in reach, and its outermost branches leave by the side corners, as in a flowchart.
fn leave(g: &Graph, x: &[f64], pos: &[usize], v: usize, ends: &mut Ends) {
    let mut segs = g.below[v].clone();
    segs.sort_by_key(|&s| pos[g.segs[s].lower]);
    let wants: Vec<f64> = segs.iter().map(|&s| x[g.segs[s].lower]).collect();
    if g.shape[v] != Some(Shape::Diamond) {
        let spread: Vec<f64> = segs.iter().map(|&s| g.segs[s].off_upper).collect();
        for (&s, off) in segs
            .iter()
            .zip(snap(x[v], reach(g, v, true), &spread, &wants))
        {
            ends.up[s] = x[v] + off;
        }
        return;
    }
    let half = g.cross[v] / 2.0;
    let last = segs.len().saturating_sub(1);
    for (i, (&s, &to)) in segs.iter().zip(&wants).enumerate() {
        let branch = last > 0 && !g.turned[g.segs[s].edge] && clear(g, x, pos, v, to);
        if (to - x[v]).abs() < reach(g, v, true) {
            ends.up[s] = to;
        } else if branch && i == 0 && to < x[v] {
            ends.side[s] = Some(x[v] - half);
            ends.up[s] = to;
        } else if branch && i == last && to > x[v] {
            ends.side[s] = Some(x[v] + half);
            ends.up[s] = to;
        } else {
            ends.up[s] = x[v];
        }
    }
}

/// Where v's arrows reach it, in line with the node above when in reach: one arrow reaches a diamond at its top
/// corner, more along its upper sides.
fn arrive(g: &Graph, x: &[f64], pos: &[usize], v: usize, ends: &mut Ends) {
    let mut segs = g.above[v].clone();
    segs.sort_by_key(|&s| pos[g.segs[s].upper]);
    let wants: Vec<f64> = segs.iter().map(|&s| x[g.segs[s].upper]).collect();
    let spread: Vec<f64> = segs.iter().map(|&s| g.segs[s].off_lower).collect();
    for (&s, off) in segs
        .iter()
        .zip(snap(x[v], reach(g, v, false), &spread, &wants))
    {
        ends.down[s] = x[v] + off;
    }
}

/// The offsets along a side, in order and `PORT_MIN` apart (closer when the side is short): in line with the node
/// each arrow goes to when that falls on the side and leaves room for the arrows after it, so the arrow runs
/// straight, and at its spread place when not.
#[allow(clippy::cast_precision_loss, reason = "a side holds few arrows")]
fn snap(at: f64, reach: f64, spread: &[f64], wants: &[f64]) -> Vec<f64> {
    let k = spread.len();
    let room = if k > 1 {
        PORT_MIN.min(2.0 * reach / (k - 1) as f64)
    } else {
        0.0
    };
    let mut out = Vec::with_capacity(k);
    let mut prev = f64::NEG_INFINITY;
    for (i, (&home, &want)) in spread.iter().zip(wants).enumerate() {
        let want = want - at;
        let last = reach - (k - 1 - i) as f64 * room;
        let next = spread.get(i + 1).map_or(f64::INFINITY, |n| n - room);
        let off = if want >= -reach && want <= last.min(next) && want >= prev + room {
            want
        } else {
            home.max(prev + room).min(last)
        };
        out.push(off);
        prev = off;
    }
    out
}

/// Whether a line from v's side corner across to `to`, then down, passes nothing else in v's rank.
fn clear(g: &Graph, x: &[f64], pos: &[usize], v: usize, to: f64) -> bool {
    let rank = &g.ranks[g.rank[v]];
    let left = to < x[v];
    let next = if left {
        pos[v].checked_sub(1).map(|j| rank[j])
    } else {
        rank.get(pos[v] + 1).copied()
    };
    next.is_none_or(|u| {
        let reach = g.cross[u] / 2.0 + 6.0;
        if left {
            x[u] + reach < to
        } else {
            x[u] - reach > to
        }
    })
}

/// One run across a gap, shared by the segments that leave the same point or reach the same point.
struct Net {
    segs: Vec<usize>,
    ups: Vec<f64>,
    downs: Vec<f64>,
    lo: f64,
    hi: f64,
}

/// Each turning segment's track in the gap below its upper rank, top first, and each gap's number of tracks.
/// Runs that overlap get their own tracks, stacked to cross the fewest lines.
fn tracks(g: &Graph, ends: &Ends) -> (Vec<usize>, Vec<usize>) {
    let mut by_gap: Vec<Vec<usize>> = vec![Vec::new(); g.ranks.len()];
    for (s, seg) in g.segs.iter().enumerate() {
        if (ends.up[s] - ends.down[s]).abs() >= HAIR {
            by_gap[g.rank[seg.upper]].push(s);
        }
    }
    let mut track = vec![0; g.segs.len()];
    let mut count = vec![0; g.ranks.len()];
    for (r, segs) in by_gap.iter().enumerate() {
        let mut nets = nets(g, segs, ends);
        nets.sort_by(|a, b| a.lo.total_cmp(&b.lo));
        for i in 1..nets.len() {
            let mut j = i;
            while j > 0 && above(&nets[j], &nets[j - 1]) < above(&nets[j - 1], &nets[j]) {
                nets.swap(j, j - 1);
                j -= 1;
            }
        }
        let mut taken: Vec<usize> = Vec::with_capacity(nets.len());
        for (i, net) in nets.iter().enumerate() {
            let t = (0..i)
                .filter(|&j| overlap(net, &nets[j]))
                .map(|j| taken[j] + 1)
                .max()
                .unwrap_or(0);
            taken.push(t);
            for &s in &net.segs {
                track[s] = t;
            }
        }
        count[r] = taken.iter().max().map_or(0, |t| t + 1);
    }
    (track, count)
}

fn nets(g: &Graph, segs: &[usize], ends: &Ends) -> Vec<Net> {
    let mut root: Vec<usize> = (0..segs.len()).collect();
    for a in 0..segs.len() {
        for b in a + 1..segs.len() {
            let (sa, sb) = (segs[a], segs[b]);
            let (ua, ub) = (&g.segs[sa], &g.segs[sb]);
            let up = ua.upper == ub.upper
                && g.is_box(ua.upper)
                && (ends.up[sa] - ends.up[sb]).abs() < SAME;
            let down = ua.lower == ub.lower
                && g.is_box(ua.lower)
                && (ends.down[sa] - ends.down[sb]).abs() < SAME;
            if up || down {
                let (ra, rb) = (find(&mut root, a), find(&mut root, b));
                root[ra] = rb;
            }
        }
    }
    let mut nets: Vec<Net> = Vec::new();
    let mut of_root = vec![usize::MAX; segs.len()];
    for (i, &s) in segs.iter().enumerate() {
        let r = find(&mut root, i);
        if of_root[r] == usize::MAX {
            of_root[r] = nets.len();
            nets.push(Net {
                segs: Vec::new(),
                ups: Vec::new(),
                downs: Vec::new(),
                lo: f64::INFINITY,
                hi: f64::NEG_INFINITY,
            });
        }
        let net = &mut nets[of_root[r]];
        net.segs.push(s);
        for (list, at) in [(&mut net.ups, ends.up[s]), (&mut net.downs, ends.down[s])] {
            if !list.iter().any(|x| (x - at).abs() < SAME) {
                list.push(at);
            }
        }
        net.lo = net.lo.min(ends.up[s]).min(ends.down[s]);
        net.hi = net.hi.max(ends.up[s]).max(ends.down[s]);
    }
    nets
}

const fn find(root: &mut [usize], i: usize) -> usize {
    let mut i = i;
    while root[i] != i {
        root[i] = root[root[i]];
        i = root[i];
    }
    i
}

/// How many lines a's run crosses, or b's crosses, when a's track is above b's.
fn above(a: &Net, b: &Net) -> usize {
    let inside = |x: f64, n: &Net| x > n.lo + SAME && x < n.hi - SAME;
    b.ups.iter().filter(|&&x| inside(x, a)).count()
        + a.downs.iter().filter(|&&x| inside(x, b)).count()
}

/// Whether two runs come close enough across to need their own tracks.
const fn overlap(a: &Net, b: &Net) -> bool {
    a.lo < b.hi + TRACK_GAP && b.lo < a.hi + TRACK_GAP
}

/// The line without repeated points or points in the middle of a straight run. A place a hair from the one before
/// takes its value, so rounding cannot tilt a straight piece.
fn simplify(pts: Vec<(f64, f64)>) -> Vec<(f64, f64)> {
    let near = |a: f64, b: f64| (a - b).abs() < 0.01;
    let mut out: Vec<(f64, f64)> = Vec::with_capacity(pts.len());
    for mut p in pts {
        if let Some(&q) = out.last() {
            if near(q.0, p.0) {
                p.0 = q.0;
            }
            if near(q.1, p.1) {
                p.1 = q.1;
            }
            if p == q {
                continue;
            }
        }
        if let [.., a, b] = out[..]
            && ((near(a.0, b.0) && near(b.0, p.0)) || (near(a.1, b.1) && near(b.1, p.1)))
        {
            out.pop();
        }
        out.push(p);
    }
    out
}
