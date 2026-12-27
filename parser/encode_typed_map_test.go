package parser

import (
	"testing"

	"github.com/gookit/goutil/testutil/assert"
)

func TestEncode_typedMapSections(t *testing.T) {
	type name string

	for title, section := range map[string]any{
		"map[string]string": map[string]string{"a": "1", "b": "2"},
		"map[string]int":    map[string]int{"a": 1, "b": 2},
		"map[string]any":    map[string]any{"a": 1, "b": "2"},
		"named key type":    map[name]int{"a": 1, "b": 2},
	} {
		t.Run(title, func(t *testing.T) {
			out, err := EncodeFull(map[string]any{"top": "x", "env": section})
			assert.NoErr(t, err)

			p, err := Parse(string(out), ModeLite)
			assert.NoErr(t, err)
			assert.Eq(t, map[string]string{"a": "1", "b": "2"}, p.LiteSection("env"))
			assert.Eq(t, map[string]string{"top": "x"}, p.LiteSection(DefSection))
		})
	}
}

func TestEncode_typedMapArrayValues(t *testing.T) {
	out, err := EncodeFull(map[string]any{"env": map[string][]string{"tags": {"a", "b"}}})
	assert.NoErr(t, err)
	assert.StrContains(t, string(out), "[env]\ntags[] = a\ntags[] = b\n")
}

func TestEncode_typedMapAsDefSection(t *testing.T) {
	out, err := EncodeFull(map[string]any{"def": map[string]string{"a": "1"}}, "def")
	assert.NoErr(t, err)
	assert.StrContains(t, string(out), "a = 1\n")
	assert.NotContains(t, string(out), "[def]")
}

func TestEncode_structMapFields(t *testing.T) {
	type config struct {
		Name string
		Env  map[string]string
		Max  map[string]int
	}
	src := config{Name: "demo", Env: map[string]string{"A": "1"}, Max: map[string]int{"x": 2}}

	out, err := Encode(src)
	assert.NoErr(t, err)

	var got config
	assert.NoErr(t, Decode(out, &got))
	assert.Eq(t, src, got)
}
