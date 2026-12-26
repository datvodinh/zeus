import type { LoginVm } from "@app/client";
import type { MachineSignIn } from "@app/protocol";
import { useEffect, useRef, useState } from "react";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { asksNow, stepOf } from "./step.ts";

const settles = 6000;
const again = 4000;

export function useSignIn(harness: string, machine: string, sign: MachineSignIn | undefined) {
  const c = useClient();
  const logins = useView(["inbox"], (x) => x.core.inbox().logins);
  const card = logins.find((l) => l.machine === machine && l.harness === harness && l.code);
  const [shown, setShown] = useState<LoginVm>();
  const [refused, setRefused] = useState("");
  if (card && card.code !== shown?.code) setShown(card);
  const had = useRef(false);
  useEffect(() => {
    had.current = !!shown;
  }, [shown]);
  const now = {
    starts: !!sign?.starts,
    signed: sign?.state === "yes",
    code: card?.code,
    shown: shown?.code,
    refused,
  };
  const asks = asksNow(now);
  useEffect(() => {
    if (!asks) return;
    let live = true;
    let next: ReturnType<typeof setTimeout>;
    const ask = () => {
      c.request("signInStart", { machine, harness }).then(
        () => live && (next = setTimeout(ask, again)),
        (e: Error) => live && setRefused(e.message),
      );
    };
    if (had.current) next = setTimeout(ask, settles);
    else ask();
    return () => {
      live = false;
      clearTimeout(next);
    };
  }, [asks, c, machine, harness]);
  return { step: stepOf(now), login: card ?? shown, refused, retry: () => setRefused("") };
}
