// View models from client-core (crates/client-core/src/view.rs). Every field is always present.

export type ThreadState = "working" | "needs_you" | "review_ready" | "done" | "failed" | "paused";

export interface ThreadVm {
  id: string;
  project: string;
  title: string;
  goal: string;
  state: ThreadState;
  reason: string;
  fix: string;
  latest: string;
  harness: string;
  provider: string;
  model: string;
  scheduleLabel: string;
  createdMs: number;
  updatedMs: number;
  needsKind: string;
  needsEnv: string;
  inbound: string;
  /** A turn is running (the live dot); false between turns. */
  active: boolean;
  signIn: string;
}

export interface ApprovalVm {
  id: string;
  project: string;
  projectName: string;
  thread: string;
  threadTitle: string;
  machine: string;
  env: string;
  harness: string;
  action: string;
  detail: string;
  cwd: string;
  risk: string;
  why: string;
  createdMs: number;
  expiresMs: number;
  status: string;
  decidedBy: string;
  count: number;
  facts: string[];
  fromThread: string;
  fromTitle: string;
  /** capability: the node that answers and whether the command writes. */
  nodeName: string;
  write: boolean;
  /** The question that asks you about this step. */
  question: string;
}

export interface QuestionOptionVm {
  label: string;
  detail: string;
}

export interface QuestionItemVm {
  prompt: string;
  header: string;
  options: QuestionOptionVm[];
  /** -1 for none. */
  recommended: number;
  multi: boolean;
}

export interface AnswerVm {
  chosen: number[];
  text: string;
}

/** A question for you (contract 16): one item in the chat, its thread and the Inbox. */
export interface QuestionVm {
  id: string;
  project: string;
  projectName: string;
  thread: string;
  threadTitle: string;
  from: "agent" | "coordinator" | "policy" | (string & {});
  items: QuestionItemVm[];
  allowText: boolean;
  action: string;
  detail: string;
  env: string;
  state: "open" | "answered" | "closed" | (string & {});
  answers: AnswerVm[];
  answeredFrom: string;
  answeredBy: string;
  createdMs: number;
}

export interface OutputVm {
  id: string;
  kind: string;
  name: string;
  url: string;
  blob: string;
}

export interface FileRefVm {
  path: string;
  size: number;
  mime: string;
}

export interface MachineVm {
  id: string;
  name: string;
  role: string;
  env: string;
  os: string;
  arch: string;
  apps: string[];
  harnesses: string[];
  status: string;
  online: boolean;
  activity: "work" | "idle" | "off";
  lastSeenMs: number;
  lastActiveMs: number;
  repos: string[];
  version: string;
  sandbox: boolean;
  hostScripts: boolean;
  commands: CommandVm[];
  desktops: boolean;
  host: boolean;
  hostOn: boolean;
  agentsOnHost: boolean;
  /** It can run a project's coordinator; if not, hostBlocker says why. */
  canHost: boolean;
  hostBlocker: "" | "capability" | "no_agent";
  /** The projects whose coordinator runs here. */
  hostedProjects: string[];
}

export interface DesktopVm {
  id: string;
  machine: string;
  kind: "sandbox" | "host";
  standing: boolean;
  state: "off" | "booting" | "ready";
  driver: "none" | "agent" | "you";
  thread: string;
  threadTitle: string;
  title: string;
  driverHarness: string;
  run: string;
  width: number;
  height: number;
}

export interface CommandVm {
  name: string;
  signature: string;
  write: boolean;
}

export interface UsageVm {
  login: string;
  provider: string;
  utilization: number;
  window: string;
  resetsMs: number;
  status: string;
  running: number;
  maxParallel: number;
  spendTodayUsd: number;
  spendCapUsd: number;
}

export interface StepVm {
  text: string;
  state: "done" | "now" | "todo" | (string & {});
  /** When the step first showed as done; 0 while it isn't. */
  doneMs: number;
}

export interface ContentVm {
  type: string;
  text: string;
  path: string;
  diff: string;
}

export interface RunVm {
  id: string;
  machine: string;
  machineName: string;
  state: string;
  harness: string;
  model: string;
  startedMs: number;
  endedMs: number;
}

interface Base {
  id: string;
  tsMs: number;
}

export type Item =
  | (Base & {
      type: "message";
      author: string;
      authorName: string;
      text: string;
      threadRefs: string[];
      approvalRefs: string[];
      outputs: OutputVm[];
      files: FileRefVm[];
      thread: string;
      threadTitle: string;
    })
  | (Base & { type: "you"; text: string; authorName: string })
  | (Base & { type: "agent"; text: string })
  | (Base & { type: "thought"; text: string })
  | (Base & {
      type: "tool";
      status: string;
      category: string;
      title: string;
      native: string;
      input: string;
      output: string;
      exitCode: number;
      content: ContentVm[];
    })
  | (Base & { type: "thread"; thread: ThreadVm })
  | (Base & { type: "quiet"; text: string })
  | (Base & { type: "decision"; question: string; options: string[]; recommended: number; chosen: number })
  | (Base & { type: "approval"; approval: ApprovalVm })
  | (Base & { type: "question"; question: QuestionVm })
  | (Base & { type: "finished"; summary: string; failed: boolean; outputs: OutputVm[] })
  | (Base & { type: "output"; output: OutputVm })
  | (Base & { type: "brief"; text: string; items: StepVm[] })
  | (Base & { type: "turnEnd"; reason: string });

export interface ChatView {
  project: string;
  items: Item[];
  /** The coordinator is answering: its thinking, tools and reply stream in. */
  working: boolean;
  workingSinceMs: number;
  threads: ThreadVm[];
  loaded: boolean;
}

export interface ScreenVm {
  run: string;
  live: boolean;
  driving: "agent" | "you" | (string & {});
  caption: string;
}

export interface ThreadView {
  thread: ThreadVm | null;
  plan: StepVm[];
  items: Item[];
  runs: RunVm[];
  screen: ScreenVm | null;
  outputs: OutputVm[];
  session: string;
  loaded: boolean;
}

export interface LoginVm {
  id: string;
  harness: string;
  machine: string;
  machineName: string;
  code: string;
  url: string;
  expiresMs: number;
  /** The page shows a code to paste back here (loginCode) instead of one to type there. */
  paste: boolean;
  /** When the sign-in started waiting on you. */
  createdMs: number;
}

export interface InboxView {
  pending: ApprovalVm[];
  logins: LoginVm[];
  /** Open questions, oldest first; a confirmation (from policy) is also its approval in pending. */
  questions: QuestionVm[];
  decided: ApprovalVm[];
  loaded: boolean;
}

export interface FleetView {
  machines: MachineVm[];
  desktops: DesktopVm[];
  usage: UsageVm[];
  loaded: boolean;
}
