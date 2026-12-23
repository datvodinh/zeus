import { type ReactNode, useSyncExternalStore } from "react";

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

let current: MenuSpec | null = null;
const listeners = new Set<() => void>();

function show(spec: MenuSpec | null) {
  current = spec;
  for (const f of listeners) f();
}

export function openMenu(spec: MenuSpec | (MenuContent & { from: HTMLElement })) {
  if ("anchor" in spec) return show(spec);
  const anchor = spec.from.getBoundingClientRect();
  show({ ...spec, anchor, x: anchor.left, y: anchor.bottom, touch: false });
}

export function closeMenu() {
  if (current) show(null);
}

export function toggles(from: Element): boolean {
  if (current?.from !== from) return true;
  closeMenu();
  return false;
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
