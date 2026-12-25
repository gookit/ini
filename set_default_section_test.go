package ini

import "testing"

func TestSetDefaultSection(t *testing.T) {
	c := NewWithOptions(IgnoreCase, func(o *Options) { o.DefSection = "Main" })
	if err := c.Set("Name", "blue"); err != nil {
		t.Fatal(err)
	}
	if c.Get("name") != "blue" || c.StringMap("")["name"] != "blue" {
		t.Fatal("missing default section value")
	}
	if !c.Delete("NAME") || len(c.SectionKeys(false)) != 0 {
		t.Fatal("unexpected extra section or missing key")
	}
}
