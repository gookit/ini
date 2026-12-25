package ini

import "testing"

func TestLiteralSectionSeparator(t *testing.T) {
	c := NewWithOptions(func(o *Options) { o.SectionSep = "::" })
	if err := c.Set("name", "a"); err != nil {
		t.Fatal(err)
	}
	if err := c.Set("name:", "b"); err != nil {
		t.Fatal(err)
	}
	if c.Get("name") != "a" || c.Get("name:") != "b" || c.Get("::name::") != "a" {
		t.Fatal("partial separator changed the key")
	}
}
