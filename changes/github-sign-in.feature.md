### Everywhere

- Continue with GitHub is a whole sign-in: no passkey is asked for after it. Passkeys and recovery codes still work.
- A device stays signed in while you use it. A sign-in used to end after 30 days, however often you opened the app.
- Connecting a GitHub or Apple account in Settings asks for your passkey first.

### Web and desktop

- The first page leads with Continue with GitHub where the server has it, and keeps the recovery code beside it.

### Broker

- `mise run configure --github-sign-in` turns GitHub sign-in on: open its link, press Create on GitHub, and your
  GitHub account opens the owner's account.
