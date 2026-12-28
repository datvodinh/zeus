import type { DesktopVm, MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { Button, LiveScreen, Rows, useDesk } from "@app/ui";
import type { ReactNode } from "react";
import { Page } from "../../../components/chrome/Page.tsx";
import { ThreadRow } from "../../../components/thread/ThreadRow.tsx";
import { useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { useThreadsOn } from "../../../hooks/useThreadsOn.ts";
import { navigate } from "../../../lib/router.ts";
import { desktopPath, realScreen, sortDesktops } from "../../../lib/window/desktop.ts";
import { Seat, usePicture } from "../MachinePicture.tsx";
import { lineOf } from "../words.ts";
import { About } from "./About.tsx";
import { AgentsHere } from "./AgentsHere.tsx";
import { OutsideSandbox } from "./OutsideSandbox.tsx";
import { RemoteRow } from "./RemoteRow.tsx";
import { Remove } from "./Remove.tsx";
import { Setup } from "./Setup.tsx";

function useScreenOf(m: MachineVm): DesktopVm | undefined {
  const all = useView(["fleet"], (c) => c.core.fleet().desktops);
  return realScreen(all, m.id) ?? sortDesktops(all.filter((d) => d.machine === m.id))[0];
}

export function MainPage({
  m,
  info,
  reload,
  screens,
  settings,
}: {
  m: MachineVm;
  info: Machine | undefined;
  reload: () => void;
  screens?: ReactNode;
  settings?: ReactNode;
}) {
  const wide = useDesk();
  const { projects } = useProjects();
  const threads = useThreadsOn().get(m.id) ?? [];
  const src = usePicture(m, info, wide ? [] : threads);
  const screen = useScreenOf(m);
  const controls = threads.length > 0 && screen?.kind === "host" && m.hostOn && screen.state === "ready";
  const open = screen && m.online ? () => navigate(desktopPath(screen)) : undefined;
  const nameOf = (id: string) => projects.find((p) => p.id === id)?.name;
  return (
    <Page
      title={m.name}
      sub={m.online ? undefined : lineOf(m, threads)}
      capsule
      back={wide ? undefined : "/machines"}
      testId="machine-detail"
      foot={
        open && (
          <Button
            wide
            main={controls}
            onClick={controls ? () => navigate(`${desktopPath(screen)}/control`) : open}
            testId="machine-screen"
          >
            {controls ? "Take Control" : "Open Screen"}
          </Button>
        )
      }
    >
      {!wide && (
        <>
          {src && open ? (
            <button type="button" className="hero-pic press" aria-label="Open Screen" onClick={open}>
              <LiveScreen src={src} />
            </button>
          ) : (
            <div className="hero-pic seat">{src ? <LiveScreen src={src} /> : <Seat m={m} />}</div>
          )}
          {!m.online && <p className="t-sub t2 center-text">{lineOf(m, threads)}</p>}
        </>
      )}
      <Setup items={info?.setup ?? []} />
      {threads.length > 0 && (
        <div className="card group" data-testid="machine-threads">
          {threads.map((t) => (
            <ThreadRow key={t.id} t={t} line={nameOf(t.project)} />
          ))}
        </div>
      )}
      <AgentsHere m={m} info={info} />
      {screens}
      {(!m.sandbox || info?.screen?.remote) && (
        <Rows>
          {!m.sandbox && <OutsideSandbox m={m} />}
          {info && <RemoteRow m={info} reload={reload} />}
        </Rows>
      )}
      {wide && settings}
      <About m={m} info={info} reload={reload} />
      <Remove m={m} />
    </Page>
  );
}
