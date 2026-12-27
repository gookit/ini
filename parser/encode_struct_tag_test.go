package parser

import (
	"testing"
	"time"

	"github.com/gookit/goutil/testutil/assert"
)

type encodeTagBase struct {
	Region string `ini:"region_name"`
}

type encodeTagDB struct {
	Host string `ini:"db_host"`
	Port int    `ini:"db_port"`
}

type encodeTagConfig struct {
	encodeTagHidden string
	AppName         string        `ini:"app_name" json:"appName"`
	Debug           bool          `json:"debug_mode"`
	Level           string        // no tag
	Secret          string        `ini:"-"`
	Tags            []string      `ini:"tag_list"`
	Main            encodeTagDB   `ini:"main_db"`
	Replica         *encodeTagDB  `ini:"replica_db"`
	Unset           *encodeTagDB  `ini:"unset_db"`
	Base            encodeTagBase `ini:",squash"`
}

func TestEncode_structIniTag(t *testing.T) {
	src := encodeTagConfig{
		encodeTagHidden: "hidden",
		AppName:         "demo",
		Debug:           true,
		Level:           "info",
		Secret:          "s3cret",
		Tags:            []string{"a", "b"},
		Main:            encodeTagDB{Host: "h1", Port: 1},
		Replica:         &encodeTagDB{Host: "h2", Port: 2},
		Base:            encodeTagBase{Region: "eu"},
	}

	want := `Level = info
app_name = demo
debug_mode = true
region_name = eu
tag_list[] = a
tag_list[] = b

[main_db]
db_host = h1
db_port = 1

[replica_db]
db_host = h2
db_port = 2

`
	for _, v := range []any{src, &src} {
		out, err := EncodeWith(v, &EncodeOptions{})
		assert.NoErr(t, err)
		assert.Eq(t, want, string(out))
	}
}

func TestEncode_structRoundTrip(t *testing.T) {
	type config struct {
		AppName string      `ini:"app_name"`
		Tags    []string    `ini:"tag_list"`
		DB      encodeTagDB `ini:"main_db"`
	}
	src := config{AppName: "demo", Tags: []string{"a", "b"}, DB: encodeTagDB{Host: "h1", Port: 1}}

	out, err := Encode(src)
	assert.NoErr(t, err)

	var got config
	assert.NoErr(t, Decode(out, &got))
	assert.Eq(t, src, got)
}

func TestEncode_structTime(t *testing.T) {
	type config struct {
		At time.Time `ini:"started_at"`
	}
	out, err := EncodeWith(config{At: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}, &EncodeOptions{})
	assert.NoErr(t, err)
	assert.Eq(t, "started_at = 2026-01-02T03:04:05Z\n\n", string(out))
}

func TestEncode_nilStructPointer(t *testing.T) {
	_, err := Encode((*encodeTagConfig)(nil))
	assert.Err(t, err)
}
