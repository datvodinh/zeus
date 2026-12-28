import type { IconName } from "@app/ui";

export type Tab = "accounts" | "appearance" | "approvals" | "backup";

export const tabs: { key: Tab; label: string; icon: IconName }[] = [
  { key: "accounts", label: "You", icon: "person" },
  { key: "appearance", label: "General", icon: "half" },
  { key: "approvals", label: "Approvals", icon: "hand" },
  { key: "backup", label: "Backup", icon: "cloud" },
];

const moved: Record<string, Tab> = {
  general: "appearance",
  usage: "appearance",
  notifications: "appearance",
  network: "approvals",
  advanced: "appearance",
};
const last = "settingsTab";

export const pageOf = (name?: string | null): Tab | undefined =>
  moved[name ?? ""] ?? tabs.find((t) => t.key === name)?.key;

export const deskTab = (name?: string): Tab =>
  pageOf(name) ?? pageOf(localStorage.getItem(last)) ?? "accounts";

export const keepTab = (tab: Tab) => localStorage.setItem(last, tab);

export const titleOf = (tab: Tab): string =>
  tab === "accounts" ? "Accounts" : (tabs.find((t) => t.key === tab)?.label ?? "");
