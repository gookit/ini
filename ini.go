/*
Package ini is a ini config file/data manage implement

Source code and other details for the project are available at GitHub:

	https://github.com/gookit/ini

INI parser is: https://github.com/gookit/ini/parser
*/
package ini

import (
	"errors"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/gookit/goutil/maputil"
)

// some default constants
const (
	SepSection = "."
	DefTagName = "ini"
)

var (
	errEmptyKey = errors.New("ini: key name cannot be empty")
	errNotFound = errors.New("ini: key does not exist in the config")
	errReadonly = errors.New("ini: config manager instance in 'readonly' mode")
	// default instance
	dc = New()
)

// Section in INI config
type Section map[string]string

type rawValueKey struct {
	section string
	key     string
}

// Ini config data manager
type Ini struct {
	errMu sync.Mutex // conversion errors can change even in readonly mode
	err   error
	opts  *Options
	lock  sync.RWMutex
	data  map[string]Section
	// regex for match user var. eg: %(VAR_NAME)s
	varRegex *regexp.Regexp
	// backup raw value line map, use for encode export.
	// will backup the value on contains var, ENV.
	rawBak map[rawValueKey]string
	// comments map, key is `section +"_"+ key`.
	comments map[string]string
}

/*************************************************************
 * config instance
 *************************************************************/

// New a config instance, with default options
func New() *Ini {
	return &Ini{
		data: make(map[string]Section),
		opts: newDefaultOptions(),
		// val backup init
		rawBak: make(map[rawValueKey]string, 6),
	}
}

// NewWithOptions new an instance and with some options
//
// Usage:
//
//	ini.NewWithOptions(ini.ParseEnv, ini.Readonly)
func NewWithOptions(opts ...func(*Options)) *Ini {
	c := New()
	// apply options
	c.WithOptions(opts...)
	return c
}

// Default config instance
func Default() *Ini { return dc }

// Reset all data for the default.
// If you want reset instance, use `ini.ResetStd()`
func Reset() { dc.Reset() }

// ResetStd instance
func ResetStd() { dc = New() }

func (c *Ini) ensureInit() {
	if !c.IsEmpty() {
		return
	}

	if c.data == nil {
		c.data = make(map[string]Section)
	}

	if c.opts == nil {
		c.opts = newDefaultOptions()
	}

	// build var regex. default is `%\(([\w-:]+)\)s`
	if c.opts.ParseVar && c.varRegex == nil {
		// regexStr := `%\([\w-:]+\)s`
		l := regexp.QuoteMeta(c.opts.VarOpen)
		r := regexp.QuoteMeta(c.opts.VarClose)

		// build like: `%\(([\w-:]+)\)s`
		regStr := l + `([\w-` + c.opts.SectionSep + `]+)` + r
		c.varRegex = regexp.MustCompile(regStr)
	}
}

/*************************************************************
 * options func
 *************************************************************/

// GetOptions get options info.
//
// Notice: return is value. so, cannot change Ini instance
func GetOptions() Options {
	return dc.Options()
}

// Options get options info.
//
// Notice: return is value. so, cannot change options
func (c *Ini) Options() Options {
	return *c.opts
}

// WithOptions apply some options
func WithOptions(opts ...func(*Options)) {
	dc.WithOptions(opts...)
}

// WithOptions apply some options
func (c *Ini) WithOptions(opts ...func(*Options)) {
	if !c.IsEmpty() {
		panic("ini: cannot set options after data has been load")
	}

	// apply options
	for _, opt := range opts {
		opt(c.opts)
	}
}

// DefSection get default section name
func DefSection() string {
	return dc.opts.DefSection
}

// DefSection get default section name
func (c *Ini) DefSection() string {
	return c.opts.DefSection
}

/*************************************************************
 * data load
 *************************************************************/

// LoadFiles load data from files
func LoadFiles(files ...string) error { return dc.LoadFiles(files...) }

// LoadFiles load data from files
func (c *Ini) LoadFiles(files ...string) (err error) {
	c.ensureInit()

	for _, file := range files {
		err = c.loadFile(file, false)
		if err != nil {
			return
		}
	}
	return
}

// LoadExists load files, will ignore not exists
func LoadExists(files ...string) error { return dc.LoadExists(files...) }

// LoadExists load files, will ignore not exists
func (c *Ini) LoadExists(files ...string) (err error) {
	c.ensureInit()

	for _, file := range files {
		err = c.loadFile(file, true)
		if err != nil {
			return
		}
	}
	return
}

// LoadStrings load data from strings
func LoadStrings(strings ...string) error { return dc.LoadStrings(strings...) }

// LoadStrings load data from strings
func (c *Ini) LoadStrings(strings ...string) (err error) {
	c.ensureInit()

	for _, str := range strings {
		err = c.parse(str)
		if err != nil {
			return
		}
	}
	return
}

// LoadData load data map
func LoadData(data map[string]Section) error { return dc.LoadData(data) }

// LoadData load data map. With IgnoreCase, ordinary section names and keys are
// processed in lexical order before normalization; later colliding names or keys
// win. An exact match for DefSection keeps its spelling on every load.
func (c *Ini) LoadData(data map[string]Section) (err error) {
	c.ensureInit()

	if c.opts.IgnoreCase && len(data) > 0 {
		normalized := make(map[string]Section, len(data))
		names := maputil.Keys(data)
		sort.Strings(names)
		for _, name := range names {
			values := data[name]
			// Default-section lookups use the configured name verbatim.
			if name != c.opts.DefSection {
				name = c.formatKey(name)
			}
			section := normalized[name]
			if section == nil && values != nil {
				section = make(Section, len(values))
			}
			copyLowerKeys(section, values)
			normalized[name] = section
		}
		data = normalized
	}
	if len(c.data) == 0 {
		// Later writes must not change the caller's maps.
		c.data = make(map[string]Section, len(data))
		for name, sec := range data {
			c.data[name] = copySection(sec)
		}
		return
	}

	for name, sec := range data {
		// IgnoreCase already normalized the names above. Folding them again
		// would turn a configured default such as "Main" into a separate "main".
		if !c.opts.IgnoreCase {
			name = c.formatKey(name)
		}
		if err = c.setSection(name, sec); err != nil {
			return
		}
	}
	return
}

func (c *Ini) loadFile(file string, loadExist bool) (err error) {
	// open file
	fd, err := os.Open(file)
	if err != nil {
		// skip not exist file
		if os.IsNotExist(err) && loadExist {
			return nil
		}

		return
	}
	//noinspection GoUnhandledErrorResult
	defer fd.Close()

	// read file content
	bts, err := io.ReadAll(fd)
	if err == nil {
		err = c.parse(string(bts))
		if err != nil {
			return
		}
	}
	return
}

/*************************************************************
 * helper methods
 *************************************************************/

// HasKey check key exists
func HasKey(key string) bool { return dc.HasKey(key) }

// HasKey check key exists
func (c *Ini) HasKey(key string) (ok bool) {
	_, ok = c.GetValue(key)
	return
}

// Delete value by key
func Delete(key string) bool { return dc.Delete(key) }

// Delete value by key
func (c *Ini) Delete(key string) (ok bool) {
	if c.opts.Readonly {
		return
	}

	key = c.formatKey(key)
	if key == "" {
		return
	}

	sec, key := c.splitSectionAndKey(key)
	mp, ok := c.data[sec]
	if !ok {
		return
	}

	// key in a section
	if _, ok = mp[key]; ok {
		delete(mp, key)
		delete(c.rawBak, rawValueKey{sec, key})
		delete(c.comments, sec+"_"+key)
		c.data[sec] = mp
	}
	return
}

// Reset all loaded data
func (c *Ini) Reset() {
	c.setConversionError(nil)
	c.data = make(map[string]Section)
	c.rawBak = make(map[rawValueKey]string, 6)
	c.comments = nil
}

// IsEmpty config data is empty
func IsEmpty() bool { return len(dc.data) == 0 }

// IsEmpty config data is empty
func (c *Ini) IsEmpty() bool {
	return len(c.data) == 0
}

// Data get all data from default instance
func Data() map[string]Section { return dc.data }

// Data get all data
func (c *Ini) Data() map[string]Section {
	return c.data
}

// Error get
func Error() error { return dc.Error() }

func (c *Ini) setConversionError(err error) {
	c.errMu.Lock()
	c.err = err
	c.errMu.Unlock()
}

// Error returns the last conversion error since Reset.
func (c *Ini) Error() error {
	c.errMu.Lock()
	defer c.errMu.Unlock()
	return c.err
}

/*************************************************************
 * internal helper methods
 *************************************************************/

func (c *Ini) splitSectionAndKey(key string) (string, string) {
	sep := c.opts.SectionSep
	// default find from default Section
	name := c.opts.DefSection

	// get val by path. eg "log.dir"
	if strings.Contains(key, sep) {
		ss := strings.SplitN(key, sep, 2)
		name, key = strings.TrimSpace(ss[0]), strings.TrimSpace(ss[1])
	}

	return name, key
}

// format key by some options
func (c *Ini) formatKey(key string) string {
	sep := c.opts.SectionSep
	key = strings.TrimSpace(key)
	for sep != "" && strings.HasPrefix(key, sep) {
		key = strings.TrimPrefix(key, sep)
	}
	for sep != "" && strings.HasSuffix(key, sep) {
		key = strings.TrimSuffix(key, sep)
	}

	if c.opts.IgnoreCase {
		key = strings.ToLower(key)
	}

	return key
}

// copySection copies the values of a section. A nil section stays nil.
func copySection(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}

	dst := make(map[string]string, len(src))
	for key, val := range src {
		dst[key] = val
	}
	return dst
}

func mapKeyToLower(src map[string]string) map[string]string {
	newMp := make(map[string]string, len(src))
	copyLowerKeys(newMp, src)
	return newMp
}

// Match LoadData's collision rule for every section write.
func copyLowerKeys(dst, src map[string]string) {
	keys := maputil.Keys(src)
	sort.Strings(keys)
	for _, key := range keys {
		dst[strings.ToLower(key)] = src[key]
	}
}
