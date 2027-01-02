package coordinator

import (
	m "example.com/app/shared/common/mcpstdio"
)

// Tools are the coordinator's MCP tools. The coordinator holds no secrets and cannot approve anything.
func Tools() []m.Tool {
	needs := m.Obj(map[string]any{
		"kind":        m.Str("computer | code | capability"),
		"os":          m.Str("macos | linux | windows, empty for any"),
		"apps":        m.Arr(m.Str("app"), "apps the computer must have"),
		"real_screen": m.Bool("kind computer: work on the machine's own screen, for an app or a sign-in that is only there. Leave it out otherwise: the thread then gets a desktop of its own where the machine can give one"),
		"repo":        m.Str("repository name"),
		"secrets":     m.Arr(m.Str("secret name"), "secrets the work needs"),
		"prefer":      m.Arr(m.Str("machine name"), "preferred computers, e.g. from an @mention"),
	})
	schedule := map[string]any{
		"id":        m.Str("schedule id (update only)"),
		"name":      m.Str("short name, e.g. Nightly invoice sync"),
		"kind":      m.Str("script | agent"),
		"cron":      m.Str("5-field cron in tz, e.g. 0 2 * * * (one of cron, every, at)"),
		"every":     m.Str("interval like 15m or 6h"),
		"at":        m.Str("RFC 3339 time for a single run"),
		"tz":        m.Str("IANA zone; default the workspace zone"),
		"run":       m.Str("script: the command or script path, run in the repo"),
		"goal":      m.Str("agent: the brief for each run's thread"),
		"machine":   m.Str("pin to a machine name (optional)"),
		"secrets":   m.Arr(m.Str("credential name"), "secrets the run may lease"),
		"egress":    m.Arr(m.Str("host glob"), "hosts it may reach"),
		"commands":  m.Arr(m.Str("command"), "commands it may run"),
		"overlap":   m.Str("skip | queue | replace | allow (default skip)"),
		"catchup":   m.Str("none | latest:1h | all:6h (default latest:1h)"),
		"retries":   m.Num("retries on infrastructure failure (default 2)"),
		"timeout_s": m.Num("time limit in seconds (default 600)"),
		"runtime":   m.Str("scripts: sandbox to run only where the computer has one (default: a sandbox where it has one)"),
		"notify":    m.Str("always | on_failure | never (default on_failure)"),
	}
	return []m.Tool{
		{
			Name: "post_message", Description: "Post a message in the project chat that points at threads (thread_refs) or shows what they made (files, artifacts). Your plain text is already your reply; a message that shows files or artifacts is your reply too, so write nothing after it.",
			Schema: m.Obj(map[string]any{
				"text": m.Str("markdown"), "thread_refs": m.Arr(m.Str("thread id"), "threads this message is about"),
				"files":     m.Arr(m.Str("path in the project's files"), "files to show as cards under the message"),
				"artifacts": m.Arr(m.Str("artifact name, as the thread reported it"), "artifacts threads published, shown as cards under the message at their live version"),
			}, "text"),
		},
		{
			Name: "start_thread", Description: "Start a thread for a piece of work. The broker picks the computer from needs; you never pick one. The thread's page opens on the person's own message and your brief, and its agent reads both.",
			Schema: m.Obj(map[string]any{
				"title": m.Str("3-6 words, verb first"), "goal": m.Str("the full brief for the worker"), "needs": needs,
				"harness": m.Str("optional harness, e.g. claude-code"), "model": m.Str("optional model"),
				"messages": m.Arr(m.Str("message id from the chat"), "the person's messages this thread is for, when it is more than the one you are answering; default that one"),
			}, "title", "goal"),
		},
		{
			Name: "forward_message", Description: "Pass the person's chat message to the thread it belongs to, word for word; both places show it as forwarded. Use it instead of retelling their words.",
			Schema: m.Obj(map[string]any{"message": m.Str("the message id from the chat"), "thread": m.Str("thread id")}, "message", "thread"),
		},
		{
			Name: "react", Description: "React to a message instead of a reply that would only say OK: 👀 seen and starting, 👍 done with nothing to add. Never in place of an answer.",
			Schema: m.Obj(map[string]any{"emoji": m.Str("one of 👍 ❤️ ⚠️ 🎉 👀"), "message": m.Str("message id; default the person's latest message")}, "emoji"),
		},
		{
			Name: "message_thread", Description: "Send a thread a message. Between turns it wakes the thread; a resolved thread reopens. steer puts it into the running turn now.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id"), "text": m.Str("message"), "steer": map[string]any{"type": "boolean", "description": "interrupt the running turn with this message"}}, "thread", "text"),
		},
		{
			Name: "list_threads", Description: "The project's threads as they are now: state, agent, model and machine, whether the agent is alive (or why not), when it did something last, and the latest line.",
			Schema: m.Obj(map[string]any{"state": m.Str("optional filter: working | needs_you | review_ready | done | failed | paused")}),
		},
		{
			Name: "read_thread", Description: "Read a thread's messages, tools and checklist.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id"), "since": m.Num("only after this seq")}, "thread"),
		},
		{
			Name: "list_projects", Description: "List the person's other projects by id, name and repository, to find the one a message is for.",
			Schema: m.Obj(map[string]any{}),
		},
		{
			Name: "message_project", Description: "Send a message to the coordinator of another of the person's projects, when work here needs something from there or changes something there. It shows in that project's chat under this project's name and reads there as information, never as the person's word. When that project's computer is away the answer says held: the message waits and goes when the computer is back, within 7 days. Not for chatting: a few messages, then tell the person where it stands.",
			Schema: m.Obj(map[string]any{"project": m.Str("project id from list_projects"), "text": m.Str("the message, complete on its own")}, "project", "text"),
		},
		{
			Name: "request_decision", Description: "Put a choice in front of the person: a question panel in the chat and their Inbox, answered on either. Recommend one option. Only for a choice that changes the goal or something only they know.",
			Schema: m.Obj(map[string]any{"question": m.Str("question"), "options": m.Arr(m.Str("option"), "2-4 options"), "recommended": m.Num("index of the recommended option")}, "question", "options"),
		},
		{
			Name: "set_thread_model", Description: "Change a thread's model to one its agent's CLI lists; a model it does not list is refused. The thread keeps its agent: only the person moves it to another, by the model in its message box.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id"), "model": m.Str("model")}, "thread", "model"),
		},
		{
			Name: "resolve_thread", Description: "Mark a thread done when its goal is met and nothing is left for anyone. Its process closes.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id")}, "thread"),
		},
		{
			Name: "merge_pull_request", Description: "Merge a thread's pull request into the project's integration branch, without asking anyone. Only into the integration branch: the default branch is the person's. A pull request that changes .zeus/ is refused: memory and project files change only through proposals. On a conflict, ask the thread that opened it to merge the integration branch into its branch, resolve and push, then merge again.",
			Schema: m.Obj(map[string]any{"number": m.Num("pull request number"), "repo": m.Str("owner/name; the project's repository when empty")}, "number"),
		},
		{
			Name: "pull_request_files", Description: "What a thread's pull request changes: each file with its status, line counts and patch (cut short). Read it before you merge.",
			Schema: m.Obj(map[string]any{"number": m.Num("pull request number"), "repo": m.Str("owner/name; the project's repository when empty"), "page": m.Num("next_page from the last call")}, "number"),
		},
		{
			Name: "reopen_thread", Description: "Reopen a resolved thread; the next message to it resumes from where it stopped.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id")}, "thread"),
		},
		{
			Name: "resume_thread", Description: "Place a paused or failed thread again.",
			Schema: m.Obj(map[string]any{"thread": m.Str("thread id")}, "thread"),
		},
		{
			Name: "memory_search", Description: "Search project memory: every word must appear in an entry's subject or text, like grep.",
			Schema: m.Obj(map[string]any{
				"query": m.Str("words to match"), "kinds": m.Arr(m.Str("fact | decision | rule | preference | commitment | pointer | lesson"), "only these kinds"),
				"subject": m.Str("only this subject"), "include_history": m.Bool("also superseded entries"), "limit": m.Num("default 10"),
			}),
		},
		{
			Name: "memory_get", Description: "One memory entry with its earlier versions, or a subject's active entries.",
			Schema: m.Obj(map[string]any{"id": m.Str("entry id"), "subject": m.Str("subject")}),
		},
		{
			Name: "memory_write", Description: "Add or edit a memory entry (one short fact, decision, preference, commitment, pointer or lesson; under 600 characters, never secrets). With id it edits that entry: pass if_version from what you read, a conflict returns the current entry. Rules need cite: the id of the person's chat message that says it. Each entry is a file in the project's repository, .zeus/memory/<kind>/<slug>.md, committed for you.",
			Schema: m.Obj(map[string]any{
				"text": m.Str("the entry"), "kind": m.Str("fact | decision | rule | preference | commitment | pointer | lesson (default fact)"),
				"subject": m.Str("short topic, e.g. checkout"), "id": m.Str("entry to edit"), "if_version": m.Num("version you read"),
				"pinned": m.Bool("always in the brief (max 40)"),
				"cite":   m.Str("the person's chat message id"), "expires_at": m.Str("when it stops applying: RFC 3339, or 2026-11-27 09:00 in the person's time zone"),
				"due": m.Str("commitments: when it is due (same forms); you are woken then with commitment.due"), "done": m.Bool("with id: the commitment is kept"),
				"path": m.Str("older form of subject"),
			}),
		},
		{
			Name: "memory_review", Description: "Accept, merge or reject a memory entry a thread proposed, or show, accept (keep) or reject (put back) a memory file someone changed on the branch outside the app. Proposals are listed in your context and in the wake that ends a thread's turn (proposals); changed files (hold_ ids) in your context and in memory.changed. Accepted, the entry is active and committed for you. Nobody else is asked about a changed file, and one left a week is put back. Keeping a change to a rule needs cite.",
			Schema: m.Obj(map[string]any{
				"id": m.Str("proposal id, or a changed file's hold_ id"), "action": m.Str("accept | merge | reject; show for a changed file"),
				"into": m.Str("merge: the entry to keep"), "text": m.Str("merge: the merged wording"),
				"cite": m.Str("accepting a change to a rule: the person's chat message id that says to"),
			}, "id", "action"),
		},
		{
			Name: "memory_supersede", Description: "Replace an entry that is no longer true. The old one is kept as history.",
			Schema: m.Obj(map[string]any{"id": m.Str("entry id"), "text": m.Str("what is true now"), "reason": m.Str("why it changed")}, "id", "text"),
		},
		{
			Name: "memory_read", Description: "Older form: read a memory subject by path, or list subjects.",
			Schema: m.Obj(map[string]any{"path": m.Str("subject")}),
		},
		{
			Name: "files_list", Description: "The project's files: one folder every thread shares (memory/ and README.md are rendered from memory and the list).",
			Schema: m.Obj(map[string]any{"prefix": m.Str("only paths under this, e.g. notes/ (.trash/ lists deleted files)")}),
		},
		{Name: "files_read", Description: "Read a text file from the project's files (up to 100 KB).", Schema: m.Obj(map[string]any{"path": m.Str("e.g. notes/plan.md")}, "path")},
		{
			Name: "files_write", Description: "Write a short note (up to 4 KB) into the project's files; a project with a repository commits it to .zeus/files/ on the integration branch, and every thread sees it from its next turn. Documents are thread work, which threads propose. Never secrets.",
			Schema: m.Obj(map[string]any{"path": m.Str("e.g. notes/plan.md"), "text": m.Str("the whole file"), "if_version": m.Num("version you read; a newer one keeps both")}, "path", "text"),
		},
		{
			Name: "files_review", Description: "Show, accept or reject files threads proposed for the project's files: listed in your context and in the wake that ends a thread's turn (file_proposals). show gives a diff against the current version. An accepted proposal is written and committed for you; one made from an older version than the file has now is stale: nothing is written, and you get its text to merge yourself with files_write or to send back to the thread.",
			Schema: m.Obj(map[string]any{"ids": m.Str("proposal ids, separated by spaces"), "action": m.Str("show | accept | reject"), "note": m.Str("reject: why, kept with the proposal")}, "ids", "action"),
		},
		{Name: "files_delete", Description: "Move a file to .trash/ in the project's files.", Schema: m.Obj(map[string]any{"path": m.Str("the file")}, "path")},
		{
			Name: "artifact_review", Description: "Show, accept or reject a version a thread proposed for another thread's artifact; the wake names the proposal. show compares it with the live version (files added, changed and removed, the entry's diff). Accepted, it is the next version, as the thread that proposed it made it; one made from an older version than the live one is never accepted, and that thread is asked to make its change again. The thread hears your answer either way. You decide; you never make or change an artifact.",
			Schema: m.Obj(map[string]any{"proposal": m.Str("the proposal's id"), "action": m.Str("show | accept | reject"), "note": m.Str("reject: why, for the thread that proposed it")}, "proposal", "action"),
		},
		{
			Name: "artifact_retract", Description: "Take an artifact off every app, only when the person asks: its versions, comments and proposals go, and its folder is deleted from the project's repository, whose history keeps it. It cannot be undone from the apps.",
			Schema: m.Obj(map[string]any{"artifact": m.Str("its name"), "reason": m.Str("what the person asked, in their words")}, "artifact", "reason"),
		},
		{
			Name: "files_search", Description: "Search the project's text files like grep: lines holding every word, case-insensitive.",
			Schema: m.Obj(map[string]any{"query": m.Str("words"), "prefix": m.Str("only paths under this")}, "query"),
		},
		{Name: "usage", Description: "Subscription and API usage, limits and spend.", Schema: m.Obj(map[string]any{})},
		{Name: "fleet", Description: "Your machines as they are now and how this project stands with each (access: always, once or ask): online, or for how long away. For one the project may use also its agents (each with what keeps a thread from starting with it there), how many threads run there and how many more fit, which of this project's do, role, apps, what you wrote of it (description, labels) and its hardware.", Schema: m.Obj(map[string]any{})},
		{
			Name: "request_machine", Description: "Ask the person to let this project use computers whose access is ask: a prompt in the chat and their Inbox with Allow Once (one thread), Always Allow (this project) and Don't Allow. Only when the work needs that computer; a thread that fits nowhere else asks by itself. After a Don't Allow, do not ask for it again unless the person brings it up.",
			Schema: m.Obj(map[string]any{"machines": m.Arr(m.Str("machine name"), "1 to 4 names, as fleet names them")}, "machines"),
		},
		{
			Name: "request_repository", Description: "Ask the person to let this project's agents read other GitHub repositories, private submodules too: one prompt in the chat and their Inbox, with Allow and Don't Allow, for all you name. They are only read: a push still goes only to the project's own repository. Name every one the work needs in one call, nested submodules included. A public one needs no permission. skipped says why one is not asked for; one the GitHub App does not reach needs the person to give the App access on GitHub first. After a Don't Allow, do not ask for it again unless the person brings it up.",
			Schema: m.Obj(map[string]any{
				"repositories": m.Arr(m.Str("owner/name"), "1 to 50 repositories"),
				"why":          m.Str("what the work needs them for, in one short sentence"),
			}, "repositories", "why"),
		},
		{
			Name: "connections", Description: "The outside systems your threads may use (a payment provider, a database, a site's login): what each is for, and the variables its values reach a run as. Never the values.",
			Schema: m.Obj(map[string]any{}),
		},
		{
			Name: "schedule_create", Description: "Create a schedule that runs a script or an agent thread on a trigger. An agent schedule that names no connection is active at once; a script, or a schedule naming a connection, waits for the person in their Inbox. It shows in the chat, where the person can pause it.",
			Schema: m.Obj(schedule, "name", "kind"),
		},
		{
			Name: "schedule_update", Description: "Change a schedule. It stays active, or paused if the person paused it; a change to a script or to the connections it names waits for the person again.",
			Schema: m.Obj(schedule, "id"),
		},
		{Name: "schedule_list", Description: "List the project's schedules with their last run.", Schema: m.Obj(map[string]any{})},
		{
			Name: "schedule_runs", Description: "A schedule's run history with exit codes and logs.",
			Schema: m.Obj(map[string]any{"id": m.Str("schedule id")}, "id"),
		},
		{Name: "schedule_run_now", Description: "Run a schedule now.", Schema: m.Obj(map[string]any{"id": m.Str("schedule id")}, "id")},
		{Name: "schedule_pause", Description: "Pause a schedule. Only the person can delete one.", Schema: m.Obj(map[string]any{"id": m.Str("schedule id")}, "id")},
	}
}

// Allowed are the tools that a host may use, by its own names: these, and none of its own.
func Allowed() []string {
	out := []string{""}
	for _, t := range Tools() {
		out = append(out, "mcp__coordinator__"+t.Name)
	}
	return out
}
