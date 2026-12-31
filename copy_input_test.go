package ini_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/ini/v2"
)

func TestWritesKeepCallerMaps(t *testing.T) {
	for name, load := range map[string]func(c *ini.Ini, values map[string]string) error{
		"LoadData": func(c *ini.Ini, values map[string]string) error {
			return c.LoadData(map[string]ini.Section{"app": values})
		},
		"LoadData again": func(c *ini.Ini, values map[string]string) error {
			assert.NoErr(t, c.LoadData(map[string]ini.Section{"other": {"key": "value"}}))
			return c.LoadData(map[string]ini.Section{"app": values})
		},
		"SetSection": func(c *ini.Ini, values map[string]string) error {
			return c.SetSection("app", values)
		},
		"NewSection": func(c *ini.Ini, values map[string]string) error {
			return c.NewSection("app", values)
		},
	} {
		t.Run(name, func(t *testing.T) {
			defaults := map[string]string{"host": "localhost", "port": "80"}
			c1, c2 := ini.New(), ini.New()
			assert.NoErr(t, load(c1, defaults))
			assert.NoErr(t, load(c2, defaults))

			assert.NoErr(t, c1.Set("app.port", "8080"))
			assert.NoErr(t, c1.LoadStrings("[app]\nname = demo"))
			assert.True(t, c1.Delete("app.host"))
			assert.Eq(t, map[string]string{"port": "8080", "name": "demo"}, c1.StringMap("app"))

			want := map[string]string{"host": "localhost", "port": "80"}
			assert.Eq(t, want, defaults)
			assert.Eq(t, want, c2.StringMap("app"))
		})
	}
}

func TestLoadDataKeepsCallerSections(t *testing.T) {
	data := map[string]ini.Section{"app": {"port": "80"}}
	c := ini.New()
	assert.NoErr(t, c.LoadData(data))
	assert.NoErr(t, c.Set("host", "localhost", "db"))
	assert.True(t, c.DelSection("app"))

	assert.Eq(t, map[string]ini.Section{"app": {"port": "80"}}, data)
}
