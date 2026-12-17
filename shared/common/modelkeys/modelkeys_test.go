package modelkeys

import "testing"

func TestEveryProviderKeyIsOneOpenCodeRunsOn(t *testing.T) {
	t.Parallel()
	open := map[string]bool{}
	for _, v := range ByHarness["opencode"] {
		open[v] = true
	}
	for provider, v := range ByProvider {
		if !open[v] {
			t.Errorf("provider %s: %s is not in opencode's list", provider, v)
		}
	}
}
