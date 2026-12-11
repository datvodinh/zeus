package main

import (
	"fmt"
	"testing"
)

func TestProxiesReadsAddressesAndCIDRs(t *testing.T) {
	t.Parallel()
	got, err := proxies(" 10.0.0.0/8, 172.18.0.5 ,, fd00::1, 192.168.1.7/24 ")
	if err != nil || fmt.Sprint(got) != "[10.0.0.0/8 172.18.0.5/32 fd00::1/128 192.168.1.0/24]" {
		t.Fatalf("%v, %v", got, err)
	}
	if got, err := proxies(""); err != nil || len(got) != 0 {
		t.Fatalf("empty: %v, %v", got, err)
	}
	for _, bad := range []string{"proxy.local", "10.0.0.0/99", "10.0.0.1,nope"} {
		if _, err := proxies(bad); err == nil {
			t.Errorf("%q was read", bad)
		}
	}
}
