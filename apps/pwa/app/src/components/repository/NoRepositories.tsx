import { Button } from "@app/ui";
import type { ReactNode } from "react";
import { Command, GITHUB_APP_COMMAND } from "../form/Command.tsx";
import { GithubAppAction } from "./GithubAppAction.tsx";

function Told({
  title,
  words,
  testId,
  children,
}: {
  title: string;
  words?: string;
  testId: string;
  children?: ReactNode;
}) {
  return (
    <div className="told-by" data-testid={testId}>
      <b className="t-name">{title}</b>
      {words && <p className="t-sub t2">{words}</p>}
      {children}
    </div>
  );
}

export function NoGithubApp() {
  return (
    <>
      <Told
        title="This broker has no GitHub App"
        words="A project keeps its work in a GitHub repository. Whoever runs the broker adds the App on its server."
        testId="no-github-app"
      />
      <GithubAppAction app={false} />
      <Command text={GITHUB_APP_COMMAND} copy testId="github-app-command" />
    </>
  );
}

export function NoRepositories() {
  return (
    <>
      <Told
        title="No repositories yet"
        words="Install the GitHub App where your projects live, and its repositories show here."
        testId="no-repositories"
      />
      <GithubAppAction app />
    </>
  );
}

export function ReposFailed({ why, onRetry }: { why: string; onRetry: () => void }) {
  return (
    <Told title="Couldn’t load the repositories" words={why} testId="repos-failed">
      <Button onClick={onRetry}>Try Again</Button>
    </Told>
  );
}
