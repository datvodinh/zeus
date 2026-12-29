import { Button, cx } from "@app/ui";
import { type ReactNode, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Face, type Mood } from "../../../components/glass/index.ts";
import { hello } from "../words.ts";
import { Hub, staysHere } from "./Hub.tsx";
import { fly, seat } from "./moves.ts";
import type { Door } from "./useDoor.ts";
import type { Way } from "./ways.ts";

type Phase = Door | "waits" | "fails";

const moods: Record<Phase, Mood> = {
  rests: "hello",
  waits: "listen",
  checks: "done",
  enters: "ready",
  in: "ready",
  fails: "error",
  leaves: "ready",
};

const sentence = (words: string) => words.charAt(0).toUpperCase() + words.slice(1);

/** The sign-in window: Mochi, what it says, and the ways in. */
export function GateScreen({
  testId,
  ways,
  door = "rests",
  comes = false,
  busy = false,
  error,
  note,
  children,
}: {
  testId: string;
  ways: Way[];
  door?: Door;
  comes?: boolean;
  busy?: boolean;
  error: string;
  note?: string;
  children?: ReactNode;
}) {
  const mochi = useRef<HTMLDivElement>(null);
  const [pressed, setPressed] = useState<Way>();
  const [came] = useState(comes || !!error);
  const [flight, setFlight] = useState<"seat" | "none">();
  const [cancelled, setCancelled] = useState(false);
  // A page the browser kept, shown again by Back, waits for nothing any more.
  useEffect(() => {
    const again = (e: PageTransitionEvent) => e.persisted && setPressed(undefined);
    addEventListener("pageshow", again);
    return () => removeEventListener("pageshow", again);
  }, []);
  useEffect(() => {
    if (!busy && pressed && !pressed.href) setPressed(undefined);
  }, [busy, pressed]);

  const waiting = comes ? "Signing You In" : pressed?.waits;
  const phase: Phase = door !== "rests" ? door : waiting ? "waits" : error && !cancelled ? "fails" : "rests";
  const failed = phase === "fails";

  useLayoutEffect(() => {
    if (door !== "enters" && door !== "leaves") return;
    const at = seat();
    setFlight(at ? "seat" : "none");
    return fly(mochi.current, at, door === "leaves");
  }, [door]);

  const press = (way: Way) => {
    setCancelled(false);
    if (way.waits) setPressed(way);
    way.onPress?.();
  };
  const cancel = () => {
    window.stop();
    setCancelled(true);
    setPressed(undefined);
  };
  const [first, ...others] = ways;
  const canCancel = phase === "waits" && !!pressed?.href;
  const offers = phase === "rests" || failed;
  return (
    <main
      className="gate"
      data-testid={testId}
      data-phase={phase}
      data-flight={flight}
      data-came={came || undefined}
    >
      <div className="gate-card">
        <div className="gate-pane glass" aria-hidden="true" />
        <div className="gate-mid">
          <div className="gate-mochi" ref={mochi}>
            <Face look={{ hat: "classic", color: "clear", item: "" }} mood={moods[phase]} large follow />
          </div>
          <div className="gate-says">
            <div className={cx("gate-say", failed && "off")} aria-hidden={failed}>
              <h1 className="t-title">{hello.title}</h1>
              {note && !error ? (
                <p className="t-body t2" role="alert" data-testid="error">
                  {note}
                </p>
              ) : (
                <p className="t-body t2">{hello.words}</p>
              )}
            </div>
            <div className={cx("gate-say", !failed && "off")} aria-hidden={!failed}>
              {error && (
                <>
                  <h1 className="t-title">Not signed in</h1>
                  <p className="t-body t2" role="alert" data-testid="error">
                    {sentence(error)}
                  </p>
                </>
              )}
            </div>
          </div>
        </div>
        <div className="gate-foot">
          {first && (
            <Hub
              way={
                failed && first.github && error.includes("GitHub account")
                  ? { ...first, label: "Use Another GitHub Account" }
                  : first
              }
              waits={phase === "waits" ? (waiting ?? "") : ""}
              done={phase === "checks" || phase === "enters"}
              onPress={() => press(first)}
            />
          )}
          <div className="gate-under">
            <div className={cx("gate-set", !offers && "off")} inert={!offers}>
              {others.map((way) =>
                way.href ? (
                  <a
                    key={way.label}
                    className="btn press clear wide"
                    href={way.href}
                    onClick={(e) => staysHere(e) && press(way)}
                    data-testid={way.testId}
                  >
                    {way.label}
                  </a>
                ) : (
                  <Button key={way.label} clear wide onClick={() => press(way)} testId={way.testId}>
                    {way.label}
                  </Button>
                ),
              )}
            </div>
            <div className={cx("gate-set", !canCancel && "off")} inert={!canCancel}>
              <Button clear wide onClick={cancel} testId="cancel-sign-in">
                Cancel
              </Button>
            </div>
          </div>
        </div>
      </div>
      {children}
    </main>
  );
}
