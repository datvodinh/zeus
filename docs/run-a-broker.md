# Run a broker

One broker serves the apps and the machines. A trial needs Postgres, the `broker`, `coordinator` and `daemon`
binaries, and the built web app.

```sh
mise run //deploy:up                       # Postgres, object storage, LiveKit
go build -o bin/ ./services/cmd/...        # broker, coordinator, daemon
pnpm --filter @app/client wasm && pnpm --filter client build   # web app in apps/client/dist
```

## Broker

| Flag | Env | Meaning |
| --- | --- | --- |
| `-data` | `BROKER_DATA_DIR` | Keys, tokens and the blob store |
| `-db` | `DATABASE_URL` | Postgres URL; migrations run on start |
| `-http` | `BROKER_HTTP_ADDR` | App, auth and coordinator listener |
| `-daemon` | `BROKER_DAEMON_ADDR` | Pairing and daemon TLS listener |
| `-public-url` | `BROKER_PUBLIC_URL` | The app's origin (also the passkey relying party) |
| `-daemon-url` | `BROKER_DAEMON_URL` | How machines reach the daemon listener |
| `-web` | `BROKER_WEB_DIR` | Built web app served at `/` |
| `-downloads` | `BROKER_DOWNLOAD_DIR` | Daemon binaries for the install scripts |

Optional features read the environment only:

- Email codes: `BROKER_SMTP_URL`.
- GitHub sign-in and the GitHub App: `BROKER_GITHUB_CLIENT_ID`, `BROKER_GITHUB_CLIENT_SECRET`, `BROKER_GITHUB_APP_ID`,
  `BROKER_GITHUB_APP_KEY_FILE`.
- Live screens: `BROKER_LIVEKIT_URL`, `BROKER_LIVEKIT_API_KEY`, `BROKER_LIVEKIT_API_SECRET`.
- Sign in with Apple: `BROKER_APPLE_CLIENT_ID`, `BROKER_APPLE_TEAM_ID`, `BROKER_APPLE_KEY_ID`, `BROKER_APPLE_KEY_FILE`.
- Native apps: `BROKER_APPLE_APP_IDS` (team-prefixed bundle ids, comma separated) for passkeys and the app handoff,
  and `BROKER_APNS_KEY_FILE`, `BROKER_APNS_KEY_ID`, `BROKER_APNS_TEAM_ID` for push.

Keep these in an env file outside the repo and point the `*_FILE` variables at keys stored outside it too.

## Coordinator

```sh
coordinator -broker http://127.0.0.1:8080 -token-file <data>/coordinator-token
```

The broker writes the token file on first start.

## First owner

With no owner yet, the broker logs a setup link (`<public-url>/#setup=…`). Opening it claims the workspace. Anyone who
can read the log or the data folder can claim it, so keep both private and never share the link.

## Reaching it from phones

Passkeys and the native apps need HTTPS on the public URL. On a Tailscale network,
`tailscale serve --bg --https=<port> http://127.0.0.1:<http port>` gives the broker a certificate; associated domains
for the native apps also need the host reachable by Apple on port 443, and the apps fall back to the broker's passkey
page when the system says the domain is not associated.
