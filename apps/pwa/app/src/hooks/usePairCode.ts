import { useEffect, useState } from "react";
import { useLoad } from "./useClient.ts";
import { useNow } from "./useNow.ts";

/** The command that pairs a computer: which system it is for, its code (renewed when it runs out), and Copy. */
export function usePairCode() {
  const [os, setOs] = useState(() =>
    navigator.platform.includes("Win") ? 2 : navigator.platform.includes("Mac") ? 0 : 1,
  );
  const [n, setN] = useState(0);
  const [copied, setCopied] = useState(false);
  const sc = useLoad(
    (c) => c.call("setupCodeCreate", { name: "", role: "computer", env: "dev" }, "setupCode"),
    [n],
  );
  const now = useNow(15000);
  useEffect(() => {
    if (sc.data && Number(sc.data.expiresMs) < now) setN((x) => x + 1);
  }, [sc.data, now]);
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
    error: sc.error,
    copied,
    // oxlint-disable-next-line typescript/no-unnecessary-condition -- no clipboard on a page served over http
    copy: () => void navigator.clipboard?.writeText(command).then(() => setCopied(true)),
  };
}

export type PairCode = ReturnType<typeof usePairCode>;
