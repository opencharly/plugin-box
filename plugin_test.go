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

// TestDescribeNamesTheBoxWord — the plugin names its module and the one method of its one key.
func TestDescribeNamesTheBoxWord(t *testing.T) {
	out, err := NewServer().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	const want = `{"module":"github.com/opencharly/plugin-box","method":{"subcommand":{"box":["run"]}}}`
	if got := string(out.GetDescribe()); got != want {
		t.Fatalf("describe answered %s, want %s", got, want)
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
