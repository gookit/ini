package ini_test

import (
	"fmt"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/ini/v2"
)

func TestWriteToNilSection(t *testing.T) {
	for _, create := range []string{"NewSection", "SetSection", "LoadData"} {
		for _, appendMethod := range []string{"Set", "LoadStrings"} {
			for _, nilMap := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/%s/nil=%v", create, appendMethod, nilMap), func(t *testing.T) {
					c := ini.New()
					values := map[string]string{}
					if nilMap {
						values = nil
					}
					var err error
					switch create {
					case "NewSection":
						err = c.NewSection("service", values)
					case "SetSection":
						err = c.SetSection("service", values)
					case "LoadData":
						err = c.LoadData(map[string]ini.Section{"service": values})
					}
					assert.NoErr(t, err)
					assert.NotPanics(t, func() {
						if appendMethod == "Set" {
							assert.NoErr(t, c.Set("service.port", "8080"))
						} else {
							assert.NoErr(t, c.LoadStrings("[service]\nport = 8080"))
						}
					})
					assert.Eq(t, "8080", c.Get("service.port"))
				})
			}
		}
	}
}
