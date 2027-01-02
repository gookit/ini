package parser_test

import (
	"reflect"
	"testing"

	"github.com/gookit/ini/v2/parser"
)

func TestParserReuseWithParseMode(t *testing.T) {
	const oldInput = "old = discarded\n[oldsection]\nkey = stale\n"
	const newInput = "# new comment\nname = fresh\ntags[] = a\ntags[] = b\n[section]\nkey = current\n"

	for _, tt := range []struct {
		name       string
		new        func() *parser.Parser
		switchMode func(*parser.Parser)
		target     func() *parser.Parser
	}{
		{
			name: "lite to full",
			new:  func() *parser.Parser { return parser.NewLite() },
			switchMode: func(p *parser.Parser) {
				p.WithOptions(func(p *parser.Parser) { p.ParseMode = parser.ModeFull })
			},
			target: func() *parser.Parser { return parser.NewFulled() },
		},
		{
			name:       "full to lite",
			new:        func() *parser.Parser { return parser.NewFulled() },
			switchMode: func(p *parser.Parser) { p.ParseMode = parser.ModeLite },
			target:     func() *parser.Parser { return parser.NewLite() },
		},
		{
			name:       "lite to lite",
			new:        func() *parser.Parser { return parser.NewLite() },
			switchMode: func(*parser.Parser) {},
			target:     func() *parser.Parser { return parser.NewLite() },
		},
		{
			name:       "full to full",
			new:        func() *parser.Parser { return parser.NewFulled() },
			switchMode: func(*parser.Parser) {},
			target:     func() *parser.Parser { return parser.NewFulled() },
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := tt.new()
			initial := tt.new()
			for _, parser := range []*parser.Parser{p, initial} {
				if err := parser.ParseString(oldInput); err != nil {
					t.Fatal(err)
				}
			}
			tt.switchMode(p)

			fresh := tt.target()
			for i, input := range []string{newInput, "name = another\n"} {
				if i == 1 {
					p.Reset()
					fresh.Reset()
					if !reflect.DeepEqual(p.ParsedData(), fresh.ParsedData()) {
						t.Errorf("Reset returned %#v, want %#v", p.ParsedData(), fresh.ParsedData())
					}
				}
				if err := fresh.ParseString(input); err != nil {
					t.Fatal(err)
				}
				if err := p.ParseString(input); err != nil {
					t.Fatal(err)
				}
				if got, want := p.ParsedData(), fresh.ParsedData(); !reflect.DeepEqual(got, want) {
					t.Errorf("reused parser returned %#v; fresh parser returned %#v", got, want)
				}
				if got, want := p.Comments(), fresh.Comments(); !reflect.DeepEqual(got, want) {
					t.Errorf("reused parser returned comments %#v; fresh parser returned %#v", got, want)
				}
				// Switching modes must not write to the previous mode's data.
				if p.ParseMode != initial.ParseMode {
					var inactive any
					if initial.ParseMode == parser.ModeLite {
						inactive = p.LiteData()
					} else {
						inactive = p.FullData()
					}
					if !reflect.DeepEqual(inactive, initial.ParsedData()) {
						t.Errorf("inactive data = %#v, want unchanged %#v", inactive, initial.ParsedData())
					}
				}
			}
		})
	}
}

func TestParserReuseWithCustomCollector(t *testing.T) {
	type value struct {
		section, key, val string
		slice             bool
	}

	var got []value
	p := parser.NewLite()
	p.Collector = func(section, key, val string, isSlice bool) {
		got = append(got, value{section, key, val, isSlice})
	}
	const input = "[section]\nname = fresh\ntags[] = a\ntags[] = b\n"

	if err := p.ParseString(input); err != nil {
		t.Fatal(err)
	}
	if want := []value{{"section", "name", "fresh", false}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("lite collector result = %#v, want %#v", got, want)
	}

	p.ParseMode = parser.ModeFull
	got = nil
	if err := p.ParseString(input); err != nil {
		t.Fatal(err)
	}
	want := []value{
		{"section", "name", "fresh", false},
		{"section", "tags", "a", true},
		{"section", "tags", "b", true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("full collector result = %#v, want %#v", got, want)
	}
	if len(p.FullData()) != 0 {
		t.Errorf("custom collector populated default map: %#v", p.FullData())
	}

	p.ParseMode = parser.ModeLite
	got = nil
	if err := p.ParseString(input); err != nil {
		t.Fatal(err)
	}
	if want := []value{{"section", "name", "fresh", false}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("collector after return to lite = %#v, want %#v", got, want)
	}

	p.ParseMode = parser.ModeFull
	p.Collector = nil
	if err := p.ParseString(input); err != nil {
		t.Fatal(err)
	}
	wantData := map[string]any{
		"section": map[string]any{"name": "fresh", "tags": []string{"a", "b"}},
	}
	if !reflect.DeepEqual(p.FullData(), wantData) {
		t.Errorf("clearing the collector did not restore default: %#v, want %#v", p.FullData(), wantData)
	}
}

func TestParserReuseWithWrappedDefaultCollector(t *testing.T) {
	p := parser.NewLite()
	if err := p.ParseString("key = initial"); err != nil {
		t.Fatal(err)
	}
	collect := p.Collector
	if collect == nil {
		t.Fatal("default Collector is nil after parsing")
	}

	p.ParseMode = parser.ModeFull
	// Until the next parse, the default still collects into the initialized data.
	collect("s", "before", "next", false)
	if got := p.LiteSection("s")["before"]; got != "next" {
		t.Fatalf("saved collector wrote %q, want next", got)
	}
	p.Collector = func(section, key, val string, isSlice bool) {
		collect(section, key, "wrapped-"+val, isSlice)
	}
	if err := p.ParseString("[s]\nitems[] = next"); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"s": map[string]any{"items": []string{"wrapped-next"}}}
	if got := p.FullData(); !reflect.DeepEqual(got, want) {
		t.Fatalf("wrapped default collected %#v, want %#v", got, want)
	}
}
