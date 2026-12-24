// Builders for the view models a faked client hands to screens: every field present, overrides on top.
import type {
  ApprovalVm,
  ArtifactVm,
  ChatView,
  DesktopVm,
  FleetView,
  InboxView,
  LoginVm,
  MachineVm,
  PullVm,
  QuestionVm,
  StepRowVm,
  StepsView,
  ThreadView,
  ThreadVm,
  UsageVm,
} from "@app/client";

export function threadVm(over: Partial<ThreadVm> = {}): ThreadVm {
  return {
    id: "t1",
    project: "p1",
    title: "Fix the login page",
    goal: "",
    state: "working",
    reason: "",
    fix: "",
    latest: "",
    harness: "claude",
    provider: "",
    model: "",
    scheduleLabel: "",
    createdMs: 0,
    updatedMs: 0,
    needsKind: "",
    inbound: "",
    active: false,
    rested: false,
    signIn: "",
    planNow: 0,
    planTotal: 0,
    planStep: "",
    changes: { files: 0, additions: 0, deletions: 0, asOfMs: 0 },
    ...over,
  };
}

export function pullVm(over: Partial<PullVm> = {}): PullVm {
  return {
    project: "p1",
    repo: "acme/site",
    number: 7,
    state: "open",
    files: 2,
    additions: 10,
    deletions: 3,
    checks: "passed",
    title: "Fix the login page",
    url: "https://github.com/acme/site/pull/7",
    head: "fix-login",
    base: "main",
    headSha: "abc1234",
    thread: "t1",
    threadTitle: "Fix the login page",
    checkedMs: 0,
    ...over,
  };
}

export function approvalVm(over: Partial<ApprovalVm> = {}): ApprovalVm {
  return {
    id: "a1",
    project: "p1",
    projectName: "Site",
    thread: "t1",
    threadTitle: "Fix the login page",
    machine: "m1",
    harness: "claude",
    action: "shell",
    detail: "rm -rf build",
    cwd: "/work",
    risk: "",
    why: "",
    createdMs: 0,
    expiresMs: 0,
    status: "pending",
    decidedBy: "",
    count: 1,
    facts: [],
    fromThread: "",
    fromTitle: "",
    nodeName: "",
    write: false,
    question: "",
    fingerprint: "",
    ...over,
  };
}

export function questionVm(over: Partial<QuestionVm> = {}): QuestionVm {
  return {
    id: "q1",
    project: "p1",
    projectName: "Site",
    thread: "t1",
    threadTitle: "Fix the login page",
    from: "agent",
    items: [
      {
        prompt: "Which database?",
        header: "Database",
        options: [
          { label: "Postgres", detail: "The one in use" },
          { label: "SQLite", detail: "" },
        ],
        recommended: 0,
        multi: false,
      },
    ],
    allowText: true,
    action: "",
    detail: "",
    state: "open",
    answers: [],
    answeredFrom: "",
    answeredBy: "",
    createdMs: 0,
    machines: [],
    ...over,
  };
}

export function machineVm(over: Partial<MachineVm> = {}): MachineVm {
  return {
    id: "m1",
    name: "Studio",
    role: "worker",
    os: "darwin",
    arch: "arm64",
    apps: [],
    harnesses: ["claude"],
    status: "approved",
    online: true,
    activity: "idle",
    lastSeenMs: 0,
    lastActiveMs: 0,
    repos: [],
    version: "1.0.0",
    sandbox: false,
    hostScripts: false,
    commands: [],
    desktops: false,
    host: false,
    hostOn: false,
    agentsOnHost: false,
    canHost: true,
    hostBlocker: "",
    hostedProjects: [],
    fingerprint: "",
    ...over,
  };
}

export function desktopVm(over: Partial<DesktopVm> = {}): DesktopVm {
  return {
    id: "d1",
    machine: "m1",
    kind: "sandbox",
    standing: false,
    state: "ready",
    driver: "none",
    thread: "",
    threadTitle: "",
    title: "",
    driverHarness: "",
    run: "",
    width: 1280,
    height: 800,
    ...over,
  };
}

export function usageVm(over: Partial<UsageVm> = {}): UsageVm {
  return {
    login: "l1",
    provider: "anthropic",
    utilization: 0,
    window: "5h",
    resetsMs: 0,
    status: "ok",
    running: 0,
    maxParallel: 4,
    spendTodayUsd: 0,
    spendCapUsd: 0,
    windows: [],
    ...over,
  };
}

export function loginVm(over: Partial<LoginVm> = {}): LoginVm {
  return {
    id: "l1",
    harness: "claude",
    machine: "m1",
    machineName: "Studio",
    code: "ABCD-1234",
    url: "https://example.com/device",
    expiresMs: 0,
    createdMs: 0,
    ...over,
  };
}

export function chatView(over: Partial<ChatView> = {}): ChatView {
  return {
    project: "p1",
    items: [],
    working: false,
    workingSinceMs: 0,
    threads: [],
    pulls: [],
    artifacts: [],
    loaded: true,
    ...over,
  };
}

export function artifactVm(over: Partial<ArtifactVm> = {}): ArtifactVm {
  return {
    project: "p1",
    name: "q4-plan",
    kind: "doc",
    title: "Q4 plan",
    version: 1,
    note: "",
    thread: "th1",
    threadTitle: "Plan Q4",
    entry: "index.md",
    size: 120,
    createdMs: 1_000,
    updatedMs: 2_000,
    excerpt: "# Q4 plan\n\nShip the team plan.",
    rowsMs: 0,
    ...over,
  };
}

export function threadView(over: Partial<ThreadView> = {}): ThreadView {
  return {
    thread: null,
    plan: [],
    items: [],
    runs: [],
    screen: null,
    outputs: [],
    pulls: [],
    session: "",
    loaded: true,
    ...over,
  };
}

export function stepRow(over: Partial<StepRowVm> = {}): StepRowVm {
  return {
    index: 1,
    kind: "computer",
    label: "Click (300, 230)",
    why: "",
    status: "done",
    atMs: 0,
    hasPicture: true,
    call: "",
    ...over,
  };
}

export function stepsView(over: Partial<StepsView> = {}): StepsView {
  return { thread: "t1", rows: [], after: 0, more: false, loaded: true, ...over };
}

export function inboxView(over: Partial<InboxView> = {}): InboxView {
  return { pending: [], logins: [], questions: [], decided: [], loaded: true, ...over };
}

export function fleetView(over: Partial<FleetView> = {}): FleetView {
  return { machines: [], desktops: [], usage: [], setupCodes: [], loaded: true, ...over };
}
