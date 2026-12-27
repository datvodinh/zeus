import type { RemoteState } from "@app/client";
import type { Machine } from "@app/protocol";
import { Button, cx, useDesk } from "@app/ui";
import { type CSSProperties, type ReactNode, useEffect, useRef, useState } from "react";
import { type MoreItem, MoreMenu } from "../../../components/chrome/MoreMenu.tsx";
import { NavButton } from "../../../components/chrome/NavButton.tsx";
import { Page } from "../../../components/chrome/Page.tsx";
import { Face } from "../../../components/glass/index.ts";
import { useMachines } from "../../../hooks/machines/useMachines.ts";
import { backTo } from "../../../lib/router.ts";
import { machinePath } from "../../../lib/window/desktop.ts";
import { Arrow } from "../Arrow.tsx";
import type { Input, Point } from "../control.ts";
import { Hand } from "../Hand.tsx";
import { KeyBar, type Mods, pasteFrom } from "../KeyBar.tsx";
import { useFull } from "../useFull.ts";
import { codecsOf } from "./codec.ts";
import { changeMods, sendKeys } from "./phoneKeys.ts";
import { RemotePicture, type Size } from "./RemotePicture.tsx";
import { useRemote } from "./useRemote.ts";
import { cannot, codecName, remotePath } from "./words.ts";

const noMods = (): Mods => ({ held: new Set(), locked: new Set() });
const all = (m: Mods) => new Set([...m.held, ...m.locked]);
/** One turn of two fingers, in the pixels a mouse wheel counts. */
const TURN = 40;

/** A computer's own screen as video, with its sound. While you have control the mouse and keyboard go straight to it;
 * on a phone the page is a trackpad with a key bar. */
export function RemotePage({ machine }: { machine: string }) {
  const m = useMachines().machines.find((x) => x.id === machine);
  const wide = useDesk();
  const r = useRemote(machine, m?.screen?.remote?.driver);
  const full = useFull();
  const box = useRef<HTMLDivElement>(null);
  const [muted, setMuted] = useState(false);
  const [size, setSize] = useState<Size>({ width: 1280, height: 800 });
  const [spot, setSpot] = useState<Point | null>(null);
  const [mods, setMods] = useState(noMods);
  const [typing, setTyping] = useState(false);
  const live = r.state?.phase === "live";
  const driving = live && !!r.state?.driving;
  const c = driving ? r.controls : undefined;
  const byHand = driving && !wide;
  useKeyboardLock(!!full?.on && driving && wide);
  useEffect(() => {
    if (!driving) setMods(noMods());
  }, [driving]);
  const back = backTo(machinePath(machine), remotePath(machine));
  if (!m || !r.state)
    return (
      <Page kind="free" className="live" title={m?.name ?? ""} capsule back={back} close backLabel="Close" />
    );

  const at = spot ?? { x: size.width / 2, y: size.height / 2 };
  const place = (p: Point) => c?.move(p.x / size.width, p.y / size.height);
  const change = (next: Mods) => {
    if (c) changeMods(c, all(mods), all(next));
    setMods(next);
  };
  const spend = () => {
    if (mods.held.size) change({ ...mods, held: new Set() });
  };
  const click = (button: "left" | "right") => {
    place(at);
    c?.press(button);
    c?.lift(button);
    spend();
  };
  const keys = (e: Input) => {
    if (c && sendKeys(c, e, all(mods).size > 0)) spend();
  };
  const paste = () => void pasteFrom(keys).finally(() => box.current?.focus());
  const codecs = codecsOf(m.screen?.remote);
  const now = r.state.codec;
  const menu: MoreItem[] = [
    ...(byHand
      ? [{ label: "Right Click", onClick: () => click("right"), testId: "remote-right-click" }]
      : []),
    ...(driving ? [{ label: "Paste", onClick: paste, testId: "remote-paste" }] : []),
    {
      label: muted ? "Turn Sound On" : "Turn Sound Off",
      onClick: () => setMuted(!muted),
      testId: "remote-sound",
    },
    ...(!wide && full ? [{ label: "Full Screen", onClick: full.turn, testId: "remote-full" }] : []),
    ...(codecs.length > 1
      ? codecs.map((codec, i) => ({
          label: codecName[codec] ?? codec,
          on: codec === now,
          divider: i === 0,
          onClick: () => {
            if (codec !== now) r.use(codec);
          },
          testId: `remote-codec-${codec}`,
        }))
      : []),
  ];
  const act = live && (
    <Button
      main
      onClick={driving ? r.handBack : r.take}
      testId={driving ? "remote-hand-back" : "remote-take"}
    >
      {driving ? "Hand Back" : "Take Control"}
    </Button>
  );
  const rate = `${r.state.fps} fps · ${codecName[r.state.codec] ?? r.state.codec}`;
  const said = driving ? "You have control" : "Watching";
  return (
    <Page
      kind="free"
      className={cx("live", driving && "has", typing && byHand && "typing")}
      title={m.name}
      sub={live ? <span data-testid="remote-status">{`${said} · ${rate}`}</span> : "Remote Desktop"}
      state={byHand ? <span data-testid="remote-status">{said}</span> : undefined}
      capsule
      back={back}
      close
      backLabel="Close"
      testId="remote-page"
      right={
        live && (
          <>
            {wide && full && (
              <NavButton
                icon={full.on ? "shrink" : "expand"}
                label={full.on ? "Leave Full Screen" : "Full Screen"}
                onClick={full.turn}
                testId="remote-full"
              />
            )}
            <MoreMenu items={menu} testId="remote-more" />
            {wide && act}
          </>
        )
      }
      foot={
        !wide &&
        act && (
          <>
            {driving && (
              <NavButton
                icon="kbd"
                label="Keyboard"
                on={typing}
                onClick={() => setTyping(!typing)}
                testId="remote-keyboard"
              />
            )}
            {act}
          </>
        )
      }
      low={byHand && typing && <KeyBar mods={mods} onMods={change} send={keys} />}
    >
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
        <RemotePicture
          boxRef={box}
          stream={r.state.stream}
          muted={muted}
          onMuted={() => setMuted(true)}
          onSize={(s) => {
            if (s.width && s.height) setSize(s);
          }}
          controls={wide ? c : undefined}
        >
          {waits(m, r.state)}
        </RemotePicture>
        {byHand && <Arrow />}
      </div>
      {r.state.phase === "failed" && <Failed m={m} state={r.state} wide={wide} onRetry={r.retry} />}
      {byHand && (
        <Hand
          size={size}
          at={at}
          onMove={(p) => {
            setSpot(p);
            place(p);
          }}
          onClick={() => click("left")}
          onRightClick={() => click("right")}
          onScroll={(dy) => c?.wheel(0, dy * TURN)}
        />
      )}
    </Page>
  );
}

function waits(m: Machine, state: RemoteState): ReactNode {
  if (state.phase === "connecting")
    return (
      <div className="over t-sub" data-testid="remote-wait">
        Connecting
      </div>
    );
  if (state.phase === "live" && state.stalled)
    return (
      <div className="over t-sub" data-testid="remote-stalled">
        {`No new picture. ${m.name} may be locked: unlock it there.`}
      </div>
    );
  return null;
}

function Failed({
  m,
  state,
  wide,
  onRetry,
}: {
  m: Machine;
  state: RemoteState;
  wide: boolean;
  onRetry: () => void;
}) {
  const why = cannot(m, state.reason, state.message);
  return (
    <div className="center" data-testid="remote-failed">
      <Face mood="offline" size={wide ? 150 : 190} large />
      <b className="t-name">{why.title}</b>
      <p className="t-sub t2 center-text">{why.text}</p>
      <Button onClick={onRetry} testId="remote-retry">
        Try Again
      </Button>
    </div>
  );
}

/** In full screen, where the browser can, its own shortcuts and Escape go to the computer too; holding Escape leaves. */
function useKeyboardLock(on: boolean) {
  useEffect(() => {
    if (!on) return;
    const keyboard = (navigator as { keyboard?: { lock?: () => Promise<void>; unlock?: () => void } })
      .keyboard;
    void keyboard?.lock?.().catch(() => {});
    return () => keyboard?.unlock?.();
  }, [on]);
}
