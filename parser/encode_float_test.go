package parser

import (
	"encoding/json"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestEncode_floatAndNil(t *testing.T) {
	opts := &EncodeOptions{}

	// a JSON decoder returns every number as a float64
	data := make(map[string]any)
	err := json.Unmarshal([]byte(`{
		"max_size": 1000000,
		"rate": 0.0000001,
		"sizes": [1000000, 2.5],
		"none": null,
		"db": {"id": 123456789012, "ids": [30000000], "none": null}
	}`), &data)
	assert.NoErr(t, err)

	bs, err := EncodeWith(data, opts)
	assert.NoErr(t, err)
	assert.Eq(t, `max_size = 1000000
none = 
rate = 0.0000001
sizes[] = 1000000
sizes[] = 2.5

[db]
id = 123456789012
ids[] = 30000000
none = 

`, string(bs))

	// the text can be read back into an integer
	var dst struct {
		MaxSize int `ini:"max_size"`
		Db      struct {
			ID  int64 `ini:"id"`
			Ids []int `ini:"ids"`
		} `ini:"db"`
	}
	assert.NoErr(t, Decode(bs, &dst))
	assert.Eq(t, 1000000, dst.MaxSize)
	assert.Eq(t, int64(123456789012), dst.Db.ID)
	assert.Eq(t, []int{30000000}, dst.Db.Ids)

	// a float32 keeps its short form
	bs, err = EncodeWith(map[string]any{"a": float32(0.1), "b": float32(16777216)}, opts)
	assert.NoErr(t, err)
	assert.Eq(t, "a = 0.1\nb = 16777216\n\n", string(bs))
}
