// View models from client-core (apps/shared/client-core/src/view/). Every field is always present.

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
  inbound: string;
  /** A turn is running (the live dot); false between turns. */
  active: boolean;
  /** At rest: resolved, or its turn ended with nothing waiting on anyone. It then reads "Done" and the time. */
  rested: boolean;
  signIn: string;
  /** The plan: the step it is on, how many steps, and the current step's words. 0, 0 and "" before one. */
  planNow: number;
  planTotal: number;
  planStep: string;
  changes: ChangesVm;
}

/** A pull request as GitHub last said: the chip's mark and the page's first lines. */
export interface PullVm {
  project: string;
  /** owner/name, lower case */
  repo: string;
  number: number;
  state: "open" | "draft" | "merged" | "closed" | (string & {});
  files: number;
  additions: number;
  deletions: number;
  checks: "passed" | "failed" | "running" | "none" | "unknown" | (string & {});
  title: string;
  url: string;
  head: string;
  base: string;
  headSha: string;
  thread: string;
  threadTitle: string;
  checkedMs: number;
}

/** An artifact as its live version has it: what a worker thread published for people to look at. */
export interface ArtifactVm {
  project: string;
  /** Unique in the project, e.g. q4-plan. */
  name: string;
  kind: "doc" | "html" | (string & {});
  title: string;
  version: number;
  /** What the version changed, one line. */
  note: string;
  /** The thread that made it, the only one that publishes its versions. */
  thread: string;
  threadTitle: string;
  /** The file it opens at, e.g. index.md or index.html. */
  entry: string;
  size: number;
  createdMs: number;
  updatedMs: number;
  /** A doc's first lines, for its card; empty for a page. */
  excerpt: string;
  /** When its page's rows last changed: an open page reads them again. */
  rowsMs: number;
}

/** An artifact's card under a message, at the version the message reports. */
export interface ArtifactRefVm {
  name: string;
  version: number;
  title: string;
  kind: ArtifactVm["kind"];
}

/** How much a thread's work changes, as of its last saved turn. No files: nothing to show. */
export interface ChangesVm {
  files: number;
  additions: number;
  deletions: number;
  asOfMs: number;
}

/** The lines of a file your message is about. An empty path means none. */
export interface QuoteVm {
  path: string;
  startLine: number;
  endLine: number;
  side: "new" | "old" | (string & {});
}

export interface ApprovalVm {
  id: string;
  project: string;
  projectName: string;
  thread: string;
  threadTitle: string;
  machine: string;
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
  /** pair: the computer's fingerprint, to compare with what its daemon printed. */
  fingerprint: string;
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
  state: "open" | "answered" | "closed" | (string & {});
  answers: AnswerVm[];
  answeredFrom: string;
  answeredBy: string;
  createdMs: number;
  /** For action "machine": the machines asked for, one for each item. Each item's options are Allow Once, Always
   * Allow and Don't Allow, in that order. */
  machines: QuestionMachineVm[];
}

/** A machine a project asks to use. */
export interface QuestionMachineVm {
  id: string;
  name: string;
  os: "macos" | "linux" | "windows" | (string & {});
  /** The thread that took an Allow Once given before any thread was named. */
  usedBy: string;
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
  /** From its public key, as its daemon printed it while it paired ("K7QF 2MXD 9RTA"). */
  fingerprint: string;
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
  windows: UsageWindowVm[];
}

export interface UsageWindowVm {
  name: "session" | "week";
  utilization: number;
  resetsMs: number;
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

/** One reaction on a message: the emoji and who gave it (human, coordinator or thread). */
export interface ReactionVm {
  emoji: string;
  by: string;
  thread: string;
  threadTitle: string;
}

/** What happened to a message after it was posted (contract 19). Empty fields mean none. */
export interface MarksVm {
  reactions: ReactionVm[];
  editedMs: number;
  deleted: boolean;
  replyMessage: string;
  replyAuthor: string;
  replyName: string;
  replyExcerpt: string;
  forwardedTo: string;
  forwardedToTitle: string;
  forwardedFrom: string;
  forwardedFromTitle: string;
}

/** One of your chat messages a thread was started for, as it read then. */
export interface StartedFromVm {
  id: string;
  tsMs: number;
  authorName: string;
  text: string;
  files: FileRefVm[];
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
      artifacts: ArtifactRefVm[];
      thread: string;
      threadTitle: string;
      marks?: MarksVm;
    })
  | (Base & {
      type: "you";
      text: string;
      authorName: string;
      author: string;
      quote: QuoteVm;
      marks?: MarksVm;
    })
  | (Base & { type: "agent"; text: string; marks?: MarksVm })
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
  /** How a thread started, the first row of its own page: your words, then the brief its agent got. */
  | (Base & {
      type: "started";
      /** coordinator | you | schedule; empty when another thread started it, or the broker did not say. */
      by: string;
      /** The line above it: "Started from the project chat", or a schedule's "Scheduled · daily 8 AM". */
      title: string;
      from: StartedFromVm[];
      /** What names the brief ("Coordinator's brief"), and the brief; both empty when your words are all of it. */
      briefLabel: string;
      brief: string;
    })
  | (Base & { type: "thread"; thread: ThreadVm })
  | (Base & { type: "quiet"; text: string })
  | (Base & { type: "decision"; question: string; options: string[]; recommended: number; chosen: number })
  | (Base & { type: "approval"; approval: ApprovalVm })
  | (Base & { type: "question"; question: QuestionVm })
  | (Base & { type: "finished"; summary: string; failed: boolean; outputs: OutputVm[] })
  | (Base & { type: "output"; output: OutputVm })
  | (Base & { type: "turnEnd"; reason: string })
  /** The sender's side of a message between the coordinator and a thread; `thread` is empty inside a thread. */
  | (Base & { type: "relay"; thread: string; threadTitle: string; text: string })
  /** Where a thread published a version of an artifact, on the thread's page. */
  | (Base & { type: "artifact"; artifact: ArtifactVm });

export interface ChatView {
  project: string;
  items: Item[];
  /** The coordinator is answering: its thinking, tools and reply stream in. */
  working: boolean;
  workingSinceMs: number;
  threads: ThreadVm[];
  pulls: PullVm[];
  /** The project's artifacts, newest first. */
  artifacts: ArtifactVm[];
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
  pulls: PullVm[];
  session: string;
  loaded: boolean;
}

/** One row of a thread's steps list (contract 15), numbered across the thread's runs. */
export interface StepRowVm {
  index: number;
  /** computer | tool */
  kind: string;
  label: string;
  why: string;
  /** done | failed */
  status: string;
  atMs: number;
  /** A computer step that kept the screen after its action (`/v1/threads/{id}/steps/{index}`). */
  hasPicture: boolean;
  /** The tool call it came with, when the thread's stream holds both. */
  call: string;
}

/** A thread's steps, oldest first, each index once. */
export interface StepsView {
  thread: string;
  rows: StepRowVm[];
  /** What the next `thread.steps` asks for. */
  after: number;
  /** There may be more to page. */
  more: boolean;
  loaded: boolean;
}

/** How many steps one `thread.steps` asks for (client-core's `STEPS_PAGE`). */
export const STEPS_PAGE = 200;

export interface LoginVm {
  id: string;
  harness: string;
  machine: string;
  machineName: string;
  code: string;
  url: string;
  expiresMs: number;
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

/** How far the pairing a setup code started has got (v1.62); never holds the code itself. */
export interface SetupCodeVm {
  id: string;
  /** waiting | joining | awaiting_approval | approved | online | failed */
  state: string;
  /** code_used | code_expired | signature | denied | approval_timeout | stopped */
  failure: string;
  expiresMs: number;
  machine: string;
  machineName: string;
  os: string;
  arch: string;
}

export interface FleetView {
  machines: MachineVm[];
  desktops: DesktopVm[];
  usage: UsageVm[];
  setupCodes: SetupCodeVm[];
  loaded: boolean;
}
