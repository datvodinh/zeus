use serde::Serialize;

/// An artifact's body as every app draws it natively: one of the typed kinds read from its entry, or a doc's
/// sections (docs/product/artifacts.md, Kinds). Every part a comment can pin to carries its anchor and label.
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ArtifactBodyVm {
    /// deck | table | chart | diagram | media | doc
    pub kind: String,
    pub title: String,
    pub caption: String,
    /// Why the entry could not be drawn; empty when it was.
    pub error: String,
    pub slides: Vec<SlideVm>,
    pub table: Option<TableVm>,
    pub chart: Option<ChartVm>,
    pub diagram: Option<DiagramVm>,
    pub items: Vec<MediaItemVm>,
    pub sections: Vec<DocSectionVm>,
}

/// One slide of a deck.
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct SlideVm {
    pub id: String,
    /// slide:<id>
    pub anchor: String,
    /// "Slide 2 · Revenue"
    pub label: String,
    pub eyebrow: String,
    pub title: String,
    pub subtitle: String,
    pub text: String,
    pub points: Vec<String>,
    pub columns: Vec<SlideColumnVm>,
    pub chart: Option<ChartVm>,
    /// A picture of the version's folder, by its path.
    pub image: String,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct SlideColumnVm {
    pub title: String,
    pub value: String,
    pub text: String,
}

/// A table: its columns, and rows of cells already written as the column says.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct TableVm {
    pub columns: Vec<TableColumnVm>,
    pub rows: Vec<TableRowVm>,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct TableColumnVm {
    pub label: String,
    /// Every cell is a number: drawn at the end of the cell, in figures of one width.
    pub numeric: bool,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct TableRowVm {
    /// row:<first cell>
    pub anchor: String,
    pub label: String,
    pub cells: Vec<String>,
}

/// A chart, with its scale worked out once so every app draws the same ticks.
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ChartVm {
    /// bar | line | area | pie
    pub kind: String,
    pub title: String,
    pub caption: String,
    pub labels: Vec<String>,
    pub series: Vec<ChartSeriesVm>,
    pub stacked: bool,
    /// The value axis, from `y_min` to `y_max`, with its ticks; a pie has none.
    pub y_min: f64,
    pub y_max: f64,
    pub ticks: Vec<ChartTickVm>,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ChartSeriesVm {
    pub name: String,
    /// One a label; none is a gap.
    pub values: Vec<Option<f64>>,
    /// Each value as it is shown, with the chart's prefix and suffix; empty for a gap.
    pub shown: Vec<String>,
    /// Which of the app's chart grays draws it, 1 to 6.
    pub shade: u32,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct ChartTickVm {
    pub value: f64,
    pub label: String,
}

/// A diagram laid out in layers: boxes at their places and the arrows' lines, in points, the same on every app.
#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct DiagramVm {
    pub width: f64,
    pub height: f64,
    pub nodes: Vec<DiagramNodeVm>,
    pub edges: Vec<DiagramEdgeVm>,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct DiagramNodeVm {
    pub id: String,
    /// node:<id>
    pub anchor: String,
    pub label: String,
    /// The label broken into the lines the box holds.
    pub lines: Vec<String>,
    /// box | round | diamond
    pub shape: String,
    /// The box's top-left corner and size.
    pub x: f64,
    pub y: f64,
    pub w: f64,
    pub h: f64,
    /// Its corners' radius; a diamond has none.
    pub radius: f64,
}

#[derive(Serialize, Clone, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct DiagramEdgeVm {
    pub from: String,
    pub to: String,
    pub label: String,
    /// The line from the first box to the second; the arrowhead goes on its last point.
    pub points: Vec<PointVm>,
    /// Where the label's middle goes.
    pub label_at: Option<PointVm>,
}

#[derive(Serialize, Clone, Copy, Debug, Default, PartialEq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
pub struct PointVm {
    pub x: f64,
    pub y: f64,
}

/// One picture, video or sound of a media artifact.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct MediaItemVm {
    pub id: String,
    /// item:<id>
    pub anchor: String,
    pub label: String,
    /// The file in the version's folder.
    pub file: String,
    pub caption: String,
    /// picture | video | sound
    pub media: String,
}

/// A doc's part under one heading, which comments pin to; the part before the first heading has no anchor.
#[derive(Serialize, Clone, Debug, Default, PartialEq, Eq)]
#[cfg_attr(feature = "uniffi", derive(uniffi::Record))]
#[serde(rename_all = "camelCase")]
pub struct DocSectionVm {
    /// section:<slug of the heading>, or empty for the part before it.
    pub anchor: String,
    pub label: String,
    pub markdown: String,
}
