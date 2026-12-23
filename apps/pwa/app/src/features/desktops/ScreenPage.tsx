import type { DesktopVm } from "@app/client";
import { Button, cx } from "@app/ui";
import { type CSSProperties, useState } from "react";
import { type MoreItem, MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { Face } from "../../components/glass/index.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { backTo, navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { desktopPath, doingOn, findDesktop, locked, machinePath } from "../../lib/window/desktop.ts";
import { type Input, type Point, withMods } from "./control.ts";
import { DesktopPicture } from "./DesktopPicture.tsx";
import { Hand } from "./Hand.tsx";
import { KeyBar, type Mods, pasteFrom } from "./KeyBar.tsx";
import { RealScreenSheet } from "./RealScreenSheet.tsx";
import { useControl } from "./useControl.ts";
import { useFloat } from "./useFloat.ts";
import { useFull } from "./useFull.ts";

const noMods = (): Mods => ({ held: new Set(), locked: new Set() });

export function ScreenPage({ machine, id, control }: { machine: string; id: string; control?: boolean }) {
  const c = useClient();
  const wide = useWideWindow();
  const fleet = useView(["fleet"], (x) => x.core.fleet());
  const d = findDesktop(fleet.desktops, id);
  const m = fleet.machines.find((x) => x.id === (d?.machine ?? machine));
  const here = desktopPath({ machine, id });
  const mine = !!control && d?.kind === "host";
  const s = useControl({ desktop: mine ? id : "", driver: d?.driver, leave: here });
  const full = useFull();
  useFloat(d?.thread ?? "", machine, d?.driver === "agent");
  const [mods, setMods] = useState(noMods);
  const [typing, setTyping] = useState(false);
  const [turnOn, setTurnOn] = useState(false);
  const [spot, setSpot] = useState<Point | null>(null);
  const name = m?.name ?? "";
  const back = backTo(machinePath(machine), here);
  if (!d)
    return <Page kind="free" className="live" title={name} capsule back={back} close backLabel="Close" />;

  const size = { width: d.width || 1280, height: d.height || 800 };
  const at = spot ?? { x: Math.round(size.width / 2), y: Math.round(size.height / 2) };
  const shut = locked(d, fleet.machines);
  const lost = mine && (!m?.online || d.state === "off");
  const input = (e: Input) => {
    const r = withMods(e, new Set([...mods.held, ...mods.locked]));
    if (r.spends && mods.held.size) setMods({ ...mods, held: new Set() });
    s.send(r.e);
  };
  const open = () =>
    void c.request("desktopOpen", { machine: d.machine, kind: d.kind }).catch((e: Error) => toast(e.message));
  const pause = () => {
    void c.request("threadAct", { thread: d.thread, action: "pause" }).catch((e: Error) => toast(e.message));
    s.handBack();
  };
  const byHand = mine && !wide && !lost;
  const menu: MoreItem[] = [
    ...(byHand
      ? [
          {
            label: "Right Click",
            onClick: () => input({ action: "click", button: "right", ...at }),
            testId: "control-right-click",
          },
          { label: "Paste", onClick: () => void pasteFrom(input), testId: "control-paste" },
        ]
      : []),
    ...(!wide && full ? [{ label: "Full Screen", onClick: full.turn, testId: "control-full" }] : []),
    ...(d.thread
      ? [
          {
            label: "Open Thread",
            divider: byHand,
            onClick: () => navigate(`/t/${d.thread}`),
            testId: "open-thread",
          },
        ]
      : []),
    ...(d.thread && mine ? [{ label: "Pause Thread", onClick: pause, testId: "control-pause" }] : []),
  ];
  const act = lost ? undefined : (
    <Act
      d={d}
      mine={mine}
      shut={shut}
      onTake={() => navigate(`${here}/control`, true)}
      onBack={s.handBack}
      onOpen={open}
      onTurnOn={() => setTurnOn(true)}
    />
  );
  return (
    <Page
      kind="free"
      className={cx("live", mine && "has", typing && byHand && "typing")}
      title={name}
      sub={doingOn(d)}
      state={mine ? <span data-testid="control-status">You have control</span> : undefined}
      capsule
      back={back}
      close
      backLabel="Close"
      testId="desktop-page"
      right={
        <>
          {wide && full && (
            <NavButton
              icon={full.on ? "shrink" : "expand"}
              label={full.on ? "Leave Full Screen" : "Full Screen"}
              onClick={full.turn}
              testId="control-full"
            />
          )}
          {menu.length > 0 && <MoreMenu items={menu} testId="control-more" />}
          {wide && act}
        </>
      }
      foot={
        !wide &&
        act && (
          <>
            {mine && (
              <NavButton
                icon="kbd"
                label="Keyboard"
                on={typing}
                onClick={() => setTyping(!typing)}
                testId="control-keyboard"
              />
            )}
            {act}
          </>
        )
      }
      low={byHand && typing && <KeyBar mods={mods} onMods={setMods} send={input} />}
    >
      {lost ? (
        <div className="center" data-testid="control-lost">
          <Face mood="offline" size={wide ? 150 : 190} large />
          <b className="t-name">{`${name} went offline`}</b>
          <Button onClick={() => void s.take()} testId="control-retry">
            Try Again
          </Button>
        </div>
      ) : (
        <div
          className="lpic"
          style={
            {
              aspectRatio: `${size.width} / ${size.height}`,
              "--px": at.x / size.width,
              "--py": at.y / size.height,
            } as CSSProperties
          }
        >
          <DesktopPicture d={d} shut={shut} onInput={mine && wide ? input : undefined} />
          {byHand && <Arrow />}
        </div>
      )}
      {byHand && (
        <Hand
          size={size}
          at={at}
          onMove={(p, end) => {
            setSpot(p);
            if (end) input({ action: "move", ...p });
          }}
          onClick={() => input({ action: "click", ...at })}
          onRightClick={() => input({ action: "click", button: "right", ...at })}
          onScroll={(dy) => input({ action: "scroll", ...at, dy })}
        />
      )}
      {turnOn && m && <RealScreenSheet m={m} ask="screen" onClose={() => setTurnOn(false)} />}
    </Page>
  );
}

function Act({
  d,
  mine,
  shut,
  onTake,
  onBack,
  onOpen,
  onTurnOn,
}: {
  d: DesktopVm;
  mine: boolean;
  shut: boolean;
  onTake: () => void;
  onBack: () => void;
  onOpen: () => void;
  onTurnOn: () => void;
}) {
  if (mine)
    return (
      <Button main onClick={onBack} testId="hand-back">
        Hand Back
      </Button>
    );
  if (d.kind !== "host")
    return (
      d.thread && (
        <Button onClick={() => navigate(`/t/${d.thread}`)} testId="desktop-thread">
          Open Thread
        </Button>
      )
    );
  if (shut)
    return (
      <Button main onClick={onTurnOn} testId="desktop-turn-on">
        Turn On
      </Button>
    );
  if (d.state === "off")
    return (
      <Button main onClick={onOpen} testId="desktop-open">
        Open
      </Button>
    );
  return (
    <Button main disabled={d.state !== "ready"} onClick={onTake} testId="desktop-control">
      Take Control
    </Button>
  );
}

function Arrow() {
  return (
    <span className="arrow" data-testid="control-cursor">
      <svg viewBox="0 0 22 28" aria-hidden="true">
        <path d="M2 2v20.5l5.2-4.8 3.5 8 3.8-1.6-3.5-7.8h7.3z" />
      </svg>
    </span>
  );
}
