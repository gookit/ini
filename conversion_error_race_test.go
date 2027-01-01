package ini

import (
	"sync"
	"testing"
)

func TestConcurrentConversionErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  *Ini
	}{
		{"default", New()},
		{"readonly", NewWithOptions(Readonly)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.cfg
			if err := c.LoadStrings("bad = invalid\nport = 80\n"); err != nil {
				t.Fatal(err)
			}
			start := make(chan struct{})
			var wg sync.WaitGroup
			for _, read := range []func(){
				func() { c.Int("bad") },
				func() { c.Int64("bad") },
				func() { c.Uint("bad") },
				func() { c.Bool("bad") },
				func() { _ = c.Error() },
			} {
				wg.Add(1)
				go func(read func()) {
					defer wg.Done()
					<-start
					for i := 0; i < 100; i++ {
						read()
					}
				}(read)
			}
			close(start)
			wg.Wait()
			if c.Error() == nil {
				t.Fatal("missing conversion error")
			}
			if c.Int("port") != 80 || c.Error() == nil {
				t.Fatal("successful read should preserve the last conversion error")
			}
		})
	}
}
