// Package perf times the paths people wait on, against the real binaries: opening a long thread, the broker taking
// in a run's events, a chat message's round trip, the first words of a reply, and starting up. It only runs with
// PERF=1 (`mise run perf`) and prints one `PERF <name> <value> <unit>` line per number; docs/engineering/performance.md keeps
// the numbers and says how to compare a change.
package perf
