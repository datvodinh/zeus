package harness

import (
	"fmt"
	"path"
	"strings"
)

// AgentToolTitle is the line a call to one of the session's own agent tools shows, for every harness.
func AgentToolTitle(t string, in map[string]any) string {
	str := func(in map[string]any, k string) string {
		v, _ := in[k].(string)
		return v
	}
	truncate := func(s string, n int) string {
		if len(s) <= n {
			return s
		}
		return s[:n] + "…"
	}
	switch t {
	case "message_coordinator":
		return "Message the coordinator"
	case "react":
		return "React " + str(in, "emoji")
	case "post_progress":
		return "Update the checklist"
	case "report_output":
		return "Attach " + str(in, "name")
	case "computer_screenshot":
		return "Look at the screen"
	case "computer_click":
		return fmt.Sprintf("Click at %v, %v", in["x"], in["y"])
	case "computer_type":
		return "Type " + truncate(str(in, "text"), 40)
	case "computer_key":
		return "Press " + str(in, "keys")
	case "computer_scroll":
		return "Scroll"
	case "sessions_list", "sessions_describe", "sessions_history":
		return "Look at other threads"
	case "sessions_send":
		return "Message another thread"
	case "sessions_spawn":
		if v := str(in, "title"); v != "" {
			return "Start a sub-thread: " + truncate(v, 50)
		}
		return "Start a sub-thread"
	case "sessions_wait":
		return "Wait for sub-threads"
	case "capability_call":
		return "Run " + str(in, "command") + " on " + str(in, "node")
	case "file_propose":
		return "Propose " + str(in, "path")
	case "artifact_publish":
		if v := str(in, "title"); v != "" {
			return "Publish " + truncate(v, 50)
		}
		return "Publish " + str(in, "artifact")
	case "artifact_get":
		return "Get " + str(in, "artifact")
	case "artifact_list":
		return "Look at the artifacts"
	case "artifact_comments":
		return "Read the comments"
	case "artifact_reply":
		return "Reply to a comment"
	case "artifact_rows":
		return "Read the rows of " + str(in, "artifact")
	case "ask_user":
		return "Ask you"
	case "open_pull_request":
		return "Open a pull request"
	case "memory_search", "memory_get":
		return "Read project memory"
	case "memory_propose":
		return "Propose a memory"
	case "state_get":
		return "Look at the project"
	}
	return strings.ReplaceAll(t, "_", " ")
}

// CoordToolTitle is the line a coordinator tool call shows in the project chat, for every harness.
func CoordToolTitle(t string, in map[string]any) string {
	str := func(k string) string {
		v, _ := in[k].(string)
		return v
	}
	switch t {
	case "start_thread":
		if v := str("title"); v != "" {
			return "Start a thread: " + v
		}
		return "Start a thread"
	case "message_thread":
		return "Message a thread"
	case "forward_message":
		return "Forward your message to a thread"
	case "react":
		return "React " + str("emoji")
	case "list_threads":
		return "Look at the threads"
	case "read_thread":
		return "Read a thread"
	case "request_decision":
		return "Ask you to decide"
	case "set_thread_model":
		return "Change a thread’s model"
	case "resolve_thread":
		return "Resolve a thread"
	case "reopen_thread":
		return "Reopen a thread"
	case "merge_pull_request":
		return "Merge a pull request"
	case "pull_request_files":
		return "Read a pull request’s files"
	case "files_list":
		return "Look at the files"
	case "files_search":
		return "Search the files"
	case "files_read":
		return "Read " + path.Base(str("path"))
	case "files_write":
		return "Write " + path.Base(str("path"))
	case "files_delete":
		return "Delete " + path.Base(str("path"))
	case "files_review":
		return "Review proposed files"
	case "artifact_review":
		return "Review an artifact"
	case "artifact_retract":
		return "Remove an artifact"
	case "list_projects":
		return "Look at your projects"
	case "message_project":
		return "Message another project"
	case "resume_thread":
		return "Resume a thread"
	case "memory_read", "memory_search", "memory_get":
		return "Read project memory"
	case "memory_write", "memory_supersede":
		return "Save to project memory"
	case "memory_review":
		return "Review project memory"
	case "usage":
		return "Check usage"
	case "fleet":
		return "Check the machines"
	case "request_machine":
		return "Ask to use a machine"
	case "request_repository":
		return "Ask to read a repository"
	case "connections":
		return "Check the connections"
	case "schedule_create":
		return "Create a schedule"
	case "schedule_update":
		return "Change a schedule"
	case "schedule_list", "schedule_runs":
		return "Look at the schedules"
	case "schedule_run_now":
		return "Run a schedule now"
	case "schedule_pause":
		return "Pause a schedule"
	}
	return strings.ReplaceAll(t, "_", " ")
}
