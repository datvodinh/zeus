# Security

## Report a vulnerability

Report it privately through GitHub: the repository's **Security** tab, then **Report a vulnerability**. Please do not
open a public issue or pull request for it. Say what you found, how to reproduce it, and which commit you tested.
You will get an answer within seven days.

## What is in scope

The broker, the coordinator, the daemon, the apps and the install scripts the broker serves. The broker is the only
place secrets are stored and approvals are decided, so anything that reads the vault, forges an app session, pairs a
machine without the owner, or lets one run act for another is the most serious kind of report.

## What to know before you run it

This is built for one owner running their own broker for their own machines. Agents work on their own by default:
they run commands and reach the network on the machines you pair without asking first. Read
[docs/product/infrastructure/security.md](../docs/product/infrastructure/security.md) for the trust boundaries and what is protected today, and
[docs/engineering/gaps.md](../docs/engineering/gaps.md) for what is designed but not built. Do not put a broker on the open internet for
people you do not trust.

The values in `e2e/compose.yaml` are test placeholders bound to localhost. Never use them for a real
deployment ([docs/product/infrastructure/run-a-broker.md](../docs/product/infrastructure/run-a-broker.md)).
