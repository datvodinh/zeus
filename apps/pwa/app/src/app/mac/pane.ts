// Whether the pane beside the chat was open, kept for this window as the Mac keeps it per window.
const key = "pane";

export const paneOpen = (): boolean => sessionStorage.getItem(key) === "1";

export function setPaneOpen(on: boolean) {
  sessionStorage.setItem(key, on ? "1" : "0");
}

/** The project whose chat was open last: the main column falls back to it under Inbox's palette and Settings. */
export const lastProject = (): string => localStorage.getItem("lastProject") ?? "";

export function setLastProject(id: string) {
  if (id) localStorage.setItem("lastProject", id);
}
