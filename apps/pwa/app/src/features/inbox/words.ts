import type { ApprovalVm, LoginVm } from "@app/client";
import { nice } from "../../lib/format.ts";
import { loginName } from "../../lib/names.ts";

interface StepWords {
  q: string;
  says?: string;
  told?: string;
  cmd?: string;
  code?: string;
  /** The one that wants to join, where it gave its name. */
  machine?: string;
  yes: string;
  no: string;
  done: [string, string];
}

const effects: Record<string, string> = {
  push: "Send this outside the machine?",
  file_write: "Write this file?",
  file_read: "Read outside the project?",
  network: "Connect to this website?",
  capability: "Run this command on the machine?",
  cu_action: "Do this on the screen?",
  secret: "Let this thread use this key?",
};

const allow = { yes: "Allow", no: "Don’t Allow", done: ["Allowed", "Not allowed"] as [string, string] };

export function stepWords(a: ApprovalVm): StepWords {
  switch (a.action) {
    case "pair": {
      const machine = a.detail.replace(/ \([^)]*\)$/, "");
      const name = machine || "this machine";
      const done: [string, string] = [`${name} joined`, "Not added"];
      return a.fingerprint
        ? {
            q: `Does ${name} show this code?`,
            code: a.fingerprint,
            machine,
            yes: "Yes, Add It",
            no: "No",
            done,
          }
        : { q: `Add ${name}?`, machine, yes: "Add It", no: "No", done };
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
        no: "Undo It",
        done: ["Kept", "Undone"],
      };
    default: {
      const q = nice(a.why) || effects[a.action] || "Allow this step?";
      return { q, cmd: a.detail && a.detail !== a.why ? a.detail : undefined, ...allow };
    }
  }
}

/** The first line of a command that says something. */
export const oneLine = (cmd: string): string =>
  cmd
    .split("\n")
    .find((l) => l.trim())
    ?.trim() ?? "";

export const loginWords = (l: LoginVm): string =>
  `Sign in to ${loginName(l.harness)}${l.machine === "coordinator" ? " for your projects" : ` on ${l.machineName}`}`;

export function factLines(facts: string[]): { k: string; v: string }[] {
  return facts.map((f) => {
    const i = f.indexOf(" ");
    return i < 0 ? { k: f, v: "" } : { k: f.slice(0, i), v: f.slice(i + 1) };
  });
}
