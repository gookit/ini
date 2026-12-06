package ini_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/ini/v2"
)

func TestLoadUTF8BOM(t *testing.T) {
	// A UTF-8 BOM at the start of the content must not become part of the first
	// key: editors on Windows write it by default.
	ini.Reset()
	assert.NoErr(t, ini.LoadStrings("\xef\xbb\xbfname = value\nport = 8080\n"))
	assert.Eq(t, "value", ini.String("name"))
	assert.Eq(t, 8080, ini.Int("port"))

	dir := t.TempDir()
	path := filepath.Join(dir, "bom.ini")
	assert.NoErr(t, os.WriteFile(path, []byte("\xef\xbb\xbfname = value\nport = 8080\n"), 0o644))

	ini.Reset()
	assert.NoErr(t, ini.LoadFiles(path))
	assert.Eq(t, "value", ini.String("name"))
	assert.Eq(t, 8080, ini.Int("port"))
}
