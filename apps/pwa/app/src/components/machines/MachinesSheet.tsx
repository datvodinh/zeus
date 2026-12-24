import { Row, Rows, Sheet, Toggle } from "@app/ui";
import { useView } from "../../hooks/useClient.ts";

export function machineWords(chosen: string[]): string {
  if (chosen.length === 0) return "All";
  return chosen.length > 2 ? `${chosen.length} machines` : chosen.join(", ");
}

export function MachineToggles({
  chosen,
  only,
  onChange,
}: {
  chosen: string[];
  only?: string[];
  onChange: (names: string[]) => void;
}) {
  const names = useView(["fleet"], (c) => c.core.fleet())
    .machines.filter((m) => m.status === "approved" && (!only || only.includes(m.name)))
    .map((m) => m.name);
  const now = chosen.length > 0 ? chosen : names;
  const set = (name: string, on: boolean) => {
    const next = names.filter((n) => (n === name ? on : now.includes(n)));
    if (next.length > 0) onChange(next.length === names.length ? [] : next);
  };
  return (
    <Rows>
      {names.map((n) => {
        const on = now.includes(n);
        const last = on && names.filter((x) => now.includes(x)).length === 1;
        return (
          <Row
            key={n}
            label={n}
            right={<Toggle on={on} label={n} disabled={last} onChange={(v) => set(n, v)} />}
          />
        );
      })}
    </Rows>
  );
}

export function MachinesSheet({
  title,
  onClose,
  ...toggles
}: {
  title: string;
  chosen: string[];
  only?: string[];
  onChange: (names: string[]) => void;
  onClose: () => void;
}) {
  return (
    <Sheet title={title} onClose={onClose} testId="machines-sheet">
      <MachineToggles {...toggles} />
    </Sheet>
  );
}
