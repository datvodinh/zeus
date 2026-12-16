use super::{Edge, Node, Placed, Shape, layout};

fn boxes(count: usize) -> Vec<Node> {
    (0..count)
        .map(|_| Node {
            w: 120.0,
            h: 44.0,
            shape: Shape::Box,
        })
        .collect()
}

fn arrows(pairs: &[(usize, usize)]) -> Vec<Edge> {
    pairs
        .iter()
        .map(|&(from, to)| Edge {
            from,
            to,
            label_w: 0.0,
            label_h: 0.0,
        })
        .collect()
}

/// Places on the layout's half-point grid are equal or apart.
fn same(a: f64, b: f64) -> bool {
    (a - b).abs() < 1e-9
}

fn center(p: &Placed, nodes: &[Node], v: usize) -> (f64, f64) {
    (
        p.corners[v].0 + nodes[v].w / 2.0,
        p.corners[v].1 + nodes[v].h / 2.0,
    )
}

#[test]
fn a_chain_runs_down_one_column_with_straight_arrows() {
    let nodes = boxes(3);
    let p = layout(&nodes, &arrows(&[(0, 1), (1, 2)]), false);
    let (a, b, c) = (
        center(&p, &nodes, 0),
        center(&p, &nodes, 1),
        center(&p, &nodes, 2),
    );
    assert!(
        same(a.0, b.0) && same(b.0, c.0),
        "one column: {a:?} {b:?} {c:?}"
    );
    assert!(a.1 < b.1 && b.1 < c.1);
    for line in &p.lines {
        assert_eq!(line.len(), 2, "a straight arrow: {line:?}");
        assert_eq!(line[0].0, line[1].0);
    }
    assert_eq!(
        p.lines[0][0].1,
        p.corners[0].1 + 44.0,
        "leaves the bottom of the first box"
    );
    assert_eq!(
        p.lines[0][1].1, p.corners[1].1,
        "reaches the top of the second"
    );
}

#[test]
fn right_runs_the_layers_left_to_right() {
    let nodes = boxes(3);
    let p = layout(&nodes, &arrows(&[(0, 1), (1, 2)]), true);
    let (a, b, c) = (
        center(&p, &nodes, 0),
        center(&p, &nodes, 1),
        center(&p, &nodes, 2),
    );
    assert!(
        same(a.1, b.1) && same(b.1, c.1),
        "one row: {a:?} {b:?} {c:?}"
    );
    assert!(a.0 < b.0 && b.0 < c.0);
    assert!(p.width > p.height);
}

#[test]
fn an_arrow_back_up_a_cycle_points_at_the_box_it_goes_to() {
    let nodes = boxes(3);
    let p = layout(&nodes, &arrows(&[(0, 1), (1, 2), (2, 0)]), false);
    let back = &p.lines[2];
    let (first, last) = (back[0], back[back.len() - 1]);
    assert_eq!(first.1, p.corners[2].1, "leaves the top of the lowest box");
    assert_eq!(
        last.1,
        p.corners[0].1 + 44.0,
        "reaches the bottom of the highest"
    );
    assert!(
        center(&p, &nodes, 0).1 < center(&p, &nodes, 2).1,
        "the cycle still reads top to bottom"
    );
}

#[test]
fn a_decision_leaves_by_its_side_corners_for_boxes_beside_it() {
    let mut nodes = boxes(3);
    nodes[0] = Node {
        w: 130.0,
        h: 72.0,
        shape: Shape::Diamond,
    };
    let mut edges = arrows(&[(0, 1), (0, 2)]);
    for e in &mut edges {
        e.label_w = 30.0;
        e.label_h = 18.0;
    }
    let p = layout(&nodes, &edges, false);
    let (x, y) = center(&p, &nodes, 0);
    let starts: Vec<(f64, f64)> = p.lines.iter().map(|l| l[0]).collect();
    assert!(
        starts.contains(&(x - 65.0, y)) && starts.contains(&(x + 65.0, y)),
        "corners: {starts:?}"
    );
    for (line, label) in p.lines.iter().zip(&p.labels) {
        let label = label.expect("a label");
        assert!(
            line.iter().any(|q| same(q.0, label.0)),
            "the label sits on its arrow: {line:?} {label:?}"
        );
    }
}

#[test]
fn arrows_into_a_diamond_meet_its_top_corner_or_spread_along_its_upper_sides() {
    let mut nodes = boxes(3);
    nodes[2] = Node {
        w: 130.0,
        h: 72.0,
        shape: Shape::Diamond,
    };
    let one = layout(&nodes, &arrows(&[(0, 2)]), false);
    let (x, top) = (one.corners[2].0 + 65.0, one.corners[2].1);
    assert_eq!(one.lines[0].last(), Some(&(x, top)));
    let two = layout(&nodes, &arrows(&[(0, 2), (1, 2)]), false);
    let ends: Vec<(f64, f64)> = two.lines.iter().filter_map(|l| l.last().copied()).collect();
    assert_ne!(
        ends[0], ends[1],
        "two arrows reach it at two places: {ends:?}"
    );
}

#[test]
fn a_box_nothing_points_at_sits_just_above_the_box_it_points_at() {
    let nodes = boxes(5);
    let p = layout(&nodes, &arrows(&[(0, 1), (1, 2), (2, 3), (4, 3)]), false);
    let (above, below) = (center(&p, &nodes, 2).1, center(&p, &nodes, 4).1);
    assert_eq!(
        above, below,
        "the lone box shares the layer just above the box it points at"
    );
}

#[test]
fn layers_are_ordered_so_arrows_do_not_cross() {
    let nodes = boxes(4);
    let p = layout(&nodes, &arrows(&[(0, 3), (1, 2)]), false);
    let left_first = center(&p, &nodes, 0).0 < center(&p, &nodes, 1).0;
    let left_target = center(&p, &nodes, 3).0 < center(&p, &nodes, 2).0;
    assert_eq!(left_first, left_target, "each arrow keeps to its side");
}

#[test]
fn an_arrow_that_cannot_be_drawn_has_no_line() {
    let nodes = boxes(2);
    let p = layout(&nodes, &arrows(&[(0, 0), (0, 5), (0, 1)]), false);
    assert!(p.lines[0].is_empty() && p.lines[1].is_empty());
    assert!(p.labels[0].is_none());
    assert_eq!(p.lines[2].len(), 2);
}

#[test]
fn a_lone_box_sits_inside_the_margins() {
    let nodes = boxes(1);
    let p = layout(&nodes, &[], false);
    assert_eq!(p.corners[0], (16.0, 16.0));
    assert_eq!((p.width, p.height), (152.0, 76.0));
}
