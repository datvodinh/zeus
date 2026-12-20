import { githubApp } from "@app/client";
import { type ReactNode, useState } from "react";
import { useGithubApp } from "./useGithubApp.ts";

/** The owner's one step for the broker's GitHub App: make it on GitHub, or install it where projects live. Anyone
 * else gets `others`, the words saying the owner does it. */
export function GithubAppAction({ app, others }: { app: boolean; others?: ReactNode }) {
  const view = useGithubApp();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  if (view.who === "loading") return null;
  if (view.who === "other") return others ?? null;
  if (app) {
    if (!view.status.installUrl) return null;
    return (
      <a className="mbtn pri" href={view.status.installUrl} data-testid="install-github-app">
        Install on GitHub
      </a>
    );
  }
  const create = () => {
    setBusy(true);
    setError("");
    githubApp.begin().then(
      (url) => window.location.assign(url),
      (e: Error) => {
        setBusy(false);
        setError(e.message);
      },
    );
  };
  return (
    <>
      <button
        type="button"
        className="mbtn pri"
        disabled={busy}
        onClick={create}
        data-testid="create-github-app"
      >
        Create GitHub App
      </button>
      {error && (
        <p className="err t-fn" role="alert" data-testid="github-app-error">
          {error}
        </p>
      )}
    </>
  );
}
