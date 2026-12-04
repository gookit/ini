package parser

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestEncodeOtherSliceTypes(t *testing.T) {
	data := map[string]any{
		"ports":  []int64{80, 443},
		"ratios": []float64{1.5, 2},
		"mixed":  []any{"a", 1, true},
		"network": map[string]any{
			"ports": []uint16{3000, 8080},
			"name":  "dev",
		},
	}
	want := map[string]any{
		"ports":  []string{"80", "443"},
		"ratios": []string{"1.5", "2"},
		"mixed":  []string{"a", "1", "true"},
		"network": map[string]any{
			"ports": []string{"3000", "8080"},
			"name":  "dev",
		},
	}

	out, err := Encode(data)
	assert.NoErr(t, err)
	p, err := Parse(string(out), ModeFull, NoDefSection)
	assert.NoErr(t, err)
	assert.Eq(t, want, p.FullData())
}

func TestEncodeStructWithInt64Slice(t *testing.T) {
	type conf struct {
		Name  string
		Ports []int64
	}

	out, err := Encode(conf{Name: "dev", Ports: []int64{80, 443}})
	assert.NoErr(t, err)

	p, err := Parse(string(out), ModeFull, NoDefSection)
	assert.NoErr(t, err)
	assert.Eq(t, map[string]any{"Name": "dev", "Ports": []string{"80", "443"}}, p.FullData())
}
