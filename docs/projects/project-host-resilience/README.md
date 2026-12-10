# Project host resilience

> Status, 2026-12-10: Designing. Findings written from an audit of the code at `4c9148ea`; design and questions next;
> nothing built.
> Scope: broker (gateway, homes, standby, backup), daemon (host, records), project side; wire change likely (`moving`);
> migration likely (dropping the broker's project tables).

| Doc | What it holds |
| --- | --- |
| This README | The design and every decision |
| `plan.md` | Written at stage 3 |

## Why

A project's records live on its coordinator's computer by default (`-records-on-host`), with a standby copy and a
sealed backup ([hosts](../../product/infrastructure/hosts.md)). The steps that make that safe are built, but the edges
are not: what the first computer wrote after the last copy is set aside and never merged, a broker restart forgets who
is away and which messages are held, and the broker still keeps every project table. These are the leftovers of
[The coordinator on your machine](../../engineering/gaps.md#the-coordinator-on-your-machine-2026-11-30).

## Findings

| # | Finding | Evidence at `4c9148ea` | Effect |
| --- | --- | --- | --- |
| H1 | What the first computer did after the last copy is put in a sealed file that nothing reads or merges | [hosts.md, the standby takes over](../../product/infrastructure/hosts.md#the-standby-takes-over) | Work done just before a takeover is lost to the project |
| H2 | The away timer is in memory and starts again after a broker restart | `broker/internal/worker/standby/standby.go:27` | A restart delays a takeover |
| H3 | `coordinator_state: moving` is never sent; only `away` and `restoring` | `broker/internal/gateway/homes/owner.go:190-192`, `route.go:205` | The apps cannot show a move in progress |
| H4 | A standby does not take over a project it has no copy of or one in another schema version; a backup in an older schema is refused | gaps.md | An upgrade can strand a project |
| H5 | Held messages for a run whose computer is away are in the broker's memory | `project/threads/held.go:89-99` | After a broker restart the agent sees them only with the next message |
| H6 | `inbox` and `projects` events of a project on its computer are kept in memory only | gaps.md | After a broker restart, while that computer is off, its Inbox cards are not shown |
| H7 | The broker keeps every project table, and nothing says what happens to a project when its computer is removed | gaps.md | Two places can hold a project; a removed computer strands one |
| H8 | With `-records-on-host=false` the standby and backup passes do not run at all | `broker/internal/server/server.go:370-375` | Projects that already moved lose their standby copies and backups; [run-a-broker.md](../../product/infrastructure/run-a-broker.md) does not say so |
| H9 | Each standby copy and backup is the whole project; a removed project's copy and backup are not cleaned up | gaps.md | Storage grows with every copy |
| H10 | A workspace cannot be removed; every workspace is open in memory from the start | `broker/internal/gateway/workspaces/registry.go:90` | A broker with many workspaces holds them all |
| H11 | Socket routing and approval waiters are in memory: one broker per database | gaps.md, Several brokers | No second broker for failover |
| H12 | A message to a project whose computer is away is refused, not held | `project/chat/across.go:86` | A peer coordinator has to retry |
| H13 | `coord.hello` is still in `proto/` and nothing sends it | `proto/protocol/v1/coordinator.proto:14` | Dead wire |

## What stays

Records on the coordinator's computer by default; the standby's sealed copy; the sealed backup opened only by the
recovery phrase; the relay.

## Design

To write at stage 2. The order follows what loses data first: H1 and H5, then H2 and H6 (state that must survive a
restart goes to Postgres), then H7 (drop the project tables once every project can be held by a computer).

## Questions

| # | Question | Options | Recommendation | Confidence and basis | Answer | Answered by, date |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | What happens to work the first computer did after the last copy (H1) | Merge it when the computer returns; offer it to the person; drop it | Offer it as a thread for the coordinator to merge | 50%: a merge of two record databases has no general answer | | |
| D2 | Several brokers (H11) | Build now; after team workspaces; never | After team workspaces | 65%: one broker per server is enough for a small team | | |
| D3 | `-records-on-host=false` (H8) | Keep the passes running; document that they stop | Keep them running | 70%: the projects that moved still need them | | |

## Out of scope

Git as the store of durable state ([git-source-of-truth](../git-source-of-truth/README.md)), the daemon socket's
transport ([daemon-grpc](../daemon-grpc/README.md)).
