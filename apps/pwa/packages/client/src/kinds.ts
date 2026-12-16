// The views of an artifact's body and its comments, as client-core gives them (apps/shared/client-core/src/view).

/** An artifact's body as every app draws it: one typed kind read from its entry, or a doc's sections. Every part a
 * comment can pin to carries its anchor and label. */
export interface ArtifactBodyVm {
  kind: "deck" | "table" | "chart" | "diagram" | "media" | "doc" | (string & {});
  title: string;
  caption: string;
  /** Why the entry could not be drawn; empty when it was. */
  error: string;
  slides: SlideVm[];
  table: TableVm | null;
  chart: ChartVm | null;
  diagram: DiagramVm | null;
  items: MediaItemVm[];
  sections: DocSectionVm[];
}

export interface SlideVm {
  id: string;
  /** slide:<id> */
  anchor: string;
  /** "Slide 2 · Revenue" */
  label: string;
  eyebrow: string;
  title: string;
  subtitle: string;
  text: string;
  points: string[];
  columns: { title: string; value: string; text: string }[];
  chart: ChartVm | null;
  /** A picture of the version's folder, by its path. */
  image: string;
}

export interface TableVm {
  columns: { label: string; numeric: boolean }[];
  rows: { anchor: string; label: string; cells: string[] }[];
}

export interface ChartVm {
  kind: "bar" | "line" | "area" | "pie" | (string & {});
  title: string;
  caption: string;
  labels: string[];
  series: ChartSeriesVm[];
  stacked: boolean;
  yMin: number;
  yMax: number;
  ticks: { value: number; label: string }[];
}

export interface ChartSeriesVm {
  name: string;
  /** One a label; null is a gap. */
  values: (number | null)[];
  /** Each value as it is shown; empty for a gap. */
  shown: string[];
  /** Which of the app's chart grays draws it, 1 to 6. */
  shade: number;
}

export interface PointVm {
  x: number;
  y: number;
}

/** A diagram laid out by the core: boxes at their places and the arrows' lines, in points. */
export interface DiagramVm {
  width: number;
  height: number;
  nodes: DiagramNodeVm[];
  edges: DiagramEdgeVm[];
}

export interface DiagramNodeVm {
  id: string;
  /** node:<id> */
  anchor: string;
  label: string;
  lines: string[];
  shape: "box" | "round" | "diamond" | (string & {});
  x: number;
  y: number;
  w: number;
  h: number;
  radius: number;
}

export interface DiagramEdgeVm {
  from: string;
  to: string;
  label: string;
  /** The line from the first box to the second; the arrowhead goes on its last point. */
  points: PointVm[];
  labelAt: PointVm | null;
}

export interface MediaItemVm {
  id: string;
  /** item:<id> */
  anchor: string;
  label: string;
  /** The file in the version's folder. */
  file: string;
  caption: string;
  media: "picture" | "video" | "sound" | (string & {});
}

/** A doc's part under one heading; the part before the first heading has no anchor. */
export interface DocSectionVm {
  anchor: string;
  label: string;
  markdown: string;
}

/** An artifact's comments, oldest first, and a pin for each anchor that has some. */
export interface ArtifactCommentsVm {
  comments: ArtifactCommentVm[];
  pins: CommentPinVm[];
}

export interface ArtifactCommentVm {
  id: string;
  /** What it was made on: slide:<id>, row:<key>, node:<id>, section:<slug>, item:<id>, or empty for the whole. */
  anchor: string;
  /** Where it shows on the version open now: its anchor, or empty when that version no longer has it. */
  pin: string;
  label: string;
  version: number;
  text: string;
  authorName: string;
  toAgent: boolean;
  answered: boolean;
  /** The version that addressed it; 0 when the answer came with no newer version. */
  answeredIn: number;
  createdMs: number;
  answers: CommentAnswerVm[];
}

export interface CommentAnswerVm {
  id: string;
  text: string;
  authorName: string;
  version: number;
  createdMs: number;
}

export interface CommentPinVm {
  anchor: string;
  count: number;
  /** Every comment there that went to the agent is answered. */
  done: boolean;
}
