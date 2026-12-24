import type { Schedule } from "@app/protocol";
import { Button } from "@app/ui";
import { Gone } from "../../components/chrome/Gone.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { dayTime } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { isBad, ranAt, resultLine } from "./words.ts";

export function RunPage({
  s,
  runId,
  back,
  act,
}: {
  s: Schedule;
  runId: string;
  back: string;
  act: (id: string, action: string) => Promise<boolean>;
}) {
  const { data } = useLoad(
    (c) => c.call("scheduleRuns", { id: s.id }, "scheduleHistory"),
    [s.id, runId, s.lastState],
  );
  const r = data?.runs.find((x) => x.id === runId);
  if (!r) return data ? <Gone what="Run" home={back} /> : <Page title="" back={back} />;
  const again = async () => {
    if (await act(s.id, "run_now")) navigate(back, false, true);
  };
  return (
    <Page
      title={dayTime(ranAt(r))}
      sub={s.name}
      back={back}
      testId="run-log"
      foot={
        <Button wide main onClick={() => void again()} testId="run-again">
          Run Again
        </Button>
      }
    >
      <p className={isBad(r) ? "t-sub red says-how" : "t-sub t2 says-how"}>{resultLine(r)}</p>
      <pre className="cmd log">{r.log.trimEnd() || "It printed nothing."}</pre>
    </Page>
  );
}
