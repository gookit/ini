package ini_test

import (
	"bytes"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/ini/v2"
)

func TestIni_WriteTo_keepsCommentsWithIgnoreCase(t *testing.T) {
	c := ini.NewWithOptions(ini.IgnoreCase)
	assert.NoErr(t, c.LoadStrings("# about name\nName = tom\n# db section\n[Db]\n# about host\nHost = a\n"))

	buf := &bytes.Buffer{}
	_, err := c.WriteTo(buf)
	assert.NoErr(t, err)

	out := buf.String()
	for _, want := range []string{"# about name\nname = tom", "# db section\n[db]", "# about host\nhost = a"} {
		assert.StrContains(t, out, want)
	}
}

func TestIni_WriteTo_keepsTrailingSectionComment(t *testing.T) {
	c := ini.New()
	assert.NoErr(t, c.LoadStrings("[service] ; listening settings\nport = 8080\n"))
	assert.Eq(t, "8080", c.Get("service.port"))

	buf := &bytes.Buffer{}
	_, err := c.WriteTo(buf)
	assert.NoErr(t, err)
	assert.StrContains(t, buf.String(), "; listening settings\n[service]\nport = 8080")
}
