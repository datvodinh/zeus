# Changes

What the next version will say. A pull request that changes what a person using an app or running a broker would
notice adds one file here. It waits here after the merge, and the next release moves the lines of every file into
[`CHANGELOG.md`](../CHANGELOG.md) and deletes them ([Releases](../docs/engineering/development.md#releases)).

The file is `<a-few-words>.<kind>.md`. The kind decides the version:

| Kind | For | The version goes |
| --- | --- | --- |
| `fix` | Something that was wrong and is right now | 1.2.3 to 1.2.4 |
| `feature` | Something new, or something that works differently | 1.2.3 to 1.3.0 |
| `breaking` | An upgrade needs a step by hand, or older apps and daemons stop working with the new broker | 1.2.3 to 1.3.0 |

Inside, plain sentences under the parts they change, in this order: Everywhere, iPhone, iPad and Mac, Web and
desktop, Broker, Daemon, Upgrading. A `breaking` file says under Upgrading what to do by hand.

```md
### iPhone, iPad and Mac

- A thread shows each run of an agent's calls as one line.

### Broker

- A new setting, `BROKER_EXAMPLE`, turns it off.
```

A change merged without a file is still released, as a fix, under its commit's title in Other changes.
`mise run changelog` checks the files, and `mise run changelog:next` prints the version and the lines the next
release would write.
