package policy

import (
	"strconv"
	"strings"
)

// BlockedHost reads one entry of the block list in Settings > Approvals as the policy matches it: a host name, an IP
// address or a "*." pattern, lowercased, without a port or brackets. ok is false for anything else, such as a URL.
// Parsed by hand: the package stays pure, without net.
func BlockedHost(entry string) (string, bool) {
	h := strings.ToLower(strings.TrimSpace(entry))
	port := ""
	switch {
	case strings.HasPrefix(h, "["):
		end := strings.Index(h, "]")
		if end < 0 {
			return "", false
		}
		rest := h[end+1:]
		h = h[1:end]
		if !ipv6(h) || (rest != "" && !strings.HasPrefix(rest, ":")) {
			return "", false
		}
		port = strings.TrimPrefix(rest, ":")
		if rest == ":" {
			return "", false
		}
	case strings.Count(h, ":") == 1:
		h, port, _ = strings.Cut(h, ":")
		if port == "" {
			return "", false
		}
	case strings.Contains(h, ":"):
		return h, ipv6(h)
	}
	if port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
			return "", false
		}
	}
	if strings.Contains(h, ":") {
		return h, true
	}
	if !hostName(strings.TrimPrefix(h, "*.")) {
		return "", false
	}
	return h, true
}

// ipv6 is an IPv6 address: eight groups of hex, or fewer around one "::", and maybe a dotted IPv4 tail.
func ipv6(s string) bool {
	compressed := strings.Contains(s, "::")
	if strings.Count(s, "::") > 1 || strings.Contains(s, ":::") ||
		(strings.HasPrefix(s, ":") && !strings.HasPrefix(s, "::")) || (strings.HasSuffix(s, ":") && !strings.HasSuffix(s, "::")) {
		return false
	}
	groups, size := strings.Split(strings.Trim(s, ":"), ":"), 0
	for i, g := range groups {
		switch {
		case g == "" && compressed:
		case i == len(groups)-1 && strings.Count(g, ".") == 3 && hostName(g) && strings.Trim(g, "0123456789.") == "":
			size += 2
		case g == "" || len(g) > 4 || strings.Trim(g, "0123456789abcdef") != "":
			return false
		default:
			size++
		}
	}
	return size == 8 || (compressed && size < 8)
}

func hostName(s string) bool {
	if s == "" || len(s) > 253 {
		return false
	}
	for label := range strings.SplitSeq(s, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_' {
				return false
			}
		}
	}
	return true
}
