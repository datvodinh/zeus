import { githubApp } from "@app/client";
import { Button } from "@app/ui";
import { type ReactNode, useState } from "react";
import { useGithubApp } from "./useGithubApp.ts";

export function GithubAppAction({ app, others }: { app: boolean; others?: ReactNode }) {
  const view = useGithubApp();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  if (view.who === "loading") return null;
  if (view.who === "other") return others ?? null;
  if (app) {
    if (!view.status.installUrl) return null;
    return (
      <a className="btn press main wide" href={view.status.installUrl} data-testid="install-github-app">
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
      <Button main wide disabled={busy} onClick={create} testId="create-github-app">
        Create the GitHub App
      </Button>
      {error && (
        <p className="note red" role="alert" data-testid="github-app-error">
          {error}
        </p>
      )}
    </>
  );
}
