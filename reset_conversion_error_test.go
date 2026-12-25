package ini

import "testing"

func TestResetConversionError(t *testing.T) {
	c := New()
	if err := c.Set("port", "bad"); err != nil {
		t.Fatal(err)
	}
	c.Int("port")
	if c.Error() == nil {
		t.Fatal("expected a conversion error")
	}
	c.Reset()
	if err := c.Set("port", "80"); err != nil {
		t.Fatal(err)
	}
	if c.Int("port") != 80 || c.Error() != nil {
		t.Fatalf("unexpected error after reset: %v", c.Error())
	}
}
