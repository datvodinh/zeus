import type { SetupCodeVm } from "@app/client";
import { useEffect, useState } from "react";
import { useLoad, useView } from "../useClient.ts";
import { useNow } from "../useNow.ts";

/** Which code the card shows (the nth asked for), and whether it replaced one that ran out. */
export interface CodeTurn {
  n: number;
  expired: boolean;
}

export type CodeStep =
  | { kind: "tick"; ranOut: boolean; started: boolean }
  | { kind: "new" }
  | { kind: "copy" };

/** Replaced only when asked or when it ran out unused, then marked expired until copied (D6). */
export function nextCode(s: CodeTurn, step: CodeStep): CodeTurn {
  switch (step.kind) {
    case "new":
      return { n: s.n + 1, expired: false };
    case "copy":
      return s.expired ? { ...s, expired: false } : s;
    case "tick":
      return step.ranOut && !step.started ? { n: s.n + 1, expired: true } : s;
  }
}

/** The pairing has gone past waiting on this code: running out no longer matters. */
export function started(p: SetupCodeVm | undefined): boolean {
  return (
    !!p && p.state !== "" && p.state !== "waiting" && !(p.state === "failed" && p.failure === "code_expired")
  );
}

const CODE_MS = 10 * 60_000;

function lifetime(ms: number): number {
  return ms > 0 && ms <= CODE_MS ? ms : CODE_MS;
}

/** The command that pairs a computer: which system it is for, its code, how its pairing goes, and Copy. */
export function usePairCode() {
  const [os, setOs] = useState(() =>
    navigator.platform.includes("Win") ? 2 : navigator.platform.includes("Mac") ? 0 : 1,
  );
  const [turn, setTurn] = useState<CodeTurn>({ n: 0, expired: false });
  const [copied, setCopied] = useState(false);
  const sc = useLoad((c) => c.call("setupCodeCreate", { name: "", role: "computer" }, "setupCode"), [turn.n]);
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const id = sc.data?.id ?? "";
  const progress = id ? fleet.setupCodes.find((p) => p.id === id) : undefined;
  const now = useNow(5000);
  // When this code arrived: a minute later with nothing heard, the card says what to check (D5).
  const [madeAt, setMadeAt] = useState(0);
  useEffect(() => {
    setMadeAt(sc.data ? Date.now() : 0);
  }, [sc.data]);
  // Counted on this page's clock from when the code came, so a clock that differs from the broker's still gets ten
  // minutes; the broker's code_expired ends it either way.
  const expiresMs = sc.data && madeAt ? madeAt + lifetime(Number(sc.data.expiresMs) - madeAt) : 0;
  const ranOut = (expiresMs > 0 && expiresMs <= now) || progress?.failure === "code_expired";
  const isStarted = started(progress);
  useEffect(() => {
    setTurn((t) => nextCode(t, { kind: "tick", ranOut, started: isStarted }));
  }, [ranOut, isStarted]);
  useEffect(() => {
    if (!copied) return;
    const t = setTimeout(() => setCopied(false), 1500);
    return () => clearTimeout(t);
  }, [copied]);
  const command = sc.data ? (os === 2 ? sc.data.windowsCommand : sc.data.command) : "";
  return {
    os,
    setOs,
    command,
    code: sc.data?.code ?? "",
    id,
    /** The broker's word on this code's pairing; undefined from a broker before v1.62. */
    progress,
    expired: turn.expired,
    minutesLeft: expiresMs ? Math.max(0, Math.ceil((expiresMs - Math.max(now, madeAt)) / 60000)) : 0,
    quietFor: madeAt ? Math.max(0, now - madeAt) : 0,
    error: sc.error,
    copied,
    renew: () => setTurn((t) => nextCode(t, { kind: "new" })),
    copy: () => {
      setTurn((t) => nextCode(t, { kind: "copy" }));
      // oxlint-disable-next-line typescript/no-unnecessary-condition -- no clipboard on a page served over http
      void navigator.clipboard?.writeText(command).then(() => setCopied(true));
    },
  };
}

export type PairCode = ReturnType<typeof usePairCode>;
