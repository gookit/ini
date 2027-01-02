/*
Package parser is a Parser for parse INI format content to golang data

There are example data:

	# comments
	name = inhere
	age = 28
	debug = true
	hasQuota1 = 'this is val'
	hasQuota2 = "this is val1"
	shell = ${SHELL}
	noEnv = ${NotExist|defValue}

	; array in def section
	tags[] = a
	tags[] = b
	tags[] = c

	; comments
	[sec1]
	key = val0
	some = value
	stuff = things
	; array in section
	types[] = x
	types[] = y

how to use, please see examples:
*/
package parser

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strings"

	"github.com/gookit/goutil/strutil/textscan"
	"github.com/gookit/ini/v2/internal"
)

// match: [section]
var sectionRegex = regexp.MustCompile(`^\[(.*)]$`)

// match: [section] ; comment  (the section name itself holds no ']')
var sectionCommentRegex = regexp.MustCompile(`^\[([^\]]*)\]\s*([#;].*)$`)
var commentChars = []byte{'#', ';'}

// TokSection for mark a section
const TokSection = textscan.TokComments + 1 + iota

// IsCommentChar check is comment char
func IsCommentChar(ch byte) bool {
	for _, v := range commentChars {
		if ch == v {
			return true
		}
	}
	return false
}

// SectionMatcher match section line: [section]
type SectionMatcher struct{}

// sectionToken is a section header token; comment holds a trailing comment
// written on the header line itself, eg. "[service] ; settings".
type sectionToken struct {
	*textscan.StringToken
	comment string
}

// Match section line: [section], optionally followed by a comment
func (m *SectionMatcher) Match(text string, _ textscan.Token) (textscan.Token, error) {
	line := strings.TrimSpace(text)

	if matched := sectionCommentRegex.FindStringSubmatch(line); matched != nil {
		section := strings.TrimSpace(matched[1])
		tok := &sectionToken{
			StringToken: textscan.NewStringToken(TokSection, section),
			comment:     strings.TrimSpace(matched[2]),
		}
		return tok, nil
	}

	if matched := sectionRegex.FindStringSubmatch(line); matched != nil {
		section := strings.TrimSpace(matched[1])
		tok := textscan.NewStringToken(TokSection, section)
		return tok, nil
	}

	return nil, nil
}

// Parser definition for parse INI content.
type Parser struct {
	*Options
	// collectorMode is the mode whose data map was initialized for the last parse.
	collectorMode parseMode

	// comments map, key is name
	comments map[string]string

	// for full parse(allow array, map section)
	fullData map[string]any
	// for simple parse(section only allow map[string]string)
	liteData map[string]map[string]string
}

// New a lite mode Parser with some options
func New(fns ...OptFunc) *Parser {
	return &Parser{Options: NewOptions(fns...)}
}

// NewLite create a lite mode Parser. alias of New()
func NewLite(fns ...OptFunc) *Parser { return New(fns...) }

// NewSimpled create a lite mode Parser
func NewSimpled(fns ...func(*Parser)) *Parser {
	return New().WithOptions(fns...)
}

// NewFulled create a full mode Parser with some options
func NewFulled(fns ...func(*Parser)) *Parser {
	return New(WithParseMode(ModeFull)).WithOptions(fns...)
}

// Parse a INI data string to golang
func Parse(data string, mode parseMode, opts ...func(*Parser)) (p *Parser, err error) {
	p = New(WithParseMode(mode)).WithOptions(opts...)
	err = p.ParseString(data)
	return
}

// Decode INI content to golang data
func Decode(blob []byte, ptr any) error {
	rv := reflect.ValueOf(ptr)
	if rv.Kind() != reflect.Ptr {
		return fmt.Errorf("ini: Decode of non-pointer %s", reflect.TypeOf(ptr))
	}

	p, err := Parse(string(blob), ModeFull, NoDefSection)
	if err != nil {
		return err
	}

	return p.MapStruct(ptr)
}

// NoDefSection set don't return DefSection title
//
// Usage:
//
//	Parser.NoDefSection()
func NoDefSection(p *Parser) { p.NoDefSection = true }

// IgnoreCase set ignore-case
func IgnoreCase(p *Parser) { p.IgnoreCase = true }

// WithOptions apply some options
func (p *Parser) WithOptions(opts ...func(p *Parser)) *Parser {
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Unmarshal parse ini text and decode to struct
func (p *Parser) Unmarshal(v []byte, ptr any) error {
	if err := p.ParseBytes(v); err != nil {
		return err
	}
	return p.MapStruct(ptr)
}

/*************************************************************
 * do parsing
 *************************************************************/

// ParseString parse from string data
func (p *Parser) ParseString(str string) error {
	if str = strings.TrimSpace(str); str == "" {
		p.Reset()
		return nil
	}
	return p.ParseReader(strings.NewReader(str))
}

// ParseBytes parse from bytes data
func (p *Parser) ParseBytes(bts []byte) (err error) {
	if len(bts) == 0 {
		p.Reset()
		return nil
	}
	return p.ParseReader(bytes.NewBuffer(bts))
}

// utf8BOM is the byte order mark some editors write at the start of a UTF-8
// file. Left in place, it becomes part of the first key.
const utf8BOM = "\xef\xbb\xbf"

// NewBOMStrippedReader wraps r so that a leading UTF-8 BOM is dropped. Callers
// that drive a scanner of their own (eg. dotenv) use it to keep the first key
// clean, as ParseReader does.
func NewBOMStrippedReader(r io.Reader) *bufio.Reader {
	br := bufio.NewReader(r)
	if prefix, _ := br.Peek(len(utf8BOM)); string(prefix) == utf8BOM {
		_, _ = br.Discard(len(utf8BOM))
	}
	return br
}

// ParseReader parse from io reader
func (p *Parser) ParseReader(r io.Reader) (err error) {
	_, err = p.ParseFrom(bufio.NewScanner(NewBOMStrippedReader(r)))
	return
}

// init parser
func (p *Parser) init() {
	p.comments = make(map[string]string)
	p.collectorMode = p.ParseMode
	if p.Collector == nil {
		p.Collector = p.collectByMode
	}

	if p.collectorMode == ModeFull {
		p.fullData = make(map[string]any)
	} else {
		p.liteData = make(map[string]map[string]string)
	}
}

// ParseFrom a data scanner
func (p *Parser) ParseFrom(in *bufio.Scanner) (count int64, err error) {
	p.init()
	count = -1

	// create scanner
	ts := textscan.NewScanner(in)
	ts.AddKind(TokSection, "Section")
	ts.AddMatchers(
		&textscan.CommentsMatcher{
			InlineChars: commentChars,
		},
		&SectionMatcher{},
		&textscan.KeyValueMatcher{
			MergeComments: true,
			InlineComment: p.InlineComment,
		},
	)

	section := p.DefSection

	// scan and parsing
	for ts.Scan() {
		tok := ts.Token()

		// comments has been merged to value token
		if !tok.IsValid() || tok.Kind() == textscan.TokComments {
			continue
		}

		if tok.Kind() == TokSection {
			section = tok.Value()

			// collect comments: a comment on the header line itself wins
			// over one written on the lines above it
			if st, ok := tok.(*sectionToken); ok && st.comment != "" {
				p.comments["_sec_"+p.formatName(section)] = st.comment
			} else if textscan.IsKindToken(textscan.TokComments, ts.PrevToken()) {
				p.comments["_sec_"+p.formatName(section)] = ts.PrevToken().Value()
			}
			continue
		}

		// collect value
		if tok.Kind() == textscan.TokValue {
			vt := tok.(*textscan.ValueToken)

			var isSli bool
			key := vt.Key()

			// is array index
			if strings.HasSuffix(key, "[]") {
				// skip parse array on lite mode
				if p.ParseMode == ModeLite {
					continue
				}

				key = key[:len(key)-2]
				isSli = true
			}

			p.collectValue(section, key, vt.Value(), isSli)
			if vt.HasComment() {
				p.comments[p.formatName(section)+"_"+p.formatName(key)] = vt.Comment()
			}
		}
	}

	count = 0
	err = ts.Err()
	return
}

// formatName returns a section name or key the way the collected data holds it.
func (p *Parser) formatName(name string) string {
	if p.IgnoreCase {
		return strings.ToLower(name)
	}
	return name
}

func (p *Parser) collectValue(section, key, val string, isSlice bool) {
	if p.IgnoreCase {
		key = strings.ToLower(key)
		section = strings.ToLower(section)
	}

	if p.ReplaceNl {
		val = strings.ReplaceAll(val, `\n`, "\n")
	}

	p.Collector(section, key, val, isSlice)
}

func (p *Parser) collectByMode(section, key, val string, isSlice bool) {
	if p.collectorMode == ModeFull {
		p.collectFullValue(section, key, val, isSlice)
	} else {
		p.collectLiteValue(section, key, val, isSlice)
	}
}

func (p *Parser) collectFullValue(section, key, val string, isSlice bool) {
	if p.NoDefSection && section == p.formatName(p.DefSection) {
		// merge a repeated key the same way as in other sections
		switch cv := p.fullData[key].(type) {
		case nil:
			if isSlice {
				p.fullData[key] = []string{val}
			} else {
				p.fullData[key] = val
			}
		case string:
			if isSlice {
				p.fullData[key] = []string{cv, val}
			} else {
				p.fullData[key] = val
			}
		case []string:
			p.fullData[key] = append(cv, val)
		default: // the name is used by a section
			if !isSlice {
				p.fullData[key] = val
			}
		}
		return
	}

	secData, exists := p.fullData[section]
	// first create
	if !exists {
		if isSlice {
			p.fullData[section] = map[string]any{key: []string{val}}
		} else {
			p.fullData[section] = map[string]any{key: val}
		}
		return
	}

	switch sd := secData.(type) {
	case map[string]any: // existed section
		if curVal, ok := sd[key]; ok {
			switch cv := curVal.(type) {
			case string:
				if isSlice {
					sd[key] = []string{cv, val}
				} else {
					sd[key] = val
				}
			case []string:
				sd[key] = append(cv, val)
			default:
				return
			}
		} else {
			if isSlice {
				sd[key] = []string{val}
			} else {
				sd[key] = val
			}
		}
		p.fullData[section] = sd
	case string: // found default section value
		if isSlice {
			p.fullData[section] = map[string]any{key: []string{val}}
		} else {
			p.fullData[section] = map[string]any{key: val}
		}
	}
}

func (p *Parser) collectLiteValue(sec, key, val string, _ bool) {
	if p.IgnoreCase {
		key = strings.ToLower(key)
		sec = strings.ToLower(sec)
	}

	if strMap, ok := p.liteData[sec]; ok {
		strMap[key] = val
		p.liteData[sec] = strMap
	} else {
		// create the section if it does not exist
		p.liteData[sec] = map[string]string{key: val}
	}
}

/*************************************************************
 * export data
 *************************************************************/

// Decode the parsed data to struct ptr
func (p *Parser) Decode(ptr any) error { return p.MapStruct(ptr) }

// MapStruct mapping the parsed data to struct ptr
func (p *Parser) MapStruct(ptr any) (err error) {
	defSec := p.formatName(p.DefSection)

	// mapping for full mode data
	if p.ParseMode == ModeFull {
		if p.NoDefSection {
			return internal.MapStruct(p.TagName, p.fullData, ptr)
		}
		return internal.FullToStruct(p.TagName, defSec, p.fullData, ptr)
	}

	// mapping for lite mode data
	return internal.LiteToStruct(p.TagName, defSec, p.liteData, ptr)
}

/*************************************************************
 * helper methods
 *************************************************************/

// Comments get all comments
func (p *Parser) Comments() map[string]string { return p.comments }

// ParsedData get parsed data
func (p *Parser) ParsedData() any {
	if p.ParseMode == ModeFull {
		return p.fullData
	}
	return p.liteData
}

// FullData get parsed data by full parse
func (p *Parser) FullData() map[string]any {
	return p.fullData
}

// LiteData get parsed data by simple parse
func (p *Parser) LiteData() map[string]map[string]string {
	return p.liteData
}

// SimpleData get parsed data by simple parse
func (p *Parser) SimpleData() map[string]map[string]string {
	return p.liteData
}

// LiteSection get parsed data by simple parse
func (p *Parser) LiteSection(name string) map[string]string {
	return p.liteData[name]
}

// Reset parser, clear parsed data
func (p *Parser) Reset() {
	// p.parsed = false
	p.comments = make(map[string]string)
	if p.ParseMode == ModeFull {
		p.fullData = make(map[string]any)
	} else {
		p.liteData = make(map[string]map[string]string)
	}
}
