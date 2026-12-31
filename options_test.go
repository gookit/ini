package ini_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/ini/v2"
)

func TestOptions_ReplaceNl(t *testing.T) {
	text := `
name = inhere
desc = i'm a developer, use\n go,php,java
`

	m := ini.NewWithOptions(ini.ReplaceNl)
	assert.NoErr(t, m.LoadStrings(text))

	assert.Eq(t, "i'm a developer, use\n go,php,java", m.String("desc"))
}

func TestWithOptionsAfterReset(t *testing.T) {
	c := ini.NewWithOptions(ini.ParseVar)
	assert.NoErr(t, c.LoadStrings("name = first\nvalue = %(name)s"))
	assert.Eq(t, "first", c.Get("value"))

	c.Reset()
	c.WithOptions(func(o *ini.Options) {
		o.VarOpen, o.VarClose = "{{", "}}"
	})
	assert.NoErr(t, c.LoadStrings("name = second\nvalue = {{name}}"))
	assert.Eq(t, "second", c.Get("value"))
}

func TestWithOptionsAfterEmptyLoad(t *testing.T) {
	c := ini.NewWithOptions(ini.ParseVar)
	assert.NoErr(t, c.LoadStrings(""))
	c.WithOptions(func(o *ini.Options) {
		o.SectionSep = ":"
	})
	assert.NoErr(t, c.LoadStrings("value = %(db:host)s\n[db]\nhost = localhost"))
	assert.Eq(t, "localhost", c.Get("value"))
}
