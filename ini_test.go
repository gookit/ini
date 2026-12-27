package ini_test

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/ini/v2"
	"github.com/gookit/ini/v2/parser"
)

func Example() {
	// config, err := LoadFiles("testdata/tesdt.ini")
	// LoadExists will ignore not exists file
	err := ini.LoadExists("testdata/test.ini", "not-exist.ini")
	if err != nil {
		panic(err)
	}

	config := ini.Default()

	// load more, will override prev data by key
	_ = config.LoadStrings(`
age = 100
[sec1]
newK = newVal
some = change val
`)
	// fmt.Printf("%v\n", config.Data())

	iv := config.Int("age")
	fmt.Printf("get int\n - val: %v\n", iv)

	bv := config.Bool("debug")
	fmt.Printf("get bool\n - val: %v\n", bv)

	name := config.String("name")
	fmt.Printf("get string\n - val: %v\n", name)

	sec1 := config.StringMap("sec1")
	fmt.Printf("get section\n - val: %#v\n", sec1)

	str := config.String("sec1.key")
	fmt.Printf("get sub-value by path 'section.key'\n - val: %s\n", str)

	// can parse env name(ParseEnv: true)
	fmt.Printf("get env 'envKey' val: %s\n", config.String("shell"))
	fmt.Printf("get env 'envKey1' val: %s\n", config.String("noEnv"))

	// set value
	_ = config.Set("name", "new name")
	name = config.String("name")
	fmt.Printf("set string\n - val: %v\n", name)

	// export data to file
	// _, err = config.WriteToFile("testdata/export.ini")
	// if err != nil {
	// 	panic(err)
	// }

	// Out:
	// get int
	// - val: 100
	// get bool
	// - val: true
	// get string
	// - val: inhere
	// get section
	// - val: map[string]string{"stuff":"things", "newK":"newVal", "key":"val0", "some":"change val"}
	// get sub-value by path 'section.key'
	// - val: val0
	// get env 'envKey' val: /bin/zsh
	// get env 'envKey1' val: defValue
	// set string
	// - val: new name
}

var iniStr = `# comments in first line
name = inhere
age = 28
debug = true
 # comments for themes
themes = a,b,c
hasQuota1 = 'this is val'
hasQuota2 = "this is val1" # comments for hq2
shell = ${SHELL}
noEnv = ${NotExist|defValue}

; comments for sec1
[sec1]
age = 23
; comments for key
key = val0
some = value
stuff = things
user_name = inhere
`

func TestLoad(t *testing.T) {
	is := assert.New(t)

	err := ini.LoadFiles("testdata/test.ini")
	is.Nil(err)
	is.False(ini.IsEmpty())
	is.NotEmpty(ini.Data())

	err = ini.LoadFiles("no-file.ini")
	is.Err(err)

	err = ini.LoadExists("testdata/test.ini", "no-file.ini")
	is.Nil(err)
	is.NotEmpty(ini.Data())

	err = ini.LoadStrings("name = inhere")
	is.Nil(err)
	is.NotEmpty(ini.Data())
	is.False(ini.IsEmpty())

	// reset
	ini.Reset()

	err = ini.LoadStrings(" ")
	is.Nil(err)
	is.Empty(ini.Data())

	// load data
	err = ini.LoadData(map[string]ini.Section{
		"sec0": {"k": "v"},
	})
	is.Nil(err)
	is.True(ini.HasKey("sec0.k"))

	// test auto init and load data
	conf := new(ini.Ini)
	err = conf.LoadData(map[string]ini.Section{
		"sec0": {"k": "v"},
	})
	is.Nil(err)
	err = conf.LoadData(map[string]ini.Section{
		"name": {"k": "v"},
	})
	is.Nil(err)

	// test error
	err = conf.LoadFiles("testdata/error.ini")
	is.Err(err)

	err = conf.LoadExists("testdata/error.ini")
	is.Err(err)

	err = conf.LoadStrings("invalid string")
	is.Err(err)

	// reset
	ini.Reset()
}

func TestBasic(t *testing.T) {
	is := assert.New(t)
	defer ini.ResetStd()

	conf := ini.Default()
	is.Eq(parser.DefSection, conf.DefSection())
	is.Eq(parser.DefSection, ini.DefSection())

	conf.WithOptions(func(opts *ini.Options) {
		opts.DefSection = "myDef"
	})
	is.Eq("myDef", conf.DefSection())

	err := conf.LoadStrings(iniStr)
	is.Nil(err)

	is.True(conf.HasKey("name"))
	is.False(conf.HasKey("notExist"))

	is.True(conf.HasSection("sec1"))
	is.False(conf.HasSection("notExist"))

	is.Panics(func() {
		ini.WithOptions(ini.IgnoreCase)
	})
}

func TestLoadDataInitialIgnoreCase(t *testing.T) {
	for _, readonly := range []bool{false, true} {
		t.Run(fmt.Sprintf("readonly=%v", readonly), func(t *testing.T) {
			c := ini.NewWithOptions(ini.IgnoreCase, ini.ParseVar, func(o *ini.Options) { o.Readonly = readonly })
			data := map[string]ini.Section{
				"Service": {"PORT": "8080"},
				"service": {"HOST": "example.test", "URL": "https://%(HOST)s"},
				"Empty":   {},
				"nil":     nil,
			}
			assert.NoErr(t, c.LoadData(data))
			assert.Eq(t, "8080", c.Get("SERVICE.PORT"))
			assert.Eq(t, "example.test", c.Get("service.host"))
			assert.Eq(t, "https://example.test", c.Get("service.url"))
			assert.True(t, c.HasSection("EMPTY"))
			assert.True(t, c.Section("empty") != nil)
			assert.True(t, c.HasSection("NIL"))
			assert.Nil(t, c.Section("nil"))
			assert.Eq(t, ini.Section{"PORT": "8080"}, data["Service"])
			assert.Eq(t, ini.Section{"HOST": "example.test", "URL": "https://%(HOST)s"}, data["service"])
			if readonly {
				assert.Err(t, c.LoadData(map[string]ini.Section{"other": {"key": "value"}}))
			}
		})
	}
	t.Run("uppercase_variable_reference", func(t *testing.T) {
		c := ini.NewWithOptions(ini.IgnoreCase, ini.ParseVar)
		assert.NoErr(t, c.LoadData(map[string]ini.Section{
			"service": {"HOST": "example.test", "url": "https://%(HOST)s"},
		}))
		assert.Eq(t, "https://example.test", c.Get("service.url"))
	})
	t.Run("custom_default_section", func(t *testing.T) {
		c := ini.NewWithOptions(ini.IgnoreCase, func(o *ini.Options) { o.DefSection = "DEFAULT" })
		assert.NoErr(t, c.LoadData(map[string]ini.Section{"DEFAULT": {"key": "value"}}))
		assert.Eq(t, "value", c.Get("key"))
		assert.Eq(t, ini.Section{"key": "value"}, c.Section(""))
		assert.Empty(t, c.SectionKeys(false))
		assert.Eq(t, "DEFAULT", c.DefSection())
	})

	c := ini.New()
	assert.NoErr(t, c.LoadData(map[string]ini.Section{"Service": {"PORT": "8080"}}))
	assert.Eq(t, "8080", c.Get("Service.PORT"))
	assert.Eq(t, "", c.Get("service.port"))
}

func TestLoadDataCustomDefaultOverride(t *testing.T) {
	c := ini.NewWithOptions(ini.IgnoreCase, func(o *ini.Options) { o.DefSection = "Main" })
	assert.NoErr(t, c.LoadData(map[string]ini.Section{"Main": {"Host": "localhost", "Port": "80"}}))
	assert.NoErr(t, c.LoadData(map[string]ini.Section{"Main": {"PORT": "8080"}}))

	assert.Eq(t, "8080", c.Get("port"))
	assert.Eq(t, "localhost", c.Get("host"))
	assert.Empty(t, c.SectionKeys(false))

	var output bytes.Buffer
	_, err := c.WriteTo(&output)
	assert.NoErr(t, err)
	assert.Contains(t, output.String(), "port = 8080")
	assert.NotContains(t, output.String(), "[main]")
}

func TestSectionIgnoreCaseCollisions(t *testing.T) {
	values := map[string]string{"PORT": "1111", "port": "2222"}
	for i := 0; i < 100; i++ {
		c := ini.NewWithOptions(ini.IgnoreCase)
		assert.NoErr(t, c.SetSection("service", values))
		assert.Eq(t, "2222", c.Get("service.port"))

		assert.NoErr(t, c.Set("service.keep", "yes"))
		assert.NoErr(t, c.SetSection("service", values))
		assert.Eq(t, "2222", c.Get("service.port"))
		assert.Eq(t, "yes", c.Get("service.keep"))

		assert.NoErr(t, c.NewSection("service", values))
		assert.Eq(t, "2222", c.Get("service.port"))
		assert.Empty(t, c.Get("service.keep"))
	}
	assert.Eq(t, "1111", values["PORT"])
}

func TestLoadDataIgnoreCaseCollisions(t *testing.T) {
	data := map[string]ini.Section{
		"Service": {"PORT": "1111", "ONLY": "preserved"},
		"service": {"PORT": "2222"},
		"Keys":    {"VALUE": "upper", "value": "lower"},
	}
	for _, mode := range []string{"initial", "readonly", "subsequent"} {
		t.Run(mode, func(t *testing.T) {
			for i := 0; i < 300; i++ {
				c := ini.NewWithOptions(ini.IgnoreCase, func(o *ini.Options) { o.Readonly = mode == "readonly" })
				if mode == "subsequent" {
					assert.NoErr(t, c.LoadData(map[string]ini.Section{"other": {"key": "value"}}))
				}
				assert.NoErr(t, c.LoadData(data))
				if got := c.Get("service.port"); got != "2222" {
					t.Fatalf("load %d: section collision chose %q; want 2222", i, got)
				}
				if got := c.Get("keys.value"); got != "lower" {
					t.Fatalf("load %d: key collision chose %q; want lower", i, got)
				}
				assert.Eq(t, "preserved", c.Get("service.only"))
				assert.Eq(t, "1111", data["Service"]["PORT"])
				assert.Eq(t, "upper", data["Keys"]["VALUE"])
				if i == 0 {
					assert.Eq(t, ini.Section{"port": "2222", "only": "preserved"}, c.Data()["service"])
					assert.NotContains(t, c.SectionKeys(false), "Service")
					var output bytes.Buffer
					_, err := c.WriteTo(&output)
					assert.NoErr(t, err)
					assert.Contains(t, output.String(), "[service]")
					assert.NotContains(t, output.String(), "[Service]")
				}
			}
		})
	}
}

func TestIgnoreCase(t *testing.T) {
	is := assert.New(t)
	conf := ini.NewWithOptions(ini.IgnoreCase)

	err := conf.LoadStrings(`
kEy = val
[sEc]
sK = val
`)
	is.Nil(err)

	opts := conf.Options()
	is.True(opts.IgnoreCase)

	str := conf.String("KEY")
	is.Eq("val", str)

	str = conf.String("key")
	is.Eq("val", str)

	is.True(conf.Delete("key"))
	is.False(conf.HasKey("kEy"))

	_ = conf.Set("NK", "val1")
	str = conf.String("nk")
	is.Eq("val1", str)

	str = conf.String("Nk")
	is.Eq("val1", str)

	sec := conf.StringMap("sec")
	is.Eq("val", sec["sk"])

	err = conf.NewSection("NewSec", map[string]string{"kEy0": "val"})
	is.Nil(err)

	sec = conf.StringMap("newSec")
	is.Eq("val", sec["key0"])

	_ = conf.SetSection("NewSec", map[string]string{"key1": "val0"})
	str = conf.String("newSec.key1")
	is.Eq("val0", str)

	_ = conf.SetSection("newSec1", map[string]string{"k0": "v0"})
	is.True(conf.HasSection("newSec1"))
	is.True(conf.HasSection("newsec1"))
	is.True(conf.DelSection("newsec1"))
}

func TestReadonly(t *testing.T) {
	is := assert.New(t)
	conf := ini.NewWithOptions(ini.Readonly)

	err := conf.LoadStrings(`
key = val
[sec]
k = v
`)
	is.Nil(err)

	opts := conf.Options()
	is.True(opts.Readonly)

	err = conf.Set("newK", "newV")
	is.Err(err)

	err = conf.LoadData(map[string]ini.Section{
		"sec1": {"k": "v"},
	})
	is.Err(err)

	ok := conf.Delete("key")
	is.False(ok)

	ok = conf.DelSection("sec")
	is.False(ok)

	err = conf.SetSection("newSec1", map[string]string{"k0": "v0"})
	is.Err(err)
	is.False(conf.HasSection("newSec1"))

	err = conf.NewSection("NewSec", map[string]string{"kEy0": "val"})
	is.Err(err)

	// Readonly and ParseVar
	conf = ini.NewWithOptions(ini.Readonly, ini.ParseVar)
	err = conf.LoadStrings(`
key = val
[sec]
k = v
k1 = %(key)s
`)
	is.Nil(err)

	opts = conf.Options()
	is.True(opts.ParseVar)

	str := conf.Get("sec.k1")
	is.Eq("val", str)
}

func TestParseEnv(t *testing.T) {
	st := assert.New(t)
	conf := ini.NewWithOptions(ini.ParseEnv)

	err := conf.LoadStrings(`
key = ${PATH}
invalid = ${invalid
notExist = ${NotExist}
hasDefault = ${HasDef|defValue}
`)
	st.Nil(err)

	opts := conf.Options()
	st.True(opts.ParseEnv)
	st.False(opts.ParseVar)

	str := conf.Get("key")
	st.NotContains(str, "${")

	str = conf.Get("notExist")
	st.Eq("", str)

	str = conf.Get("invalid")
	st.Contains(str, "${")
	st.Eq("${invalid", str)

	str = conf.Get("hasDefault")
	st.NotContains(str, "${")
	st.Eq("defValue", str)
}

func TestStringMapKeepsVariableReferences(t *testing.T) {
	is := assert.New(t)
	conf := ini.NewWithOptions(ini.ParseVar)
	is.Nil(conf.LoadStrings("[web]\nhost = first\nurl = https://%(host)s/api"))
	is.Eq("https://first/api", conf.StringMap("web")["url"])

	is.Nil(conf.Set("web.host", "second"))
	is.Eq("https://second/api", conf.Get("web.url"))
	is.Eq("https://second/api", conf.Section("web")["url"])
}

func TestParseVar(t *testing.T) {
	is := assert.New(t)
	conf := ini.NewWithOptions(ini.ParseVar)
	err := conf.LoadStrings(`
key = val
ref = %(sec.host)s
invalid = %(secs
notExist = %(varNotExist)s
debug = true
[sec]
enable = %(debug)s
url = http://%(host)s/api
host = localhost
`)
	is.Nil(err)

	opts := conf.Options()
	is.False(opts.IgnoreCase)
	is.True(opts.ParseVar)
	// fmt.Println(conf.Data())

	str := conf.Get("invalid")
	is.Eq("%(secs", str)

	str = conf.Get("notExist")
	is.Eq("%(varNotExist)s", str)

	str = conf.Get("sec.host")
	is.Eq("localhost", str)

	str = conf.Get("ref")
	is.Eq("localhost", str)

	str = conf.Get("sec.enable")
	is.Eq("true", str)

	str = conf.Get("sec.url")
	is.Eq("http://localhost/api", str)

	mp := conf.StringMap("sec")
	is.Eq("true", mp["enable"])
}

func TestParseCustomRef(t *testing.T) {
	is := assert.New(t)
	conf := ini.NewWithOptions(func(opts *ini.Options) {
		*opts = ini.Options{
			IgnoreCase: false,
			ParseEnv:   false,
			ParseVar:   true,
			SectionSep: "|",
			VarOpen:    "${",
			VarClose:   "}",
			Readonly:   true,
		}
	})
	err := conf.LoadStrings(`
key = val
ref = ${sec|host}
invalid = ${secs
notExist = ${varNotExist}
debug = true
[sec]
enable = ${debug}
url = http://${host}/api
host = localhost
`)
	is.Nil(err)

	opts := conf.Options()
	is.False(opts.IgnoreCase)
	is.False(opts.ParseEnv)
	is.True(opts.ParseVar)
	is.Eq("|", opts.SectionSep)
	is.Eq("${", opts.VarOpen)
	is.Eq("}", opts.VarClose)

	str := conf.Get("invalid")
	is.Eq("${secs", str)

	str = conf.Get("notExist")
	is.Eq("${varNotExist}", str)

	str = conf.Get("sec|host")
	is.Eq("localhost", str)

	str = conf.Get("ref")
	is.Eq("localhost", str)

	str = conf.Get("sec|enable")
	is.Eq("true", str)

	str = conf.Get("sec|url")
	is.Eq("http://localhost/api", str)

	mp := conf.StringMap("sec")
	is.Eq("true", mp["enable"])

}

func TestIni_WriteTo(t *testing.T) {
	is := assert.New(t)

	err := ini.LoadStrings(iniStr)
	is.Nil(err)

	ns := ini.SectionKeys(false)
	is.Contains(ns, "sec1")
	is.NotContains(ns, ini.GetOptions().DefSection)

	ns = ini.SectionKeys(true)
	is.Contains(ns, "sec1")
	is.Contains(ns, ini.GetOptions().DefSection)

	conf := ini.Default()

	// export as INI string
	buf := &bytes.Buffer{}
	_, err = conf.WriteTo(buf)
	is.Nil(err)

	str := buf.String()
	is.Contains(str, "inhere")
	is.Contains(str, "[sec1]")

	// export as formatted JSON string
	str = conf.PrettyJSON()
	is.Contains(str, "inhere")
	is.Contains(str, "sec1")

	// export to file
	_, err = conf.WriteToFile("not/exist/export.ini")
	is.Err(err)

	// tip: write to a temp file, or the testdata file is changed on every test run
	n, err := conf.WriteToFile(filepath.Join(t.TempDir(), "export.ini"))
	is.True(n > 0)
	is.Nil(err)

	conf.Reset()
	is.Empty(conf.Data())

	conf = ini.New()
	str = conf.PrettyJSON()
	is.Eq("", str)
}

func TestParseVar_depthLimit(t *testing.T) {
	is := assert.New(t)

	// a long reference chain must stop, and keep the unresolved placeholder
	var sb strings.Builder
	for i := 0; i < 30; i++ {
		if i == 29 {
			fmt.Fprintf(&sb, "k%d = end\n", i)
		} else {
			fmt.Fprintf(&sb, "k%d = %%(k%d)s%d\n", i, i+1, i)
		}
	}

	conf := ini.NewWithOptions(ini.ParseVar)
	is.Nil(conf.LoadStrings(sb.String()))

	val := conf.Get("k0")
	// the recursion was stopped at the depth limit, the last reference is kept as is.
	// NOTE: the refs before the limit are still resolved, so the value is not empty.
	is.Contains(val, "%(")
	is.NotEmpty(val)

	// a short chain is resolved fully
	conf2 := ini.NewWithOptions(ini.ParseVar)
	is.Nil(conf2.LoadStrings("a = A\nb = %(a)s-B\nc = %(b)s-C\n"))
	is.Eq("A-B-C", conf2.Get("c"))
	is.NotContains(conf2.Get("c"), "%(")
}

func TestParseVar_nestedReference(t *testing.T) {
	is := assert.New(t)
	conf := ini.NewWithOptions(ini.ParseVar)
	err := conf.LoadStrings(`
name = inhere
base = %(name)s-x
full = %(base)s!
loopA = %(loopB)s
loopB = %(loopA)s
[sec]
dir = /data/%(full)s
log = %(dir)s/app.log
`)
	is.Nil(err)

	is.Eq("inhere-x!", conf.Get("full"))
	is.Eq("/data/inhere-x!/app.log", conf.Get("sec.log"))
	is.Eq("/data/inhere-x!/app.log", conf.StringMap("sec")["log"])
	// circular references must not hang
	is.Contains(conf.Get("loopA"), "%(")
}

func TestIni_WriteTo_keepsCommentsOfEarlierLoads(t *testing.T) {
	c := ini.New()
	assert.NoErr(t, c.LoadStrings("# about name\nname = tom\n# db section\n[db]\n# about host\nhost = a\n"))
	assert.NoErr(t, c.LoadStrings("# about age\nage = 3\n"))

	buf := &bytes.Buffer{}
	_, err := c.WriteTo(buf)
	assert.NoErr(t, err)

	out := buf.String()
	for _, want := range []string{"# about name\nname = tom", "# about age\nage = 3", "# db section\n[db]", "# about host\nhost = a"} {
		assert.StrContains(t, out, want)
	}

	// Reset drops the comments with the data
	c.Reset()
	assert.NoErr(t, c.LoadStrings("name = tom\n"))
	buf.Reset()
	_, err = c.WriteTo(buf)
	assert.NoErr(t, err)
	assert.NotContains(t, buf.String(), "# about name")
}

func TestIni_Delete_dropsTheComment(t *testing.T) {
	c := ini.New()
	assert.NoErr(t, c.LoadStrings("# old name\nname = tom\n# old db\n[db]\n# old host\nhost = a\n"))
	assert.True(t, c.Delete("name"))
	assert.True(t, c.DelSection("db"))
	assert.NoErr(t, c.LoadStrings("name = sam\n[db]\nhost = b\n"))

	buf := &bytes.Buffer{}
	_, err := c.WriteTo(buf)
	assert.NoErr(t, err)
	assert.NotContains(t, buf.String(), "# old")
}
