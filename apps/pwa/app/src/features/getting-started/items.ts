/** What Getting started counts, each from what the app already knows. */
export interface Facts {
  passkeys: number;
  /** Approved computers. */
  computers: number;
  /** The broker has a GitHub App (`repository.list`). */
  app: boolean;
  /** How many repositories the App reaches: an App installed nowhere reaches none. */
  repositories: number;
  projects: number;
}

export type ItemKey = "claim" | "passkey" | "computer" | "github" | "project";

export interface Item {
  key: ItemKey;
  label: string;
  done: boolean;
  /** Its step cannot finish until the items before it are done. */
  waits: boolean;
}

/** The five items, in onboarding's order. Signing in means the broker was claimed. */
export function itemsOf(f: Facts): Item[] {
  const github = f.app && f.repositories > 0;
  const ready = f.computers > 0 && github;
  return [
    { key: "claim", label: "Claim the broker", done: true, waits: false },
    { key: "passkey", label: "Add a passkey", done: f.passkeys > 0, waits: false },
    { key: "computer", label: "Pair a computer", done: f.computers > 0, waits: false },
    { key: "github", label: "Add the GitHub App", done: github, waits: false },
    { key: "project", label: "Create a project", done: f.projects > 0, waits: !ready },
  ];
}

/** What this browser keeps: the owner closed the list, or saw it with every item done. */
export type Kept = "" | "dismissed" | "done";

/** Whether the list shows: once loaded, until it is dismissed or a visit after the one that saw it complete (that
 * visit still shows it, every item ticked). */
export function shown({ kept, loaded }: { kept: Kept; loaded: boolean }): boolean {
  return loaded && kept === "";
}
