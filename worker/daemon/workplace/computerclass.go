package workplace

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/hook"
	"example.com/app/worker/daemon/sidecar"
)

// intents are what a click or a key press says it does (the agent tools' intent).
var intents = []string{"look", "navigate", "fill", "send", "buy", "delete"}

// classes from the strictest: when the intent and the label name two, the stricter wins.
var classes = []string{"buy", "delete", "send"}

// classWords are the words on a button that send, buy or delete; English only.
var classWords = map[string][]string{
	"send":   {"send", "post", "reply", "submit", "publish", "share", "tweet"},
	"buy":    {"buy", "pay", "purchase", "checkout", "place order", "subscribe", "donate"},
	"delete": {"delete", "remove", "erase", "discard", "empty trash", "close account"},
}

// labelWait bounds the sidecar's answer; it gives up itself after two seconds.
const labelWait = 2500 * time.Millisecond

// labelClass is the strictest class whose words stand as whole words in the label.
func labelClass(label string) string {
	words := " " + strings.Join(strings.FieldsFunc(strings.ToLower(label), func(r rune) bool { return !unicode.IsLetter(r) }), " ") + " "
	for _, c := range classes {
		for _, w := range classWords[c] {
			if strings.Contains(words, " "+w+" ") {
				return c
			}
		}
	}
	return ""
}

// actionClass is send, buy, delete or empty: the stricter of what the agent says and what the label says.
func actionClass(intent, label string) string {
	fromLabel := labelClass(label)
	for _, c := range classes {
		if intent == c || fromLabel == c {
			return c
		}
	}
	return ""
}

// commits says whether a key press commits what is in focus, as a click on it would.
func commits(keys string) bool {
	k := strings.ToLower(strings.ReplaceAll(keys, " ", ""))
	return slices.Contains([]string{"enter", "return", "space", "ctrl+enter", "cmd+enter", "ctrl+return", "cmd+return"}, k)
}

// needsIntent: the agent tools take an intent on a click and a key press. The computer-use agent drives Anthropic's
// own computer tool, whose schema cannot carry one, so its actions are classed by the label alone.
func needsIntent(harness, action string) bool {
	return harness != "computer-use" && (action == "click" || action == "key")
}

// computerAsk is what one computer action asks policy: plain cu_action, or cu_action:send, buy or delete with the
// question the person reads.
func computerAsk(harness, action string, in map[string]any, cwd, label string) *pb.Approval {
	ap := hook.Approval(harness, hook.Input{Tool: "mcp__agent__computer_" + action, ToolInput: in, Cwd: cwd})
	intent, _ := in["intent"].(string)
	class := actionClass(intent, label)
	if class == "" {
		return ap
	}
	what := label
	if what == "" && action == "click" {
		what = fmt.Sprintf("(%v, %v)", in["x"], in["y"])
	}
	verb := "click " + what
	if action == "key" {
		keys, _ := in["keys"].(string)
		verb = "press " + keys
		if label != "" {
			verb += " on " + label
		}
	}
	why, _ := in["why"].(string)
	ap.Action, ap.Detail = "cu_action:"+class, verb
	ap.Why = strings.ToUpper(class[:1]) + class[1:] + " on the desktop: " + verb
	ap.Facts = nil
	if intent != "" {
		ap.Why += " (intent " + intent + ")"
		ap.Facts = append(ap.Facts, "intent "+intent)
	}
	if label != "" {
		ap.Facts = append(ap.Facts, "label "+label)
	}
	if why != "" {
		ap.Facts = append(ap.Facts, "why "+why)
	}
	return ap
}

// labelUnder asks the desktop for the words under a click, or in focus for a key press that commits; empty when it
// cannot say in time.
func labelUnder(ctx context.Context, sc *sidecar.Client, action string, in map[string]any) string {
	var method string
	var params any
	switch action {
	case "click":
		x, _ := in["x"].(float64)
		y, _ := in["y"].(float64)
		method, params = "label_at", map[string]int{"x": int(x), "y": int(y)}
	case "key":
		if keys, _ := in["keys"].(string); !commits(keys) {
			return ""
		}
		method, params = "focused_label", map[string]any{}
	default:
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, labelWait)
	defer cancel()
	var out struct {
		Label string `json:"label"`
	}
	if err := sc.Call(ctx, method, params, &out); err != nil {
		return ""
	}
	return strings.TrimSpace(out.Label)
}
