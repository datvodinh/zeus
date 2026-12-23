import type { ApprovalVm, LoginVm } from "@app/client";
import { nice } from "../../lib/format.ts";
import { harnessName } from "../../lib/names.ts";

export interface StepWords {
  q: string;
  says?: string;
  told?: string;
  cmd?: string;
  code?: string;
  yes: string;
  no: string;
  done: [string, string];
}

const effects: Record<string, string> = {
  push: "Publish outside the machine?",
  push_branch: "Push this branch?",
  file_write: "Write this file?",
  file_read: "Read outside the project?",
  network: "Reach this address?",
  capability: "Use this on the machine?",
  cu_action: "Do this on the screen?",
  secret: "Hand this connection to the thread?",
};

const allow = { yes: "Allow", no: "Don’t Allow", done: ["Allowed", "Not allowed"] as [string, string] };

export function stepWords(a: ApprovalVm): StepWords {
  switch (a.action) {
    case "pair": {
      const name = a.detail.replace(/ \([^)]*\)$/, "") || "this machine";
      const done: [string, string] = [`${name} joined`, "Not added"];
      return a.fingerprint
        ? { q: `Does ${name} show this code?`, code: a.fingerprint, yes: "Yes, Add It", no: "No", done }
        : { q: `Add ${name}?`, yes: "Add It", no: "No", done };
    }
    case "peer_message":
      return { q: `Let ${a.fromTitle} write to ${a.threadTitle}?`, told: a.detail, ...allow };
    case "schedule": {
      const m = /^Schedule "([^"]+)", (.*)$/s.exec(a.detail);
      return {
        q: m ? `Let ${m[1]} run on its own?` : "Let this schedule run?",
        cmd: m?.[2] ?? a.detail,
        ...allow,
      };
    }
    case "repository_change":
      return {
        q: "Keep this change to the project?",
        says: "It was made outside the app. Nothing reads it until you decide.",
        cmd: a.detail,
        yes: "Keep It",
        no: "Put It Back",
        done: ["Kept", "Put back"],
      };
    default: {
      const q = nice(a.why) || effects[a.action] || "Allow this step?";
      return { q, cmd: a.detail && a.detail !== a.why ? a.detail : undefined, ...allow };
    }
  }
}

export function loginName(h: string): string {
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

export const loginWords = (l: LoginVm): string =>
  `Sign in to ${loginName(l.harness)}${l.machine === "coordinator" ? " for the coordinator" : ` on ${l.machineName}`}`;

export function factLines(facts: string[]): { k: string; v: string }[] {
  return facts.map((f) => {
    const i = f.indexOf(" ");
    return i < 0 ? { k: f, v: "" } : { k: f.slice(0, i), v: f.slice(i + 1) };
  });
}
