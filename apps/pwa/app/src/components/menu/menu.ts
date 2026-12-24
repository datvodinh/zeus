import type { ReactNode } from "react";
import { store, useStore } from "../../lib/store.ts";

export interface MenuItem {
  label: string;
  onSelect: () => void;
  value?: string;
  keys?: string;
  on?: boolean;
  danger?: boolean;
  disabled?: boolean;
  divider?: boolean;
  testId?: string;
}

export interface MenuContent {
  items: MenuItem[];
  reactions?: { given: (emoji: string) => boolean; pick: (emoji: string) => void };
  peek?: ReactNode;
  testId?: string;
  label?: string;
}

export interface MenuSpec extends MenuContent {
  x: number;
  y: number;
  anchor: DOMRect;
  touch: boolean;
  round?: string;
  lit?: HTMLElement;
  from?: HTMLElement;
}

const current = store<MenuSpec | null>(null);

export function openMenu(spec: MenuSpec | (MenuContent & { from: HTMLElement })) {
  if ("anchor" in spec) return current.set(spec);
  const anchor = spec.from.getBoundingClientRect();
  current.set({ ...spec, anchor, x: anchor.left, y: anchor.bottom, touch: false });
}

export const closeMenu = () => current.set(null);

export function toggles(from: Element): boolean {
  if (current.get()?.from !== from) return true;
  closeMenu();
  return false;
}

export const useMenu = (): MenuSpec | null => useStore(current);
