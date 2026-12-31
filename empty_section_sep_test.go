package ini_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/ini/v2"
)

func TestEmptySectionSep(t *testing.T) {
	noSep := func(opts *ini.Options) { opts.SectionSep = "" }

	c := ini.NewWithOptions(noSep, ini.ParseVar)
	assert.NoErr(t, c.LoadStrings(`
name = inhere
log.level = debug
hello = hi %(name)s

[db]
host = localhost
`))

	// the keys of the default section are found, also a key with a dot
	assert.Eq(t, "inhere", c.String("name"))
	assert.Eq(t, "debug", c.String("log.level"))
	assert.Eq(t, "hi inhere", c.String("hello"))
	assert.True(t, c.HasKey("name"))
	assert.False(t, c.HasKey("db.host"))
	assert.Eq(t, "localhost", c.Section("db")["host"])

	// Set and Delete use the default section too
	assert.NoErr(t, c.Set("name", "tom"))
	assert.NoErr(t, c.Set("host", "127.0.0.1", "db"))
	assert.Eq(t, "tom", c.String("name"))
	assert.Eq(t, "127.0.0.1", c.Section("db")["host"])
	assert.Eq(t, []string{"db"}, c.SectionKeys(false))

	assert.True(t, c.Delete("log.level"))
	assert.False(t, c.HasKey("log.level"))
}
