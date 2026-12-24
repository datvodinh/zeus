// Package real drives the agents' own programs (Claude Code, OpenCode, Codex, Gemini CLI, Grok Build), each with a small
// model, signed in as this computer's user is. Other suites have stand-ins for them, which do what we believe the real
// ones do. It only runs with REAL=1, or with the names of some of them (`mise run e2e:real`).
package real
