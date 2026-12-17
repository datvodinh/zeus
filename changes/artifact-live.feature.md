### Everywhere

- A page an agent made can keep data the people using it change, such as a checklist, votes or a board's cards. A change made in one app shows at once on every app that has the page open, and the thread that made the page can read and change the same data. The page never holds a token: the app answers it, for that page's data alone.
- Edit an artifact's file in the viewer, for every kind but media, and Save makes its next version in your name. When a newer version came in while you edited, the app says so and keeps your text.
- A schedule's runs share their artifacts: a later run publishes the next version of what an earlier run made, so a daily report stays one artifact with a version a day.
- Artifacts stay in their project: nothing links to one from outside.

### Web and desktop

- A sheet opened from the pane, such as the editor, now takes its clicks over the pane's edge.

### Daemon

- A run's scripts publish and read artifacts with `"$DAEMON_BIN" artifact publish|list|get|rows`, the same calls its agent makes. Agents read and change a page's data with `artifact_rows`.
