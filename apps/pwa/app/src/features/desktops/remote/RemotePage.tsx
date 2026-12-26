import { useEffect, useRef, useState } from "react";
import { Back } from "../../../components/chrome/Back.tsx";
import { Mg } from "../../../components/chrome/Mg.tsx";
import { Tbar } from "../../../components/chrome/Tbar.tsx";
import { useMachineRow } from "../../../components/machines/useMachineRow.ts";
import { useWide } from "../../../hooks/useWide.ts";
import { navigate } from "../../../lib/router.ts";
import { PhoneRemote } from "./PhoneRemote.tsx";
import { overPicture, type RemoteProps } from "./parts.tsx";
import { RemotePicture } from "./RemotePicture.tsx";
import { useRemote } from "./useRemote.ts";
import { codecName } from "./words.ts";

/** A computer's remote desktop: you see and hear its screen, and take control of it with your passkey. Wide, the
 * mouse and keyboard go straight to it while you do; on a phone, a trackpad and a key bar. */
export function RemotePage({ machine }: { machine: string }) {
  const { m } = useMachineRow(machine);
  const wide = useWide();
  const r = useRemote(machine, m?.screen?.remote?.driver);
  const [muted, setMuted] = useState(false);
  const leave = `/machines/${encodeURIComponent(machine)}`;
  if (!m || !r.state) return <Tbar title="" left={<Back to={leave} label="Machines" />} />;
  const props = { m, r, state: r.state, leave, muted, setMuted };
  return wide ? <WideRemote {...props} /> : <PhoneRemote {...props} />;
}

function WideRemote({ m, r, state, leave, muted, setMuted }: RemoteProps) {
  const box = useRef<HTMLDivElement>(null);
  const live = state.phase === "live";
  const driving = live && state.driving;
  useEffect(() => {
    if (driving) return;
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !document.fullscreenElement) navigate(leave, false, true);
    };
    window.addEventListener("keydown", esc);
    return () => window.removeEventListener("keydown", esc);
  }, [driving, leave]);
  const paste = () =>
    void navigator.clipboard
      .readText()
      .then((t) => r.controls?.text(t))
      .catch(() => {})
      .finally(() => box.current?.focus());
  return (
    <>
      <Tbar
        title={m.name}
        sub={
          <span data-testid="remote-status">
            {!live
              ? "Remote Desktop"
              : `${driving ? "You’re in control" : "Watching"} · ${state.fps} fps · ${codecName[state.codec] ?? state.codec}`}
          </span>
        }
        left={<Back to={leave} label={m.name} />}
        right={
          live && (
            <>
              <Mg
                items={[
                  ...(driving
                    ? [{ icon: "copy" as const, label: "Paste", onClick: paste, testId: "remote-paste" }]
                    : []),
                  {
                    icon: muted ? "mute" : "sound",
                    label: muted ? "Turn Sound On" : "Turn Sound Off",
                    onClick: () => setMuted(!muted),
                    testId: "remote-sound",
                  },
                  {
                    icon: "expand",
                    label: "Full Screen",
                    onClick: () => void fullScreen(box.current),
                    testId: "remote-full",
                  },
                ]}
              />
              <button
                type="button"
                className="mbtn pri lg"
                onClick={driving ? r.handBack : r.take}
                data-testid={driving ? "remote-hand-back" : "remote-take"}
              >
                {driving ? "Hand Back" : "Take Control"}
              </button>
            </>
          )
        }
      />
      <div className="mcols">
        <div className="mdet rmt-wide">
          <RemotePicture
            boxRef={box}
            stream={state.stream}
            muted={muted}
            onMuted={() => setMuted(true)}
            controls={driving ? r.controls : undefined}
          >
            {overPicture({ m, r, state })}
          </RemotePicture>
        </div>
      </div>
    </>
  );
}

/** Fills the screen with the picture. Where the browser lets a page have them, its own shortcuts and Escape then go
 * to the computer too, and holding Escape leaves. */
async function fullScreen(box: HTMLElement | null) {
  const keyboard = (navigator as { keyboard?: { lock?: () => Promise<void> } }).keyboard;
  try {
    await box?.requestFullscreen();
    box?.focus();
    await keyboard?.lock?.();
  } catch {
    // The browser said no: the picture stays in the page.
  }
}
