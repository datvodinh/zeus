import type { DesktopVm, MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { Button, LiveScreen, Row, Rows, Toggle } from "@app/ui";
import type { ReactNode } from "react";
import { MoreMenu } from "../../../components/chrome/MoreMenu.tsx";
import { Page } from "../../../components/chrome/Page.tsx";
import { accessOf } from "../../../components/machines/machineAccess.ts";
import { ThreadRow } from "../../../components/thread/ThreadRow.tsx";
import { useWideWindow } from "../../../hooks/page/useWide.ts";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { useThreadsOn } from "../../../hooks/useThreadsOn.ts";
import { navigate } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";
import { desktopPath, machinePath, realScreen, sortDesktops } from "../../../lib/window/desktop.ts";
import { Seat, usePicture } from "../MachinePicture.tsx";
import { useMachineMenu } from "../useMachineMenu.ts";
import { lineOf, loads, systemOf } from "../words.ts";
import { Setup } from "./Setup.tsx";
import { useRemoval } from "./useRemoval.tsx";

const agentsOf = (m: MachineVm) => m.harnesses.filter((h) => h !== "script");

function useScreenOf(m: MachineVm): DesktopVm | undefined {
  const all = useView(["fleet"], (c) => c.core.fleet().desktops);
  return realScreen(all, m.id) ?? sortDesktops(all.filter((d) => d.machine === m.id))[0];
}

export function MainPage({
  m,
  info,
  screens,
}: {
  m: MachineVm;
  info: Machine | undefined;
  screens?: ReactNode;
}) {
  const wide = useWideWindow();
  const { projects } = useProjects();
  const threads = useThreadsOn().get(m.id) ?? [];
  const src = usePicture(m, info, wide ? [] : threads);
  const screen = useScreenOf(m);
  const menu = useMachineMenu(m, info);
  const removal = useRemoval(m);
  const path = machinePath(m.id);
  const controls = threads.length > 0 && screen?.kind === "host" && m.hostOn;
  const open = screen && m.online ? () => navigate(desktopPath(screen)) : undefined;
  const nameOf = (id: string) => projects.find((p) => p.id === id)?.name;
  return (
    <Page
      title={m.name}
      sub={m.online ? systemOf(m, info) : lineOf(m, threads)}
      capsule
      back={wide ? undefined : "/machines"}
      testId="machine-detail"
      right={
        <MoreMenu
          testId="machine-more"
          items={[
            { label: "Details", onClick: () => navigate(`${path}/details`), testId: "machine-details" },
            { label: "Connections", onClick: () => navigate("/machines/connections") },
            ...menu.editor,
            ...menu.pictures,
            removal.item,
          ]}
        />
      }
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
      <div className="rows">
        <Row
          label="Agents"
          value={<span className="num">{agentsOf(m).length}</span>}
          go
          onClick={() => navigate(`${path}/agents`)}
          testId="machine-agents"
        />
        <Row
          label="Projects"
          value={<Reach m={m} />}
          go
          onClick={() => navigate(`${path}/projects`)}
          testId="machine-reach"
        />
        <RunsThreads m={m} />
      </div>
      {screens}
      <Rows testId="machine-hardware">
        {!wide && <Row label="System" value={systemOf(m, info)} />}
        {loads(info).map(([label, value]) => (
          <Row key={label} label={label} value={<span className="num">{value}</span>} />
        ))}
      </Rows>
      {removal.ask}
    </Page>
  );
}

function Reach({ m }: { m: MachineVm }) {
  const { projects } = useProjects();
  const always = projects.filter((p) => accessOf(p, m.id) === "always").length;
  if (always === 0) return "Ask";
  return always === projects.length ? "All" : `${always} of ${projects.length}`;
}

function RunsThreads({ m }: { m: MachineVm }) {
  const c = useClient();
  const set = (on: boolean) =>
    void c
      .request("machineDecide", {
        machine: m.id,
        decision: "update",
        harnesses: m.harnesses,
        hostScripts: m.hostScripts,
        role: on ? (m.desktops ? "computer" : "code") : "coordinator",
      })
      .catch((e: Error) => toast(e.message));
  return (
    <Row
      label="Runs threads"
      right={
        <Toggle on={m.role !== "coordinator"} label="Runs threads" onChange={set} testId="runs-threads" />
      }
    />
  );
}
