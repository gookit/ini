package parser

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/timex"
)

// needQuote reports whether emitting value verbatim would not survive a parse
// round-trip. The parser trims surrounding whitespace, strips one matching quote
// pair, and reads a trailing backslash or a triple-quote prefix as a multi-line
// marker.
func needQuote(v string) bool {
	if v == "" {
		return false
	}
	if strings.TrimSpace(v) != v {
		return true
	}
	if v[len(v)-1] == '\\' {
		return true
	}
	if len(v) > 2 {
		if strings.HasPrefix(v, `"""`) || strings.HasPrefix(v, "'''") {
			return true
		}
		if c := v[0]; (c == '"' || c == '\'') && v[len(v)-1] == c {
			return true
		}
	}
	return false
}

// quoteValue wraps a value that would otherwise be corrupted on reload. It picks
// a quote style whose opening pair the parser won't read as a multi-line marker;
// the parser strips exactly this pair, so the round-trip is exact. Values that
// already survive verbatim are returned unchanged.
func quoteValue(v string) string {
	// a value with line breaks can only be read back as a multi-line block.
	if strings.Contains(v, "\n") {
		if strings.Contains(v, `"""`) {
			return "'''" + v + "'''"
		}
		return `"""` + v + `"""`
	}
	if !needQuote(v) {
		return v
	}
	if strings.HasPrefix(v, `""`) {
		return "'" + v + "'"
	}
	return `"` + v + `"`
}

type EncodeOptions struct {
	// DefSection name
	DefSection string
	// AddExportDate add export date to head of file. default: true
	AddExportDate bool
	// Comments maps `section + "_" + key` to value comments and
	// `"_sec_" + section` to section comments. A plain section name is also
	// accepted when the prefixed key is absent.
	Comments map[string]string
	// RawValueMap raw value map, key is `section +"_"+ key`, value is raw value.
	//
	// TIP: if you want to set raw value to INI file, you can use this option. see `rawBak` in ini.Ini
	RawValueMap map[string]string
}

func newEncodeOptions(defSection []string) *EncodeOptions {
	opts := &EncodeOptions{AddExportDate: true}
	if len(defSection) > 0 {
		opts.DefSection = defSection[0]
	}
	return opts
}

// EncodeWith golang data(map, struct) to INI string, can with options.
func EncodeWith(v any, opts *EncodeOptions) ([]byte, error) {
	if opts == nil {
		opts = &EncodeOptions{AddExportDate: true}
	}

	switch vd := v.(type) {
	case map[string]any: // from full mode
		return encodeFull(vd, opts)
	case map[string]map[string]string: // from lite mode
		return encodeLite(vd, opts)
	default:
		if vd != nil {
			// as struct data, use structs.ToMap convert
			anyMap, err := structs.StructToMap(vd)
			if err != nil {
				return nil, err
			}
			return encodeFull(anyMap, opts)
		}
		return nil, errors.New("ini: invalid data to encode as INI")
	}
}

// Encode golang data(map, struct) to INI string.
func Encode(v any) ([]byte, error) { return EncodeWithDefName(v) }

// EncodeWithDefName golang data(map, struct) to INI, can set default section name
func EncodeWithDefName(v any, defSection ...string) (out []byte, err error) {
	return EncodeWith(v, newEncodeOptions(defSection))
}

// EncodeFull full mode data to INI, can set default section name
func EncodeFull(data map[string]any, defSection ...string) (out []byte, err error) {
	return encodeFull(data, newEncodeOptions(defSection))
}

// EncodeSimple data to INI
func EncodeSimple(data map[string]map[string]string, defSection ...string) ([]byte, error) {
	return encodeLite(data, newEncodeOptions(defSection))
}

// EncodeLite data to INI
func EncodeLite(data map[string]map[string]string, defSection ...string) (out []byte, err error) {
	return encodeLite(data, newEncodeOptions(defSection))
}

// EncodeFull full mode data to INI, can set default section name
func encodeFull(data map[string]any, opts *EncodeOptions) (out []byte, err error) {
	ln := len(data)
	if ln == 0 {
		return
	}

	defSecName := opts.DefSection
	sortedGroups := make([]string, 0, ln)
	for section := range data {
		sortedGroups = append(sortedGroups, section)
	}

	buf := &bytes.Buffer{}
	buf.Grow(ln * 4)
	if opts.AddExportDate {
		buf.WriteString("; exported at " + timex.Now().Datetime() + "\n\n")
	}

	sort.Strings(sortedGroups)
	maxLn := len(sortedGroups) - 1
	secBuf := &bytes.Buffer{}

	for idx, section := range sortedGroups {
		item := data[section]
		switch tpData := item.(type) {
		case []int:
			for _, v := range tpData {
				fmt.Fprintf(buf, "%s[] = %d\n", section, v)
			}
		case []string: // array of the default section
			for _, v := range tpData {
				buf.WriteString(section + "[] = " + quoteValue(v) + "\n")
			}
		// case map[string]string: // is section
		case map[string]any: // is section
			if section != defSecName {
				secBuf.WriteString("[" + section + "]\n")
				writeAnyMap(secBuf, tpData)
			} else {
				writeAnyMap(buf, tpData)
			}

			if idx < maxLn {
				secBuf.WriteByte('\n')
			}
		default: // k-v of the default section
			if writeArray(buf, section, tpData) {
				break
			}
			buf.WriteString(section + " = " + quoteValue(fmt.Sprint(tpData)) + "\n")
		}
	}

	buf.WriteByte('\n')
	buf.Write(secBuf.Bytes())
	out = buf.Bytes()
	secBuf = nil
	return
}

func writeAnyMap(buf *bytes.Buffer, data map[string]any) {
	for key, item := range data {
		switch tpData := item.(type) {
		case []int:
			for _, v := range tpData {
				fmt.Fprintf(buf, "%s[] = %d\n", key, v)
			}
		case []string: // array of the default section
			for _, v := range tpData {
				buf.WriteString(key + "[] = " + quoteValue(v) + "\n")
			}
		default: // k-v of the section
			if writeArray(buf, key, tpData) {
				continue
			}
			buf.WriteString(key + " = " + quoteValue(fmt.Sprint(tpData)) + "\n")
		}
	}
}

// writeArray writes a slice or array of any other element type, like []int64,
// []float64 or []any, as `key[] = item` lines. fmt.Sprint would write it as
// `key = [1 2]`, which reads back as one string. Returns false when v is not
// such a value. A []byte is not treated as an array.
func writeArray(buf *bytes.Buffer, key string, v any) bool {
	rv := reflect.ValueOf(v)
	if k := rv.Kind(); k != reflect.Slice && k != reflect.Array {
		return false
	}
	if rv.Type().Elem().Kind() == reflect.Uint8 {
		return false
	}

	for i := 0; i < rv.Len(); i++ {
		buf.WriteString(key + "[] = " + quoteValue(fmt.Sprint(rv.Index(i).Interface())) + "\n")
	}
	return true
}

func encodeLite(data map[string]map[string]string, opts *EncodeOptions) (out []byte, err error) {
	ln := len(data)
	if ln == 0 {
		return
	}

	defSecName := opts.DefSection
	sortedGroups := make([]string, 0, ln)
	for section := range data {
		// don't add section title for default section
		if section != defSecName {
			sortedGroups = append(sortedGroups, section)
		}
	}

	buf := &bytes.Buffer{}
	buf.Grow(ln * 4)
	if opts.AddExportDate {
		buf.WriteString("; exported at " + timex.Now().Datetime() + "\n\n")
	}

	// first, write default section values
	if defSec, ok := data[defSecName]; ok {
		writeStrMap(buf, defSec, defSecName, opts)
		buf.WriteByte('\n')
	}

	sort.Strings(sortedGroups)
	maxLn := len(sortedGroups) - 1
	for idx, section := range sortedGroups {
		// comments for section
		s, ok := opts.Comments["_sec_"+section]
		if !ok {
			s, ok = opts.Comments[section]
		}
		if ok {
			buf.WriteString(s + "\n")
		}

		buf.WriteString("[" + section + "]\n")
		writeStrMap(buf, data[section], section, opts)

		if idx < maxLn {
			buf.WriteByte('\n')
		}
	}

	out = buf.Bytes()
	return
}

func writeStrMap(buf *bytes.Buffer, strMap map[string]string, section string, opts *EncodeOptions) {
	sortedKeys := make([]string, 0, len(strMap))
	for key := range strMap {
		sortedKeys = append(sortedKeys, key)
	}

	sort.Strings(sortedKeys)
	for _, key := range sortedKeys {
		value := strMap[key]
		keyPath := section + "_" + key
		// add comments
		if s, ok := opts.Comments[keyPath]; ok {
			buf.WriteString(s + "\n")
		}

		if val1, ok := opts.RawValueMap[keyPath]; ok {
			value = val1
		}
		buf.WriteString(key + " = " + quoteValue(value) + "\n")
	}
}
