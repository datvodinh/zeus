import type { TableVm } from "@app/client";
import { Button } from "@app/ui";
import { useState } from "react";
import { type Parts, usePart } from "./parts.ts";

const SHOWN = 300;

function TableRow({ t, at, comment, pin }: { t: TableVm; at: number } & Parts) {
  const row = t.rows[at] ?? { anchor: "", label: "", cells: [] };
  const part = usePart({ comment }, row.anchor, row.label);
  return (
    <tr {...(comment ? part : {})}>
      {row.cells.map((cell, i) => (
        <td key={i} className={t.columns[i]?.numeric ? "num" : undefined}>
          {cell}
        </td>
      ))}
      {pin && <td className="kpincell">{pin(row.anchor, row.label)}</td>}
    </tr>
  );
}

export function TableView({
  t,
  comment,
  pin,
  rows = SHOWN,
  preview = false,
}: { t: TableVm; rows?: number; preview?: boolean } & Parts) {
  const [all, setAll] = useState(false);
  const shown = all ? t.rows : t.rows.slice(0, rows);
  return (
    <div className="ksheet" data-testid="table">
      <table>
        <thead>
          <tr>
            {t.columns.map((c, i) => (
              <th key={i} className={c.numeric ? "num" : undefined} scope="col">
                {c.label}
              </th>
            ))}
            {pin && <th className="kpincell" aria-label="Comments" />}
          </tr>
        </thead>
        <tbody>
          {shown.map((r, i) => (
            <TableRow key={r.anchor || i} t={t} at={i} comment={comment} pin={pin} />
          ))}
        </tbody>
      </table>
      {!preview && shown.length < t.rows.length && (
        <Button small className="kmore" onClick={() => setAll(true)} testId="table-all">
          Show all {t.rows.length.toLocaleString()} rows
        </Button>
      )}
    </div>
  );
}
