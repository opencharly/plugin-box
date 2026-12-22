package box

import (
	"os"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestTheSchemaTakesWhatTheCommandTakesAndPrints(t *testing.T) {
	ctx := cuecontext.New()
	module, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		def, value string
		valid      bool
	}{
		{"#BoxSubcommand", `{"args":["validate"]}`, true},
		{"#BoxSubcommand", `{"args":[]}`, true},
		{"#BoxSubcommand", `{}`, false},
		{"#BoxSubcommand", `{"args":"validate"}`, false},
		{"#BoxSubcommand", `{"args":["validate"],"word":"box"}`, false},
		{"#BoxCreated", `{"created":"/shop/charly.yml"}`, true},
		{"#BoxCreated", `{}`, false},
		{"#BoxCreated", `{"created":["/shop/charly.yml"]}`, false},
	} {
		err := module.LookupPath(cue.ParsePath(tc.def)).Unify(ctx.CompileString(tc.value)).Validate(cue.Concrete(true))
		if (err == nil) != tc.valid {
			t.Errorf("%s %s: %v, want valid=%v", tc.def, tc.value, err, tc.valid)
		}
	}
}
