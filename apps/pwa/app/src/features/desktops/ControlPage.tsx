import type { DesktopVm } from "@app/client";
import { Icon } from "@app/ui";
import { type ReactNode, useState } from "react";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useWide } from "../../hooks/useWide.ts";
import { ControlBar, ControlBarItem, ControlMore } from "./ControlBar.tsx";
import { type Input, modGlyphs, withMods } from "./control.ts";
import { DesktopPicture } from "./DesktopPicture.tsx";
import { KeyBar, pasteFrom } from "./KeyBar.tsx";
import { Trackpad } from "./Trackpad.tsx";
import { useControl } from "./useControl.ts";
import { agentOf, findDesktop } from "./words.ts";

/** You drive a computer's real screen: wide, straight on the picture; on a phone (the Apple apps' ControlScreen) with
 * taps, a trackpad and the bar. Leaving hands back. An agent's own desktop is only watched, so it is never taken. */
export function ControlPage({ machine = "", desktop }: { machine?: string; desktop: string }) {
  const c = useClient();
  const wide = useWide();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const found = findDesktop(fleet.desktops, desktop);
  const d = found?.kind === "host" ? found : undefined;
  const m = fleet.machines.find((x) => x.id === found?.machine);
  const computer = m?.name ?? "";
  const leave = `/machines/${encodeURIComponent(machine)}/desktops/${encodeURIComponent(desktop)}`;
  const s = useControl({ desktop: d ? desktop : "", host: true, driver: d?.driver, leave });
  const [held, setHeld] = useState(new Set<string>());
  const [locked, setLocked] = useState(new Set<string>());
  const input = (e: Input) => {
    const r = withMods(e, new Set([...held, ...locked]));
    if (r.spends && held.size) setHeld(new Set());
    s.send(r.e);
  };
  const t = d?.thread ?? "";
  const pause = () =>
    void c
      .request("threadAct", { thread: t, action: "pause" })
      .catch(() => {})
      .then(s.handBack);
  const gone = !m?.online || d?.state === "off";
  if (!d || gone)
    return (
      <>
        <Tbar title={computer} left={<Gb icon="chevL" label="Back" onClick={() => void s.handBack()} />} />
        {s.took && (
          <div className="empty-scene" data-testid="control-lost">
            <Icon name="offline" size="l" />
            <b>Lost {computer}</b>
            <button type="button" className="mbtn" onClick={() => void s.take()} data-testid="control-retry">
              Try Again
            </button>
          </div>
        )}
      </>
    );
  if (wide)
    return (
      <>
        <Tbar
          title={computer}
          right={
            <>
              {t && (
                <Mg items={[{ icon: "pause", label: "Pause", onClick: pause, testId: "control-pause" }]} />
              )}
              <button
                type="button"
                className="mbtn pri lg"
                onClick={() => void s.handBack()}
                data-testid="hand-back"
              >
                Hand Back
              </button>
            </>
          }
        />
        <div className="mcols">
          <div className="mdet ctl-wide">
            <DesktopPicture d={d} onInput={input} />
          </div>
        </div>
      </>
    );
  const mods = new Set([...held, ...locked]);
  const more = mods.size ? `${modGlyphs(mods)} held` : t ? `${agentOf(d)} waits` : "";
  return (
    <>
      <Tbar
        title={computer}
        left={<Gb icon="chevL" label="Hand Back" onClick={() => void s.handBack()} testId="hand-back" />}
        right={t && <Gb icon="pause" label="Pause" onClick={pause} testId="control-pause" />}
      />
      <PhoneControl
        d={d}
        status={more ? `You’re in control · ${more}` : "You’re in control"}
        input={input}
        keys={
          <KeyBar
            held={held}
            locked={locked}
            onMods={(h, l) => {
              setHeld(h);
              setLocked(l);
            }}
            send={input}
          />
        }
      />
    </>
  );
}

function PhoneControl({
  d,
  status,
  input,
  keys,
}: {
  d: DesktopVm;
  status: string;
  input: (e: Input) => void;
  keys: ReactNode;
}) {
  const [keyboard, setKeyboard] = useState(false);
  const [full, setFull] = useState(false);
  const size = { width: d.width || 1280, height: d.height || 800 };
  const [at, setAt] = useState<{ x: number; y: number } | null>(null);
  const cur = at ?? { x: Math.round(size.width / 2), y: Math.round(size.height / 2) };
  const onPicture = (e: Input) => {
    if (e.action === "click" && e.x !== undefined && e.y !== undefined) setAt({ x: e.x, y: e.y });
    input(e);
  };
  const setFullScreen = (on: boolean) => {
    setFull(on);
    if (on)
      void Promise.resolve()
        .then(() => document.documentElement.requestFullscreen())
        .catch(() => {});
    else if (document.fullscreenElement) void document.exitFullscreen().catch(() => {});
  };
  const more = (
    <ControlMore
      onPaste={() => void pasteFrom(input)}
      onRightClick={() => input({ action: "click", button: "right", ...cur })}
    />
  );
  const keyboardItem = (words: boolean) => (
    <ControlBarItem
      title="Keyboard"
      icon="kbd"
      words={words}
      on={keyboard}
      onClick={() => setKeyboard(!keyboard)}
      testId="control-keyboard"
    />
  );
  if (full)
    return (
      <div className="ctl-full" data-testid="control-fullscreen">
        <DesktopPicture d={d} onInput={onPicture} style={{ borderRadius: 0 }} />
        <ControlBar vertical>
          <ControlBarItem
            title="Exit Full Screen"
            icon="shrink"
            onClick={() => setFullScreen(false)}
            testId="control-full-exit"
          />
          {keyboardItem(false)}
          {more}
        </ControlBar>
        {keyboard && <div className="ctl-keys">{keys}</div>}
      </div>
    );
  return (
    <div className="ctl">
      <div className="ctl-status" data-testid="control-status">
        <Icon name="cursor" size="s" />
        {status}
      </div>
      <div className="ctl-pic" style={{ aspectRatio: `${size.width} / ${size.height}` }}>
        <DesktopPicture d={d} onInput={onPicture} style={{ position: "absolute", inset: 0 }} />
        <span
          className="ctl-cursor"
          style={{ left: `${(cur.x / size.width) * 100}%`, top: `${(cur.y / size.height) * 100}%` }}
          data-testid="control-cursor"
        >
          <Icon name="cursor" />
        </span>
      </div>
      {keyboard ? (
        <span className="sp" />
      ) : (
        <Trackpad
          size={size}
          at={cur}
          onMove={(p, end) => {
            setAt(p);
            if (end) input({ action: "move", ...p });
          }}
          onClick={() => input({ action: "click", ...cur })}
        />
      )}
      <div className="ctl-foot">
        <ControlBar>
          <ControlBarItem
            title="Full Screen"
            icon="expand"
            words
            onClick={() => setFullScreen(true)}
            testId="control-full"
          />
          {keyboardItem(true)}
          {more}
        </ControlBar>
        {keyboard && keys}
      </div>
    </div>
  );
}
