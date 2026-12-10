import { stepped } from "@app/client";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import type { Input } from "./control.ts";

/** A control session on one desktop: take it on open (the real screen asks for your passkey first), hand it back on
 * leaving, start the broker's two-minute hand-back while the tab is hidden, and leave when someone else drives. */
export function useControl({
  desktop,
  host,
  driver,
  leave,
}: {
  desktop: string;
  host: boolean;
  driver: string | undefined;
  leave: string;
}) {
  const c = useClient();
  const [took, setTook] = useState(false);
  const leaving = useRef(false);
  const away = useRef(false);
  const now = useRef({ took, host, driver, leave });
  useLayoutEffect(() => {
    now.current = { took, host, driver, leave };
  });
  const go = useCallback(() => {
    leaving.current = true;
    navigate(now.current.leave);
  }, []);

  const take = useCallback(async () => {
    if (!desktop) return;
    try {
      await stepped(() => c.request("screenControl", { desktop, takeOver: true }));
      setTook(true);
    } catch (e) {
      toast((e as Error).message);
      if (!now.current.took && now.current.host && !leaving.current) go();
    }
  }, [c, desktop, go]);

  useEffect(() => {
    void take();
    return () => {
      if (desktop && !leaving.current)
        void c.request("screenControl", { desktop, takeOver: false }).catch(() => {});
    };
  }, [c, desktop, take]);

  useEffect(() => {
    if (!desktop) return;
    const seen = () => {
      if (document.visibilityState === "hidden") {
        away.current = true;
        void c.request("screenControl", { desktop, background: true }).catch(() => {});
      } else if (away.current) {
        away.current = false;
        if (now.current.driver === "you") void take();
        else if (!leaving.current) {
          toast("Handed back after 2 min away");
          go();
        }
      }
    };
    document.addEventListener("visibilitychange", seen);
    return () => document.removeEventListener("visibilitychange", seen);
  }, [c, desktop, take, go]);

  const was = useRef(driver);
  useEffect(() => {
    const before = was.current;
    was.current = driver;
    if (before === "you" && driver !== "you" && !away.current && !leaving.current) go();
  }, [driver, go]);

  const handBack = async () => {
    if (leaving.current) return;
    leaving.current = true;
    if (desktop) await c.request("screenControl", { desktop, takeOver: false }).catch(() => {});
    navigate(now.current.leave);
  };

  const send = (e: Input) =>
    void c
      .request("screenInput", {
        desktop,
        action: e.action,
        x: e.x ?? 0,
        y: e.y ?? 0,
        toX: e.toX ?? 0,
        toY: e.toY ?? 0,
        text: e.text ?? "",
        dy: e.dy ?? 0,
        button: e.button ?? "",
        mods: e.mods ?? [],
      })
      .catch(() => {});

  return { took, take, handBack, send };
}
