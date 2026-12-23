import type { IconName } from "@app/ui";

export type Tab =
  | "accounts"
  | "appearance"
  | "notifications"
  | "approvals"
  | "network"
  | "backup"
  | "advanced";

export const tabs: { key: Tab; label: string; icon: IconName }[] = [
  { key: "accounts", label: "You", icon: "person" },
  { key: "appearance", label: "Appearance", icon: "half" },
  { key: "notifications", label: "Notifications", icon: "bell" },
  { key: "approvals", label: "Approvals", icon: "hand" },
  { key: "network", label: "Network", icon: "globe" },
  { key: "backup", label: "Backup", icon: "cloud" },
  { key: "advanced", label: "Advanced", icon: "gear" },
];

const moved: Record<string, Tab> = { general: "advanced", usage: "advanced" };
const last = "settingsTab";

export const pageOf = (name?: string | null): Tab | undefined =>
  moved[name ?? ""] ?? tabs.find((t) => t.key === name)?.key;

export const deskTab = (name?: string): Tab =>
  pageOf(name) ?? pageOf(localStorage.getItem(last)) ?? "accounts";

export const keepTab = (tab: Tab) => localStorage.setItem(last, tab);

export const titleOf = (tab: Tab): string =>
  tab === "accounts" ? "Accounts" : (tabs.find((t) => t.key === tab)?.label ?? "");
