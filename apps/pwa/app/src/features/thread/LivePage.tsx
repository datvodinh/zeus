import type { ThreadView } from "@app/client";
import { Button, LiveScreen } from "@app/ui";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { useScreen } from "../../hooks/machines/useScreen.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useView } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { machineOf } from "./plan.ts";

export function LivePage({ tv, onClose }: { tv: ThreadView; onClose: () => void }) {
  const wide = useWideWindow();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const sc = tv.screen;
  const frame = useScreen(sc?.run, !!sc?.live);
  const machine = tv.runs.at(-1)?.machine ?? "";
  const path = `/machines/${encodeURIComponent(machine)}/desktops/${encodeURIComponent(`run:${sc?.run ?? ""}`)}`;
  const real = fleet.desktops.find((d) => d.run !== "" && d.run === sc?.run)?.kind === "host";
  return (
    <Page
      kind="free"
      className="live"
      back={onClose}
      close
      backLabel="Close"
      title={machineOf(tv) || "Screen"}
      sub={sc?.caption || "Live"}
      capsule
      testId="screen-big"
      right={
        wide &&
        machine && (
          <NavButton
            icon="window"
            label="Open in New Window"
            onClick={() => window.open(path, "_blank", "noopener")}
          />
        )
      }
      foot={
        real && (
          <Button main wide onClick={() => navigate(`${path}/control`)} testId="desktop-control">
            Take Control
          </Button>
        )
      }
    >
      <div className="lpic">
        <LiveScreen src={frame?.url} driving={sc?.driving === "you"} />
      </div>
    </Page>
  );
}
