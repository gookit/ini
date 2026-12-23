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
