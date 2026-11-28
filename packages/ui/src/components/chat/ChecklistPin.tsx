import { cx } from "../../lib/cx.ts";
import { Icon } from "../basics/Icon.tsx";

export function ChecklistPin({ steps }: { steps: { text: string; state: string }[] }) {
  return (
    <div className="pin" data-testid="checklist">
      {steps.map((s, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: steps are positional
        <div key={i} className={cx("ck", s.state === "done" && "d", s.state === "now" && "n")}>
          <i>{s.state === "done" && <Icon name="check" size="xs" />}</i>
          {s.text}
        </div>
      ))}
    </div>
  );
}
