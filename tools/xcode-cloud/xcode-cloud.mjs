#!/usr/bin/env node
// Xcode Cloud through the App Store Connect API, with no dependencies. Reads ASC_KEY_ID, ASC_ISSUER_ID and the key
// itself from ASC_KEY_P8 (PEM) or ASC_KEY_P8_BASE64.
//
//   xcode-cloud.mjs list                          products, workflows, Xcode versions
//   xcode-cloud.mjs setup [mac]                   create or update the "UI tests" workflow (manual start, any branch),
//                                                 or with mac the separate "Mac UI tests" workflow
//   xcode-cloud.mjs run <branch> [out-dir] [mac]  start that workflow on a branch, wait, print the results, save the
//                                                 result bundle and logs into out-dir
import { createSign } from "node:crypto";
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const API = "https://api.appstoreconnect.apple.com";
const PHONE = /^iPhone 17 Pro$/;
// The iPhone and the Mac each have their own workflow, so setting one up never touches the other.
const workflowName = (platform) => (platform === "mac" ? "Mac UI tests" : "UI tests");

function key() {
  const pem = process.env.ASC_KEY_P8 || Buffer.from(process.env.ASC_KEY_P8_BASE64 || "", "base64").toString();
  if (!pem || !process.env.ASC_KEY_ID || !process.env.ASC_ISSUER_ID) throw new Error("ASC_KEY_ID, ASC_ISSUER_ID and ASC_KEY_P8 are needed");
  return pem;
}

let token = { value: "", exp: 0 };
function jwt() {
  const now = Math.floor(Date.now() / 1000);
  if (token.exp - 60 > now) return token.value;
  const b64 = (o) => Buffer.from(JSON.stringify(o)).toString("base64url");
  const head = b64({ alg: "ES256", kid: process.env.ASC_KEY_ID, typ: "JWT" });
  const body = b64({ iss: process.env.ASC_ISSUER_ID, iat: now, exp: now + 1100, aud: "appstoreconnect-v1" });
  const sig = createSign("SHA256").update(`${head}.${body}`).sign({ key: key(), dsaEncoding: "ieee-p1363" }).toString("base64url");
  token = { value: `${head}.${body}.${sig}`, exp: now + 1100 };
  return token.value;
}

async function api(path, { method = "GET", body } = {}) {
  for (let i = 0; ; i++) {
    let res;
    try {
      res = await fetch(path.startsWith("http") ? path : API + path, {
        method,
        headers: { Authorization: `Bearer ${jwt()}`, "Content-Type": "application/json" },
        body: body ? JSON.stringify(body) : undefined,
      });
    } catch (e) {
      if (i >= 6) throw e;
      await sleep(10000 * (i + 1));
      continue;
    }
    if (res.status >= 500 && i < 4) {
      await sleep(5000 * (i + 1));
      continue;
    }
    const text = await res.text();
    if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${text.slice(0, 1500)}`);
    return text ? JSON.parse(text) : {};
  }
}

async function all(path) {
  const out = [];
  let next = path;
  while (next) {
    const page = await api(next);
    out.push(...page.data);
    next = page.links?.next;
  }
  return out;
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function product() {
  const ps = await all("/v1/ciProducts?limit=50");
  if (ps.length !== 1) throw new Error(`expected one Xcode Cloud product, found ${ps.map((p) => p.attributes.name).join(", ") || "none"}`);
  const p = ps[0];
  const repos = await all(`/v1/ciProducts/${p.id}/primaryRepositories?limit=10`).catch(() => []);
  return { id: p.id, name: p.attributes.name, repo: repos[0]?.id };
}

async function workflows(p) {
  return all(`/v1/ciProducts/${p.id}/workflows?limit=50&include=xcodeVersion,macOsVersion,repository`).catch(() =>
    all(`/v1/ciProducts/${p.id}/workflows?limit=50`),
  );
}

async function list() {
  const p = await product();
  console.log(`product ${p.name} ${p.id} repo ${p.repo}`);
  for (const w of await workflows(p)) {
    const a = w.attributes;
    console.log(`workflow ${a.name} ${w.id} enabled=${a.isEnabled} container=${a.containerFilePath}`);
    console.log(`  xcode ${w.relationships.xcodeVersion?.data?.id} macos ${w.relationships.macOsVersion?.data?.id}`);
    console.log(`  actions ${JSON.stringify(a.actions)}`);
  }
  for (const x of await all("/v1/ciXcodeVersions?limit=50&include=macOsVersions").catch(() => all("/v1/ciXcodeVersions?limit=50"))) {
    const phones = (x.attributes.testDestinations || []).filter((d) => PHONE.test(d.deviceTypeName));
    console.log(`xcode ${x.attributes.version} ${x.id} macos ${(x.relationships.macOsVersions?.data || []).map((m) => m.id).join(",")}`);
    const macs = (x.attributes.testDestinations || []).filter((d) => d.kind === "MAC");
    for (const d of [...phones, ...macs]) console.log(`  ${d.deviceTypeName} ${d.deviceTypeIdentifier} ${d.kind} ${(d.availableRuntimes || []).map((r) => r.runtimeName + "=" + r.runtimeIdentifier).join(" ")}`);
  }
}

// The iPhone simulator the tests run on, from what this Xcode offers.
function phoneDestination(xcode) {
  const dest = (xcode.data.attributes.testDestinations || []).find((d) => PHONE.test(d.deviceTypeName));
  if (!dest) throw new Error(`Xcode ${xcode.data.attributes.version} lists no ${PHONE}`);
  const runtime = dest.availableRuntimes.find((r) => /SimRuntime\.iOS-\d+-\d+$/.test(r.runtimeIdentifier)) || dest.availableRuntimes[0];
  return {
    deviceTypeName: dest.deviceTypeName,
    deviceTypeIdentifier: dest.deviceTypeIdentifier,
    runtimeName: runtime.runtimeName,
    runtimeIdentifier: runtime.runtimeIdentifier,
    kind: dest.kind,
  };
}

// The Mac the build runs on is also where its tests run.
function macDestination(xcode) {
  const dest = (xcode.data.attributes.testDestinations || []).find((d) => d.kind === "MAC");
  const runtime = dest?.availableRuntimes?.[0];
  return {
    deviceTypeName: dest?.deviceTypeName || "Mac",
    deviceTypeIdentifier: dest?.deviceTypeIdentifier || "mac",
    runtimeName: runtime?.runtimeName || "Same As Selected macOS Version",
    runtimeIdentifier: runtime?.runtimeIdentifier || "builder",
    kind: "MAC",
  };
}

async function setup(platform) {
  const WORKFLOW = workflowName(platform);
  const mac = platform === "mac";
  const p = await product();
  const ws = await workflows(p);
  const base = ws.find((w) => !["UI tests", "Mac UI tests"].includes(w.attributes.name) && w.attributes.containerFilePath);
  if (!base) throw new Error("no existing workflow to copy the project, Xcode and macOS from");
  const xcodeId = base.relationships.xcodeVersion.data.id;
  const xcode = await api(`/v1/ciXcodeVersions/${xcodeId}`);
  const attributes = {
    name: WORKFLOW,
    description: mac
      ? "End-to-end UI tests and design-review screenshots of the Mac app. Started by apple.yml only."
      : "End-to-end UI tests and design-review screenshots on one iPhone simulator. Started by apple.yml only.",
    isEnabled: true,
    clean: false,
    containerFilePath: base.attributes.containerFilePath,
    manualBranchStartCondition: { source: { isAllMatch: true } },
    actions: [
      {
        name: mac ? "Test - Mac" : "Test - iPhone",
        actionType: "TEST",
        scheme: mac ? "AppMac" : "App",
        platform: mac ? "MACOS" : "IOS",
        isRequiredToPass: true,
        testConfiguration: {
          kind: "USE_SCHEME_SETTINGS",
          testDestinations: [mac ? macDestination(xcode) : phoneDestination(xcode)],
        },
      },
    ],
  };
  const rel = {
    xcodeVersion: { data: { type: "ciXcodeVersions", id: xcodeId } },
    macOsVersion: { data: { type: "ciMacOsVersions", id: base.relationships.macOsVersion.data.id } },
  };
  const have = ws.find((w) => w.attributes.name === WORKFLOW);
  if (have) {
    await api(`/v1/ciWorkflows/${have.id}`, { method: "PATCH", body: { data: { type: "ciWorkflows", id: have.id, attributes, relationships: rel } } });
    console.log(`updated ${WORKFLOW} ${have.id}`);
    return have.id;
  }
  const repo = base.relationships.repository?.data?.id || p.repo;
  const made = await api("/v1/ciWorkflows", {
    method: "POST",
    body: {
      data: {
        type: "ciWorkflows",
        attributes,
        relationships: { ...rel, product: { data: { type: "ciProducts", id: p.id } }, repository: { data: { type: "scmRepositories", id: repo } } },
      },
    },
  });
  console.log(`created ${WORKFLOW} ${made.data.id}`);
  return made.data.id;
}

async function gitRef(repo, branch) {
  for (let i = 0; i < 30; i++) {
    const refs = await all(`/v1/scmRepositories/${repo}/gitReferences?limit=200`);
    const r = refs.find((g) => g.attributes.canonicalName === `refs/heads/${branch}` && !g.attributes.isDeleted);
    if (r) return r.id;
    await sleep(10000);
  }
  throw new Error(`Xcode Cloud does not see the branch ${branch}`);
}

async function run(branch, out, platform) {
  const WORKFLOW = workflowName(platform);
  const p = await product();
  const w = (await workflows(p)).find((x) => x.attributes.name === WORKFLOW);
  if (!w) throw new Error(`no "${WORKFLOW}" workflow: run setup first`);
  const repo = w.relationships.repository?.data?.id || p.repo;
  const ref = await gitRef(repo, branch);
  const made = await api("/v1/ciBuildRuns", {
    method: "POST",
    body: {
      data: {
        type: "ciBuildRuns",
        attributes: { clean: false },
        relationships: { workflow: { data: { type: "ciWorkflows", id: w.id } }, sourceBranchOrTag: { data: { type: "scmGitReferences", id: ref } } },
      },
    },
  });
  const id = made.data.id;
  console.log(`build ${made.data.attributes.number} (${id}) on ${branch}`);
  let b = made.data;
  let last = "";
  const started = Date.now();
  while (b.attributes.executionProgress !== "COMPLETE") {
    if (Date.now() - started > 150 * 60 * 1000) throw new Error("build did not finish in 150 minutes");
    await sleep(30000);
    b = (await api(`/v1/ciBuildRuns/${id}`)).data;
    const now = b.attributes.executionProgress;
    if (now !== last) console.log(`${new Date().toISOString()} ${now}`);
    last = now;
  }
  console.log(`build ${b.attributes.number}: ${b.attributes.completionStatus}`);
  let ok = b.attributes.completionStatus === "SUCCEEDED";
  if (out) mkdirSync(out, { recursive: true });
  for (const a of await all(`/v1/ciBuildRuns/${id}/actions`)) {
    console.log(`action ${a.attributes.name}: ${a.attributes.completionStatus} ${JSON.stringify(a.attributes.issueCounts || {})}`);
    for (const is of await all(`/v1/ciBuildActions/${a.id}/issues?limit=200`).catch(() => [])) {
      const at = is.attributes;
      console.log(`  ${at.issueType}: ${at.message}${at.fileSource ? ` (${at.fileSource.path}:${at.fileSource.lineNumber})` : ""}`);
    }
    for (const t of await all(`/v1/ciBuildActions/${a.id}/testResults?limit=200`).catch(() => [])) {
      const at = t.attributes;
      console.log(`  Test Case ${at.className}/${at.name} ${at.status}${at.message ? `: ${at.message}` : ""}`);
      if (at.status === "FAILURE") ok = false;
    }
    if (!out) continue;
    for (const f of await all(`/v1/ciBuildActions/${a.id}/artifacts?limit=50`)) {
      const at = f.attributes;
      if (!["RESULT_BUNDLE", "LOG_BUNDLE"].includes(at.fileType)) continue;
      const res = await fetch(at.downloadUrl);
      if (!res.ok) throw new Error(`download ${at.fileName}: ${res.status}`);
      writeFileSync(join(out, at.fileName), Buffer.from(await res.arrayBuffer()));
      console.log(`  saved ${at.fileName} (${at.fileType}, ${at.fileSize} bytes)`);
    }
  }
  return ok;
}

const [cmd, ...args] = process.argv.slice(2);
try {
  if (cmd === "list") await list();
  else if (cmd === "setup") await setup(args[0]);
  else if (cmd === "run") process.exitCode = (await run(args[0], args[1], args[2])) ? 0 : 1;
  else {
    console.error("usage: xcode-cloud.mjs list | setup [mac] | run <branch> [out-dir] [mac]");
    process.exitCode = 2;
  }
} catch (e) {
  console.error(e.message);
  process.exitCode = 1;
}
