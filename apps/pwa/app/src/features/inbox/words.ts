import type { ApprovalVm } from "@app/client";
import { harnessName } from "../../lib/names.ts";

export const monoActions = new Set([
  "shell",
  "secret",
  "push",
  "push_branch",
  "file_write",
  "file_read",
  "network",
  "capability",
  "schedule",
  "cu_action",
]);

export function actionText(a: ApprovalVm): string {
  if (a.action === "pair") return `Add ${a.detail || a.machine}`;
  if (a.action === "peer_message") return a.why || (a.detail.split("\n")[0] ?? "");
  return a.detail || a.action;
}

export function consequence(a: ApprovalVm): string {
  if (a.action === "peer_message") return `To ${a.threadTitle}`;
  if (a.action === "schedule") return a.why;
  if (a.action === "capability" && a.nodeName) return `${a.nodeName} · ${a.write ? "Write" : "Read"}`;
  if (a.why) return a.why;
  return (
    {
      push: "Publishes outside the machine",
      file_write: "Writes a file",
      file_read: "Reads outside the project",
      network: "Reaches the network",
      capability: "Uses a capability",
      cu_action: "Acts on the screen",
      pair: "Joins your machines",
      secret: "Hands a connection to this thread until it resolves",
    }[a.action] ?? ""
  );
}

export function amountOf(a: ApprovalVm): string | undefined {
  return /\$[\d,]+(\.\d+)?/.exec(a.detail)?.[0];
}

export function threadWord(a: ApprovalVm) {
  if (a.action === "peer_message") return `from ${a.fromTitle}`;
  return a.action === "schedule" ? "New schedule" : a.threadTitle;
}

export function loginName(h: string) {
  return (
    {
      codex: "ChatGPT",
      opencode: "ChatGPT in OpenCode",
      "claude-code": "Claude",
      "gemini-cli": "Google",
      "grok-build": "Grok",
    }[h] ??
    harnessName[h] ??
    h
  );
}

export function factLines(facts: string[]) {
  return facts.map((f) => {
    const i = f.indexOf(" ");
    return i < 0 ? { k: f, v: "" } : { k: f.slice(0, i), v: f.slice(i + 1) };
  });
}
