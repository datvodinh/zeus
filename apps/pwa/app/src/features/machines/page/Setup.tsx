import type { SetupItem } from "@app/protocol";
import { Rows } from "@app/ui";
import { Command } from "../../../components/form/Command.tsx";
import { nice } from "../../../lib/format.ts";

export function Setup({ items }: { items: SetupItem[] }) {
  if (items.length === 0) return null;
  return (
    <Rows head="Finish setup" testId="machine-setup">
      {items.map((it) => (
        <div key={it.key} className="words1" data-testid={`setup-${it.key}`}>
          <b className="t-strong block">{nice(it.title)}</b>
          {it.text && <span className="t-sub t2 block">{nice(it.text)}</span>}
          {it.command && <Command text={it.command} copy testId={`setup-${it.key}-command`} />}
        </div>
      ))}
    </Rows>
  );
}
