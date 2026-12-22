package box

import (
	"bytes"
	"os"
	"regexp"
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

// The module file has to name a version of spec, and nothing reads it (D-SCH-8), so it could only
// mislead if it differed from the one go.mod links.
func TestTheSchemaModuleNamesTheLinkedSpec(t *testing.T) {
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	cuemod, err := os.ReadFile("cue.mod/module.cue")
	if err != nil {
		t.Fatal(err)
	}
	linked := regexp.MustCompile(`github\.com/opencharly/spec (v\S+)`).FindSubmatch(gomod)
	named := regexp.MustCompile(`"github\.com/opencharly/spec@v0": v: "(v[^"]+)"`).FindSubmatch(cuemod)
	if linked == nil || named == nil || !bytes.Equal(linked[1], named[1]) {
		t.Errorf("go.mod links spec %q and cue.mod/module.cue names %q", linked, named)
	}
}
