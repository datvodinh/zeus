// Package daemon runs on every paired machine: claims tasks and runs harnesses in sandboxes.
//
// A capability node (role capability) runs no agents. It answers typed commands from a commands file
// (`daemon run -commands commands.json`):
//
//	{"commands": [{
//	  "name": "failed_orders", "description": "Orders that failed to charge",
//	  "args": [{"name": "hours", "type": "int", "min": 1, "max": 72}],
//	  "run": ["psql", "-At", "-c", "select id from orders where failed_at > now() - interval '{{hours}} hours'"],
//	  "secrets": ["PGPASSWORD"], "timeout_s": 30, "max_rows": 100, "write": false
//	}]}
//
// String arguments need a pattern or an enum. The program runs with no shell, a small environment plus the named
// secrets from the daemon's own environment, and its output (one row per line, at most 256 KB) has those secrets
// redacted before it leaves the machine.
package daemon
