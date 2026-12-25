package ini

import "testing"

func TestDecodeVariable(t *testing.T) {
	c := NewWithOptions(ParseVar)
	if err := c.LoadStrings("host = localhost\nurl = http://%(host)s"); err != nil {
		t.Fatal(err)
	}
	var dst struct {
		URL string `ini:"url"`
	}
	if err := c.Decode(&dst); err != nil {
		t.Fatal(err)
	}
	if dst.URL != "http://localhost" {
		t.Fatalf("decoded URL = %q", dst.URL)
	}
}
