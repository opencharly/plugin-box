package box

import (
	"bytes"
	"strings"
	"testing"

	"github.com/opencharly/spec/spec"
)

func closureReport() spec.ClosureOutput {
	return spec.ClosureOutput{Plugin: []spec.ClosurePlugin{
		{Word: "http", Repo: "github.com/opencharly/plugin-http", Rev: "3f1c0a9d2b4e6f8091a2b3c4d5e6f708192a3b4c", Tag: []spec.RepositoryTag{"main", "v2026.342.1731"}, Via: [][]spec.Name{{"http"}}, Provide: []spec.Key{"verb:http"}, Used: true, Run: "binary"},
		{Word: "oci", Repo: "github.com/opencharly/plugin-oci", Override: "/work/plugin-oci", Via: [][]spec.Name{{"http", "oci"}}, Provide: []spec.Key{"api:oci"}, Used: true, Run: "in_process"},
		{Word: "box", Repo: "github.com/opencharly/plugin-box", Via: [][]spec.Name{}, Provide: []spec.Key{"subcommand:box"}, Used: true, Run: "in_process"},
	}}
}

// TestPrintClosureTree proves the report names every plugin with its source, run mode and use,
// its provided keys and each declaring path, and that an override replaces the rev.
func TestPrintClosureTree(t *testing.T) {
	var out bytes.Buffer
	if err := printClosure(&out, closureReport()); err != nil {
		t.Fatalf("printClosure: %v", err)
	}
	want := []string{
		"http  github.com/opencharly/plugin-http@3f1c0a9d2b4e6f8091a2b3c4d5e6f708192a3b4c (main, v2026.342.1731)  run=binary  used=true",
		"  provides: verb:http",
		"  via: the project > http\n",
		"oci  github.com/opencharly/plugin-oci (override /work/plugin-oci)  run=in_process  used=true",
		"  via: the project > http > oci\n",
		"box  github.com/opencharly/plugin-box  run=in_process  used=true\n  provides: subcommand:box\n  built in: no declaration names it\n",
	}
	for _, w := range want {
		if !strings.Contains(out.String(), w) {
			t.Errorf("closure report lacks %q:\n%s", w, out.String())
		}
	}
}

// TestPrintClosureEmpty proves a project with no plugin prints an explicit empty report.
func TestPrintClosureEmpty(t *testing.T) {
	var out bytes.Buffer
	if err := printClosure(&out, spec.ClosureOutput{Plugin: []spec.ClosurePlugin{}}); err != nil {
		t.Fatalf("printClosure: %v", err)
	}
	if got := strings.TrimSpace(out.String()); got != "plugin closure: no plugins" {
		t.Fatalf("empty closure printed %q", got)
	}
}

// A plugin the project's own `plugin:` declares and nothing uses is an error (D-PLUG-6). One another
// plugin brought in is not, nor is one that serves a command, which is used by typing it.
func TestOnlyAnUnusedPluginOfTheProjectIsAnError(t *testing.T) {
	for name, tc := range map[string]struct {
		change func([]spec.ClosurePlugin)
		want   string
	}{
		"all used":            {func([]spec.ClosurePlugin) {}, ""},
		"declared and unused": {func(p []spec.ClosurePlugin) { p[0].Used = false }, "nothing uses http,"},
		"brought in":          {func(p []spec.ClosurePlugin) { p[1].Used = false }, ""},
		"serves a command":    {func(p []spec.ClosurePlugin) { p[0].Used, p[0].Provide = false, []spec.Key{"subcommand:secret"} }, ""},
	} {
		report := closureReport()
		tc.change(report.Plugin)
		if err := unused(report); (err == nil) != (tc.want == "") || err != nil && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
	}
}
