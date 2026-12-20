// The broker's GitHub App over /v1/github/app: what it is, and the link that makes it (the owner, after a passkey).
import { RequestError } from "./client.ts";
import { stepped } from "./stepped.ts";

/** Whether the broker has its App, where it is installed on repositories, and how many places it is. */
export interface GithubAppStatus {
  configured: boolean;
  /** GitHub's page that installs the App; "" while there is no App. */
  installUrl: string;
  installations: number;
}

async function fail(res: Response): Promise<never> {
  const words = (await res.text()).trim() || res.statusText;
  if (res.status === 428) throw new RequestError("forbidden", words, "passkey");
  throw new Error(words);
}

async function status(): Promise<GithubAppStatus> {
  const res = await fetch("/v1/github/app", { credentials: "same-origin" });
  if (!res.ok) return fail(res);
  const b = (await res.json()) as { configured: boolean; install_url: string; installations: number };
  return { configured: b.configured, installUrl: b.install_url, installations: b.installations };
}

async function post(choice: { org?: string; name?: string }): Promise<string> {
  const res = await fetch("/v1/github/app/begin", {
    method: "POST",
    credentials: "same-origin",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(choice),
  });
  if (!res.ok) return fail(res);
  return ((await res.json()) as { url: string }).url;
}

export const githubApp = {
  status,
  /** The one-use link that sends the browser to GitHub to make the App, confirming with the passkey first. */
  begin: (choice: { org?: string; name?: string } = {}) => stepped(() => post(choice)),
};
