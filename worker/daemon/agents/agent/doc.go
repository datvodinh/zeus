// Package agent is one agent: its journal (docs/product/infrastructure/protocol.md, Journals), what that says (State), the
// one thing to do now (Next), what the next program is told (Tell), and the loop that does it (Agent). It has no clock, no
// process, no network and no file: those are its ports, so the tests run the same code on made-up computers.
package agent
