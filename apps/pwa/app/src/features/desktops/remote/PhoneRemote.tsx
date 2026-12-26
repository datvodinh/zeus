import { Icon } from "@app/ui";
import { type CSSProperties, useEffect, useState } from "react";
import { Gb } from "../../../components/chrome/Gb.tsx";
import { Tbar } from "../../../components/chrome/Tbar.tsx";
import { navigate } from "../../../lib/router.ts";
import { ControlBar, ControlBarItem, ControlMore } from "../ControlBar.tsx";
import { modGlyphs } from "../control.ts";
import { KeyBar, pasteFrom } from "../KeyBar.tsx";
import { Trackpad } from "../Trackpad.tsx";
import { overPicture, type RemoteProps, Status } from "./parts.tsx";
import { changeMods, sendKeys } from "./phoneKeys.ts";
import { RemotePicture, type Size } from "./RemotePicture.tsx";

/** The remote desktop on a phone: the picture, then Take Control, or the trackpad and the keys while you have it. */
export function PhoneRemote({ m, r, state, leave, muted, setMuted }: RemoteProps) {
  const [size, setSize] = useState<Size>({ width: 16, height: 10 });
  const [at, setAt] = useState<{ x: number; y: number } | null>(null);
  const [keyboard, setKeyboard] = useState(false);
  const [full, setFull] = useState(false);
  const [held, setHeld] = useState(new Set<string>());
  const [locked, setLocked] = useState(new Set<string>());
  const live = state.phase === "live";
  const driving = live && state.driving;
  const c = driving ? r.controls : undefined;
  const mods = new Set([...held, ...locked]);
  useEffect(() => {
    if (driving) return;
    setHeld(new Set());
    setLocked(new Set());
  }, [driving]);
  const setMods = (h: Set<string>, l: Set<string>) => {
    if (c) changeMods(c, mods, new Set([...h, ...l]));
    setHeld(h);
    setLocked(l);
  };
  const cur = at ?? { x: size.width / 2, y: size.height / 2 };
  const place = (p: { x: number; y: number }) => c?.move(p.x / size.width, p.y / size.height);
  const click = (p: { x: number; y: number }, button: "left" | "right" = "left") => {
    place(p);
    c?.press(button);
    c?.lift(button);
    if (held.size) setMods(new Set(), locked);
  };
  const tap = (p: { x: number; y: number }) => {
    const to = { x: p.x * size.width, y: p.y * size.height };
    setAt(to);
    click(to);
  };
  const keys = (e: Parameters<typeof sendKeys>[1]) => {
    if (c && sendKeys(c, e, mods.size > 0) && held.size) setMods(new Set(), locked);
  };
  const sound = (words: boolean) => (
    <ControlBarItem
      title={muted ? "Turn Sound On" : "Turn Sound Off"}
      icon={muted ? "mute" : "sound"}
      words={words}
      onClick={() => setMuted(!muted)}
      testId="remote-sound"
    />
  );
  const board = (
    <ControlBarItem
      title="Keyboard"
      icon="kbd"
      on={keyboard}
      onClick={() => setKeyboard(!keyboard)}
      testId="remote-keyboard"
    />
  );
  const more = <ControlMore onPaste={() => void pasteFrom(keys)} onRightClick={() => click(cur, "right")} />;
  const bar = <KeyBar held={held} locked={locked} onMods={setMods} send={keys} />;
  const picture = (
    <RemotePicture
      stream={state.stream}
      muted={muted}
      onMuted={() => setMuted(true)}
      onSize={(s) => {
        if (s.width && s.height) setSize(s);
      }}
      onTap={driving ? tap : undefined}
    >
      {overPicture({ m, r, state })}
      {driving && (
        <span
          className="ctl-cursor"
          style={{ left: `${(cur.x / size.width) * 100}%`, top: `${(cur.y / size.height) * 100}%` }}
          data-testid="control-cursor"
        >
          <Icon name="cursor" />
        </span>
      )}
    </RemotePicture>
  );
  const shape = {
    aspectRatio: `${size.width} / ${size.height}`,
    "--ratio": size.width / size.height,
  } as CSSProperties;
  const isFull = full && live;
  return (
    <>
      {!isFull && (
        <Tbar
          title={m.name}
          left={
            <Gb icon="chevL" label="Back" onClick={() => navigate(leave, false, true)} testId="remote-back" />
          }
        />
      )}
      <div className={isFull ? "ctl-full" : "ctl"}>
        {!isFull && live && <Status driving={driving} mods={modGlyphs(mods)} />}
        <div className="ctl-pic" style={shape}>
          {picture}
        </div>
        {isFull ? (
          <ControlBar vertical>
            <ControlBarItem
              title="Exit Full Screen"
              icon="shrink"
              onClick={() => setFull(false)}
              testId="remote-full-exit"
            />
            {driving && board}
            {sound(false)}
            {driving && more}
          </ControlBar>
        ) : (
          <>
            {driving && !keyboard ? (
              <Trackpad
                size={size}
                at={cur}
                onMove={(p) => {
                  setAt(p);
                  place(p);
                }}
                onClick={() => click(cur)}
              />
            ) : (
              <span className="sp" />
            )}
            {live && (
              <div className="ctl-foot">
                <ControlBar>
                  <ControlBarItem
                    title="Full Screen"
                    icon="expand"
                    onClick={() => setFull(true)}
                    testId="remote-full"
                  />
                  {driving && board}
                  {sound(false)}
                  {driving && more}
                </ControlBar>
                {driving && keyboard && bar}
                <button
                  type="button"
                  className="mbtn pri lg"
                  onClick={driving ? r.handBack : r.take}
                  data-testid={driving ? "remote-hand-back" : "remote-take"}
                >
                  {driving ? "Hand Back" : "Take Control"}
                </button>
              </div>
            )}
          </>
        )}
        {isFull && driving && keyboard && <div className="ctl-keys">{bar}</div>}
      </div>
    </>
  );
}
