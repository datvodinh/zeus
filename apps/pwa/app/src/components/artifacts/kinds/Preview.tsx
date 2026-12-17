import { ChartView } from "./Chart.tsx";
import { DiagramView } from "./Diagram.tsx";
import { MediaView } from "./Media.tsx";
import { SlideCard } from "./Slide.tsx";
import { TableView } from "./Table.tsx";
import { useBody, type Version } from "./useBody.ts";

/** The start of a typed kind for its card: a deck's first slide, the chart, the whole diagram, a table's first rows
 * or the first picture. Nothing while the entry loads or when it cannot be drawn. */
export function KindPreview({ v }: { v: Version }) {
  const { body } = useBody(v);
  if (!body || body.error) return null;
  const slide = body.slides[0];
  const item = body.items[0];
  return (
    <span className="kprev" data-testid="kind-preview">
      {body.title && <b className="ktitle">{body.title}</b>}
      {slide ? (
        <SlideCard s={slide} v={v} />
      ) : body.chart ? (
        <ChartView c={body.chart} />
      ) : body.diagram ? (
        <DiagramView d={body.diagram} whole />
      ) : body.table ? (
        <TableView t={body.table} rows={12} preview />
      ) : item ? (
        <MediaView item={item} v={v} still />
      ) : null}
    </span>
  );
}
