# Connectors: test checklist

One test run per item. Authoritative for test state.

- [ ] T1 P1, e2e:go: the agent sees a stand-in; the host gets the value; the echo comes back as the stand-in; another
      host gets the stand-in. `TestTheAgentSeesAStandIn` in `e2e/go/connections`. Result:
- [ ] T2 P1, e2e:go: refusals and plain connections. `TestAConnectionHoldsSeveralValuesWithADescription`. Result:
- [ ] T3 P1, e2e:web: Add Connection with hosts or plain. `credentials/connection.spec.ts`. Result:
- [ ] T4 P1: `mise run //services:check` and `mise run check`. Result:
- [ ] T5 P2, e2e:go: `TestSSHKeyThroughAnAgent`. Result:
- [ ] T6 P3, e2e:go: `TestOneKind`. Result:
- [ ] T7 P4, e2e:go: `TestValuesInOpenBao`. Result:
