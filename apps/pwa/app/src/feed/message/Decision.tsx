import type { Item } from "@app/client";
import { cx } from "@app/ui";
import { useClient } from "../../hooks/useClient.ts";
import { nice } from "../../lib/format.ts";
import { toast } from "../../lib/toast.ts";

export function Decision({ d, stream }: { d: Extract<Item, { type: "decision" }>; stream: string }) {
  const c = useClient();
  if (d.chosen >= 0)
    return (
      <div className="turn" data-testid="decision">
        <div className="card says voice">
          <span className="md-line md-row">{nice(d.question)}</span>
        </div>
        <div className="me">
          <div>{nice(d.options[d.chosen] ?? "")}</div>
        </div>
      </div>
    );
  return (
    <div className="card askcard" data-testid="decision">
      <div className="words">
        <div className="q">{nice(d.question)}</div>
      </div>
      <div className="choices">
        {d.options.map((o, i) => (
          <button
            type="button"
            key={i}
            className={cx("choice press", d.recommended === i && "main")}
            onClick={() =>
              void c
                .request("decisionAnswer", { stream, id: d.id, chosen: i })
                .catch((e: Error) => toast(e.message))
            }
          >
            <span className="t-strong">{nice(o)}</span>
          </button>
        ))}
      </div>
    </div>
  );
}
