package parser

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestParseSectionHeaderWithTrailingComment(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   string
		section string
		comment string
	}{
		{"semicolon", "[service] ; listening settings\nport = 8080\n", "service", "; listening settings"},
		{"hash", "[service] # listening settings\nport = 8080\n", "service", "# listening settings"},
		{"no space", "[service];listening settings\nport = 8080\n", "service", ";listening settings"},
		{"bracket in comment", "[service] ; see [docs]\nport = 8080\n", "service", "; see [docs]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewLite()
			assert.NoErr(t, p.ParseString(tc.input))
			assert.Eq(t, "8080", p.LiteData()[tc.section]["port"])
			assert.Eq(t, tc.comment, p.Comments()["_sec_"+tc.section])
		})
	}

	// a section name may still contain a closing bracket when the rest of
	// the line is not a comment
	p := NewLite()
	assert.NoErr(t, p.ParseString("[a]b]\nport = 8080\n"))
	assert.Eq(t, "8080", p.LiteData()["a]b"]["port"])

	// trailing text that is not a comment is still invalid
	assert.Err(t, NewLite().ParseString("[service] extra\nport = 8080\n"))
}
