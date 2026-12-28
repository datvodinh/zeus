import { stepped } from "@app/client";
import { useCallback, useEffect, useLayoutEffect, useRef } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import type { Input } from "./control.ts";

export function useControl({
  desktop,
  driver,
  leave,
}: {
  desktop: string;
  driver: string | undefined;
  leave: string;
}) {
  const c = useClient();
  const took = useRef(false);
  const leaving = useRef(false);
  const away = useRef(false);
  const now = useRef({ driver, leave });
  useLayoutEffect(() => {
    now.current = { driver, leave };
  });
  const go = useCallback(() => {
    leaving.current = true;
    navigate(now.current.leave, true);
  }, []);

  const take = useCallback(async () => {
    if (!desktop) return;
    try {
      await stepped(() => c.request("screenControl", { desktop, takeOver: true }));
      took.current = true;
    } catch (e) {
      toast((e as Error).message);
      if (!took.current && !leaving.current) go();
    }
  }, [c, desktop, go]);

  useEffect(() => {
    if (!desktop) return;
    leaving.current = false;
    took.current = false;
    void take();
    return () => {
      if (!leaving.current) void c.request("screenControl", { desktop, takeOver: false }).catch(() => {});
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
          toast("Control ended after 2 min away");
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
    if (desktop && before === "you" && driver !== "you" && !away.current && !leaving.current) go();
  }, [desktop, driver, go]);

  const handBack = () => {
    if (leaving.current || !desktop) return;
    void c.request("screenControl", { desktop, takeOver: false }).catch(() => {});
    go();
  };

  const send = (e: Input) => {
    if (!desktop) return;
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
  };

  return { take, handBack, send };
}
