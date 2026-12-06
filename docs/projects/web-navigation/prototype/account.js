import { D } from "./data.js";
import { S, bar, esc, group, meter, row } from "./ui.js";

// Usage and settings: what your subscriptions have left, where the work went, and the workspace's settings.
const ACCOUNT_TABS = [
  { id: "usage", label: "Usage" },
  { id: "general", label: "General" },
  { id: "approvals", label: "Approvals" },
  { id: "backup", label: "Backup" },
  { id: "account", label: "Account" },
];

function usageView() {
  const meters = D.usage.meters
    .map(
      (m) => `<div class="stat">
        <span>${esc(m.name)}</span><b>${m.used}% used</b>${meter(m.used)}
        <i>${esc(m.window)} · ${esc(m.reset)}${m.running ? ` · ${m.running} running` : ""}</i>
        <i>Signed in on ${m.on.map(esc).join(", ")}</i>
      </div>`,
    )
    .join("");
  return `
    <section class="grp"><h3>Subscriptions and keys</h3><div class="stats">${meters}</div>
      <p class="hint">Each sign-in lives on its worker and is never stored by the broker. These meters are what the
        workers report.</p></section>
    ${group(
      "Limits",
      row("Daily spend cap on API keys", "$20.00", '<button class="btn small">Change</button>') +
        row("Agents at once on one subscription", "3", '<button class="btn small">Change</button>') +
        row("At a limit", "Continue on the API key, then wait for the reset"),
    )}`;
}

function settingsView(tab) {
  if (tab === "general") {
    return (
      group("Workspace", row("Name", "Huy's workspace") + row("Broker", "broker.example.com")) +
      group(
        "Appearance",
        row(
          "Mode",
          '<div class="seg small"><a data-act="theme" data-id="system">System</a>' +
            `<a data-act="theme" data-id="dark" class="${S.theme === "dark" ? "on" : ""}">Dark</a>` +
            `<a data-act="theme" data-id="light" class="${S.theme === "light" ? "on" : ""}">Light</a></div>`,
        ) + row("Text size", "Default"),
      ) +
      group("Daily brief", row("Time", "08:00") + row("Topics", "Threads, approvals, usage"))
    );
  }
  if (tab === "approvals") {
    return group(
      "Agents ask before",
      row("Deploying to production", "Always") + row("Publishing", "Always") + row("Pushing to a default branch", "Always"),
    );
  }
  if (tab === "backup") {
    return group("Backup", row("Sealed backups", "On") + row("Recovery phrase", "Saved", '<button class="btn small">Show</button>'));
  }
  return (
    group("You", row("Name", D.me.name) + row("Sign-in", "Passkey · GitHub")) +
    '<div class="acts"><button class="btn danger">Sign out</button></div>'
  );
}

export const accountView = (tab = "usage") => {
  const nav = ACCOUNT_TABS.map(
    (t) => `<a href="#/account/${t.id}" class="conv ${t.id === tab ? "on" : ""}"><span class="conv-t"><b>${t.label}</b></span></a>`,
  ).join("");
  const title = ACCOUNT_TABS.find((t) => t.id === tab)?.label ?? "Usage";
  return `${bar("Usage and settings", title)}
    <div class="split has-sel">
      <aside class="clist narrow-row">${nav}</aside>
      <section class="det">${tab === "usage" ? usageView() : settingsView(tab)}</section>
    </div>`;
};

export const inboxView = () => `${bar("Inbox", "What needs you, from every project")}
  <div class="split has-sel"><section class="det">
    <div class="question">
      <span class="from">Landing page refresh · Pricing table copy asks</span>
      <p>Which plan should be marked as the default on the pricing table?</p>
      <button class="opt rec">Team (recommended)</button><button class="opt">Solo</button><button class="opt">No default</button>
    </div>
    <div class="question">
      <span class="from">Workers</span>
      <p>${esc(D.pendingWorker.name)} (${esc(D.pendingWorker.os)}) asks to join as a worker.</p>
      <button class="opt rec">Approve</button><button class="opt">Deny</button>
    </div>
  </section></div>`;
