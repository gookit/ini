package ini_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gookit/ini/v2"
)

// TestVarRefDepthBoundary pins the documented limit on nested variable references:
// a chain of 11 references resolves to the leaf value, and one reference deeper
// stops at the reference text instead of resolving it.
func TestVarRefDepthBoundary(t *testing.T) {
	chain := func(n int) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "v%d = %%(v%d)s\n", i, i+1)
		}
		fmt.Fprintf(&b, "v%d = leaf\n", n)
		return b.String()
	}
	load := func(s string) *ini.Ini {
		c := ini.NewWithOptions(func(o *ini.Options) { o.ParseVar = true })
		if err := c.LoadStrings(s); err != nil {
			t.Fatalf("LoadStrings: %v", err)
		}
		return c
	}

	if got := load(chain(11)).String("v0"); got != "leaf" {
		t.Errorf("11 references resolved to %q, want %q", got, "leaf")
	}
	if got := load(chain(12)).String("v0"); got != "%(v12)s" {
		t.Errorf("12 references resolved to %q, want the reference text %q", got, "%(v12)s")
	}
}
