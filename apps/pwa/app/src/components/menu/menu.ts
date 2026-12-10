import type { IconName } from "@app/ui";
import { type ReactNode, useSyncExternalStore } from "react";

export interface MenuItem {
  label: string;
  icon?: IconName;
  onSelect: () => void;
  danger?: boolean;
  /** A line above this item. */
  divider?: boolean;
  testId?: string;
}

/** What a hold or a right-click opens: the five reactions on top for a message, an optional peek, then the items. */
export interface MenuContent {
  items: MenuItem[];
  reactions?: { given: (emoji: string) => boolean; pick: (emoji: string) => void };
  peek?: ReactNode;
  testId?: string;
}

export interface MenuSpec extends MenuContent {
  /** Where the pointer was: a right-click opens the menu there. */
  x: number;
  y: number;
  /** What was held: on touch it stays clear of the dim and the menu opens beside it. */
  anchor: DOMRect;
  touch: boolean;
}

let current: MenuSpec | null = null;
const listeners = new Set<() => void>();

export function openMenu(spec: MenuSpec) {
  current = spec;
  for (const f of listeners) f();
}

export function closeMenu() {
  if (!current) return;
  current = null;
  for (const f of listeners) f();
}

export function useMenu(): MenuSpec | null {
  return useSyncExternalStore(
    (f) => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => current,
  );
}
