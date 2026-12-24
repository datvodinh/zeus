import type { ThreadView } from "@app/client";
import { useEffect, useRef } from "react";
import { closePip, floatPip, floatsOnLeave } from "../../lib/window/pip.ts";

export function useFloat(id: string, live: boolean, tv: ThreadView) {
  const leaving = useRef(false);
  useEffect(() => {
    leaving.current = floatsOnLeave(live, !!tv.screen, tv.thread?.state);
  });
  useEffect(() => {
    closePip(id);
    return () => {
      if (leaving.current) floatPip(id);
    };
  }, [id]);
}
