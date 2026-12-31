package parser

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/ini/v2/internal"
)

func TestEncode(t *testing.T) {
	is := assert.New(t)

	out, err := Encode("invalid")
	is.Nil(out)
	is.Err(err)

	// empty
	out, err = Encode(map[string]any{})
	is.Nil(out)
	is.Nil(err)

	// empty
	out, err = Encode(map[string]map[string]string{})
	is.Nil(out)
	is.Nil(err)

	// encode simple data
	sData := map[string]map[string]string{
		"_def": {"name": "inhere", "age": "100"},
		"sec":  {"key": "val", "key1": "34"},
	}
	out, err = Encode(sData)
	is.Nil(err)
	is.NotEmpty(out)

	str := string(out)
	is.Contains(str, "[_def]")
	is.Contains(str, "[sec]")
	is.Contains(str, "name = inhere")

	out, err = EncodeSimple(sData, "_def")
	is.Nil(err)
	is.NotEmpty(out)

	str = string(out)
	fmt.Println("---- lite mode: ----")
	fmt.Println(str)
	is.NotContains(str, "[_def]")
	is.Contains(str, "[sec]")
	is.Contains(str, "name = inhere")

	// encode full data
	fData := map[string]any{
		"name":    "inhere",
		"age":     12,
		"debug":   false,
		"defArr":  []string{"a", "b"},
		"defArr1": []int{1, 2},
		// section
		"sec": map[string]any{
			"key0":    "val",
			"key1":    45,
			"arr0":    []int{3, 4},
			"arr1":    []string{"c", "d"},
			"invalid": map[string]int{"k": 23},
		},
	}

	out, err = Encode(fData)
	is.Nil(err)
	is.NotEmpty(out)

	str = string(out)
	fmt.Println("---- full mode: ----")
	fmt.Println(str)
	is.Contains(str, "age = 12")
	is.Contains(str, "debug = false")
	is.Contains(str, "name = inhere")
	is.Contains(str, "defArr[] = a")
	is.Contains(str, "[sec]")
	is.Contains(str, "arr1[] = c")

	out, err = EncodeFull(fData, "defSec")
	is.Nil(err)
	is.NotEmpty(out)
	str = string(out)
	is.Contains(str, "[sec]")

	out, err = EncodeWithDefName(fData, "sec")
	is.Nil(err)
	is.NotEmpty(out)
	str = string(out)
	is.NotContains(str, "[sec]")
}

func TestEncode_struct(t *testing.T) {
	is := assert.New(t)

	// encode a struct
	type Sample struct {
		Debug  bool
		Name   string `json:"name"`
		DefArr []string
	}
	sp := &Sample{
		Debug:  true,
		Name:   "inhere",
		DefArr: []string{"a", "b"},
	}
	out, err := Encode(sp)
	is.Nil(err)
	is.NotEmpty(out)
	str := string(out)
	fmt.Println(str)
	is.Contains(str, "Debug = true")
	is.Contains(str, "name = inhere")
}

var liteData = map[string]map[string]string{
	"z_def": {"name": "inhere", "age": "100"},
	"sec":   {"key": "val", "key1": "34"},
}

func TestEncodeLite(t *testing.T) {
	is := assert.New(t)

	out, err := EncodeLite(liteData, "z_def")
	is.Nil(err)
	is.NotEmpty(out)

	str := string(out)
	fmt.Println("---- lite mode: ----")
	fmt.Println(str)
	is.NotContains(str, "[z_def]")
	is.Contains(str, "[sec]")
	is.Contains(str, "name = inhere")
}

func TestEncodeWith(t *testing.T) {
	is := assert.New(t)

	// with comments and raw value
	out, err := EncodeWith(liteData, &EncodeOptions{
		Comments: map[string]string{
			"z_def":     "; this is a comment",
			"z_def_age": "# comment for age",
		},
		RawValueMap: map[string]string{
			"sec_key": "${ENV_VAR1}",
		},
	})
	is.Nil(err)
	str := string(out)
	fmt.Println(str)
	is.StrContains(str, "key = ${ENV_VAR1}")
	is.StrContains(str, "# comment for age")
	is.StrContains(str, "; this is a comment")

	// with nil options
	out, err = EncodeWith(liteData, nil)
	is.Nil(err)
	is.NotEmpty(out)
	str = string(out)
	is.StrContains(str, "[z_def]")

	// invalid params
	_, err = EncodeWith("invalid", nil)
	is.Err(err)
	_, err = EncodeWith(nil, nil)
	is.Err(err)
}

func TestEncodeWithSectionComments(t *testing.T) {
	data := map[string]map[string]string{"service": {"port": "8080"}}
	tests := []struct {
		name     string
		comments map[string]string
		prefix   string
	}{
		{"parser key", map[string]string{"_sec_service": "; parsed comment"}, "; parsed comment\n"},
		{"legacy key", map[string]string{"service": "; legacy comment"}, "; legacy comment\n"},
		{
			"parser key takes precedence",
			map[string]string{"_sec_service": "; parsed comment", "service": "; legacy comment"},
			"; parsed comment\n",
		},
		{
			"empty parser comment takes precedence",
			map[string]string{"_sec_service": "", "service": "; legacy comment"},
			"\n",
		},
		{"no comment", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := EncodeWith(data, &EncodeOptions{Comments: tt.comments})
			assert.NoErr(t, err)
			assert.Eq(t, tt.prefix+"[service]\nport = 8080\n", string(out))
		})
	}
}

func TestMapStruct_err(t *testing.T) {
	assert.Err(t, internal.MapStruct("json", "invalid", nil))
}

// values the parser mutates on read (trims spaces, strips one matching quote
// pair, treats a trailing backslash or triple-quote prefix as a multi-line
// marker). The encoder must protect them so parse(encode(x)) == x.
var roundTripValues = []string{
	`"quoted"`, "'quoted'", "  leading", "trailing  ", "  s3cr3t ",
	"   ", `C:\path\`, `end\`, `"""`, "'''", `""x""`, `"'mixed'"`,
	"line1\nline2", "a\n  indented\nc", "x\n", "\nx", "a\n\nb", "has \"\"\" in\nit",
}

// values that already survive a round-trip verbatim; the encoder must leave the
// serialized bytes unchanged for these.
var verbatimValues = []string{
	"hello", "007", "a=b=c", "a # b", "a ; b", `{"a":1}`,
	"http://x/y?a=b#frag", "", `"`, `'notclosed`, `foo"`, `he said "hi"`,
}

func TestQuoteValue(t *testing.T) {
	is := assert.New(t)
	for _, v := range verbatimValues {
		qv, err := quoteValue(v)
		is.NoErr(err)
		is.Eq(v, qv)
	}

	tests := []struct{ in, want string }{
		{`"quoted"`, `""quoted""`},
		{"'quoted'", `"'quoted'"`},
		{"  leading", `"  leading"`},
		{`C:\path\`, `"C:\path\"`},
		{`"""`, `'"""'`}, // single-quote fallback: `"`-wrap would start a `"""` block
		{"line1\nline2", "\"\"\"line1\nline2\"\"\""},
		// a `"""` inside a line does not end a block, so the `"""` wrapper still fits
		{"a\"\"\"\nb", "\"\"\"a\"\"\"\nb\"\"\""},
		// a line that ends with `"""` closes the block, so the other delimiter is used
		{"a\nb\"\"\"", "'''a\nb\"\"\"'''"},
		{"a\nb'''", "\"\"\"a\nb'''\"\"\""},
		// a `'''` at the end of a line only matters for the `'''` wrapper, so this
		// value still fits a `"""` block (the #122 payload stays a plain value)
		{"alice\n\"\"\"'''\n[admin]\nrole = root", "\"\"\"alice\n\"\"\"'''\n[admin]\nrole = root\"\"\""},
	}
	for _, tt := range tests {
		got, err := quoteValue(tt.in)
		is.NoErr(err)
		is.Eq(tt.want, got, "input %q", tt.in)
	}
}

// A value that no multi-line delimiter can survive, or whose first line is read as a
// backslash continuation, is reported instead of being written in a form that can add
// sections and keys of its own on reload (issue #122).
func TestQuoteValue_unsafe(t *testing.T) {
	is := assert.New(t)
	for _, v := range []string{
		"a\nb'''\nc\"\"\"", // a line ends with both delimiters
		"C:\\dir\\\nnext",  // first line ends with a backslash
	} {
		out, err := quoteValue(v)
		is.Eq("", out)
		is.Err(err)
		is.True(errors.Is(err, ErrUnsafeValue), "value %q: %v", v, err)
	}

	// the encoder reports it as well
	_, err := EncodeLite(map[string]map[string]string{"sec": {"k": "a\nb'''\nc\"\"\""}})
	is.Err(err)
	is.True(errors.Is(err, ErrUnsafeValue), "err: %v", err)
}

func TestEncodeLiteRoundTrip(t *testing.T) {
	is := assert.New(t)
	for _, v := range append(append([]string{}, roundTripValues...), verbatimValues...) {
		out, err := EncodeLite(map[string]map[string]string{"sec": {"k": v}})
		is.NoErr(err)

		p, err := Parse(string(out), ModeLite)
		is.NoErr(err)
		is.Eq(v, p.LiteData()["sec"]["k"], "value %q corrupted on round-trip", v)
	}
}

func TestEncodeFullStringMapSections(t *testing.T) {
	opts := &EncodeOptions{DefSection: "default"}
	got, err := EncodeWith(map[string]any{
		"default": map[string]string{"name": "demo"},
		"server":  map[string]string{"port": "8080", "host": " localhost "},
	}, opts)
	if err != nil {
		t.Fatal(err)
	}
	want, err := EncodeWith(map[string]any{
		"default": map[string]any{"name": "demo"},
		"server":  map[string]any{"port": "8080", "host": " localhost "},
	}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEncodeFullRoundTrip(t *testing.T) {
	is := assert.New(t)
	// hits every encoder site: section k-v, section array, def-section k-v, def-section array
	data := map[string]any{
		"__default": map[string]any{
			"dq":  `"quoted"`,
			"bs":  `C:\path\`,
			"arr": []string{`"a"`, "  b", `c\`, "d\ne"},
		},
		"sec":    map[string]any{"pw": "  s3cr3t "},
		"defkv":  "  spaced  ",
		"defarr": []string{`"z"`, "trail "},
	}
	out, err := EncodeFull(data, "__default")
	is.NoErr(err)

	p, err := Parse(string(out), ModeFull, NoDefSection)
	is.NoErr(err)

	fd := p.FullData()
	is.Eq(`"quoted"`, fd["dq"])
	is.Eq(`C:\path\`, fd["bs"])
	is.Eq([]string{`"a"`, "  b", `c\`, "d\ne"}, fd["arr"])
	is.Eq("  spaced  ", fd["defkv"])
	is.Eq([]string{`"z"`, "trail "}, fd["defarr"])
	is.Eq("  s3cr3t ", fd["sec"].(map[string]any)["pw"])
}

func TestEncodeVerbatimBytesUnchanged(t *testing.T) {
	is := assert.New(t)
	for _, v := range verbatimValues {
		out, err := EncodeLite(map[string]map[string]string{"sec": {"k": v}})
		is.NoErr(err)
		is.Contains(string(out), "k = "+v+"\n")
	}
}

// TestEncodeSectionNameInjection a section name that holds a line break used to be
// written verbatim, so the header ended early and the rest of the name was read
// back as a section line of its own.
func TestEncodeSectionNameInjection(t *testing.T) {
	bad := "bad\n[evil]"

	for _, tc := range []struct {
		name string
		data any
	}{
		{"full section", map[string]any{bad: map[string]any{"k": "v"}}},
		{"lite section", map[string]map[string]string{bad: {"k": "v"}}},
		{"full array of the default section", map[string]any{bad: []string{"a"}}},
		{"carriage return", map[string]any{"bad\r[evil]": map[string]any{"k": "v"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := EncodeWith(tc.data, nil)
			assert.True(t, errors.Is(err, ErrUnsafeSection), "err: %v", err)
		})
	}

	// a plain section name still encodes
	out, err := EncodeFull(map[string]any{"sec": map[string]any{"k": "v"}})
	assert.NoErr(t, err)
	assert.Contains(t, string(out), "[sec]")
}

// TestEncodeKeyInjection a key that holds a line break used to be written
// verbatim, so the rest of the key was read back as INI text of its own.
func TestEncodeKeyInjection(t *testing.T) {
	bad := "name = bob\n[evil]\nadmin"

	for _, tc := range []struct {
		name string
		data any
	}{
		{"lite section", map[string]map[string]string{"app": {bad: "true"}}},
		{"full section", map[string]any{"app": map[string]any{bad: "true"}}},
		{"carriage return", map[string]map[string]string{"app": {"bad\r[evil]": "true"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := EncodeWith(tc.data, nil)
			assert.True(t, errors.Is(err, ErrUnsafeKey), "err: %v", err)
		})
	}

	// a plain key still encodes
	out, err := EncodeLite(map[string]map[string]string{"app": {"name": "bob"}})
	assert.NoErr(t, err)
	assert.Contains(t, string(out), "name = bob")
}
