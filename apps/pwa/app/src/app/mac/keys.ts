import { useEffect, useLayoutEffect, useRef } from "react";
import { openProjectSettings } from "../../lib/projectSettings.ts";
import { navigate } from "../../lib/router.ts";
import { takeToastAction } from "../../lib/toast.ts";

const typing = (e: KeyboardEvent) =>
  e.target instanceof HTMLElement && !!e.target.closest("input, textarea, select, [contenteditable]");

export interface DeskKeys {
  /** The projects in the sidebar's order, and the one whose chat is open. */
  projects: string[];
  project?: string;
  onSearch: () => void;
  onSidebar: () => void;
}

/** The Mac's menu keys in the wide window (design system 06, The desk's keys), less the ones a browser keeps for
 * itself. */
export function useDeskKeys(keys: DeskKeys) {
  const now = useRef(keys);
  useLayoutEffect(() => {
    now.current = keys;
  });
  useEffect(() => {
    const step = (by: number) => {
      const { projects, project } = now.current;
      // The address is ahead of the last render, so a second press steps from the project the first one opened.
      const open = /^\/p\/([^/]+)/.exec(location.pathname)?.[1] ?? project;
      const next = projects[projects.indexOf(open ?? "") + by];
      if (next) navigate(`/p/${next}`);
    };
    const key = (e: KeyboardEvent) => {
      if (!e.metaKey && !e.ctrlKey) return;
      const k = e.key.toLowerCase();
      // Hide Sidebar is Control Command S on a Mac, Control Alt S where there is no Command key.
      if (k === "s" && e.ctrlKey && (e.metaKey || e.altKey)) now.current.onSidebar();
      else if (k === "k" && !e.shiftKey && !e.altKey) now.current.onSearch();
      else if (k === "i" && e.shiftKey && !e.altKey) navigate("/inbox");
      else if (k === "m" && e.shiftKey && !e.altKey) navigate("/machines");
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
