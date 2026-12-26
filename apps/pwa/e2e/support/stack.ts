// Test helpers over the web stack's control API, plus fixtures: a fresh broker per test, the owner signed in.
import { writeFileSync } from "node:fs";
import { type BrowserContext, test as base, expect, type Page } from "@playwright/test";

const ctl = () => {
  const u = process.env.WEB_STACK;
  if (!u) throw new Error("WEB_STACK is not set (run through playwright.config.ts)");
  return u;
};

async function call<T>(path: string, body?: unknown, method = "POST"): Promise<T> {
  const r = await fetch(ctl() + path, {
    method,
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const j = (await r.json()) as T & { error?: string };
  if (!r.ok) throw new Error(`${path}: ${j.error ?? r.status}`);
  return j;
}

export interface FakePull {
  title: string;
  head: string;
  base: string;
  sha: string;
  draft?: boolean;
  closed?: boolean;
  merged?: boolean;
  files?: Record<string, unknown>[];
  runs?: Record<string, unknown>[];
}

export const changed = (
  filename: string,
  additions: number,
  deletions: number,
  patch: string,
  status = "modified",
) => ({ filename, status, additions, deletions, changes: additions + deletions, patch });

export const check = (name: string, conclusion: string, title = "", status = "completed") => ({
  name,
  status,
  conclusion,
  html_url: `https://ci.example.com/${name}`,
  output: { title },
});

export class Broker {
  constructor(
    public id: string,
    public url: string,
    public daemonURL: string,
    public setupToken: string,
  ) {}

  static async start(
    opts: {
      github?: boolean;
      apple?: boolean;
      codeHost?: boolean;
      /** A broker with no mail server: no email sign-in. */
      noMail?: boolean;
      /** A broker with no GitHub App, as a stack before `configure --github-app`. */
      noGitHubApp?: boolean;
      /** Runs a media process beside the broker, for the remote desktop. */
      media?: boolean;
      args?: string[];
    } = {},
  ) {
    const r = await call<{ id: string; url: string; daemonURL: string; setupToken: string }>("/broker", opts);
    return new Broker(r.id, r.url, r.daemonURL, r.setupToken);
  }

  /** The latest sign-in code mailed to an address. */
  /** Stops the broker, its machines and coordinator, and drops its database. */
  async stop() {
    await call(`/broker/${this.id}/stop`).catch(() => {});
  }

  /** The broker's log and each computer's, with the harness calls there: kept with a failed test's results. */
  async logs(): Promise<string> {
    const r = await fetch(`${ctl()}/broker/${this.id}/logs`).catch(() => null);
    return r?.ok ? r.text() : `no logs: ${r?.status ?? "the stack did not answer"}`;
  }

  async mailCode(to: string): Promise<string> {
    for (let i = 0; i < 50; i++) {
      const r = await call<{ code: string }>(
        `/broker/${this.id}/mail?to=${encodeURIComponent(to)}`,
        undefined,
        "GET",
      );
      if (r.code) return r.code;
      await new Promise((r) => setTimeout(r, 100));
    }
    throw new Error(`no code mailed to ${to}`);
  }

  /** Runs `broker -cmd owner-link` as the operator does, and returns the link it printed. */
  async ownerLink(): Promise<string> {
    return (await call<{ link: string }>(`/broker/${this.id}/owner-link`)).link;
  }

  /** Signs the owner up with a software passkey and puts the session cookie in the browser. */
  async signIn(context: BrowserContext) {
    const { cookie } = await call<{ cookie: string }>(`/broker/${this.id}/owner`);
    const u = new URL(this.url);
    await context.addCookies(
      cookie
        .split("; ")
        .filter(Boolean)
        .map((kv) => {
          const i = kv.indexOf("=");
          return {
            name: kv.slice(0, i),
            value: kv.slice(i + 1),
            domain: u.hostname,
            path: "/",
            httpOnly: true,
            sameSite: "Lax" as const,
          };
        }),
    );
  }

  /** Makes do() act with the session this browser signed in with. */
  async adopt(context: BrowserContext) {
    const u = new URL(this.url);
    const cookie = (await context.cookies(this.url))
      .filter((c) => c.domain.replace(/^\./, "") === u.hostname)
      .map((c) => `${c.name}=${c.value}`)
      .join("; ");
    await call(`/broker/${this.id}/adopt`, { cookie });
  }

  /** One app request as the owner (protojson Request without id). */
  async do<T = Record<string, unknown>>(req: Record<string, unknown>): Promise<T> {
    return call<T>(`/broker/${this.id}/do`, req);
  }

  /** Makes a repository on the fake GitHub, as a person does by hand; the broker's GitHub App reaches it. */
  async repository(name: string): Promise<string> {
    return (await call<{ repository: string }>(`/broker/${this.id}/repository`, { name })).repository;
  }

  /** A new project in a new private repository; with no computer to take it, the coordinator's is paired first. */
  async project(name: string, extra: Record<string, unknown> = {}): Promise<string> {
    if (!extra.coordinatorMachine)
      await call(`/broker/${this.id}/coordinator`, { scenario: '{"rules":[]}', keep: true });
    const slug =
      name
        .toLowerCase()
        .replaceAll(/[^a-z0-9]+/g, "-")
        .replaceAll(/^-|-$/g, "") || "project";
    const repository = `acme/${slug}-${Math.random().toString(16).slice(2, 8)}`;
    const r = await this.do<{ project: { project: { id: string } } } & { project?: { id: string } }>({
      projectCreate: { name, repository, makeRepository: true, ...extra },
    });
    const p = (r as unknown as { project: { project: { id: string } } }).project.project;
    await this.allow();
    return p.id;
  }

  /** A test of a project asking for a machine sets this: its projects start with only their coordinator's. */
  asksFirst = false;

  /** Lets every project always use every paired computer, so a test is about what it shows and not about access. */
  private async allow() {
    if (!this.asksFirst) await call(`/broker/${this.id}/allow`);
  }

  /** Pushes a commit to a branch of a repository on the broker's GitHub; its pull requests then merge for real. */
  async commit(repo: string, branch: string, message: string) {
    await call(`/broker/${this.id}/commit`, { repo, branch, message });
  }

  /** A file on a branch of a repository on the broker's GitHub; "" when it is not there. */
  async fileOn(repo: string, branch: string, path: string): Promise<string> {
    const q = new URLSearchParams({ repo, branch, path });
    const r = await call<{ body: string; found: boolean }>(`/broker/${this.id}/file?${q}`, undefined, "GET");
    return r.found ? r.body : "";
  }

  /** Makes the broker's GitHub unreachable, or reachable again. */
  async githubAway(away: boolean) {
    await call(`/broker/${this.id}/github/away`, { away });
  }

  /** The project's repository, as owner/name. */
  async repositoryOf(project: string): Promise<string> {
    const r = await this.do<{ projects: { projects: { id: string; repository?: string }[] } }>({
      projectList: {},
    });
    return r.projects.projects.find((x) => x.id === project)?.repository ?? "";
  }

  /** Makes a project the broker holds look like one from before a project had one repository: none, and these listed. */
  async oldProject(project: string, repos: string[]) {
    await call(`/broker/${this.id}/old-project`, { project, repos });
  }

  /** Confirms on the session /do uses (two minutes), as approving a computer needs; off ends it again. */
  async stepUp(off = false) {
    await call(`/broker/${this.id}/stepup`, off ? { off } : undefined);
  }

  /** Approves a computer as the owner, stepping up for it and leaving no step-up behind for the test's own prompts. */
  private async approve(machine: string, harnesses: string[]) {
    await this.stepUp();
    await this.do({ machineDecide: { machine, decision: "approve", harnesses } });
    await this.stepUp(true);
  }

  /** Starts `daemon pair` with a setup code (or the whole command the app showed). */
  async pair(
    code: string,
    name: string,
    scenario = '{"rules":[]}',
    apps: string[] = [],
    env: string[] = [],
    commands = "",
    repos: string[] = [],
  ) {
    await call(`/broker/${this.id}/pair`, { code, name, scenario, apps, env, commands, repos });
  }

  /** Creates a file in a machine's fake harness folder (the fake Codex reads codex-device-ok as a finished sign-in). */
  async touch(machine: string, file: string) {
    await call(`/broker/${this.id}/machine/${machine}/touch`, { file });
  }

  /** Creates a code, pairs a machine and approves it. */
  async machine(
    name: string,
    scenario = '{"rules":[]}',
    apps: string[] = [],
    hostScripts = false,
    procEnv: string[] = [],
    harnesses: string[] = ["claude-code", "computer-use"],
    commands = "",
    repos: string[] = [],
  ): Promise<string> {
    const role = commands ? "capability" : "computer";
    const sc = await this.do<{ setupCode: { code: string } }>({ setupCodeCreate: { name, role } });
    await this.pair(sc.setupCode.code, name, scenario, apps, procEnv, commands, repos);
    let id = "";
    for (let i = 0; i < 200 && !id; i++) {
      const ms = await this.do<{ machines: { machines?: { id: string; name: string; status: string }[] } }>({
        machineList: {},
      });
      id = ms.machines.machines?.find((m) => m.name === name)?.id ?? "";
      if (!id) await new Promise((r) => setTimeout(r, 100));
    }
    await this.approve(id, harnesses);
    for (let i = 0; i < 200; i++) {
      const ms = await this.do<{ machines: { machines?: { name: string; online?: boolean }[] } }>({
        machineList: {},
      });
      if (ms.machines.machines?.find((m) => m.name === name)?.online) {
        if (hostScripts) {
          await this.stepUp();
          await this.do({ machineDecide: { machine: id, decision: "update", hostScripts: true } });
          await this.stepUp(true);
        }
        if (role === "computer") await this.hosting(name);
        await this.allow();
        return id;
      }
      await new Promise((r) => setTimeout(r, 150));
    }
    throw new Error(`${name} did not come online`);
  }

  /** Waits a while for a computer to take projects: it reports its sign-ins a moment after it comes online. */
  private async hosting(name: string): Promise<void> {
    for (let i = 0; i < 100; i++) {
      const ms = await this.do<{ machines: { machines?: { name: string; canHost?: boolean }[] } }>({
        machineList: {},
      });
      if (ms.machines.machines?.find((m) => m.name === name)?.canHost) return;
      await new Promise((r) => setTimeout(r, 150));
    }
  }

  /** Pairs and approves a machine whose daemon offers an editor (a stand-in for VS Code's server). */
  async editorMachine(name: string, scenario = '{"rules":[]}'): Promise<string> {
    return this.pairExtra(name, scenario, { editor: true }, ["claude-code"]);
  }

  /** Pairs and approves a machine that has editors and the sidecar installed (stand-ins) and whose daemon holds no setting by a flag. */
  async plainMachine(name: string, scenario = '{"rules":[]}'): Promise<string> {
    return this.pairExtra(name, scenario, { findsTools: true }, ["claude-code"]);
  }

  /** Pairs and approves a machine whose daemon runs the real editor server `E2E_REAL_EDITOR` names. */
  async realEditorMachine(name: string, scenario = '{"rules":[]}'): Promise<string> {
    return this.pairExtra(name, scenario, { realEditor: true }, ["claude-code"]);
  }

  /** Pairs and approves a computer whose real screen is the drawn test screen (its daemon's -host-screen). */
  async screenMachine(name: string, scenario = '{"rules":[]}'): Promise<string> {
    return this.pairExtra(name, scenario, { hostScreen: true }, ["claude-code", "computer-use"]);
  }

  /** Pairs and approves a computer with a remote desktop: a stand-in captures a flat blue screen, green while pressed. */
  async remoteMachine(name: string): Promise<string> {
    return this.pairExtra(name, '{"rules":[]}', { remoteDesktop: true }, ["claude-code"]);
  }

  /** What a computer's remote desktop was given, a line each: "key down 4". */
  async remoteInputs(machine: string): Promise<string[]> {
    const r = await call<{ inputs: string }>(
      `/broker/${this.id}/machine/${machine}/remote-inputs`,
      undefined,
      "GET",
    );
    return r.inputs.split("\n").filter(Boolean);
  }

  private async pairExtra(
    name: string,
    scenario: string,
    extra: Record<string, boolean>,
    harnesses: string[],
  ): Promise<string> {
    const sc = await this.do<{ setupCode: { code: string } }>({
      setupCodeCreate: { name, role: "computer" },
    });
    await call(`/broker/${this.id}/pair`, { code: sc.setupCode.code, name, scenario, ...extra });
    type List = { machines: { machines?: { id: string; name: string; online?: boolean }[] } };
    const find = async () =>
      (await this.do<List>({ machineList: {} })).machines.machines?.find((m) => m.name === name);
    let approved = false;
    for (let i = 0; i < 300; i++) {
      const m = await find();
      if (m && !approved) {
        await this.approve(m.id, harnesses);
        approved = true;
      }
      if (m?.online) {
        await this.allow();
        return m.id;
      }
      await new Promise((r) => setTimeout(r, 150));
    }
    throw new Error(`${name} did not come online`);
  }

  /** Turns a paired machine off, or on again. */
  async power(machine: string, to: "off" | "on") {
    await call(`/broker/${this.id}/machine/${machine}/power/${to}`);
  }

  /** Holds up a paired machine's records, so a project moving to it stays on its way until let go. */
  async hold(machine: string, to: "on" | "off") {
    await call(`/broker/${this.id}/machine/${machine}/hold/${to}`);
  }

  async scenario(machine: string, scenario: string) {
    await call(`/broker/${this.id}/machine/${machine}/scenario`, { scenario });
  }

  async calls(machine: string): Promise<Record<string, unknown>[]> {
    const r = await call<{ calls: string }>(`/broker/${this.id}/machine/${machine}/calls`, undefined, "GET");
    return r.calls
      .split("\n")
      .filter(Boolean)
      .map((l) => JSON.parse(l));
  }

  /** Sets a pull request on the stand-in code host (Broker.start({ codeHost: true })), as someone there would. */
  async pull(id: string, pull: FakePull) {
    await call(`/broker/${this.id}/pull`, { id, pull });
  }

  /** The merges the code host was asked for. */
  async merges(): Promise<Record<string, unknown>[]> {
    return call(`/broker/${this.id}/merges`, undefined, "GET");
  }

  /** Stops a machine's daemon, as a computer that is turned off. */
  async turnOff(machine: string) {
    await call(`/broker/${this.id}/machine/${machine}/off`, {});
  }

  /** Uploads a file into a project as the composer does: text, or a gradient PNG of w×h. */
  async upload(project: string, name: string, f: { text?: string; w?: number; h?: number } = {}) {
    return call<{ path: string; upload_id: string }>(`/broker/${this.id}/upload`, { project, name, ...f });
  }

  /** The project's files, every folder. */
  async files(project: string): Promise<{ path: string; version?: number; conflictOf?: string }[]> {
    const r = await this.do<{ files: { files?: { path: string; version?: number; conflictOf?: string }[] } }>(
      {
        filesList: { project, recursive: true },
      },
    );
    return r.files.files ?? [];
  }

  async coordinator(scenario: string) {
    await call(`/broker/${this.id}/coordinator`, { scenario });
  }
}

type Fixtures = {
  codeHost: boolean;
  broker: Broker;
  app: Page;
  newBroker: (opts?: {
    github?: boolean;
    apple?: boolean;
    codeHost?: boolean;
    noMail?: boolean;
    noGitHubApp?: boolean;
    media?: boolean;
    args?: string[];
  }) => Promise<Broker>;
};

export const test = base.extend<Fixtures>({
  /** A stand-in GitHub with acme/web, and its App on the broker. */
  codeHost: [false, { option: true }],
  broker: async ({ codeHost }, use, testInfo) => {
    const b = await Broker.start({ codeHost });
    await use(b);
    if (testInfo.status !== testInfo.expectedStatus) {
      const path = testInfo.outputPath("stack-logs.txt");
      writeFileSync(path, await b.logs());
      await testInfo.attach("stack-logs", { path, contentType: "text/plain" });
    }
    await b.stop();
  },
  /** Brokers a test starts itself (sign-in flows); stopped when the test ends. */
  newBroker: async ({}, use) => {
    const started: Broker[] = [];
    await use(async (opts) => {
      const b = await Broker.start(opts);
      started.push(b);
      return b;
    });
    await Promise.all(started.map((b) => b.stop()));
  },
  /** The app, signed in as the owner, on the broker. */
  app: async ({ page, context, broker }, use) => {
    await broker.signIn(context);
    await page.goto(broker.url);
    await use(page);
  },
});

export { expect };

/** A virtual platform authenticator (Touch ID / Face ID stand-in) that says yes to every prompt. */
export async function virtualPasskey(page: Page) {
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("WebAuthn.enable");
  const { authenticatorId } = await cdp.send("WebAuthn.addVirtualAuthenticator", {
    options: {
      protocol: "ctap2",
      transport: "internal",
      hasResidentKey: true,
      hasUserVerification: true,
      isUserVerified: true,
      automaticPresenceSimulation: true,
    },
  });
  return {
    count: async () => (await cdp.send("WebAuthn.getCredentials", { authenticatorId })).credentials.length,
  };
}

/** Starts a thread from the chat and opens it. */
export async function startThread(app: Page, broker: Broker, project: string, text: string) {
  await app.goto(`${broker.url}/p/${project}`);
  const box = app.getByRole("textbox", { name: "Message" });
  await box.fill(text);
  await box.press("Enter");
  await app.getByTestId("thread-chip").filter({ hasText: text }).click();
  await expect(app.getByTestId("title")).toHaveText(text);
}

/** The thread's Details: its ··· menu, then Details (the Mac keeps them off the conversation). */
export async function openDetails(app: Page) {
  await app.getByTestId("thread-more").click();
  await app.getByTestId("toggle-details").click();
  await expect(app.getByTestId("details")).toBeVisible();
}

/** Opens the thread's ··· menu and picks an item. */
export async function threadMenu(app: Page, item: string) {
  await app.getByTestId("thread-more").click();
  await app.getByTestId(item).click();
}
