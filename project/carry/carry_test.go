package carry

import (
	"regexp"
	"testing"
)

var fromTable = regexp.MustCompile(`\bFROM\s+(\w+)`)

func TestTablesComeAfterWhatTheyPointTo(t *testing.T) {
	t.Parallel()
	if tables[0].name != "projects" {
		t.Fatalf("the first table is %q: every other row points at its project", tables[0].name)
	}
	seen := map[string]bool{}
	for _, tb := range tables {
		for _, m := range fromTable.FindAllStringSubmatch(tb.where, -1) {
			if !seen[m[1]] {
				t.Errorf("%s picks its rows through %s, which comes later or is not carried", tb.name, m[1])
			}
		}
		if seen[tb.name] {
			t.Errorf("%s is listed twice", tb.name)
		}
		seen[tb.name] = true
	}
}
