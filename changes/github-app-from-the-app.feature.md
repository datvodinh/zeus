### Web and desktop

- The broker's owner creates the GitHub App and installs it from Getting started or New Project, with no terminal. Create GitHub App asks for a passkey, takes you to GitHub and back, and then Install on GitHub; "Add the GitHub App" is ticked only once the App can reach a repository, and an empty repository list in New Project links to the install page.

### Broker

- A broker's owner can make its GitHub App from the app (`GET /v1/github/app`, `POST /v1/github/app/begin`). The broker keeps the App's id and key in OpenBao (`BROKER_GITHUB_APP_KEY_B64`) and starts over with them; `mise run configure --github-app` still works. The App's manifest now has a setup address, so GitHub brings the browser back to the app after the install.

### Upgrading

- The stack's OpenBao policy for the broker now allows `patch` on `secret/broker`: `mise run up` writes it. A broker whose root token was removed keeps the old policy and the app answers that it cannot make the App; use `mise run configure --github-app` there.
