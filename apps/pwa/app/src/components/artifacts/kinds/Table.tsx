import type { TableVm } from "@app/client";
import { useState } from "react";
import { type Parts, pickKeys } from "./parts.ts";

// Rows drawn at once; a longer table shows the rest on asking, so a big one never stalls the page.
const shownRows = 300;

/** A table: numbers at the end of their cells in figures of one width, and a pin at the end of a row with comments. */
export function TableView({
  t,
  pick,
  pins,
  rows = shownRows,
  preview = false,
}: { t: TableVm; rows?: number; preview?: boolean } & Parts) {
  const [all, setAll] = useState(false);
  const shown = all ? t.rows : t.rows.slice(0, rows);
  return (
    <div className="ktable" data-testid="table">
      <table>
        <thead>
          <tr>
            {t.columns.map((c, i) => (
              <th key={i} className={c.numeric ? "num" : undefined} scope="col">
                {c.label}
              </th>
            ))}
            {pins && <th className="kpincell" aria-label="Comments" />}
          </tr>
        </thead>
        <tbody>
          {shown.map((r, i) => (
            <tr
              key={i}
              className={pick ? "pick" : undefined}
              data-anchor={r.anchor}
              {...pickKeys(pick, r.anchor, r.label)}
            >
              {r.cells.map((cell, j) => (
                <td key={j} className={t.columns[j]?.numeric ? "num" : undefined}>
                  {cell}
                </td>
              ))}
              {pins && <td className="kpincell">{pins.get(r.anchor)}</td>}
            </tr>
          ))}
        </tbody>
      </table>
      {!preview && shown.length < t.rows.length && (
        <button type="button" className="mbtn kmore" onClick={() => setAll(true)} data-testid="table-all">
          Show all {t.rows.length.toLocaleString()} rows
        </button>
      )}
    </div>
  );
}
