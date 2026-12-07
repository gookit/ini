// Package dotenv provide load .env data to os ENV
package dotenv

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gookit/goutil/fsutil"
	"github.com/gookit/ini/v2/parser"
)

var (
	// UpperEnvKey change key to upper on set ENV
	UpperEnvKey = true

	// DefaultName default file name
	DefaultName = ".env"

	// OnlyLoadExists only load on file exists
	OnlyLoadExists bool

	// save original Env data
	// originalEnv []string

	// cache all lib loaded ENV data
	loadedData  = map[string]string{}
	loadedFiles []string // cache all loaded files
)

// DontUpperEnvKey don't change key to upper on set ENV
func DontUpperEnvKey() { UpperEnvKey = false }

// LoadedData get all loaded data by dotenv
func LoadedData() map[string]string { return loadedData }

// LoadedFiles get all loaded files
func LoadedFiles() []string { return loadedFiles }

// Reset clear the previously set ENV value
func Reset() { ClearLoaded() }

// ClearLoaded clear the previously set ENV value
func ClearLoaded() {
	for key := range loadedData {
		_ = os.Unsetenv(key)
	}

	// reset
	loadedData = map[string]string{}
}

//
// -------------------- load env file/data --------------------
//

// Load parse dotenv file data to os ENV. default load ".env" file
//
// - NEW: filename support simple glob pattern. eg: ".env.*", "*.env"
//
// Usage:
//
//	dotenv.Load("./", ".env")
func Load(dir string, filenames ...string) (err error) {
	if len(filenames) == 0 {
		filenames = []string{DefaultName}
	}

	for _, filename := range filenames {
		// filename support simple glob pattern.
		if strings.ContainsRune(filename, '*') {
			if err = loadMatched(dir, filename); err != nil {
				break
			}
			continue
		}

		filePath := filepath.Join(dir, filename)
		if err = loadFile(filePath); err != nil {
			break
		}
	}
	return
}

// LoadMatched load env files by match filename pattern. Default pattern is *.env
//
// Usage:
//
//	dotenv.LoadMatched("./local")
//	dotenv.LoadMatched("./", "*.env")
func LoadMatched(dir string, patterns ...string) error {
	if !fsutil.DirExist(dir) {
		return nil
	}
	if len(patterns) == 0 {
		patterns = []string{"*.env"}
	}

	for _, pattern := range patterns {
		if err := loadMatched(dir, pattern); err != nil {
			return err
		}
	}
	return nil
}

func loadMatched(dir string, pattern string) error {
	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return err
	}

	if len(matches) == 0 {
		return nil
	}
	return LoadFiles(matches...)
}

// LoadExists only load on file exists. see Load
func LoadExists(dir string, filenames ...string) error {
	oldVal := OnlyLoadExists

	OnlyLoadExists = true
	err := Load(dir, filenames...)
	OnlyLoadExists = oldVal

	return err
}

// LoadFiles load ENV from given file path.
func LoadFiles(filePaths ...string) (err error) {
	for _, filePath := range filePaths {
		if err = loadFile(filePath); err != nil {
			break
		}
	}
	return
}

// LoadExistFiles load ENV from given files, only load exists
func LoadExistFiles(filePaths ...string) error {
	oldVal := OnlyLoadExists
	defer func() {
		OnlyLoadExists = oldVal
	}()

	OnlyLoadExists = true
	return LoadFiles(filePaths...)
}

// LoadFromMap load data from given string map
func LoadFromMap(kv map[string]string) (err error) {
	for key, val := range kv {
		if UpperEnvKey {
			key = strings.ToUpper(key)
		}

		err = os.Setenv(key, val)
		if err != nil {
			break
		}

		// cache it
		loadedData[key] = val
	}
	return
}

//
// -------------------- get env value --------------------
//

// Get os ENV value by name
func Get(name string, defVal ...string) (val string) {
	if val1, ok := getVal(name); ok {
		return val1
	}

	if len(defVal) > 0 {
		val = defVal[0]
	}
	return
}

// Bool get a bool value by key
func Bool(name string, defVal ...bool) (val bool) {
	if str, ok := getVal(name); ok {
		val1, err := strconv.ParseBool(str)
		if err == nil {
			return val1
		}
	}

	if len(defVal) > 0 {
		val = defVal[0]
	}
	return
}

// Int get an int value by key
func Int(name string, defVal ...int) (val int) {
	if str, ok := getVal(name); ok {
		val, err := strconv.ParseInt(str, 10, 0)
		if err == nil {
			return int(val)
		}
	}

	if len(defVal) > 0 {
		val = defVal[0]
	}
	return
}

func getVal(name string) (val string, ok bool) {
	if UpperEnvKey {
		name = strings.ToUpper(name)
	}

	// cached
	if val = loadedData[name]; val != "" {
		ok = true
		return
	}

	// NOTICE: if is windows OS, os.Getenv() Key is not case-sensitive
	return os.LookupEnv(name)
}

// load and parse .env file data to os ENV
func loadFile(file string) (err error) {
	fd, err := os.Open(file)
	if err != nil {
		if OnlyLoadExists && os.IsNotExist(err) {
			return nil
		}
		return err
	}

	//noinspection GoUnhandledErrorResult
	defer fd.Close()

	// parse file contents. NOTE: the reader drops a leading UTF-8 BOM, which would
	// otherwise become part of the first key.
	p := parser.NewLite(parser.InlineComment)
	if _, err = p.ParseFrom(bufio.NewScanner(parser.NewBOMStrippedReader(fd))); err != nil {
		return
	}

	// set data to os ENV
	if mp := p.LiteSection(p.DefSection); len(mp) > 0 {
		err = LoadFromMap(mp)
	}

	// add to loadedFiles
	loadedFiles = append(loadedFiles, file)
	return
}
