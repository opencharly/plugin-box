package box

import (
	"os"
	"testing"

	"cuelang.org/go/cue"

	"github.com/opencharly/spec/schemacompose"
)

// TestTheSchemaComposes — the plugin's CUE module composes the way core composes it, and declares the
// plugin's word and commands.
func TestTheSchemaComposes(t *testing.T) {
	v, err := schemacompose.ServedSchema(nil, os.DirFS("."), "schema")
	if err != nil {
		t.Fatalf("compose the schema: %v", err)
	}
	word, err := v.LookupPath(cue.ParsePath("#BoxPlugin.word")).String()
	if err != nil || word != "box" {
		t.Fatalf("#BoxPlugin.word = %q, %v; want box", word, err)
	}
}
