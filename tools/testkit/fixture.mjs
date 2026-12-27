// A throwaway git repository for one test: the scripts under test read git and the tree, so each test builds the
// tree it needs under the system temp folder and runs the real script there as a child process.
import { spawnSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

export const TOOLS = resolve(dirname(fileURLToPath(import.meta.url)), "..");

const made = [];
process.on("exit", () => {
  for (const dir of made) rmSync(dir, { recursive: true, force: true });
});

// A hook exports GIT_DIR and GIT_INDEX_FILE, a release the folder it remembers its checks in; a child that inherited
// them would act on the real repository.
const OUTER = /^(GIT_|MISE_TASK_CACHE_DIR$)/;

function cleanEnv(extra) {
  const env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !OUTER.test(k)));
  return {
    ...env,
    GIT_CONFIG_GLOBAL: "/dev/null",
    GIT_CONFIG_NOSYSTEM: "1",
    GIT_AUTHOR_NAME: "Test",
    GIT_AUTHOR_EMAIL: "test@example.com",
    GIT_COMMITTER_NAME: "Test",
    GIT_COMMITTER_EMAIL: "test@example.com",
    ...extra,
  };
}

export const byText = (a, b) => (a < b ? -1 : a > b ? 1 : 0);

export function lines(count, text = "x") {
  return `${Array.from({ length: count }, () => text).join("\n")}\n`;
}

export function tempDir() {
  const dir = mkdtempSync(join(tmpdir(), "tools-test-"));
  made.push(dir);
  return dir;
}

export function repo(files = {}) {
  const dir = tempDir();
  const run = (cmd, args = [], options = {}) => {
    const r = spawnSync(cmd, args, {
      cwd: options.cwd ?? dir,
      env: cleanEnv(options.env),
      encoding: "utf8",
      maxBuffer: 1 << 26,
    });
    if (r.error) throw r.error;
    return { code: r.status, stdout: r.stdout, stderr: r.stderr, out: r.stdout + r.stderr };
  };
  const git = (...args) => {
    const r = run("git", args);
    if (r.code !== 0) throw new Error(`git ${args.join(" ")}: ${r.stderr}`);
    return r.stdout;
  };
  const write = (all) => {
    for (const [path, text] of Object.entries(all)) {
      mkdirSync(dirname(join(dir, path)), { recursive: true });
      writeFileSync(join(dir, path), text);
    }
  };
  const self = {
    dir,
    run,
    git,
    write,
    remove: (...paths) => {
      for (const path of paths) rmSync(join(dir, path), { recursive: true, force: true });
    },
    commit: (message = "change") => {
      git("add", "-A");
      git("commit", "-q", "--allow-empty", "-m", message);
    },
    // Copies a real tool to the same place in the fixture: a script that finds the root from its own path then sees the fixture.
    tool: (path) => {
      mkdirSync(dirname(join(dir, "tools", path)), { recursive: true });
      cpSync(join(TOOLS, path), join(dir, "tools", path));
      return join(dir, "tools", path);
    },
    node: (path, args = [], options = {}) => run(process.execPath, [join(TOOLS, path), ...args], options),
  };
  git("init", "-q", "-b", "main");
  write(files);
  return self;
}
