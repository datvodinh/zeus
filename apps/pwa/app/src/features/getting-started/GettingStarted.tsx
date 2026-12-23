import { cx, Icon, IconButton, Sheet } from "@app/ui";
import { useState } from "react";
import { Command, GITHUB_APP_COMMAND } from "../../components/form/Command.tsx";
import { GithubAppAction } from "../../components/repository/GithubAppAction.tsx";
import { navigate } from "../../lib/router.ts";
import type { Item, ItemKey } from "./items.ts";
import { useGettingStarted } from "./useGettingStarted.ts";

export function GettingStarted({ onNewProject }: { onNewProject: () => void }) {
  const { items, visible, dismiss, app } = useGettingStarted();
  const [adding, setAdding] = useState(false);
  if (!visible) return null;
  const act: Record<ItemKey, () => void> = {
    claim: () => {},
    passkey: () => navigate("/settings/accounts"),
    computer: () => navigate("/machines/new"),
    github: () => setAdding(true),
    project: onNewProject,
  };
  return (
    <section className="rowset begins" aria-label="Getting started" data-testid="getting-started">
      <div className="begins-head">
        <h2 className="sec">Getting started</h2>
        <IconButton icon="x" label="Dismiss" size={14} weight={2.4} onClick={dismiss} testId="gs-dismiss" />
      </div>
      <div className="rows">
        {items.map((i) => (
          <Step key={i.key} item={i} onClick={act[i.key]} />
        ))}
      </div>
      {adding && <AppSheet app={app} onClose={() => setAdding(false)} />}
    </section>
  );
}

function Step({ item, onClick }: { item: Item; onClick: () => void }) {
  const data = { "data-testid": `gs-${item.key}`, "data-done": item.done, "data-waits": item.waits };
  if (item.done)
    return (
      <div {...data}>
        <span className="grow one t3">{item.label}</span>
        <Icon name="check" size={16} weight={2.5} className="t3" />
      </div>
    );
  return (
    <button type="button" onClick={onClick} {...data}>
      <span className={cx("grow one", item.waits && "t2")}>{item.label}</span>
      <span className="chev">
        <Icon name="chevR" size={13} weight={2.6} />
      </span>
    </button>
  );
}

function AppSheet({ app, onClose }: { app: boolean; onClose: () => void }) {
  return (
    <Sheet title="GitHub App" onClose={onClose} width={460} testId="github-app-sheet">
      <p className="lead t-sub t2">
        {app
          ? "The App is made. Install it where your projects live."
          : "Projects keep their work in GitHub repositories, through an App you own."}
      </p>
      <GithubAppAction app={app} others={<p className="lead t-sub t2">The broker’s owner adds the App.</p>} />
      <p className="lead t-sub t2">Or whoever runs the broker adds it on its server:</p>
      <Command text={GITHUB_APP_COMMAND} copy testId="github-app-command" />
    </Sheet>
  );
}
