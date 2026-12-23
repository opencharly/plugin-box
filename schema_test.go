package box

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesWhatTheCommandTakesAndPrints(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#BoxSubcommand": {
			`{"args":["validate"]}`:              true,
			`{"args":[]}`:                        true,
			`{}`:                                 false,
			`{"args":"validate"}`:                false,
			`{"args":["validate"],"word":"box"}`: false,
		},
		"#BoxCreated": {
			`{"created":"/shop/charly.yml"}`:   true,
			`{}`:                               false,
			`{"created":["/shop/charly.yml"]}`: false,
		},
	})
}
