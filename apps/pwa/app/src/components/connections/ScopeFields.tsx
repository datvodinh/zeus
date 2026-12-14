import { Toggle } from "@app/ui";
import { useView } from "../../hooks/useClient.ts";
import { Grp } from "../form/Grp.tsx";
import { MCell } from "../form/MCell.tsx";

export interface Scope {
  machines: string[];
}

const tog = (list: string[], v: string, on: boolean) => (on ? [...list, v] : list.filter((x) => x !== v));

export function ScopeFields({ scope, set }: { scope: Scope; set: (s: Scope) => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const machines = fleet.machines.filter((m) => m.status === "approved");
  return (
    <Grp head="Computers">
      {machines.map((m) => (
        <MCell
          key={m.id}
          label={m.name}
          right={
            <Toggle
              on={!scope.machines.length || scope.machines.includes(m.name)}
              label={m.name}
              onChange={(on) =>
                set({
                  machines: tog(
                    scope.machines.length ? scope.machines : machines.map((x) => x.name),
                    m.name,
                    on,
                  ),
                })
              }
            />
          }
        />
      ))}
    </Grp>
  );
}
