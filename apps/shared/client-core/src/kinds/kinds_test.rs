use serde_json::json;

use super::artifact_body;

fn body(kind: &str, entry: &str, value: &serde_json::Value) -> crate::view::ArtifactBodyVm {
    artifact_body(kind, entry, &value.to_string())
}

#[test]
fn a_deck_names_each_slide_by_its_place_and_words() {
    let deck = json!({"title": "Q3", "slides": [
        {"id": "intro", "eyebrow": "Quarterly review", "title": "Revenue grew", "points": ["New plans", "Fewer losses"]},
        {"id": "split", "columns": [{"title": "New", "value": "$42k"}, {"title": "Lost", "value": "$8k"}]},
        {"id": "trend", "title": "Twelve weeks", "chart": {"type": "line", "labels": ["W1", "W2"], "series": [{"values": [1, 2]}]}},
    ]});
    let out = body("deck", "deck.json", &deck);
    assert_eq!(out.title, "Q3");
    let labels: Vec<&str> = out.slides.iter().map(|s| s.label.as_str()).collect();
    assert_eq!(
        labels,
        [
            "Slide 1 · Revenue grew",
            "Slide 2",
            "Slide 3 · Twelve weeks"
        ]
    );
    assert_eq!(out.slides[0].anchor, "slide:intro");
    assert_eq!(out.slides[0].points, ["New plans", "Fewer losses"]);
    assert_eq!(out.slides[1].columns[0].value, "$42k");
    assert_eq!(
        out.slides[2].chart.as_ref().map(|c| c.kind.as_str()),
        Some("line")
    );
}

#[test]
fn a_table_writes_each_cell_as_its_column_says() {
    let table = json!({"title": "Weekly revenue", "columns": [
        {"label": "Week"}, {"label": "New", "prefix": "$", "suffix": "k", "decimals": 1}, {"label": "Paid"},
    ], "rows": [["W1", 12.25, true], ["W2", -3, false], ["W3", null, null]]});
    let out = body("table", "table.json", &table);
    let t = out.table.expect("a table");
    assert_eq!(
        t.columns.iter().map(|c| c.numeric).collect::<Vec<_>>(),
        [false, true, false]
    );
    assert_eq!(t.rows[0].cells, ["W1", "$12.2k", "Yes"]);
    assert_eq!(t.rows[1].cells, ["W2", "−$3.0k", "No"]);
    assert_eq!(t.rows[2].cells, ["W3", "", ""]);
    assert_eq!(
        (t.rows[0].anchor.as_str(), t.rows[0].label.as_str()),
        ("row:W1", "Row · W1")
    );
}

#[test]
fn a_csv_table_reads_quotes_and_finds_its_numeric_columns() {
    let csv = "\u{feff}Name,Amount,Note\r\n\"Doe, Jane\",12.5,\"said \"\"hi\"\"\"\r\nRoe,7,\"two\nlines\"\r\n";
    let out = artifact_body("table", "data.csv", csv);
    let t = out.table.expect("a table");
    assert_eq!(
        t.columns
            .iter()
            .map(|c| c.label.as_str())
            .collect::<Vec<_>>(),
        ["Name", "Amount", "Note"]
    );
    assert_eq!(
        t.columns.iter().map(|c| c.numeric).collect::<Vec<_>>(),
        [false, true, false]
    );
    assert_eq!(t.rows[0].cells, ["Doe, Jane", "12.5", "said \"hi\""]);
    assert_eq!(t.rows[1].cells, ["Roe", "7", "two\nlines"]);
    assert_eq!(t.rows[0].anchor, "row:Doe, Jane");
    let broken = artifact_body("table", "data.csv", "a,b\n\"open");
    assert!(
        broken.table.is_none() && broken.error.contains("quoted"),
        "{}",
        broken.error
    );
}

#[test]
fn a_table_with_tabs_in_its_first_line_is_cut_at_them() {
    let out = artifact_body("table", "data.csv", "Name\tOwed\nDoe, Jane\t12.5\n");
    let t = out.table.expect("a table");
    assert_eq!(t.columns[1].label, "Owed");
    assert!(t.columns[1].numeric);
    assert_eq!(t.rows[0].cells, ["Doe, Jane", "12.5"]);
}

#[test]
fn a_chart_works_out_round_ticks_once_for_every_app() {
    let chart = json!({"type": "bar", "labels": ["Mon", "Tue", "Wed"], "prefix": "$",
        "series": [{"name": "New", "values": [12, 87.5, 40]}, {"name": "Lost", "values": [3, null, 9]}]});
    let c = body("chart", "chart.json", &chart).chart.expect("a chart");
    assert_eq!((c.y_min, c.y_max), (0.0, 100.0));
    assert_eq!(
        c.ticks.iter().map(|t| t.label.as_str()).collect::<Vec<_>>(),
        ["$0", "$25", "$50", "$75", "$100"]
    );
    assert_eq!(c.series[0].shown, ["$12.0", "$87.5", "$40.0"]);
    assert_eq!(c.series[1].values, [Some(3.0), None, Some(9.0)]);
    assert_eq!(c.series[1].shown[1], "");
    assert_eq!((c.series[0].shade, c.series[1].shade), (1, 2));
}

#[test]
fn a_stacked_chart_scales_to_its_sums_and_a_line_need_not_start_at_zero() {
    let stacked = json!({"type": "area", "stacked": true, "labels": ["a", "b"],
        "series": [{"name": "x", "values": [30, 40]}, {"name": "y", "values": [50, 45]}]});
    let c = body("chart", "chart.json", &stacked)
        .chart
        .expect("a chart");
    assert!(c.stacked && c.y_max >= 85.0 && c.y_min == 0.0, "{c:?}");
    let line = json!({"type": "line", "labels": ["a", "b", "c"], "series": [{"values": [980, 1010, 1040]}]});
    let c = body("chart", "chart.json", &line).chart.expect("a chart");
    assert!(
        c.y_min > 0.0 && c.y_min <= 980.0 && c.y_max >= 1040.0,
        "{c:?}"
    );
    let negative = json!({"type": "bar", "labels": ["a"], "series": [{"values": [-12]}]});
    let c = body("chart", "chart.json", &negative)
        .chart
        .expect("a chart");
    assert!(
        c.y_min <= -12.0 && c.y_max == 0.0 && c.ticks[0].label.starts_with('−'),
        "{c:?}"
    );
    let pie = json!({"type": "pie", "labels": ["a", "b"], "series": [{"values": [1, 3]}]});
    assert_eq!(
        body("chart", "chart.json", &pie)
            .chart
            .expect("a pie")
            .ticks
            .len(),
        0,
        "a pie has no axis"
    );
}

#[test]
fn a_diagram_gives_every_box_its_anchor_place_and_lines() {
    let diagram = json!({"title": "Flow", "nodes": [
        {"id": "ask", "label": "Customer asks for a refund today"},
        {"id": "ok", "label": "Under €50?", "shape": "diamond"},
        {"id": "pay", "label": "Refund", "shape": "round"},
    ], "edges": [{"from": "ask", "to": "ok"}, {"from": "ok", "to": "pay", "label": "Yes"}, {"from": "ok", "to": "gone"}]});
    let out = body("diagram", "diagram.json", &diagram);
    let d = out.diagram.expect("a diagram");
    assert_eq!(
        d.nodes
            .iter()
            .map(|n| n.anchor.as_str())
            .collect::<Vec<_>>(),
        ["node:ask", "node:ok", "node:pay"]
    );
    assert_eq!(
        d.nodes[0].lines,
        ["Customer asks for", "a refund today"],
        "two even lines"
    );
    assert_eq!(
        (d.nodes[1].shape.as_str(), d.nodes[1].radius),
        ("diamond", 0.0)
    );
    assert_eq!(d.nodes[2].radius, 22.0);
    assert_eq!(
        d.edges.len(),
        2,
        "an arrow to a box that is not there is left out"
    );
    assert_eq!(d.edges[1].label, "Yes");
    assert!(d.edges[1].label_at.is_some());
    assert!(
        d.nodes
            .iter()
            .all(|n| n.x + n.w <= d.width && n.y + n.h <= d.height)
    );
}

#[test]
fn media_items_take_their_file_names_as_ids_and_their_kind_from_the_file() {
    let media = json!({"items": [{"file": "shots/Home screen.png", "caption": "The new home"}, {"id": "demo", "file": "demo.mp4"}]});
    let items = body("media", "media.json", &media).items;
    assert_eq!(
        (items[0].id.as_str(), items[0].anchor.as_str()),
        ("Home-screen", "item:Home-screen")
    );
    assert_eq!(
        (items[0].media.as_str(), items[0].label.as_str()),
        ("picture", "The new home")
    );
    assert_eq!(
        (items[1].media.as_str(), items[1].label.as_str()),
        ("video", "demo.mp4")
    );
    let one = artifact_body("media", "voice.M4A", "");
    assert_eq!(
        (one.items[0].media.as_str(), one.items[0].file.as_str()),
        ("sound", "voice.M4A")
    );
}

#[test]
fn a_doc_splits_at_headings_outside_code_with_one_anchor_each() {
    let doc = "Intro line.\n\n# Plan\nText.\n```\n# not a heading\n```\n## Plan\n### Risks & costs ###\n    # indented code\n";
    let sections = artifact_body("doc", "README.md", doc).sections;
    let anchors: Vec<&str> = sections.iter().map(|s| s.anchor.as_str()).collect();
    assert_eq!(
        anchors,
        ["", "section:plan", "section:plan-2", "section:risks-costs"]
    );
    assert_eq!(sections[1].label, "Plan");
    assert!(sections[1].markdown.contains("# not a heading"));
    assert!(sections[3].markdown.contains("indented code"));
    assert_eq!(
        sections
            .iter()
            .map(|s| s.markdown.as_str())
            .collect::<String>(),
        doc,
        "nothing lost"
    );
}

#[test]
fn an_entry_that_cannot_be_read_says_why() {
    assert!(
        artifact_body("chart", "chart.json", "{nope")
            .error
            .contains("not JSON")
    );
    assert!(
        artifact_body("deck", "deck.json", "[1]")
            .error
            .contains("not a JSON object")
    );
    assert!(
        artifact_body("map", "map.json", "{}")
            .error
            .contains("does not draw map")
    );
    let empty = artifact_body("deck", "deck.json", "{}");
    assert!(empty.error.is_empty() && empty.slides.is_empty());
}
