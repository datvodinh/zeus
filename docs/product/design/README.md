# Design

How the product looks and behaves on every screen: the design system, the mascot, and where the reference material
lives. Always current, like the rest of [product/](../README.md): a change to the look updates these pages in the
same pull request.

There are two surfaces. Pick the one you are working on before reading further:

| Surface | Look | Follow |
| --- | --- | --- |
| The apps: iPhone, iPad, Mac, the web app and the desktop shell | Black and gray, floating glass, and one mascot in color | [design_system/](design_system/README.md) |
| The public landing page (`apps/landing`) | Long pages of real screens and screen recordings of the apps | [apps.md, The landing page](../apps.md#the-landing-page). It has no written design rules of its own yet |

## Pages

| Page | What it covers |
| --- | --- |
| [design_system/](design_system/README.md) | Principles, colors and type, layout, components, interaction and states, and the checklist |
| [mascot.md](mascot.md) | Glass, the cat: what it says with its eyes, where it stands, its hats, colors and items, the files |

## Where the material lives

| What | Where | Note |
| --- | --- | --- |
| Tokens: colors, sizes, corners, motion | `design/tokens.json` | The source. `mise run gen` writes the Swift and the CSS |
| The shared parts and their names | [Components](design_system/04_components_and_assets.md#the-component-set) | One list, Swift beside React |
| Project looks and how Glass is drawn | `design/avatars.json` | Hats, colors, items, and where each sits on the head |
| Icons of files, artifacts, pull requests and links | `design/kinds.json` | One drawing for every app, in a main part and a lighter rest |
| Old project icon keys | `design/icons.json` | What older apps may still send. No app draws them |
| The Apple apps' design code | `apps/apple/Shared/Sources/DesignSystem`, `apps/apple/Shared/Sources/Mochi` | `Theme`, `Kit`, rows, controls, pages; Glass. Its API is in `apps/apple/README.md`, Look |
| The web's design code | `apps/pwa/packages/ui/src`, `apps/pwa/app/src/components` | `styles/theme.css` holds both modes; Glass is `components/glass` |
| A project's prototype | `docs/projects/<name>/prototype/` | HTML built from the tokens, reviewed before app code ([framework](../../projects/framework.md#stage-2-design)) |

These pages are the design system's only text. A number that is not here is in the token file or in the code named
beside the part.
