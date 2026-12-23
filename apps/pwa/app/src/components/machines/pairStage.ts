import type { SetupCodeVm } from "@app/client";

export type PairStage = "waiting" | "nocontact" | "joining" | "approve" | "approved" | "online" | "failed";

export const NO_CONTACT_MS = 60000;

export function pairStage(p: SetupCodeVm | undefined, quietFor: number): PairStage {
  switch (p?.state) {
    case "joining":
      return "joining";
    case "awaiting_approval":
      return "approve";
    case "approved":
      return "approved";
    case "online":
      return "online";
    case "failed":
      return p.failure === "code_expired" ? "waiting" : "failed";
    default:
      return quietFor >= NO_CONTACT_MS ? "nocontact" : "waiting";
  }
}

export interface Failure {
  title: string;
  text: string;
}

export function failureCopy(failure: string, machine: string): Failure {
  const name = machine || "Your machine";
  const again = `Run the new command on ${machine || "it"}.`;
  switch (failure) {
    case "code_used":
      return {
        title: "This code was already used",
        text: "Another machine used it first. If that wasn’t you, nothing joined: you were never asked.",
      };
    case "approval_timeout":
      return {
        title: `${name} stopped waiting`,
        text: `No answer came within 15 minutes. ${again}`,
      };
    case "stopped":
      return {
        title: `${name} stopped waiting`,
        text: `Its command stopped before you answered. ${again}`,
      };
    case "denied":
      return {
        title: `${name} was not added`,
        text: "To add it after all, run a new command on it.",
      };
    default:
      return {
        title: "It couldn’t prove its key",
        text: "What it signed doesn’t match the key it joined with, so nothing joined. Run the new command on the machine you meant to add.",
      };
  }
}
