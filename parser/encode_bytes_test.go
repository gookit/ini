package parser

import (
	"strings"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// A []byte is not written as an array, but it was written with fmt.Sprint, so
// []byte("secret") became "[115 101 99 114 101 116]" and could not be read back.
func TestEncode_bytesAsText(t *testing.T) {
	type app struct {
		Name  string `ini:"name"`
		Token []byte `ini:"token"`
		DB    struct {
			Pass []byte `ini:"pass"`
		} `ini:"db"`
	}

	src := app{Name: "app", Token: []byte("secret")}
	src.DB.Pass = []byte("p@ss word")

	bs, err := EncodeWith(src, &EncodeOptions{})
	assert.NoErr(t, err)
	assert.Eq(t, strings.Join([]string{
		"name = app",
		"token = secret",
		"",
		"[db]",
		"pass = p@ss word",
		"",
		"",
	}, "\n"), string(bs))

	// the text is read back as the same bytes
	var dst app
	assert.NoErr(t, Decode(bs, &dst))
	assert.Eq(t, src, dst)

	// the same for a map value, a named byte slice, and empty bytes
	type rawText []byte
	bs, err = EncodeWith(map[string]any{
		"key":   []byte("value"),
		"raw":   rawText("text"),
		"empty": []byte(nil),
		"sec":   map[string]any{"key": []byte(" padded ")},
	}, &EncodeOptions{})
	assert.NoErr(t, err)
	assert.Eq(t, strings.Join([]string{
		"empty = ",
		"key = value",
		"raw = text",
		"",
		"[sec]",
		`key = " padded "`,
		"",
	}, "\n"), string(bs))

	// other slices are still written as array items
	bs, err = EncodeWith(map[string]any{"ids": []uint16{1, 2}}, &EncodeOptions{})
	assert.NoErr(t, err)
	assert.Eq(t, strings.Join([]string{"ids[] = 1", "ids[] = 2", "", ""}, "\n"), string(bs))
}
