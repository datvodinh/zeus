import { useEffect, useLayoutEffect, useRef } from "react";
import { openProjectSettings } from "../../lib/projectSettings.ts";
import { navigate } from "../../lib/router.ts";
import { takeToastAction } from "../../lib/toast.ts";
import { addressOf } from "./pane.ts";

const typing = (e: KeyboardEvent) =>
  e.target instanceof HTMLElement && !!e.target.closest("input, textarea, select, [contenteditable]");

export interface DeskKeys {
  projects: string[];
  project?: string;
  onSearch: () => void;
  onSidebar: () => void;
}

export function useDeskKeys(keys: DeskKeys) {
  const now = useRef(keys);
  useLayoutEffect(() => {
    now.current = keys;
  });
  useEffect(() => {
    const step = (by: number) => {
      const { projects, project } = now.current;
      const open = /^\/p\/([^/]+)/.exec(location.pathname)?.[1] ?? project;
      const next = projects[projects.indexOf(open ?? "") + by];
      if (next) navigate(addressOf(`/p/${next}`));
    };
    const key = (e: KeyboardEvent) => {
      if (!e.metaKey && !e.ctrlKey) return;
      const k = e.key.toLowerCase();
      const shifted = e.shiftKey && !e.altKey;
      if (k === "s" && e.ctrlKey && (e.metaKey || e.altKey)) now.current.onSidebar();
      else if (k === "k" && !e.shiftKey && !e.altKey) now.current.onSearch();
      else if (k === "i" && shifted) navigate("/inbox");
      else if (k === "a" && shifted) navigate(addressOf("/schedules"));
      else if (k === "m" && shifted) navigate(addressOf("/machines"));
      else if (e.key === "ArrowDown" && e.altKey) step(1);
      else if (e.key === "ArrowUp" && e.altKey) step(-1);
      else if (k === "i" && !e.shiftKey && !e.altKey && now.current.project && !typing(e))
        openProjectSettings(now.current.project);
      else if (k === "z" && !e.shiftKey && !e.altKey && !typing(e) && takeToastAction()) void 0;
      else return;
      e.preventDefault();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, []);
}
