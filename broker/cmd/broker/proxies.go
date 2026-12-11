package main

import (
	"fmt"
	"net/netip"
	"strings"
)

// proxies reads -trusted-proxy: addresses and CIDRs, comma-separated; an address is a prefix of itself alone.
func proxies(list string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for p := range strings.SplitSeq(list, ",") {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		if a, err := netip.ParseAddr(p); err == nil {
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
			continue
		}
		pre, err := netip.ParsePrefix(p)
		if err != nil {
			return nil, fmt.Errorf("%q is not an address or a CIDR", p)
		}
		out = append(out, pre.Masked())
	}
	return out, nil
}
