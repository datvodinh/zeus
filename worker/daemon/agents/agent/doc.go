// Package agent is the behavior of one agent: a journal, what it says (State), the one thing to do now (Next), what the
// next program is told (Tell), and the loop that does it (Agent). It has no clock, no process, no network and no file:
// those are its ports, so the tests run the same code on made-up computers. docs/projects/durable-core has the design.
package agent
