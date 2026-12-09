// Builders and a faked code host for the Git pages: one pull request with its files and checks, or a thread's work.
import {
  type ChangedFile,
  ChangedFileSchema,
  type ChangedFilesSchema,
  type CheckRunSchema,
  type PullRequestSchema,
} from "@app/protocol";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { FakeClient } from "./fakeClient.ts";

export const patch = ["@@ -1,3 +1,3 @@ fn main", " keep", "-old one", "-old two", "+new one", " tail"].join(
  "\n",
);

export function changedFile(over: MessageInitShape<typeof ChangedFileSchema> = {}): ChangedFile {
  return create(ChangedFileSchema, {
    path: "src/app/main.ts",
    status: "modified",
    additions: 1,
    deletions: 2,
    patch,
    ...over,
  });
}

export const pullRequest = (
  over: MessageInitShape<typeof PullRequestSchema> = {},
): MessageInitShape<typeof PullRequestSchema> => ({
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
  project: "p1",
  checkedMs: 5n,
  ...over,
});

export interface Host {
  pull?: MessageInitShape<typeof PullRequestSchema>;
  files?: MessageInitShape<typeof ChangedFileSchema>[];
  checks?: MessageInitShape<typeof CheckRunSchema>[];
  denied?: boolean;
  work?: MessageInitShape<typeof ChangedFilesSchema>;
}

/** A client whose code host answers prGet, prFiles (one page), prChecks and threadDiff. */
export function gitClient(host: Host = {}): FakeClient {
  return new FakeClient()
    .on("prGet", () => ({ case: "pullRequest", value: pullRequest(host.pull) }))
    .on("prFiles", () => ({
      case: "changedFiles",
      value: {
        files: host.files ?? [changedFile(), changedFile({ path: "README.md", patch: "@@ -1 +1 @@\n+hi" })],
      },
    }))
    .on("prChecks", () => ({
      case: "checkRuns",
      value: { checks: host.checks ?? [], denied: host.denied ?? false },
    }))
    .on("threadDiff", () => ({
      case: "changedFiles",
      value: {
        files: [changedFile()],
        source: "live",
        machineName: "Studio",
        machineOnline: true,
        branch: "work/fix-login",
        additions: 1,
        deletions: 2,
        ...host.work,
      },
    }));
}
