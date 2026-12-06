package editor

import "strings"

// framedBy is the editor server's policies with every frame rule of its own taken out and the broker's put in: only
// the app may frame the editor. A browser applies every policy it is sent, so a server's own `frame-ancestors 'self'`
// left beside the broker's would refuse the app's page (VS Code's server sends one).
func framedBy(policies []string, app string) []string {
	out := make([]string, 0, len(policies)+1)
	for _, p := range policies {
		var keep []string
		for d := range strings.SplitSeq(p, ";") {
			name, _, _ := strings.Cut(strings.TrimSpace(d), " ")
			if strings.TrimSpace(d) == "" || strings.EqualFold(name, "frame-ancestors") {
				continue
			}
			keep = append(keep, strings.TrimSpace(d))
		}
		if len(keep) > 0 {
			out = append(out, strings.Join(keep, "; "))
		}
	}
	return append(out, "frame-ancestors "+app)
}
