# New look

> Status, 2026-12-25: Finished. The owner approved the design on 2026-12-23 ("Nice. Fully implement the new UI
> design for me.") and asked for all of it in one release ("Just merge and deploy everything."). Built in PR 320,
> released as 1.30.0 together with the [durable core](../../durable-core/README.md) and on the trial broker on
> 2026-12-25. Left open: the Mac app on the owner's own Mac, the upload to TestFlight, which waits for the owner's
> word, and the Mac's own UI tests (`gaps.md`, Tests on the Mac).
> Scope: `design/`, `apps/pwa`, `apps/apple`, `e2e/apple`, `apps/pwa/e2e`, the words of the broker and the daemon that a
> person reads; contract change yes (v1.97: a project's look, an agent's limits); one migration
> (`shared/db/control/00006_usage_windows.sql`).
> Plan and state: [plan.md](plan.md).

One design for every app, made new from the ground: black, gray and white, floating glass, and one mascot, Glass, a
clear cat whose pixel eyes say what an agent does. The owner asked to "fully audit everything" for "a
world-class and the smoothest user experience".

## Where it is written

This folder holds only the work. What was decided is in the pages it governs:

| What | Page |
| --- | --- |
| How it looks, moves and speaks | [The design system](../../../product/design/design_system/README.md), [the mascot](../../../product/design/mascot.md) |
| What each page of an app shows and does, and where its code is | [apps.md](../../../product/apps.md) |
| What an event does on a screen | [The interaction contract](../../../product/interaction-contract.md), sections 6, 15 to 22 |
| The Swift side: folders, layout, pictures, tests | `apps/apple/README.md` |

## What the owner decided on the way

- Glass is the mascot, of clear glass "like liquid glass, not like glass with water", with no mouth: "All emotion
  should express by the eye", pixel eyes in one color.
- A project's color stands on the edge of the glass only, and there are six of them.
- The desk's sidebar has names only. The Projects tab keeps its two chat bubbles.
- What needs an answer is listed in the Inbox and nowhere else.
- JetBrains Mono for code, the system's font for words, and sizes a step smaller than the first draft's.
- The web, Windows and Linux follow the Mac's design.

## A page that comes later

A row, a page or a sheet added after this is built from the shared parts
([components](../../../product/design/design_system/04_components_and_assets.md)), in every app at once:
[worker-settings](../../worker-settings/README.md) P5 (the Remote Desktop row) goes into the machine's Details beside
Editor and Agent desktops, and [remote-desktop](../../remote-desktop/README.md) P2.9 (its viewer) into the page a
machine's screen already has ([Live screens](../../../product/apps.md#live-screens)). What was built for a machine's
settings before this is drawn in the new design; its behavior did not change.
