package box

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestPluginCandyIsAtTheRepositoryRoot pins DESIGN §4.1: the plugin candy sits at the root of its
// repository, its `module:` is the Go module the root go.mod declares, it provides the one
// `subcommand: box` word, and no second manifest lives in a nested candy directory.
func TestPluginCandyIsAtTheRepositoryRoot(t *testing.T) {
	manifest, err := os.ReadFile("charly.yml")
	if err != nil {
		t.Fatalf("the plugin candy must be charly.yml at the repository root: %v", err)
	}
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	const module = "github.com/opencharly/plugin-box"
	if !strings.Contains(string(manifest), "module: "+module+"\n") {
		t.Errorf("charly.yml must declare `module: %s`", module)
	}
	if !strings.Contains(string(manifest), "subcommand: {box: {}}") {
		t.Error("charly.yml must provide the one `subcommand: {box: {}}` word")
	}
	if !strings.HasPrefix(string(gomod), "module "+module+"\n") {
		t.Errorf("go.mod must declare `module %s`, got %q", module, strings.SplitN(string(gomod), "\n", 2)[0])
	}
	if _, err := os.Stat("candy"); err == nil {
		t.Error("no nested candy/ directory may hold a second manifest: one plugin candy per repository")
	}
	if strings.Contains(string(manifest), "providers:") {
		t.Error("the retired `plugin.providers` declaration must not return: `provide:` is the manifest")
	}
}

// TestSchemaCommandsAreTheWordsTheDispatchKnows pins that the `commands` list `#BoxPlugin` documents
// in schema/box.cue is exactly the set of words `dispatchBoxCommand` routes: a word the schema lists
// that the dispatch does not know answers "unknown command word" to a user who read the schema, and a
// word the dispatch serves that the schema omits is undocumented.
func TestSchemaCommandsAreTheWordsTheDispatchKnows(t *testing.T) {
	schema, err := os.ReadFile("schema/box.cue")
	if err != nil {
		t.Fatalf("read the schema: %v", err)
	}
	list := regexp.MustCompile(`commands:\s*\[([^\]]*)\]`).FindSubmatch(schema)
	if list == nil {
		t.Fatal("schema/box.cue carries no commands list")
	}
	documented := quotedWords(string(list[1]))

	source, err := os.ReadFile("box.go")
	if err != nil {
		t.Fatalf("read the dispatch: %v", err)
	}
	body := string(source)
	start := strings.Index(body, "func dispatchBoxCommand(")
	end := strings.Index(body[start:], "\n}\n")
	if start < 0 || end < 0 {
		t.Fatal("dispatchBoxCommand was not found in box.go")
	}
	var routed []string
	for _, line := range strings.Split(body[start:start+end], "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "case ") {
			routed = append(routed, quotedWords(line)...)
		}
	}

	sort.Strings(documented)
	sort.Strings(routed)
	if strings.Join(documented, ",") != strings.Join(routed, ",") {
		t.Fatalf("schema/box.cue documents %v, but dispatchBoxCommand routes %v", documented, routed)
	}
}

func quotedWords(s string) []string {
	var words []string
	for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(s, -1) {
		words = append(words, m[1])
	}
	return words
}
