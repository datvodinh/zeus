import type { Machine, MachineSignIn } from "@app/protocol";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { harnessName } from "../../lib/names.ts";

/** "Subscription · dana@example.com · Pro", "API key", "Not signed in". */
function words(s: MachineSignIn): string {
  if (s.state === "no") return "Not signed in";
  if (s.state !== "yes") return "Not known until it runs";
  const kind = s.kind === "api_key" ? "API key" : "Subscription";
  return [kind, s.account, s.plan].filter(Boolean).join(" · ");
}

/**
 * Which agents are signed in on this worker, as the worker found. A sign-in is made on the worker itself and stays
 * there: this page only says whether it is there.
 */
export function MachineSignIns({ m }: { m: Machine }) {
  if (m.signIns.length === 0) return null;
  return (
    <Grp head="Signed in" testId="machine-signins">
      {m.signIns.map((s) => (
        <MCell
          key={s.harness}
          label={harnessName[s.harness] ?? s.harness}
          value={words(s)}
          testId={`signin-${s.harness}`}
        />
      ))}
    </Grp>
  );
}
