package ini

import "testing"

func TestLoadCustomDefault(t *testing.T) {
	c := NewWithOptions(IgnoreCase, func(o *Options) { o.DefSection = "Main" })
	if err := c.LoadStrings("Port = 80\n[Other]\nPort = 81"); err != nil {
		t.Fatal(err)
	}
	if c.Get("PORT") != "80" || c.Get("other.port") != "81" {
		t.Fatalf("unexpected data: %v", c.Data())
	}
}
