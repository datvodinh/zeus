# Mochi

Mochi is the cat mascot. It appears only at moments with feeling, never as decoration on a working screen. The
artwork is not part of the code's license (`NOTICE`).

## Where it appears

| Place | State | Size |
| --- | --- | --- |
| Welcome | hello, after a 1 s entrance | 280 pt |
| Projects first run, the Mac's first run board | hello | 200 pt |
| Inbox all clear | idle | 200 pt |
| Cold start with nothing cached ("Connecting to your machines") | working | 200 pt |
| Offline | offline | 200 pt |
| Load error | error | 200 pt |
| The needs-you Live Activity | ask | 44 pt; the head at 24 pt in the compact and minimal Dynamic Island |
| The Mac menu bar | A template glyph | |
| The app icon | The head over flat `#232326` | |

The landing page shows the new Mochi, a cat of clear glass with pixel eyes, drawn live
([The landing page](../apps.md#the-landing-page)). Its screens and films show the apps' new design, so they show the new Mochi too.

## Motion

Each state is a seamless 3 s loop. It plays muted once its first frame is ready and pauses off screen and in the
background. States cross-fade in 0.25 s, and the contact shadow is in the art. Reduce Motion or Low Power Mode shows
the still poster.

## Avatars

A project's avatar is a Mochi bust on a gray circle: twelve looks (classic, headphones, glasses, shades, beanie,
hard hat, party hat, chef, cap, flower, goggles, scarf) on three circle tones, 36 in all (`design/avatars.json`).
The wire carries `<look>-<tone>`. The broker assigns one when a project is created and picks the first unused.
Project Settings has the Mascot picker. An avatar is static; while the project works it carries the three dots.

## Files

| What | Where |
| --- | --- |
| The loops and posters | `apps/apple/App/Resources/Mochi/mochi-<state>.mov` (HEVC with alpha, 720 px, about 1 MB) and `mochi-<state>.png` |
| The busts | `apps/apple/App/Resources/Assets.xcassets/Avatars/mochi-<look>.imageset` |
| The view | `apps/apple/Shared/Sources/DesignSystem/Mochi.swift` |
| The README's picture | `docs/readme/mochi-hello.webp` |

How the loops are made from the design kit's frames is in `apps/apple/README.md` (Mochi).
