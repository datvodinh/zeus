# Guided onboarding: research

## Rybbit's first run

Rybbit is an open-source web analytics product with a first run that is quick to reach first value. Read from
its repository at `master` (github.com/rybbit-io/rybbit) on 2026-12-10; the hosted app was not opened, so a line
about a live screen is a guess where it says so.

| Source | Path in the repository |
| --- | --- |
| setup | `setup.sh` |
| compose | `docker-compose.yml`, `Caddyfile`, `.env.example` |
| docs | `docs/content/docs/(docs)/self-hosting.mdx`, `self-hosting-guides/self-hosting-manual.mdx`, `self-hosting-advanced.mdx`, `managing-your-installation.mdx` |
| sign-up | `client/src/app/signup/page.tsx`, `components/SetupStep.tsx`, `AccountStep.tsx`; `server/src/lib/auth.ts` |
| waiting card | `client/src/app/[site]/components/Header/NoData.tsx`, `firstPageview.ts`, `FirstPageviewCard.tsx` |
| install check | `server/src/api/sites/checkInstall.ts` |
| unclaimed sites | `server/src/api/sites/createUnclaimedSite.ts`, `Header/ClaimSiteBanner.tsx` |

### Self-hosting

- Needs a server with 2 GB and a domain pointing at it; Docker is installed by the person. Four commands: clone,
  `cd`, `chmod +x *.sh`, `./setup.sh <domain>`.
- `setup.sh` never prompts: the domain is an argument, the rest are flags (`--no-webserver`, ports). It generates the
  auth secret, writes `.env`, starts the stack and prints how to watch the logs. It overwrites `.env` without asking.
- Caddy is an optional compose profile that gets the certificate by itself; without it there is a guide per reverse
  proxy. Databases listen on loopback only.
- Compose health checks order the services (`service_healthy`); there is no doctor. Troubleshooting is
  `docker compose ps` and a Discord link.
- First visit: `/signup` makes the first account the admin, then a two-step stepper (Account, Add site) whose
  steps turn into ticks. The site step asks for the domain only and names everything else from it.
- Day two: `update.sh`, `restart.sh`, `IMAGE_TAG` to pin, `docker-compose.override.yml` for local changes.

### Waiting for the first data

- The site's page opens on a card "Waiting for the first pageview from {name}": a pulsing dot, "This page updates
  on its own once data arrives", the snippet already filled in, tabs for HTML and for a coding agent (a prompt to
  paste into Claude Code or Cursor), a collapsed "If the snippet doesn't work, try…", links to install docs and
  troubleshooting, and guides per framework.
- It polls for data every 30 s and re-checks at once when its 10 s live count sees someone. A small state machine
  (unknown, waiting, filling, ready, dismissed) drives the card.
- When data arrives the same card becomes "Now tracking {name}" with three ticks (snippet installed; first pageview
  from {country} · {browser}; dashboard filling in) and one button, which takes focus; a screen-reader status line
  announces it.
- An email "still nothing from your site" links to a signed, expiring, rate-limited check that fetches the homepage
  and answers installed, snippet missing, or could not reach.

### Copy

Sentence case, second person, each state carries its own docs link, error copy says what to do next ("Too many
checks in a row - wait a minute and try again."). Small celebration at the happy state.

### Security choices

- The first account made becomes the admin, and sign-up stays open until the operator sets `DISABLE_SIGNUP`.
- No email verification; default database passwords unless the operator changes them; Cloudflare's ranges trusted as
  proxies by default.
- On the cloud, an "unclaimed" site is held by a private link alone until someone signs up.

## What we take, and what we do not

| Rybbit does | We take it as | Journey |
| --- | --- | --- |
| One setup command, flags instead of prompts, prints the next step | `configure` keeps its few prompts for a person at a terminal, takes every answer as a flag, and ends on the setup link and what is left | Broker |
| A stepper whose steps become ticks | A first-run checklist with the same items in the app, in the terminal and in doctor | Both |
| The first screen asks for one thing, the rest is named from it | New Project asks for a name; the rest defaults from what is there | Broker |
| A waiting card that updates by itself, then turns in place into three ticks and one button | The Add a Machine sheet and Pair step show each stage of the pairing as it happens, then the facts of the new computer and one approve button | Worker |
| Poll slowly, re-check at once on a cheap live signal | Pairing state is pushed over the app socket as it changes, not polled | Worker |
| The command filled in, tabs per platform, a prompt for a coding agent | The install command per OS, and a "with a coding agent" tab | Worker |
| "If that didn't work…", docs and troubleshooting inside the card | Every pairing failure shown in the card with its fix | Worker |
| A check that tells unreachable, wrong and missing apart | `daemon pair` and the broker report the failing stage to the app; doctor checks what the first pairing needs | Both |

Not taken, because each trades a check for ease:

- **First account to reach sign-up becomes the admin, sign-up open.** Our workspace is claimed only with the one-use
  setup token, and there is no open sign-up ([identity.md](../../product/infrastructure/identity.md)).
- **Default secrets, no email check, proxies trusted by default.** `configure` generates every secret and never
  overwrites one; email codes stay; the daemon port takes no terminating proxy.
- **A link as the only credential.** A setup code stays one use, 10 minutes, pinned to the CA, and every computer
  still needs the owner's approval.
