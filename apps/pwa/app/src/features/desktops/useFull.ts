import { useEffect, useState } from "react";

export function useFull(): { on: boolean; turn: () => void } | undefined {
  const [on, setOn] = useState(false);
  useEffect(() => {
    const seen = () => setOn(!!document.fullscreenElement);
    document.addEventListener("fullscreenchange", seen);
    return () => {
      document.removeEventListener("fullscreenchange", seen);
      if (document.fullscreenElement) void document.exitFullscreen().catch(() => {});
    };
  }, []);
  if (!document.fullscreenEnabled) return undefined;
  const turn = () =>
    void (on ? document.exitFullscreen() : document.documentElement.requestFullscreen()).catch(() => {});
  return { on, turn };
}
