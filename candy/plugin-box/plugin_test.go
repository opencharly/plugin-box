package box

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"gopkg.in/yaml.v3"
)

// TestNewMetaDeclaresNestedSubcommands proves Describe advertises the twelve nested box
// subcommands on DESIGN's subcommand role with the parent identity and the list catalog.
func TestNewMetaDeclaresNestedSubcommands(t *testing.T) {
	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	got := map[string]bool{}
	for _, c := range caps.GetProvided() {
		if c.GetClass() != "subcommand" {
			t.Errorf("capability %s:%s is class %q, want subcommand", c.GetClass(), c.GetWord(), c.GetClass())
		}
		if c.GetCommandParent() != "box" {
			t.Errorf("subcommand:%s command_parent = %q, want box", c.GetWord(), c.GetCommandParent())
		}
		if c.GetInputDef() != "" {
			t.Errorf("subcommand:%s carries InputDef %q; command args are pass-through", c.GetWord(), c.GetInputDef())
		}
		if c.GetWord() == "list" {
			if len(c.GetSubcommands()) != len(boxListSubcommands) {
				t.Errorf("list subcommands = %d, want %d", len(c.GetSubcommands()), len(boxListSubcommands))
			}
		}
		got[c.GetWord()] = true
	}
	for _, want := range []string{"generate", "validate", "new", "pull", "build", "inspect", "list", "labels", "load", "merge", "reconcile", "feature"} {
		if !got[want] {
			t.Errorf("Describe missing subcommand:%s (got %v)", want, got)
		}
	}
	if len(caps.GetProvided()) != 12 {
		t.Errorf("want 12 subcommand capabilities, got %d", len(caps.GetProvided()))
	}
}

// TestValidateRefusesUntilClosureRow proves box validate fails loudly (exit 1) instead of
// reporting a fabricated closure tree while the D-PLUG-6 host row is not yet signed.
func TestValidateRefusesUntilClosureRow(t *testing.T) {
	if err := dispatchBoxCommand(&hostClient{ctx: context.Background()}, "validate", nil); err == nil {
		t.Fatal("box validate succeeded without the D-PLUG-6 closure host row")
	}
}

// TestNewBoxScaffoldsFromAndRequire proves `box new box` writes the DESIGN node form through the
// current kit.AddBox signature: from the named source and require the listed candies.
func TestNewBoxScaffoldsFromAndRequire(t *testing.T) {
	dir := t.TempDir()
	if err := kit.ScaffoldProject(dir); err != nil {
		t.Fatalf("ScaffoldProject: %v", err)
	}
	t.Chdir(dir)
	var g newGrammar
	parser, err := kong.New(&g, kong.Exit(func(int) {}))
	if err != nil {
		t.Fatal(err)
	}
	kctx, err := parser.Parse([]string{"box", "my-box", "--base", "arch-image", "--candy", "a,b"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := kctx.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "box", "my-box", "charly.yml"))
	if err != nil {
		t.Fatalf("read box file: %v", err)
	}
	var doc map[string]struct {
		From    string   `yaml:"from"`
		Require []string `yaml:"require"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse box file: %v\n%s", err, raw)
	}
	if got := doc["my-box"].From; got != "arch-image" {
		t.Errorf("from = %q, want arch-image\n%s", got, raw)
	}
	if got := doc["my-box"].Require; !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("require = %v, want [a b]\n%s", got, raw)
	}
}
