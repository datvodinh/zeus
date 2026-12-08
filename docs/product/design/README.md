# Design

How the product looks and behaves on every screen: the design system, the mascot, and where the reference material
lives. Always current, like the rest of [product/](../README.md): a change to the look updates these pages in the
same pull request.

There are two surfaces. Pick the one you are working on before reading further:

| Surface | Look | Follow |
| --- | --- | --- |
| The apps: iPhone, iPad, Mac, the web app and the desktop shell | Flat gray, monochrome, dark and light | [design_system/](design_system/README.md) |
| The public landing page (`apps/landing`) | Long pages of real screens and screen recordings rendered from the app's boards | [apps.md, The landing page](../apps.md#the-landing-page). It has no written design rules of its own yet |

## Pages

| Page | What it covers |
| --- | --- |
| [design_system/](design_system/README.md) | Principles, colors and type, layout, components, interaction and states, and the checklist |
| [mascot.md](mascot.md) | Mochi: where it appears, its states, the avatars, the files |

## Where the material lives

| What | Where | Note |
| --- | --- | --- |
| Tokens: colors, radii, spacing | `design/tokens.json` | The source. `mise run gen` writes the Swift and CSS |
| Component names, props and states | `design/components.json` | Frozen names shared by React and Swift |
| Project icons and their palette | `design/icons.json` | A neutral key on the wire, an SF Symbol and a Lucide icon |
| Project avatars | `design/avatars.json` | Twelve Mochi busts on three circle tones |
| Reference boards | `design/boards/`, `design/prototype/` | HTML boards every screen is checked against. Reference, not app code |
| Web app first screens | `design/web-p1-guide.md` | The guide the first web screens were built from. Where it and these pages differ, these pages are current |
| The Apple apps' design code | `apps/apple/Shared/Sources/DesignSystem` | `Theme`, cells, controls, chips, presence, Mochi, text size. Its API is in `apps/apple/README.md`, Look |
| The web's design code | `apps/pwa/packages/ui/src/styles`, `apps/pwa/packages/ui/src/components` | `theme.css` holds both modes |
| A project's prototype | `docs/projects/<name>/prototype/` | HTML built from the tokens, reviewed before app code ([framework](../../projects/framework.md#stage-2-design)) |

The design system's own spec (`implementation-spec.md`, v3.1) and the full canvas are kept outside the repo, in the
design thread's project files. The numbers in "design system 63" or "component 51" across these docs and the code
are its component numbers. These pages gather what the repo itself states; where the spec says more, it is not
repeated here.
