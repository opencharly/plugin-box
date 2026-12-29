package box

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// stores answers the `document` and `release` stores as core does, and keeps which releases it was asked for.
type stores struct {
	document string
	release  map[spec.Repo]string

	mu    sync.Mutex
	asked []string
}

func (s *stores) get(in *pb.GetInput) (*pb.GetOutput, error) {
	var key spec.StoreKeyWire
	if err := json.Unmarshal(in.GetGet(), &key); err != nil {
		return nil, callerror.Errorf("invalid", "%s", err)
	}
	if key.Document != nil {
		return &pb.GetOutput{Get: fmt.Appendf(nil, `{"document":%s}`, s.document)}, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = append(s.asked, string(key.Release))
	release, ok := s.release[key.Release]
	if !ok {
		return nil, callerror.Errorf("unavailable", "%s does not answer", key.Release)
	}
	return &pb.GetOutput{Get: fmt.Appendf(nil, `{"release":%q}`, release)}, nil
}

const rootDocument = `repo: example/shop
# the distro our boxes start from
import:
    arch: '@github.com/opencharly/distro-arch:v2026.300.0100'   # newest we tested
    layer-main: '@github.com/opencharly/layer-main:main'
    layer-latest: '@github.com/opencharly/layer-latest:latest'
    layer-rev: '@github.com/opencharly/layer-rev:` + someRev + `'
    layer-new: '@github.com/opencharly/layer-new:v2026.350.0000'
plugin:
    plugin-a: '@github.com/opencharly/plugin-a:v2026.300.0100'
    plugin-b: '@git.example.org/team/plugin-b:v2026.200.0000'

web:
    description: |-
        Replaces '@github.com/opencharly/distro-arch:v2026.300.0100', which had no web server.
`

// No newline ends this document, and a character of two bytes stands before its reference.
const otherDocument = "db:\n    description: é\n    plugin:\n        plugin-a: \"@github.com/opencharly/plugin-a:v2026.300.0100\""

const places = `[
	{"file":"charly.yml","node":[{"name":"web","line":13,"column":1}],"reference":[
		{"repo":"opencharly/distro-arch","tag":"v2026.300.0100","line":4,"column":11},
		{"repo":"opencharly/layer-main","tag":"main","line":5,"column":17},
		{"repo":"opencharly/layer-latest","tag":"latest","line":6,"column":19},
		{"repo":"opencharly/layer-rev","rev":"` + someRev + `","line":7,"column":16},
		{"repo":"opencharly/layer-new","tag":"v2026.350.0000","line":8,"column":16},
		{"repo":"opencharly/plugin-a","tag":"v2026.300.0100","line":10,"column":15},
		{"repo":"git.example.org/team/plugin-b","tag":"v2026.200.0000","line":11,"column":15}]},
	{"file":"parts/db.yml","node":[],"reference":[
		{"repo":"opencharly/plugin-a","tag":"v2026.300.0100","line":4,"column":19}]}]`

func releases() map[spec.Repo]string {
	return map[spec.Repo]string{"opencharly/distro-arch": "v2026.350.1200", "opencharly/plugin-a": "v2026.351.0000",
		"git.example.org/team/plugin-b": "v2026.201.0000", "opencharly/layer-new": "v2026.349.0000"}
}

// shop is a project with both documents.
func shop(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "parts"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"charly.yml": rootDocument, "parts/db.yml": otherDocument} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// holds reports whether the project's documents have exactly these texts.
func holds(t *testing.T, root, document, other string) {
	t.Helper()
	for name, want := range map[string]string{"charly.yml": document, "parts/db.yml": other} {
		if got, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(got) != want {
			t.Errorf("%s holds, %v:\n%s\nwant:\n%s", name, err, got, want)
		}
	}
}

func TestReconcileMovesEachOlderCalVerTag(t *testing.T) {
	host := &stores{document: places, release: releases()}
	plugin := plugintest.Start(t, "./cmd/serve", core{stores: host})
	root := shop(t)
	moved := strings.NewReplacer(
		"arch: '@github.com/opencharly/distro-arch:v2026.300.0100'", "arch: '@github.com/opencharly/distro-arch:v2026.350.1200'",
		"plugin-a:v2026.300.0100", "plugin-a:v2026.351.0000", "plugin-b:v2026.200.0000", "plugin-b:v2026.201.0000")

	// With --emit the diff is the same and no file changes. git applies it to a copy.
	emitted := typed(t, plugin, root, root, "reconcile", "--emit")
	if emitted.exit != 0 {
		t.Fatalf("reconcile --emit: %+v", emitted)
	}
	holds(t, root, rootDocument, otherDocument)
	copied := shop(t)
	git := exec.CommandContext(t.Context(), "git", "apply", "--unidiff-zero")
	git.Dir, git.Stdin = copied, strings.NewReader(emitted.stdout)
	if out, err := git.CombinedOutput(); err != nil {
		t.Fatalf("git apply: %v %s\n%s", err, out, emitted.stdout)
	}
	holds(t, copied, moved.Replace(rootDocument), moved.Replace(otherDocument))

	if r := typed(t, plugin, t.TempDir(), root, "reconcile"); r != emitted {
		t.Errorf("reconcile answered %+v, and with --emit %+v", r, emitted)
	}
	holds(t, root, moved.Replace(rootDocument), moved.Replace(otherDocument))

	// Each repository at a CalVer tag is asked for once in a run, and no other.
	once := []string{"git.example.org/team/plugin-b", "opencharly/distro-arch", "opencharly/layer-new", "opencharly/plugin-a"}
	if want := slices.Concat(once, once); !reflect.DeepEqual(host.asked, want) {
		t.Errorf("core was asked for the releases of %q, want %q", host.asked, want)
	}
}

func TestReconcileMovesOnlyTheRepositoriesNamed(t *testing.T) {
	host := &stores{document: places, release: map[spec.Repo]string{"opencharly/plugin-a": "v2026.351.0000"}}
	root := shop(t)
	r := typed(t, plugintest.Start(t, "./cmd/serve", core{stores: host}), root, root, "reconcile", "opencharly/plugin-a", "--format", "json")
	want := `{"move":[{"file":"charly.yml","line":10,"repo":"opencharly/plugin-a","tag":"v2026.300.0100","release":"v2026.351.0000"},` +
		`{"file":"parts/db.yml","line":4,"repo":"opencharly/plugin-a","tag":"v2026.300.0100","release":"v2026.351.0000"}]}` + "\n"
	if r.exit != 0 || r.stdout != want {
		t.Errorf("got %+v, want %s", r, want)
	}
	moved := strings.NewReplacer("plugin-a:v2026.300.0100", "plugin-a:v2026.351.0000")
	holds(t, root, moved.Replace(rootDocument), moved.Replace(otherDocument))
}

// After an error no file is changed, and what D-REF-5 refuses is refused before a release is asked for.
func TestReconcileRefusesAndWritesNothing(t *testing.T) {
	refused := strings.Replace(places, `]}]`, `]},{"file":"bad.yml","node":[],"error":{"code":"invalid","message":"is not YAML"}}]`, 1)
	override := strings.Replace(places, `"line":4,`, `"override":"/src/distro-arch","line":4,`, 1)
	host := &stores{}
	plugin := plugintest.Start(t, "./cmd/serve", core{stores: host})
	for name, c := range map[string]struct {
		document string
		args     []string
		without  spec.Repo // a repository whose host does not answer
		want     []string
		asks     bool
	}{
		"a refused document":                    {document: refused, want: []string{"bad.yml", "is not YAML"}},
		"a refused document, with an argument":  {document: refused, args: []string{"opencharly/plugin-a"}, want: []string{"bad.yml", "is not YAML"}},
		"an override":                           {document: override, want: []string{"CHARLY_REPO_OVERRIDE", "opencharly/distro-arch", "/src/distro-arch"}},
		"a repository nothing names":            {document: places, args: []string{"opencharly/other"}, want: []string{"opencharly/other"}},
		"a repository named at no CalVer tag":   {document: places, args: []string{"opencharly/layer-main"}, want: []string{"opencharly/layer-main"}},
		"a host that does not answer":           {document: places, without: "opencharly/plugin-a", want: []string{"opencharly/plugin-a", "unavailable"}, asks: true},
		"another text at the last place":        {document: strings.Replace(places, `"line":4,"column":19`, `"line":4,"column":20`, 1), want: []string{"parts/db.yml:4:20"}, asks: true},
		"a place past the end of the document":  {document: strings.Replace(places, `"line":4,"column":19`, `"line":9,"column":9`, 1), want: []string{"parts/db.yml:9:9"}, asks: true},
		// The contract refuses these two answers before the command reads them.
		"a file outside the project's root":     {document: strings.Replace(places, `parts/db.yml`, `../db.yml`, 1), want: []string{"#StoreValue: document.", ".file:"}},
		"an answer without references or error": {document: `[{"file":"charly.yml","node":[]}]`, want: []string{"#StoreValue: document.0"}},
	} {
		t.Run(name, func(t *testing.T) {
			host.document, host.release, host.asked = c.document, releases(), nil
			delete(host.release, c.without)
			root := shop(t)
			r := typed(t, plugin, root, root, append([]string{"reconcile"}, c.args...)...)
			if r.exit != 1 || r.stdout != "" {
				t.Errorf("got %+v, want exit status 1 and no diff", r)
			}
			for _, word := range c.want {
				if !strings.Contains(r.stderr, word) {
					t.Errorf("the error %q does not name %q", r.stderr, word)
				}
			}
			if asked := len(host.asked) > 0; asked != c.asks {
				t.Errorf("core was asked for the releases of %q", host.asked)
			}
			holds(t, root, rootDocument, otherDocument)
		})
	}

	// An override of a repository the call does not name is no error.
	host.document, host.release = override, releases()
	root := shop(t)
	if r := typed(t, plugin, root, root, "reconcile", "opencharly/plugin-a"); r.exit != 0 {
		t.Errorf("an override of another repository: %+v", r)
	}
	if r := typed(t, plugintest.Start(t, "./cmd/serve", nil), root, root, "reconcile"); r.exit != 1 || !strings.Contains(r.stderr, "box reconcile") {
		t.Errorf("without core: %+v", r)
	}
}
