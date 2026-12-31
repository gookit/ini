package parser

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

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

// ErrUnsafeValue reports a value that the encoder cannot write so that it reads
// back as the same value: it holds line breaks and no multi-line delimiter is safe
// for it, or its first line is read as a backslash continuation instead of a block.
// The value is dropped instead of being written in a form that can add sections or
// keys of its own on reload.
var ErrUnsafeValue = errors.New("ini: value cannot be written safely")

// quoteValue wraps a value that would otherwise be corrupted on reload. It picks
// a quote style whose opening pair the parser won't read as a multi-line marker;
// the parser strips exactly this pair, so the round-trip is exact. Values that
// already survive verbatim are returned unchanged.
func quoteValue(v string) (string, error) {
	// a value with line breaks can only be read back as a multi-line block.
	if strings.Contains(v, "\n") {
		return quoteMultiLine(v)
	}
	if !needQuote(v) {
		return v, nil
	}
	if strings.HasPrefix(v, `""`) {
		return "'" + v + "'", nil
	}
	return `"` + v + `"`, nil
}

// quoteMultiLine writes a value with line breaks as a block. The reader starts the
// block at the leading mark and ends it at the first line whose trimmed text ends
// with that mark, so the mark must not end a value line — otherwise the rest of the
// value is read as INI text and can add sections and keys of its own (issue #122).
// The first line also must not end with a backslash, which the reader takes as a
// backslash continuation instead of a block start.
func quoteMultiLine(v string) (string, error) {
	lines := strings.Split(v, "\n")
	if strings.HasSuffix(lines[0], `\`) {
		return "", fmt.Errorf("%w: the first line ends with a backslash", ErrUnsafeValue)
	}
	// The reader trims the line that carries the closing mark before it looks for
	// the mark, so the last line comes back without its leading spaces, and a last
	// line that holds only spaces comes back empty.
	if last := lines[len(lines)-1]; last != "" && strings.TrimLeft(last, " \t") != last {
		return "", fmt.Errorf("%w: the last line starts with a space", ErrUnsafeValue)
	}

	for _, mark := range []string{`"""`, "'''"} {
		if !anyLineEndsWith(lines[1:], mark) {
			return mark + v + mark, nil
		}
	}
	return "", fmt.Errorf("%w: a line ends with every multi-line delimiter", ErrUnsafeValue)
}

// anyLineEndsWith reports whether the trimmed text of a line ends with mark. The
// reader trims a line before it looks for the closing mark.
func anyLineEndsWith(lines []string, mark string) bool {
	for _, ln := range lines {
		if strings.HasSuffix(strings.TrimSpace(ln), mark) {
			return true
		}
	}
	return false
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
			rv := reflect.Indirect(reflect.ValueOf(vd))
			if rv.Kind() != reflect.Struct {
				return nil, fmt.Errorf("ini: cannot encode %T as INI, want a map or struct", v)
			}
			return encodeFull(structToMap(rv), opts)
		}
		return nil, errors.New("ini: invalid data to encode as INI")
	}
}

// structToMap collects the exported fields of a struct. Nil pointers are skipped.
func structToMap(rv reflect.Value) map[string]any {
	mp := make(map[string]any, rv.NumField())
	for i := 0; i < rv.NumField(); i++ {
		sf := rv.Type().Field(i)
		if sf.PkgPath != "" { // unexported
			continue
		}

		name, squash := fieldName(sf)
		fv := reflect.Indirect(rv.Field(i))
		if name == "-" || !fv.IsValid() {
			continue
		}

		if tv, ok := fv.Interface().(time.Time); ok {
			mp[name] = tv.Format(time.RFC3339)
		} else if fv.Kind() != reflect.Struct {
			mp[name] = fv.Interface()
		} else if sub := structToMap(fv); squash {
			for key, val := range sub {
				mp[key] = val
			}
		} else {
			mp[name] = sub
		}
	}
	return mp
}

// fieldName returns the key of a struct field. It reads the same tag as the decoder
// (see TagName), and the "json" tag for a field without it.
func fieldName(sf reflect.StructField) (name string, squash bool) {
	tag, ok := sf.Tag.Lookup(TagName)
	if !ok {
		tag = sf.Tag.Get("json")
	}

	name, flags, _ := strings.Cut(tag, ",")
	if name = strings.TrimSpace(name); name == "" {
		name = sf.Name
	}
	return name, ok && strings.Contains(flags, "squash")
}

// Encode golang data(map, struct) to INI string.
//
// A struct field is written under the name in its "ini" tag, like Decode reads it.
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
		if err := checkSectionName(section); err != nil {
			return nil, err
		}

		item := data[section]
		if mp, ok := toAnyMap(item); ok {
			item = mp
		}
		switch tpData := item.(type) {
		case []int:
			for _, v := range tpData {
				fmt.Fprintf(buf, "%s[] = %d\n", section, v)
			}
		case []string: // array of the default section
			for _, v := range tpData {
				qv, qErr := quoteValue(v)
				if qErr != nil {
					return nil, qErr
				}
				buf.WriteString(section + "[] = " + qv + "\n")
			}
		case map[string]any: // is section
			if section != defSecName {
				secBuf.WriteString("[" + section + "]\n")
				if wErr := writeAnyMap(secBuf, tpData); wErr != nil {
					return nil, wErr
				}
			} else {
				if wErr := writeAnyMap(buf, tpData); wErr != nil {
					return nil, wErr
				}
			}

			if idx < maxLn {
				secBuf.WriteByte('\n')
			}
		default: // k-v of the default section
			wrote, wErr := writeArray(buf, section, tpData)
			if wErr != nil {
				return nil, wErr
			}
			if wrote {
				break
			}

			qv, qErr := quoteValue(valueText(tpData))
			if qErr != nil {
				return nil, qErr
			}
			buf.WriteString(section + " = " + qv + "\n")
		}
	}

	buf.WriteByte('\n')
	buf.Write(secBuf.Bytes())
	out = buf.Bytes()
	secBuf = nil
	return
}

// ErrUnsafeSection reports a section name that cannot be written as an INI header:
// a line break ends the header early, so the rest of the name is read as INI text
// and can add sections or keys of its own.
var ErrUnsafeSection = errors.New("ini: section name cannot be written safely")

// checkSectionName rejects a name that would end the header early on reload.
func checkSectionName(section string) error {
	if strings.ContainsAny(section, "\r\n") {
		return fmt.Errorf("%w: %q", ErrUnsafeSection, section)
	}
	return nil
}

// ErrUnsafeKey reports a key that cannot be written as an INI key: a line
// break ends the key early, so the rest of the key is read as INI text and
// can add sections and keys of its own.
var ErrUnsafeKey = errors.New("ini: key cannot be written safely")

// checkKey rejects a key that would end its line early on reload.
func checkKey(key string) error {
	if strings.ContainsAny(key, "\r\n") {
		return fmt.Errorf("%w: %q", ErrUnsafeKey, key)
	}
	return nil
}

// toAnyMap converts a map with string keys of any other value type, like
// map[string]string or map[string]int, so that it is written as a section.
func toAnyMap(v any) (map[string]any, bool) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Map || rv.Type().Key().Kind() != reflect.String {
		return nil, false
	}

	mp := make(map[string]any, rv.Len())
	for _, key := range rv.MapKeys() {
		mp[key.String()] = rv.MapIndex(key).Interface()
	}
	return mp, true
}

func writeAnyMap(buf *bytes.Buffer, data map[string]any) error {
	// sort the keys, otherwise the encoded output follows the map range order and
	// changes between runs. The lite encoder sorts its keys the same way.
	sortedKeys := make([]string, 0, len(data))
	for key := range data {
		sortedKeys = append(sortedKeys, key)
	}
	sort.Strings(sortedKeys)

	for _, key := range sortedKeys {
		if err := checkKey(key); err != nil {
			return err
		}
		item := data[key]
		switch tpData := item.(type) {
		case []int:
			for _, v := range tpData {
				fmt.Fprintf(buf, "%s[] = %d\n", key, v)
			}
		case []string: // array of the default section
			for _, v := range tpData {
				qv, qErr := quoteValue(v)
				if qErr != nil {
					return qErr
				}
				buf.WriteString(key + "[] = " + qv + "\n")
			}
		default: // k-v of the section
			wrote, wErr := writeArray(buf, key, tpData)
			if wErr != nil {
				return wErr
			}
			if wrote {
				continue
			}

			qv, qErr := quoteValue(valueText(tpData))
			if qErr != nil {
				return qErr
			}
			buf.WriteString(key + " = " + qv + "\n")
		}
	}
	return nil
}

// writeArray writes a slice or array of any other element type, like []int64,
// []float64 or []any, as `key[] = item` lines. fmt.Sprint would write it as
// `key = [1 2]`, which reads back as one string. Returns false when v is not
// such a value. A []byte is not treated as an array.
func writeArray(buf *bytes.Buffer, key string, v any) (bool, error) {
	rv := reflect.ValueOf(v)
	if k := rv.Kind(); k != reflect.Slice && k != reflect.Array {
		return false, nil
	}
	if rv.Type().Elem().Kind() == reflect.Uint8 {
		return false, nil
	}

	for i := 0; i < rv.Len(); i++ {
		qv, qErr := quoteValue(valueText(rv.Index(i).Interface()))
		if qErr != nil {
			return true, qErr
		}
		buf.WriteString(key + "[] = " + qv + "\n")
	}
	return true, nil
}

// valueText returns the text of a single value. fmt.Sprint writes a float like
// 1000000 as "1e+06", which cannot be read back as an integer, and nil as "<nil>".
// A JSON decoder returns every number as a float64.
func valueText(v any) string {
	if v == nil {
		return ""
	}
	if _, ok := v.(fmt.Stringer); ok {
		return fmt.Sprint(v)
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'f', -1, rv.Type().Bits())
	}
	return fmt.Sprint(v)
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
		if wErr := writeStrMap(buf, defSec, defSecName, opts); wErr != nil {
			return nil, wErr
		}
		buf.WriteByte('\n')
	}

	sort.Strings(sortedGroups)
	maxLn := len(sortedGroups) - 1
	for idx, section := range sortedGroups {
		if err := checkSectionName(section); err != nil {
			return nil, err
		}

		// comments for section
		s, ok := opts.Comments["_sec_"+section]
		if !ok {
			s, ok = opts.Comments[section]
		}
		if ok {
			buf.WriteString(s + "\n")
		}

		buf.WriteString("[" + section + "]\n")
		if wErr := writeStrMap(buf, data[section], section, opts); wErr != nil {
			return nil, wErr
		}

		if idx < maxLn {
			buf.WriteByte('\n')
		}
	}

	out = buf.Bytes()
	return
}

func writeStrMap(buf *bytes.Buffer, strMap map[string]string, section string, opts *EncodeOptions) error {
	sortedKeys := make([]string, 0, len(strMap))
	for key := range strMap {
		sortedKeys = append(sortedKeys, key)
	}

	sort.Strings(sortedKeys)
	for _, key := range sortedKeys {
		if err := checkKey(key); err != nil {
			return err
		}
		value := strMap[key]
		keyPath := section + "_" + key
		// add comments
		if s, ok := opts.Comments[keyPath]; ok {
			buf.WriteString(s + "\n")
		}

		if val1, ok := opts.RawValueMap[keyPath]; ok {
			value = val1
		}

		qv, qErr := quoteValue(value)
		if qErr != nil {
			return fmt.Errorf("%s: %w", keyPath, qErr)
		}
		buf.WriteString(key + " = " + qv + "\n")
	}
	return nil
}
