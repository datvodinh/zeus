import { useEffect, useRef } from "react";
import { machinePath } from "../../lib/window/desktop.ts";
import { closePip, floatPip } from "../../lib/window/pip.ts";

export function useFloat(thread: string, machine: string, watching: boolean) {
  const on = useRef(watching);
  useEffect(() => {
    on.current = watching;
  });
  useEffect(() => {
    if (!thread) return;
    closePip(thread);
    return () => {
      const at = location.pathname;
      const near = at.startsWith(`/t/${thread}`) || at.startsWith(machinePath(machine));
      if (on.current && !near) floatPip(thread);
    };
  }, [thread, machine]);
}
