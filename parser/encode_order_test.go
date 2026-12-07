package parser_test

import (
	"testing"

	"github.com/gookit/ini/v2/parser"
)

// TestEncodeFullKeyOrder the full encoder must write the keys of a section in a
// stable order. It ranged the section map directly, so the same data encoded to
// a different byte sequence on almost every run.
func TestEncodeFullKeyOrder(t *testing.T) {
	data := map[string]any{
		"app": map[string]any{
			"name":  "demo",
			"debug": true,
			"port":  8080,
			"host":  "localhost",
		},
		"log": map[string]any{"level": "info", "file": "app.log"},
	}
	want := "\n[app]\ndebug = true\nhost = localhost\nname = demo\nport = 8080\n\n[log]\nfile = app.log\nlevel = info\n"

	for i := 1; i <= 50; i++ {
		got, err := parser.EncodeWith(data, &parser.EncodeOptions{})
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		if string(got) != want {
			t.Fatalf("encode #%d:\ngot:\n%s\nwant:\n%s", i, got, want)
		}
	}
}
