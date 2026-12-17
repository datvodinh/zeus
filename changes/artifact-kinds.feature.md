### Everywhere

- Threads publish five more kinds of artifact, each drawn by the app itself: a deck of slides, a table, a chart, a diagram and media (pictures, video and sound). A doc reads by its sections.
- Comment on a slide, a row, a box, a section, an item or the whole artifact. Just Comment keeps a note for people; Send to the Agent also wakes the thread that made it, which publishes the change and answers on the comment, naming the version that addressed it.
- Every artifact lists its versions, and an older one opens with the way back to the newest.
- A thread's version of another thread's artifact is a proposal the coordinator reviews: accepted, it is the next version; rejected, the thread hears why. The coordinator takes an artifact off every app when you ask, and the repository's history keeps it.
- A page can load a few common libraries (Chart.js, D3, three.js, Mermaid, marked, Papa Parse and Tailwind) from its own host, each file checked against the copy pinned in the broker.

### iPhone, iPad and Mac

- On the iPhone the viewer's bottom bar holds Comment and the version; on the iPad and the Mac the title opens the versions. Pins on each part count its comments and turn to a check once the agent answered them.

### Web and desktop

- The same kinds, comments, pins and versions. In a narrow window the comment box opens as a sheet over the page.

### Broker

- A new setting, `BROKER_LIB_SOURCE` (`-lib-source`), names where the pinned libraries are fetched from, once each, into `lib/` in the data folder. By default it is the npm registry's CDN.

### Daemon

- Agents read the comments on their artifacts with `artifact_comments` and answer one with `artifact_reply`. The coordinator decides proposals with `artifact_review` and retracts with `artifact_retract`.
