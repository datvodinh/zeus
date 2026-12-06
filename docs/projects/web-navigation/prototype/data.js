// Sample data for the prototype. Nothing here is read from a broker.
export const D = {
  me: { name: "Huy Hoang", initials: "HH" },

  projects: [
    { id: "landing", name: "Landing page refresh", icon: "globe", env: "dev", needs: 1, host: "mac-studio" },
    { id: "billing", name: "Billing service", icon: "box", env: "staging", needs: 0, host: "build-linux-01" },
    { id: "launch", name: "Launch video", icon: "bolt", env: "dev", needs: 0, host: "mac-studio" },
  ],

  // An agent in a project is one thread: a harness working on one goal on one worker.
  agents: {
    landing: [
      {
        id: "hero", title: "Hero section redesign", harness: "Claude Code", model: "Fable 5.2",
        worker: "mac-studio", state: "working", line: "Step 3 of 5 · Building the hero",
      },
      {
        id: "pricing", title: "Pricing table copy", harness: "Codex", model: "GPT-5.5",
        worker: "build-linux-01", state: "needs_you", line: "Needs you · Which plan is the default?",
      },
      {
        id: "audit", title: "Lighthouse audit", harness: "Computer use", model: "Fable 5.2",
        worker: "gpu-box", state: "done", line: "Done · 2 files",
      },
    ],
    billing: [
      {
        id: "webhooks", title: "Retry failed webhooks", harness: "Claude Code", model: "Opus 5.5",
        worker: "build-linux-01", state: "review_ready", line: "Review ready · Pull request #212",
      },
    ],
    launch: [
      {
        id: "cut", title: "30 second cut", harness: "Computer use", model: "Fable 5.2",
        worker: "gpu-box", state: "working", line: "Step 2 of 4 · Rendering scene 3",
      },
    ],
  },

  coordinatorFeed: [
    { from: "you", text: "Refresh the landing page: new hero, clearer pricing, and check we still score 95+ on Lighthouse." },
    {
      from: "coord",
      text: "I split this into three threads and started them:",
      tags: ["hero", "pricing", "audit"],
    },
    { from: "thread", agent: "audit", text: "Performance 97, accessibility 100. Report and two screenshots are in Artifacts." },
    { from: "thread", agent: "hero", text: "New hero is on branch thread/hero. Building the responsive variants now." },
    {
      from: "question", agent: "pricing",
      text: "Which plan should be marked as the default on the pricing table?",
      options: ["Team (recommended)", "Solo", "No default"],
    },
  ],

  agentFeed: [
    { from: "you", text: "Keep the headline under eight words and use the new brand font." },
    { from: "tool", text: "Read  apps/landing/src/sections/Hero.tsx" },
    { from: "tool", text: "Edit  apps/landing/src/sections/Hero.tsx  +42 −17" },
    { from: "tool", text: "Run   pnpm --filter landing build" },
    { from: "agent", text: "Headline is now “Every computer, one chat.” The build passes. Next: the tablet and phone variants." },
  ],

  workers: [
    {
      id: "mac-studio", name: "mac-studio", role: "computer", env: "dev", online: true, activity: "work",
      seen: "now", os: "macOS 26.1", arch: "arm64", daemon: "0.42.0", sandbox: true,
      cpu: "Apple M2 Ultra · 24 cores", cpuLoad: 38, mem: "128 GB", memLoad: 41, disk: "2 TB · 1.2 TB free",
      diskLoad: 40, gpu: "60-core GPU", gpuLoad: 12,
      description: "Design and video work. Has Final Cut, the brand fonts and the Figma desktop app.",
      labels: ["team=design", "gpu=apple", "location=office"],
      signins: ["Claude · Max plan", "OpenAI · Pro plan"], harnesses: ["Claude Code", "Codex", "Computer use"], hosts: ["landing", "launch"], running: 1,
    },
    {
      id: "build-linux-01", name: "build-linux-01", role: "code", env: "staging", online: true, activity: "work",
      seen: "now", os: "Ubuntu 24.04 LTS", arch: "x86_64", daemon: "0.42.0", sandbox: true,
      cpu: "AMD EPYC 7543 · 32 vCPU", cpuLoad: 64, mem: "64 GB", memLoad: 52, disk: "500 GB · 310 GB free",
      diskLoad: 38, gpu: "None", gpuLoad: 0,
      description: "Build box for the API repositories. Docker and the staging database tunnel.",
      labels: ["team=backend", "docker=yes"],
      signins: ["Claude · Max plan", "OpenAI · API key"], harnesses: ["Claude Code", "Codex", "OpenCode"], hosts: ["billing"], running: 2,
    },
    {
      id: "gpu-box", name: "gpu-box", role: "computer", env: "dev", online: true, activity: "idle",
      seen: "now", os: "Ubuntu 24.04 LTS", arch: "x86_64", daemon: "0.42.0", sandbox: true,
      cpu: "Intel i9-14900K · 24 cores", cpuLoad: 6, mem: "96 GB", memLoad: 18, disk: "4 TB · 2.9 TB free",
      diskLoad: 27, gpu: "NVIDIA RTX 4090 · 24 GB", gpuLoad: 3,
      description: "Image and video generation, and desktops for computer use.",
      labels: ["gpu=nvidia", "cuda=12.4"],
      signins: ["Claude · Max plan"], harnesses: ["Claude Code", "Computer use"], hosts: [], running: 0,
    },
    {
      id: "win-office", name: "win-office", role: "code", env: "dev", online: false, activity: "off",
      seen: "2h ago", os: "Windows 11 Pro 24H2", arch: "x86_64", daemon: "0.41.3", sandbox: false,
      cpu: "Intel i7-13700 · 16 cores", cpuLoad: 0, mem: "32 GB", memLoad: 0, disk: "1 TB · 420 GB free",
      diskLoad: 58, gpu: "Intel UHD 770", gpuLoad: 0,
      description: "Windows builds and the Excel add-in.",
      labels: ["os=windows"],
      signins: ["OpenAI · Pro plan"], harnesses: ["Codex"], hosts: [], running: 0,
    },
    {
      id: "nas-node", name: "nas-node", role: "capability", env: "prod", online: true, activity: "idle",
      seen: "now", os: "Debian 12", arch: "arm64", daemon: "0.42.0", sandbox: false,
      cpu: "ARM Cortex-A76 · 4 cores", cpuLoad: 9, mem: "8 GB", memLoad: 30, disk: "16 TB · 9 TB free",
      diskLoad: 44, gpu: "None", gpuLoad: 0,
      description: "Answers typed commands only: backups and media transcodes. Runs no agents.",
      labels: ["commands=backup.run,media.transcode"],
      signins: [], harnesses: [], hosts: [], running: 0,
    },
  ],
  pendingWorker: { name: "thinkpad-x1", os: "Fedora 41", arch: "x86_64" },

  roles: [
    { id: "computer", name: "Computer", what: "Runs coding agents and drives a desktop." },
    { id: "code", name: "Code", what: "Runs terminal coding agents only." },
    { id: "coordinator", name: "Coordinator", what: "Runs project coordinators only, no threads." },
    { id: "capability", name: "Capability", what: "Answers typed commands only. Never runs an agent." },
  ],

  files: {
    tree: [
      { path: "apps/landing/src/sections", dir: true, depth: 0 },
      { path: "Hero.tsx", mark: "M", depth: 1 },
      { path: "Pricing.tsx", mark: "M", depth: 1 },
      { path: "HeroVariants.tsx", mark: "U", depth: 1 },
      { path: "Footer.tsx", depth: 1 },
      { path: "apps/landing/src/styles", dir: true, depth: 0 },
      { path: "hero.css", mark: "M", depth: 1 },
      { path: "index.css", depth: 1 },
      { path: "package.json", depth: 0 },
      { path: "README.md", depth: 0 },
    ],
    body: {
      "Hero.tsx": [
        ["k", "export function "], ["f", "Hero"], ["p", "({ words }: { words: HeroWords }) {\n"],
        ["k", "  return "], ["p", "(\n"],
        ["p", '    <section className="hero">\n'],
        ["p", "      <h1>{words.headline}</h1>\n"],
        ["p", "      <p>{words.sub}</p>\n"],
        ["p", "      <HeroVariants at={useWidth()} />\n"],
        ["p", "    </section>\n  );\n}\n\n"],
        ["c", "// Every computer, one chat: the headline stays under eight words.\n"],
        ["k", "export const "], ["f", "words"], ["p", ": HeroWords = {\n"],
        ["p", '  headline: "Every computer, one chat.",\n'],
        ["p", '  sub: "Pair your machines once. Ask for work in one place.",\n};\n'],
      ],
    },
  },

  assets: [
    { id: "a1", name: "hero-desktop.png", kind: "image", size: "1.8 MB", dims: "2880 × 1620", by: "hero", at: "Today 10:42" },
    { id: "a2", name: "hero-loop.mp4", kind: "video", size: "24 MB", dims: "1920 × 1080 · 0:12", by: "hero", at: "Today 10:31" },
    { id: "a3", name: "lighthouse-mobile.png", kind: "image", size: "412 KB", dims: "1170 × 2532", by: "audit", at: "Today 09:58" },
    { id: "a4", name: "lighthouse-desktop.png", kind: "image", size: "530 KB", dims: "2560 × 1440", by: "audit", at: "Today 09:57" },
    { id: "a5", name: "pricing-v2.png", kind: "image", size: "940 KB", dims: "2880 × 1800", by: "pricing", at: "Yesterday" },
    { id: "a6", name: "walkthrough.mp4", kind: "video", size: "61 MB", dims: "1920 × 1080 · 0:48", by: "audit", at: "Yesterday" },
  ],

  connections: [
    {
      id: "github", name: "GitHub", group: "Connectors", what: "Repositories, pull requests and checks for every project.",
      envs: ["dev", "staging", "prod"], keys: ["GITHUB_APP_ID", "GITHUB_INSTALLATION", "GITHUB_PRIVATE_KEY"],
      usedBy: "3 projects", last: "2 min ago",
    },
    {
      id: "s3", name: "Asset bucket", group: "Connectors", what: "The S3 bucket each project's images and videos are kept in.",
      envs: ["dev", "staging", "prod"], keys: ["S3_ENDPOINT", "S3_BUCKET", "S3_ACCESS_KEY", "S3_SECRET_KEY"],
      usedBy: "3 projects", last: "8 min ago",
    },
    {
      id: "stripe", name: "Stripe", group: "Connectors", what: "Test-mode keys for the billing service. No live key is stored.",
      envs: ["dev", "staging"], keys: ["STRIPE_SECRET_KEY", "STRIPE_WEBHOOK_SECRET"],
      usedBy: "Billing service", last: "Yesterday",
    },
  ],

  usage: {
    meters: [
      { name: "Claude · Max plan", used: 62, window: "5 hour window", reset: "Resets 16:40", running: 2, on: ["mac-studio", "build-linux-01", "gpu-box"] },
      { name: "Claude · weekly", used: 31, window: "7 day window", reset: "Resets Monday", running: 2, on: ["mac-studio", "build-linux-01", "gpu-box"] },
      { name: "OpenAI · Pro plan", used: 18, window: "5 hour window", reset: "Resets 15:10", running: 1, on: ["mac-studio", "win-office"] },
      { name: "OpenAI · API key", used: 21, window: "$4.20 of $20 today", reset: "Resets at midnight", running: 0, on: ["build-linux-01"] },
    ],
  },

  schedules: {
    landing: [
      { name: "Weekly Lighthouse audit", when: "Every Monday 09:00", next: "Mon 09:00", last: "passed 6 days ago" },
      { name: "Check for broken links", when: "Every day 07:00", next: "Tomorrow 07:00", last: "passed today" },
    ],
    billing: [
      { name: "Reconcile yesterday's invoices", when: "Every day 02:00", next: "Tomorrow 02:00", last: "failed today", paused: true },
    ],
  },
};
