// Package harness defines the adapter interface shared by the daemon (workers) and the coordinator (hosts).
//
// An adapter starts one harness process and maps its native protocol to protocol.v1 stream events. Adapters never
// import broker or daemon code: what they need from outside (approvals, the agent MCP server) comes in through Spec.
package harness
