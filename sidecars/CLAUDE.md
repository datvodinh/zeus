# sidecars

`sandbox/`: uv project, `src/` layout. Stdio JSON-RPC that the daemon calls for sandbox actions. It never holds model
keys or secrets. `mise run //sidecars/sandbox:check` (ruff, pytest).
