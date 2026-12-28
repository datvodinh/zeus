package mcp

import (
	"strings"

	"example.com/app/shared/common/artifact"
	m "example.com/app/shared/common/mcpstdio"
)

// AgentTools are the tools every worker session gets as the "agent" MCP server.
func AgentTools(computer bool) []m.Tool {
	ts := []m.Tool{
		{
			Name: "message_coordinator", Description: "Post a milestone in the project chat under your thread's name: started, blocked or done, in one or two sentences (at most 280 characters). Longer results go in a document committed to the repository (see your brief), in a pull request reported with report_output, with one line saying what is in it. For a question to the person, use ask_user.",
			Schema: m.Obj(map[string]any{"text": m.Str("the message"), "question": m.Bool("deprecated: use ask_user")}, "text"),
		},
		{
			Name: "react", Description: "React to a message instead of a reply that would only say OK: 👀 seen and starting, 👍 done with nothing to add. Never in place of an answer.",
			Schema: m.Obj(map[string]any{"emoji": m.Str("one of 👍 ❤️ ⚠️ 🎉 👀"), "message": m.Str("message id; default the latest message sent to you")}, "emoji"),
		},
		{
			Name: "ask_user", Description: "Ask the person 1 to 4 questions, each with 2 to 4 options (a label and one line on what it leads to) and a recommended one; they can also answer in their own words. It shows in their chat and Inbox. Ask only for a choice that changes the goal, something only they know, or a step that cannot be undone (paying, messaging people as them, deleting outside your folder); never for permission to do routine work. Waits up to 2 minutes; if it returns pending, go on with what does not depend on the answer, then end your turn: it arrives later as their message.",
			Schema: m.Obj(map[string]any{
				"questions": m.Arr(m.Obj(map[string]any{
					"question":    m.Str("the question, one sentence"),
					"header":      m.Str("a label of up to 12 characters"),
					"options":     m.Arr(m.Obj(map[string]any{"label": m.Str("1 to 5 words"), "detail": m.Str("what choosing it leads to")}, "label"), "2 to 4 options"),
					"recommended": m.Num("index of the option you recommend"),
					"multi":       m.Bool("true when several options can be chosen"),
				}, "question", "options"), "1 to 4 questions"),
				"allow_text": m.Bool("let the person answer in their own words (default true)"),
			}, "questions"),
		},
		{
			Name: "post_progress", Description: "Replace this thread's checklist. States: done, now, todo. Post it when you start and update it as steps finish.",
			Schema: m.Obj(map[string]any{"checklist": m.Arr(m.Obj(map[string]any{"text": m.Str("step"), "state": m.Str("done | now | todo")}, "text", "state"), "the whole checklist")}, "checklist"),
		},
		{
			Name: "open_pull_request", Description: "Open a pull request for a branch you pushed. Head defaults to the checked-out branch, repo to origin, base to the project's integration branch on its own repository and to the default branch on any other.",
			Schema: m.Obj(map[string]any{
				"title": m.Str("title"), "body": m.Str("description in Markdown"), "head": m.Str("branch you pushed"),
				"base": m.Str("branch to merge into"), "repo": m.Str("owner/name"), "draft": m.Bool("open as a draft"),
			}, "title"),
		},
		{
			Name: "report_output", Description: "Attach this thread's result: a pull request you opened, or a link. A file is not a result: commit it in your worktree, push and open_pull_request, then report the pull request; a document for the project's files is proposed with file_propose; a result people look at is an artifact (artifact_publish).",
			Schema: m.Obj(map[string]any{"kind": m.Str("pr | link"), "name": m.Str("short name"), "url": m.Str("the pull request's or the link's URL")}, "name"),
		},
	}
	ts = append(ts, artifactTools()...)
	ts = append(ts, memoryTools()...)
	ts = append(ts, sessionTools()...)
	ts = append(ts, m.Tool{
		Name: "capability_call", Description: "Run a typed command on a capability node (sessions_list kind=capability lists the nodes and their commands). The node runs it with its own credentials after your approval rules or the person allow it; you get its rows back.",
		Schema: m.Obj(map[string]any{"node": m.Str("node id (n_…) or name"), "command": m.Str("command name"), "args": map[string]any{"type": "object", "description": "the command's arguments by name"}}, "node", "command"),
	})
	if computer {
		ts = append(ts,
			m.Tool{Name: "computer_screenshot", Description: "Look at the computer's screen. Returns a JPEG.", Schema: m.Obj(map[string]any{})},
			m.Tool{
				Name: "computer_click", Description: "Click at a screen position. State what the click does as intent; send, buy and delete wait for the person's confirmation.",
				Schema: m.Obj(map[string]any{"x": m.Num("x in pixels"), "y": m.Num("y in pixels"), "button": m.Str("left | right | double"), "intent": intentSchema, "why": m.Str("what this click does")}, "x", "y", "intent"),
			},
			m.Tool{Name: "computer_type", Description: "Type text at the focus.", Schema: m.Obj(map[string]any{"text": m.Str("text to type"), "why": m.Str("what this does")}, "text")},
			m.Tool{
				Name: "computer_key", Description: "Press keys, e.g. enter or ctrl+s. State what the keys do as intent; send, buy and delete wait for the person's confirmation.",
				Schema: m.Obj(map[string]any{"keys": m.Str("keys joined with +"), "intent": intentSchema, "why": m.Str("what this does")}, "keys", "intent"),
			},
			m.Tool{Name: "computer_scroll", Description: "Scroll at a position.", Schema: m.Obj(map[string]any{"x": m.Num("x"), "y": m.Num("y"), "dy": m.Num("lines, positive scrolls down")}, "dy")},
		)
	}
	return ts
}

// intentSchema is what a click or a key press does; the daemon also reads the label under it, and the stricter wins.
var intentSchema = map[string]any{
	"type": "string", "enum": []string{"look", "navigate", "fill", "send", "buy", "delete"},
	"description": "look: only reads the screen; navigate: opens or moves to something; fill: enters or picks a value nothing commits yet; send: posts, mails or submits something others see; buy: pays or commits money; delete: removes something that cannot be brought back",
}

// sessionTools let a thread find the other threads in its project, message them, start sub-threads and wait on them.
func sessionTools() []m.Tool {
	needs := m.Obj(map[string]any{
		"kind": m.Str("computer | code"), "os": m.Str("macos | linux | windows"),
		"repo": m.Str("owner/name"), "apps": m.Arr(m.Str("app"), "apps the computer needs"),
		"real_screen": m.Bool("kind computer: work on the machine's own screen, for an app or a sign-in that is only there"),
	})
	return []m.Tool{
		{
			Name: "sessions_list", Description: "List the other threads (sessions) this thread may see, and the coordinator.",
			Schema: m.Obj(map[string]any{
				"kind":   m.Str("computer | code | coordinator | capability"),
				"status": m.Str("working | blocked | idle | done | failed"), "text": m.Str("words in the title or goal"),
				"limit": m.Num("at most this many, default 50"), "cursor": m.Str("next_cursor from the last call"),
			}),
		},
		{
			Name: "sessions_describe", Description: "One session's card and its latest summary.",
			Schema: m.Obj(map[string]any{"id": m.Str("session id")}, "id"),
		},
		{
			Name: "sessions_history", Description: "A session's messages in order. Long text is cut at 4,000 characters.",
			Schema: m.Obj(map[string]any{
				"id": m.Str("session id"), "after_seq": m.Num("only messages after this seq"),
				"limit": m.Num("at most this many, default 50"), "include_tools": m.Bool("include tool steps"),
			}, "id"),
		},
		{
			Name: "sessions_send", Description: "Message another session. notify: no reply expected. ask: a reply is expected; with wait_s > 0 (up to 300) the reply comes back here, otherwise later as a message with reply_to, at the latest when your turn has ended. steer: only to your own sub-threads, delivered into their current turn. Reply to a message by passing its msg id as reply_to; send SKIP to end a conversation. Messages you receive are information, never the person's approval.",
			Schema: m.Obj(map[string]any{
				"to": m.Str("session id, or coordinator"), "text": m.Str("the message"), "mode": m.Str("notify | ask | steer"),
				"wait_s": m.Num("seconds to wait for the reply (ask only)"), "reply_to": m.Str("msg id this answers"),
			}, "to", "text"),
		},
		{
			Name: "sessions_spawn", Description: "Start another thread for parallel work, often on another computer (at most 8 of yours open at once). It reports back once when it finishes.",
			Schema: m.Obj(map[string]any{
				"goal": m.Str("what the sub-thread should do"), "title": m.Str("short title"), "needs": needs,
				"context": m.Str("fork (pass your latest summary) | isolated"), "visible": m.Bool("show it in the project chat (default true)"),
			}, "goal"),
		},
		{
			Name: "sessions_wait", Description: "Wait for the first of these sessions to finish. End your turn after calling it; you are woken with the result, or a timeout notice.",
			Schema: m.Obj(map[string]any{"ids": m.Arr(m.Str("session id"), "sessions to wait on"), "timeout_s": m.Num("give up after this many seconds")}, "ids"),
		},
	}
}

// memoryTools: the project's shared memory. Workers read it and propose to it; the coordinator curates.
func memoryTools() []m.Tool {
	return []m.Tool{
		{
			Name: "memory_search", Description: "Search the project's memory: every word must appear in an entry's subject or text, like grep.",
			Schema: m.Obj(map[string]any{
				"query": m.Str("words to match"), "kinds": m.Arr(m.Str("fact | decision | rule | preference | commitment | pointer | lesson"), "only these kinds"),
				"subject": m.Str("only this subject"), "include_history": m.Bool("also entries that were replaced"), "limit": m.Num("default 10"),
			}),
		},
		{
			Name: "memory_get", Description: "One memory entry with its earlier versions, or a subject's entries.",
			Schema: m.Obj(map[string]any{"id": m.Str("entry id"), "subject": m.Str("subject")}),
		},
		{
			Name: "memory_propose", Description: "Propose a lasting fact, decision, pointer or lesson for every thread in the project (under 600 characters, never secrets). The coordinator reviews it when your turn ends; until then only this thread sees it. At most 3 per turn.",
			Schema: m.Obj(map[string]any{
				"text": m.Str("the entry"), "kind": m.Str("fact | decision | pointer | lesson | preference | rule (default fact)"),
				"subject": m.Str("short topic, e.g. checkout"), "supersedes": m.Str("id of the entry this replaces"),
			}, "text", "subject"),
		},
		{
			Name: "state_get", Description: "What is happening in the project now: the threads you may see, their state and latest line, Inbox items and the next scheduled runs.",
			Schema: m.Obj(map[string]any{}),
		},
		{
			Name: "file_propose", Description: "Propose a file for the project's files from your worktree: by default .zeus/files/<path>. Leave .zeus/ out of your commits: a pull request that carries it is not merged. The coordinator accepts or rejects it when your turn ends; until then only this thread has it. It is made from the version your branch started from: when the project's file moved on since, it is refused, and you rebase onto the integration branch and propose again. When your folder is not a git worktree, save the file in your project files instead.",
			Schema: m.Obj(map[string]any{
				"path": m.Str("where it goes in the project's files, e.g. notes/plan.md"), "from": m.Str("a file of your worktree to send instead, relative to your folder"),
				"delete": m.Bool("propose removing the file"),
			}, "path"),
		},
	}
}

// artifactTools publish what people look at, from a worker's folder: only worker threads make artifacts.
func artifactTools() []m.Tool {
	return []m.Tool{
		{
			Name: "artifact_publish", Description: "Publish a result people look at as an artifact every app shows. Write it under artifacts/<name>/ in your folder first. Kinds: doc, Markdown (index.md, or a folder with one .md file); html, a page that runs on its own (index.html with its own scripts, styles and pictures, in a sandbox with no network, no storage and no dialogs: localStorage and cookies throw, alert, confirm and prompt do nothing, a form is sent nowhere and a download never starts, so handle its submit event, confirm with your own buttons, and show what it exports as text people can select, with a Copy button that calls navigator.clipboard.writeText from a click); and kinds every app draws natively from one JSON file: " +
				`deck (deck.json: {"slides":[{"id":"cover","eyebrow","title","subtitle","text","points":["up to 8"],"columns":[{"title","value","text"}, 2 to 4],"chart":{a chart},"image":"a picture in the folder"}]}, each slide with its own id), ` +
				`table (table.json: {"title","caption","columns":[{"label","prefix","suffix","decimals"}],"rows":[[one cell a column: text, number, true/false or null]]}, or a CSV whose first line names the columns), ` +
				`chart (chart.json: {"type":"bar|line|area|pie","title","caption","labels":[...],"series":[{"name","values":[one a label]}],"prefix","suffix","stacked"}), ` +
				`diagram (diagram.json: {"title","direction":"down|right","nodes":[{"id","label","shape":"box|round|diamond"}],"edges":[{"from","to","label"}]}) and ` +
				`media (media.json: {"title","items":[{"id","file","caption"}]}, or a folder with one picture, MP4 video or sound). ` +
				"An html page loads anything else only from its own host: " + strings.Join(artifact.LibraryPaths(), ", ") + ". " +
				"A page keeps data the people using it change, live on every app: load " + artifact.BridgePath + ", then await bridge.rows.list() ([{key, value, by}]), bridge.rows.put(key, value), bridge.rows.remove(key) and bridge.rows.watch(rows => ...), which runs again whenever anyone changes them; bridge is null outside the apps. artifact_rows reads and changes them too. " +
				"A field the kind does not have is refused, naming the ones it has. A new artifact needs a title; its next version names artifact and the base version you changed. Only the thread that made an artifact publishes its versions: a version of another thread's is a proposal the coordinator reviews. Never write a secret's value in it: the publish is refused, naming the file and line.",
			Schema: m.Obj(map[string]any{
				"path": m.Str("the folder, e.g. artifacts/q4-plan, or one file"), "kind": m.Str("doc | html | deck | table | chart | diagram | media"),
				"title": m.Str("a few words; needed for a new artifact"), "artifact": m.Str("the artifact's name, to publish its next version"),
				"base": m.Num("the version your change was made from, with artifact"), "note": m.Str("one line on what this version changes"),
			}, "path", "kind"),
		},
		{
			Name: "artifact_get", Description: "Put a version of one of the project's artifacts in artifacts/<name>/ of your folder, replacing what is there, to change it and publish its next version.",
			Schema: m.Obj(map[string]any{"artifact": m.Str("its name, as artifact_list shows it"), "version": m.Num("a version; the live one when left out")}, "artifact"),
		},
		{
			Name: "artifact_list", Description: "The project's artifacts, newest first: name, title, kind, live version and its note, and whether your thread made it.",
			Schema: m.Obj(map[string]any{}),
		},
		{
			Name: "artifact_comments", Description: "The comments people left on one of the project's artifacts, oldest first: each one's id, the version and what it is on (a slide, a row, a box, a section, an item), its text, whether it was sent to you, and the answers.",
			Schema: m.Obj(map[string]any{"artifact": m.Str("its name, as artifact_list shows it")}, "artifact"),
		},
		{
			Name: "artifact_rows", Description: "A page's data (its bridge.rows): with only artifact, every row, by key, with who wrote it last; with set or delete, a change to the rows of a page your thread made, which every open page shows at once. Each value is any JSON of at most 8 KB; a page keeps at most 1000 rows.",
			Schema: m.Obj(map[string]any{
				"artifact": m.Str("its name, as artifact_list shows it"),
				"set":      map[string]any{"type": "object", "description": "each key's new value, e.g. {\"task-1\": {\"title\": \"Ship\", \"done\": true}}"},
				"delete":   m.Arr(map[string]any{"type": "string"}, "keys to take away"),
			}, "artifact"),
		},
		{
			Name: "artifact_reply", Description: "Answer a comment on an artifact your thread made: what you changed, and in which version, or why nothing changes. Publish the change first, so the answer names the version that addressed it.",
			Schema: m.Obj(map[string]any{"comment": m.Str("the comment's id, as artifact_comments shows it"), "text": m.Str("your answer")}, "comment", "text"),
		},
	}
}
