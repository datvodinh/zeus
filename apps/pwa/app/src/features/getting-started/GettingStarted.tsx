import { Icon } from "@app/ui";
import { useState } from "react";
import { CommandBox, GITHUB_APP_COMMAND } from "../../components/form/CommandBox.tsx";
import { GithubAppAction } from "../../components/repository/GithubAppAction.tsx";
import { navigate } from "../../lib/router.ts";
import type { Item, ItemKey } from "./items.ts";
import { useGettingStarted } from "./useGettingStarted.ts";

/** Getting started (guided-onboarding D4): the first run's five items, each undone one with its one action, until
 * every item is done or the owner dismisses it. On the desk it is a card in the main column, on the welcome page and
 * over Inbox while its list stands alone; on a phone it heads Projects. */
export function GettingStarted({ onNewProject }: { onNewProject: () => void }) {
  const { items, visible, dismiss, app } = useGettingStarted();
  const [command, setCommand] = useState(false);
  if (!visible) return null;
  const done = items.filter((i) => i.done).length;
  const act: Record<ItemKey, () => void> = {
    claim: () => {},
    passkey: () => navigate("/settings/accounts"),
    computer: () => navigate("/machines/new"),
    github: () => setCommand(!command),
    project: onNewProject,
  };
  return (
    <section className="gstart" aria-label="Getting Started" data-testid="getting-started">
      <div className="gshead">
        <span>
          Getting Started · {done} of {items.length}
        </span>
        <span className="sp" />
        <button
          type="button"
          className="plainbtn"
          aria-label="Dismiss"
          onClick={dismiss}
          data-testid="gs-dismiss"
        >
          <Icon name="x" size="xs" />
        </button>
      </div>
      <div className="mgrp">
        {items.map((i) => (
          <Row key={i.key} item={i} onClick={act[i.key]} />
        ))}
      </div>
      {command && !items.find((i) => i.key === "github")?.done && (
        <>
          <p className="gsnote">
            {app
              ? "The App is made; install it on the repositories projects may use."
              : "Projects keep their work in GitHub repositories, through an App you own."}
          </p>
          <GithubAppAction app={app} others={<p className="gsnote">The broker’s owner adds the App.</p>} />
          <p className="gsnote">Or whoever runs the broker adds it on its server:</p>
          <CommandBox command={GITHUB_APP_COMMAND} testId="github-app-command" />
        </>
      )}
    </section>
  );
}

function Row({ item, onClick }: { item: Item; onClick: () => void }) {
  const mark = (
    <span className={item.done ? "gsmark" : "gsmark todo"}>
      {item.done && <Icon name="check" size="xs" />}
    </span>
  );
  const data = { "data-testid": `gs-${item.key}`, "data-done": item.done, "data-waits": item.waits };
  if (item.done)
    return (
      <div className="mcell" {...data}>
        {mark}
        <span>{item.label}</span>
      </div>
    );
  return (
    <button type="button" className="mcell" onClick={onClick} {...data}>
      {mark}
      <span>{item.label}</span>
      <span className="sp" />
      <Icon name="chevR" size="xs" className="l3" />
    </button>
  );
}
