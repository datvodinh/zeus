### Everywhere

- Threads publish artifacts: a doc in Markdown, or a page in HTML with its own scripts, styles and pictures, for you to read or click through. Each publish is a version that never changes, and the coordinator shows one a thread published on a card under its message. Only a thread makes an artifact, never the coordinator.
- Nothing in an artifact can reach the network or your session. The thread's computer, the broker and the project's computer each refuse a version that holds a connection's value or a secret, naming the file and line, and a page runs only in a sandbox on the content host, with no network and nothing of the app's.

### iPhone, iPad and Mac

- A project's Overview leads with "Artifacts · N": a row of live previews, newest first, with a dot on a version you have not opened. See all opens every artifact as a grid, and a thread's row carries a chip for each one it made.
- The viewer draws a doc with the app's own Markdown and runs a page offline in a web view that keeps nothing. On the iPad and the Mac it opens beside the chat and can fill the window; Escape gives it back to the pane.

### Web and desktop

- The same Overview row, See all, cards and viewer. A page runs in a sandboxed frame at an address signed for that one version.

### Broker

- A new setting, `BROKER_CONTENT_URL` (`-content-url`, or `CONTENT_HOST` in the stack's `.env`), gives artifacts' pages a host name of their own. Without it they run under `/c/` on the app's address, still sandboxed. The broker refuses to start when it is the app's own name.

### Daemon

- Every agent can draft under `artifacts/<name>/` and publish with `artifact_publish`, and read with `artifact_get` and `artifact_list`. Git leaves those drafts out of a worktree's commits. Claude Code's own artifact tools are off in every run, so nothing is published to claude.ai on the account a computer signed in with.
