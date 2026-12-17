// Starts e2e/go/webstack TestWebStack (real brokers, daemons with the fake harness, the coordinator) and builds nothing:
// the web app must be built first (pnpm --filter client build), which `mise run e2e:web` does.
import { spawn } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

export default async function setup() {
  const file = join(mkdtempSync(join(tmpdir(), "web-stack-")), "addr");
  const root = join(import.meta.dirname, "..", "..", "..");
  const p = spawn("go", ["test", "-count=1", "-run", "^TestWebStack$", "-timeout", "60m", "./webstack"], {
    cwd: join(root, "e2e", "go"),
    env: { ...process.env, E2E_WEB_STACK: file },
    // go test prints only what failed, when it ends: that is where a broker that did not start says why.
    stdio: ["ignore", "inherit", "inherit"],
  });
  const started = Date.now();
  while (!existsSync(file) || !readFileSync(file, "utf8")) {
    if (p.exitCode !== null) throw new Error(`the web stack exited (${p.exitCode})`);
    if (Date.now() - started > 240_000) throw new Error("the web stack did not start");
    await new Promise((r) => setTimeout(r, 200));
  }
  process.env.WEB_STACK = readFileSync(file, "utf8").trim();
  return async () => {
    await fetch(`${process.env.WEB_STACK}/stop`, { method: "POST" }).catch(() => {});
    await new Promise((r) => p.once("exit", r));
  };
}
