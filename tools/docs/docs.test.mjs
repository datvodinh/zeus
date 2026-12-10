import assert from "node:assert/strict";
import { join } from "node:path";
import { test } from "node:test";
import { repo } from "../testkit/fixture.mjs";

function check(pages) {
  const r = repo(pages);
  r.tool("docs/docs.mjs");
  r.git("add", "-A");
  const out = r.run(process.execPath, [join(r.dir, "tools/docs/docs.mjs")]);
  return { ...out, problems: out.stderr.split("\n").filter(Boolean) };
}

function passes(pages) {
  const out = check(pages);
  assert.equal(out.code, 0, out.out);
  assert.deepEqual(out.problems, []);
  return out;
}

function refuses(pages, ...problems) {
  const out = check(pages);
  assert.equal(out.code, 1, out.out);
  assert.deepEqual(out.problems, problems);
  assert.match(out.stdout, new RegExp(`${problems.length} problems$`, "m"));
}

test("pages whose links all resolve pass, and the summary counts pages and diagrams", () => {
  const out = passes({
    "README.md":
      "# Repo\n\nSee [docs](docs/README.md), [a folder](docs/), [code](broker/main.go) and [up](#repo).\n",
    "docs/README.md":
      '# Docs\n\n[back](../README.md#repo) ![shot](readme/shot.png "The app")\n\n```mermaid\ngraph TD; a-->b\n```\n',
    "docs/readme/shot.png": "x",
    "broker/main.go": "package main\n",
  });
  assert.equal(out.stdout, "2 pages, 1 diagrams, 0 problems\n");
});

test("a link to a missing file is reported with its page and line", () => {
  refuses(
    { "docs/a.md": "# A\n\ntext\n[gone](gone.md) and ![shot](shots/x.png)\n[up](../nowhere/)\n" },
    "docs/a.md:4 link to a missing file: gone.md",
    "docs/a.md:4 link to a missing file: shots/x.png",
    "docs/a.md:5 link to a missing file: ../nowhere/",
  );
});

test("a link resolves from the page's own folder, not from the root", () => {
  refuses(
    { "docs/a.md": "[b](docs/b.md)\n[b](b.md)\n", "docs/b.md": "# B\n" },
    "docs/a.md:1 link to a missing file: docs/b.md",
  );
});

test("a link to a heading the target page lacks is reported", () => {
  refuses(
    {
      "docs/a.md": "# A\n\n[one](b.md#setup) [two](b.md#set-up) [here](#a) [nowhere](#b)\n",
      "docs/b.md": "# B\n\n## Set up\n",
    },
    "docs/a.md:3 link to a missing heading: b.md#setup",
    "docs/a.md:3 link to a missing heading: #b",
  );
});

test("heading anchors follow GitHub: lower case, punctuation dropped, repeats numbered, code kept", () => {
  const target = [
    "# Why it is built this way",
    "## What's `mise run check`?",
    "## Lanes & [links](a.md)",
    "## Setup",
    "## Setup",
    "```sh",
    "# not a heading",
    "```",
  ].join("\n");
  const anchors = ["why-it-is-built-this-way", "whats-mise-run-check", "lanes--links", "setup", "setup-1"];
  passes({ "a.md": anchors.map((a) => `[x](b.md#${a})`).join("\n"), "b.md": target });
  refuses(
    { "a.md": "[x](b.md#setup-2) [y](b.md#not-a-heading)\n", "b.md": target },
    "a.md:1 link to a missing heading: b.md#setup-2",
    "a.md:1 link to a missing heading: b.md#not-a-heading",
  );
});

test("an address with a scheme is never checked", () => {
  passes({ "a.md": "[web](https://example.com/x#y) [mail](mailto:a@example.com) [app](app://thread/1)\n" });
});

test("a link inside a code block or code span is not a link", () => {
  passes({
    "a.md":
      "`[x](gone.md)` and ``[y](gone.md) ` ``\n\n```md\n[z](gone.md)\n<placeholder>\n```\n\n~~~\n[w](gone.md)\n~~~\n",
  });
});

test("text in angle brackets that GitHub drops is reported with the fix", () => {
  refuses(
    { "a.md": "# A\n\nRun `x <name>` then docs/projects/<name>/ with <YOUR-KEY> set.\n" },
    "a.md:3 <name> is dropped by GitHub: write \\<name\\> or put it in backticks",
    "a.md:3 <YOUR-KEY> is dropped by GitHub: write \\<YOUR-KEY\\> or put it in backticks",
  );
});

test("the HTML GitHub keeps, an escaped bracket and a comparison are fine", () => {
  passes({
    "a.md": [
      "line<br>break <kbd>K</kbd> H<sub>2</sub>O x<sup>2</sup>",
      "<details><summary>More</summary>",
      '<p><a href="b.md"><img src="x.png"></a></p><div align="center">x</div>',
      '<picture><source srcset="x.png"></picture></details>',
      "docs/projects/\\<name\\>/ and a < b > c and 1 <2",
      "<BR>",
    ].join("\n"),
  });
});

test("a frozen page keeps its dead links but not its dropped text", () => {
  refuses(
    {
      "docs/audits/2026-01-01-x.md": "[gone](gone.md) <thing>\n",
      "docs/projects/finished/p/plan.md": "[gone](gone.md)\n",
      "docs/audits/README.md": "[gone](gone.md)\n",
      "docs/projects/finished/README.md": "[gone](gone.md)\n",
      "docs/projects/open/plan.md": "[gone](gone.md)\n",
    },
    "docs/audits/2026-01-01-x.md:1 <thing> is dropped by GitHub: write \\<thing\\> or put it in backticks",
    "docs/audits/README.md:1 link to a missing file: gone.md",
    "docs/projects/finished/README.md:1 link to a missing file: gone.md",
    "docs/projects/open/plan.md:1 link to a missing file: gone.md",
  );
});

test("only tracked Markdown pages are read", () => {
  const r = repo({ "a.md": "# A\n", "notes.txt": "[gone](gone.md) <x>\n" });
  r.tool("docs/docs.mjs");
  r.git("add", "-A");
  r.write({ "draft.md": "[gone](gone.md)\n" });
  const out = r.run(process.execPath, [join(r.dir, "tools/docs/docs.mjs")]);
  assert.equal(out.out, "1 pages, 0 diagrams, 0 problems\n");
  assert.equal(out.code, 0);
});

test("a repository with no pages passes", () => {
  assert.equal(passes({ "broker/main.go": "package main\n" }).stdout, "0 pages, 0 diagrams, 0 problems\n");
});

const FRAMES = "proto/protocol/v1/frames.proto";
const PROTOCOL = "docs/product/infrastructure/protocol.md";
const frames =
  "message Request {\n  string id = 1;\n  oneof params {\n    // app\n    ChatSend chat_send = 14;\n    BackupKeySet backup_key_set = 154;\n  }\n}\nmessage Response {\n  oneof result {\n    Ok done = 9;\n  }\n}\n";

test("every request in frames.proto is named in protocol.md", () => {
  passes({ [FRAMES]: frames, [PROTOCOL]: "# Protocol\n\n| `chat.send` | `backup.key_set` |\n" });
});

test("a request protocol.md does not name is reported", () => {
  refuses(
    { [FRAMES]: frames, [PROTOCOL]: "# Protocol\n\n`chat.send`, and backup.key_set outside code\n" },
    `${PROTOCOL} does not name the request \`backup.key_set\` (${FRAMES})`,
  );
});
