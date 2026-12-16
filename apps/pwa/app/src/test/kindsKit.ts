// Builders for an artifact's body and comments as the core gives them, every field present, overrides on top.
import type {
  ArtifactBodyVm,
  ArtifactCommentsVm,
  ArtifactCommentVm,
  ChartVm,
  DiagramVm,
  MediaItemVm,
  SlideVm,
  TableVm,
} from "@app/client";

export function bodyVm(over: Partial<ArtifactBodyVm> = {}): ArtifactBodyVm {
  return {
    kind: "doc",
    title: "",
    caption: "",
    error: "",
    slides: [],
    table: null,
    chart: null,
    diagram: null,
    items: [],
    sections: [],
    ...over,
  };
}

export function slideVm(over: Partial<SlideVm> = {}): SlideVm {
  const id = over.id ?? "cover";
  return {
    id,
    anchor: `slide:${id}`,
    label: `Slide 1 · ${over.title ?? "Q4 plan"}`,
    eyebrow: "",
    title: "Q4 plan",
    subtitle: "",
    text: "",
    points: [],
    columns: [],
    chart: null,
    image: "",
    ...over,
  };
}

/** Revenue by quarter as bars, on ticks from $0 to $1.5M. */
export function chartVm(over: Partial<ChartVm> = {}): ChartVm {
  return {
    kind: "bar",
    title: "Revenue",
    caption: "",
    labels: ["Q2", "Q3", "Q4"],
    series: [{ name: "", values: [1.1, 1.17, 1.3], shown: ["$1.10M", "$1.17M", "$1.30M"], shade: 1 }],
    stacked: false,
    yMin: 0,
    yMax: 1.5,
    ticks: [
      { value: 0, label: "$0" },
      { value: 0.5, label: "$0.5M" },
      { value: 1, label: "$1M" },
      { value: 1.5, label: "$1.5M" },
    ],
    ...over,
  };
}

/** Regions and their revenue, `n` rows. */
export function tableVm(n = 3): TableVm {
  const regions = ["North", "South", "East", "West", "Central", "Islands"];
  return {
    columns: [
      { label: "Region", numeric: false },
      { label: "Revenue", numeric: true },
    ],
    rows: Array.from({ length: n }, (_, i) => {
      const region = regions[i % regions.length] ?? "North";
      return { anchor: `row:${region.toLowerCase()}${i}`, label: region, cells: [region, `$${i + 1}.0M`] };
    }),
  };
}

/** A refund asked for, a decision, and an arrow labeled yes between them, laid out by the core. */
export function diagramVm(): DiagramVm {
  const box = { radius: 10, x: 100, w: 120 };
  return {
    width: 320,
    height: 200,
    nodes: [
      {
        ...box,
        id: "ask",
        anchor: "node:ask",
        label: "Refund asked",
        lines: ["Refund asked"],
        shape: "round",
        y: 10,
        h: 44,
      },
      {
        ...box,
        id: "ok",
        anchor: "node:ok",
        label: "Under 30 days?",
        lines: ["Under", "30 days?"],
        shape: "diamond",
        y: 110,
        h: 80,
      },
    ],
    edges: [
      {
        from: "ask",
        to: "ok",
        label: "yes",
        points: [
          { x: 160, y: 54 },
          { x: 160, y: 110 },
        ],
        labelAt: { x: 160, y: 82 },
      },
    ],
  };
}

export function mediaVm(over: Partial<MediaItemVm> = {}): MediaItemVm {
  const id = over.id ?? "hero";
  return {
    id,
    anchor: `item:${id}`,
    label: "Hero shot",
    file: "hero.png",
    caption: "",
    media: "picture",
    ...over,
  };
}

export function commentVm(over: Partial<ArtifactCommentVm> = {}): ArtifactCommentVm {
  return {
    id: "cm1",
    anchor: "slide:cover",
    pin: over.anchor ?? "slide:cover",
    label: "Slide 1 · Q4 plan",
    version: 1,
    text: "Make the title shorter",
    authorName: "Dana",
    toAgent: true,
    answered: false,
    answeredIn: 0,
    createdMs: 3_000,
    answers: [],
    ...over,
  };
}

/** Comments with their pins counted the way the core counts them. */
export function commentsVm(comments: ArtifactCommentVm[]): ArtifactCommentsVm {
  const pins = new Map<string, { count: number; sent: boolean; waiting: boolean }>();
  for (const c of comments) {
    const p = pins.get(c.pin) ?? { count: 0, sent: false, waiting: false };
    p.count += 1;
    p.sent ||= c.toAgent;
    p.waiting ||= c.toAgent && !c.answered;
    pins.set(c.pin, p);
  }
  return {
    comments,
    pins: [...pins].map(([anchor, p]) => ({ anchor, count: p.count, done: p.sent && !p.waiting })),
  };
}
