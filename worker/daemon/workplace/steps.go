package workplace

import "fmt"

// stepLabel words a computer action as a short verb and object.
func stepLabel(action, button, text, keys string, x, y int, dy float64) string {
	switch action {
	case "screenshot":
		return "Look at the screen"
	case "click":
		verb := map[string]string{"right": "Right-click", "double": "Double-click"}[button]
		if verb == "" {
			verb = "Click"
		}
		return fmt.Sprintf("%s (%d, %d)", verb, x, y)
	case "type":
		if r := []rune(text); len(r) > 40 {
			text = string(r[:40]) + "…"
		}
		return "Type “" + text + "”"
	case "key":
		return "Press " + keys
	case "scroll":
		if dy < 0 {
			return "Scroll up"
		}
		return "Scroll down"
	}
	return action
}
