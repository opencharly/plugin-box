package box

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"gopkg.in/yaml.v3"
)

// TestNewMeta_DeclaresNestedCommands proves Describe advertises exactly the twelve nested
// command capabilities, each declaring CommandParent=="box" so the host keys
// command:<word>:box (the capability IDENTITY, carried on the wire). Each is class
// "command" with no InputDef (a command's args are pass-through tokens, not a structured
// plugin_input). This FAILS on the pre-change code, which declared no command_parent.
func TestNewMeta_DeclaresNestedCommands(t *testing.T) {
	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	got := map[string]bool{}
	for _, c := range caps.GetProvided() {
		if c.GetClass() != "command" {
			t.Errorf("capability %s:%s is not class command", c.GetClass(), c.GetWord())
		}
		if c.GetInputDef() != "" {
			t.Errorf("command:%s must ship no InputDef, got %q", c.GetWord(), c.GetInputDef())
		}
		if c.GetCommandParent() != boxCommandParent {
			t.Errorf("command:%s must declare command_parent %q (its identity), got %q", c.GetWord(), boxCommandParent, c.GetCommandParent())
		}
		got[c.GetWord()] = true
	}
	for _, want := range []string{"generate", "validate", "new", "pull", "build", "inspect", "list", "labels", "load", "merge", "reconcile", "feature"} {
		if !got[want] {
			t.Errorf("Describe missing command:%s (got %v)", want, got)
		}
	}
	// The literal and the want list above must move TOGETHER. This assertion is the
	// plugin's declared-surface guard: bumping the count alone would leave it unable to
	// distinguish "12 because we added load" from "12 because something leaked a provider",
	// which is the only question it exists to answer.
	if len(caps.GetProvided()) != 12 {
		t.Errorf("want 12 command capabilities, got %d", len(caps.GetProvided()))
	}
}

// TestGenerateGrammar_Parse confirms `box generate` accepts the optional boxes positional (incl. the
// `all` sentinel) and the --tag / --include-disabled flags — the surface that formerly lived on the
// core GenerateCmd (its Kong-parse test moved here with the P15 externalization).
func TestGenerateGrammar_Parse(t *testing.T) {
	parse := func(args ...string) generateGrammar {
		var g generateGrammar
		if _, err := parseLeaf("generate", &g, args); err != nil {
			t.Fatalf("parse %v: %v", args, err)
		}
		return g
	}
	if g := parse(); len(g.Boxes) != 0 {
		t.Errorf("bare generate: Boxes = %v, want empty", g.Boxes)
	}
	if g := parse("all"); !reflect.DeepEqual(g.Boxes, []string{"all"}) {
		t.Errorf("generate all: Boxes = %v, want [all]", g.Boxes)
	}
	if g := parse("fedora", "arch"); !reflect.DeepEqual(g.Boxes, []string{"fedora", "arch"}) {
		t.Errorf("generate fedora arch: Boxes = %v, want [fedora arch]", g.Boxes)
	}
	if g := parse("immich", "--include-disabled"); !g.IncludeDisabled {
		t.Errorf("generate immich --include-disabled: IncludeDisabled = false, want true")
	}
	if g := parse("fedora", "--tag", "v1"); g.Tag != "v1" {
		t.Errorf("generate --tag v1: Tag = %q, want v1", g.Tag)
	}
}

// TestNewGrammar_Parse confirms the `box new` subcommand tree parses candy/project/box and their
// flags (the whole group externalized to kit, so its grammar lives here).
func TestNewGrammar_Parse(t *testing.T) {
	mustParse := func(args ...string) *kong.Context {
		var g newGrammar
		parser, err := kong.New(&g, kong.Name("box new"), kong.Exit(func(int) {}))
		if err != nil {
			t.Fatalf("kong.New: %v", err)
		}
		kctx, err := parser.Parse(args)
		if err != nil {
			t.Fatalf("parse %v: %v", args, err)
		}
		return kctx
	}
	if cmd := mustParse("candy", "my-candy").Command(); cmd != "candy <name>" {
		t.Errorf("new candy: command = %q, want %q", cmd, "candy <name>")
	}
	if cmd := mustParse("project", "somedir").Command(); cmd != "project <dir>" {
		t.Errorf("new project: command = %q, want %q", cmd, "project <dir>")
	}
	if cmd := mustParse("box", "my-box", "--base", "quay.io/fedora/fedora:43", "--build", "rpm", "--candy", "a,b").Command(); cmd != "box <name>" {
		t.Errorf("new box: command = %q, want %q", cmd, "box <name>")
	}
	// A box names its package formats: `box new box` without --build is a parse error.
	var g newGrammar
	parser, err := kong.New(&g, kong.Exit(func(int) {}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.Parse([]string{"box", "my-box", "--base", "quay.io/fedora/fedora:43"}); err == nil {
		t.Error("new box without --build parsed; --build must be required")
	}
}

// TestNewBoxGrammar_RunWritesBuild: `box new box --build deb,rpm` writes the formats into the
// box's own file, so the box it scaffolds names its package formats.
func TestNewBoxGrammar_RunWritesBuild(t *testing.T) {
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
	kctx, err := parser.Parse([]string{"box", "my-box", "--base", "quay.io/fedora/fedora:43", "--build", "deb,rpm"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := kctx.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "box", "my-box", "charly.yml"))
	if err != nil {
		t.Fatalf("read the box file: %v", err)
	}
	var doc map[string]struct {
		Candy struct {
			Build []string `yaml:"build"`
		} `yaml:"candy"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse the box file: %v\n%s", err, raw)
	}
	if got, want := doc["my-box"].Candy.Build, []string{"deb", "rpm"}; !reflect.DeepEqual(got, want) {
		t.Errorf("my-box build = %v, want %v\n%s", got, want, raw)
	}
}

// TestPullGrammar_Parse confirms `box pull` accepts the required box positional plus the optional
// --tag flag — byte-identical to the former static BoxPullCmd Kong leaf (FINAL/K5 unit 6a M4c).
//
// It also asserts that `--platform` is GONE (opencharly/plugin-box#40): it was parsed and never
// read, so this test now fails if anyone re-adds a flag with no consumer behind it.
func TestPullGrammar_Parse(t *testing.T) {
	var g pullGrammar
	if _, err := parseLeaf("pull", &g, []string{"jupyter", "--tag", "2026.100.0000"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if g.Box != "jupyter" {
		t.Errorf("Box = %q, want jupyter", g.Box)
	}
	if g.Tag != "2026.100.0000" {
		t.Errorf("Tag = %q, want 2026.100.0000", g.Tag)
	}
	if _, err := parseLeaf("pull", &g, []string{"jupyter", "--platform", "linux/amd64"}); err == nil {
		t.Error("`box pull --platform` still parses: the flag was deleted as dead, so a re-added spelling must fail loudly rather than be silently accepted again")
	}
}

// TestPullGrammar_Parse_MinimalArgs confirms Tag defaults to empty (unset) when omitted —
// dispatchPull relies on this to decide whether to forward it in the reentry argv. The platform
// assertion is gone with the flag itself (opencharly/plugin-box#40).
func TestPullGrammar_Parse_MinimalArgs(t *testing.T) {
	var g pullGrammar
	if _, err := parseLeaf("pull", &g, []string{"ghcr.io/opencharly/jupyter:v1"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if g.Box != "ghcr.io/opencharly/jupyter:v1" {
		t.Errorf("Box = %q, want ghcr.io/opencharly/jupyter:v1", g.Box)
	}
	if g.Tag != "" {
		t.Errorf("Tag = %q, want empty", g.Tag)
	}
}

// TestBuildGrammar_Parse confirms `box build` accepts the optional boxes positional plus every one
// of the nine flags — byte-identical to the former static BuildCmd Kong leaf (FINAL/K5 unit 6a
// M4d).
func TestBuildGrammar_Parse(t *testing.T) {
	var g buildGrammar
	args := []string{
		"jupyter", "arch-builder",
		"--push", "--tag", "2026.100.0000", "--platform", "linux/amd64",
		"--cache", "registry", "--no-cache",
		"--concurrency", "8", "--action-concurrency", "2",
		"--include-disabled", "--dev-local-pkg",
	}
	if _, err := parseLeaf("build", &g, args); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !reflect.DeepEqual(g.Boxes, []string{"jupyter", "arch-builder"}) {
		t.Errorf("Boxes = %v, want [jupyter arch-builder]", g.Boxes)
	}
	if !g.Push {
		t.Error("Push = false, want true")
	}
	if g.Tag != "2026.100.0000" {
		t.Errorf("Tag = %q, want 2026.100.0000", g.Tag)
	}
	if g.Platform != "linux/amd64" {
		t.Errorf("Platform = %q, want linux/amd64", g.Platform)
	}
	if g.Cache != "registry" {
		t.Errorf("Cache = %q, want registry", g.Cache)
	}
	if !g.NoCache {
		t.Error("NoCache = false, want true")
	}
	if g.Concurrency != 8 {
		t.Errorf("Concurrency = %d, want 8", g.Concurrency)
	}
	if g.ActionConcurrency != 2 {
		t.Errorf("ActionConcurrency = %d, want 2", g.ActionConcurrency)
	}
	if !g.IncludeDisabled {
		t.Error("IncludeDisabled = false, want true")
	}
	if !g.DevLocalPkg {
		t.Error("DevLocalPkg = false, want true")
	}
}

// TestAcquireBuildActivityLock_WritesContentAndReleases covers the write side of the
// live-build-floor mechanism, relocated with the `charly box build` body from core in P8b:
// dispatchBuild's acquireBuildActivityLock WRITES a flocked nonce file under kit.BuildActivityDir
// (candy/plugin-clean's retention engine READS that same dir — liveBuildFloor). Proves the held
// lock's file carries the CalVer content, is still flock-held while acquired, and both the lock and
// its content disappear on release. Reconstructed from kit primitives, byte-equivalent to the former
// core acquireBuildActivityLock.
func TestAcquireBuildActivityLock_WritesContentAndReleases(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	dir := filepath.Join(cache, "charly", "locks", "builds")

	rel, err := acquireBuildActivityLock("2026.188.1900")
	if err != nil {
		t.Fatal(err)
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read build-activity dir: %v", err)
	}
	if len(ents) != 1 {
		t.Fatalf("want 1 lock file, got %d: %v", len(ents), ents)
	}
	lockPath := filepath.Join(dir, ents[0].Name())
	content, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(content); got != "2026.188.1900\n" {
		t.Fatalf("lock content = %q, want %q", got, "2026.188.1900\n")
	}
	// Still held — a non-blocking acquire of the SAME path must report busy.
	if _, err := kit.AcquireFileLock(lockPath, false); !errors.Is(err, kit.ErrLockBusy) {
		t.Fatalf("expected the lock to still be held, got %v", err)
	}

	if err := rel(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Fatal("lock file must be removed on release")
	}
}

// TestBuildGrammar_EnvBindings verifies the Kong env bindings on the build grammar:
// CHARLY_ACTION_CONCURRENCY → ActionConcurrency (the per-build override of
// section.build.action_concurrency, DESIGN D-STORE-15) and CHARLY_BUILD_CACHE → Cache.
// CHARLY_BUILD_JOBS and CHARLY_STAGE_PARALLELISM are set too and must bind NOTHING: the contract
// names neither, so a binding to either fails here rather than steering a build from a variable
// the contract does not define.
func TestBuildGrammar_EnvBindings(t *testing.T) {
	t.Setenv("CHARLY_ACTION_CONCURRENCY", "9")
	t.Setenv("CHARLY_BUILD_CACHE", "registry")
	t.Setenv("CHARLY_BUILD_JOBS", "6")
	t.Setenv("CHARLY_STAGE_PARALLELISM", "7")

	var cli struct {
		Build buildGrammar `cmd:""`
	}
	p, err := kong.New(&cli)
	if err != nil {
		t.Fatalf("kong.New: %v", err)
	}
	if _, err := p.Parse([]string{"build"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cli.Build.ActionConcurrency != 9 {
		t.Errorf("ActionConcurrency from CHARLY_ACTION_CONCURRENCY = %d, want 9", cli.Build.ActionConcurrency)
	}
	if cli.Build.Concurrency != 0 {
		t.Errorf("Concurrency = %d, want 0: no environment variable binds it", cli.Build.Concurrency)
	}
	if cli.Build.Cache != "registry" {
		t.Errorf("Cache from CHARLY_BUILD_CACHE = %q, want registry", cli.Build.Cache)
	}
}

// TestBuildGrammar_RequestThreadsConcurrency: the parsed `--concurrency` / `--action-concurrency`
// reach the spec.BuildRequest build:box receives as Concurrency / ActionConcurrency (the per-build
// overrides of section.build, DESIGN D-STORE-15), beside every other flag.
func TestBuildGrammar_RequestThreadsConcurrency(t *testing.T) {
	var g buildGrammar
	if _, err := parseLeaf("build", &g, []string{"--concurrency", "3", "--action-concurrency", "5", "--cache", "none", "--push"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	req := g.request([]string{"app"}, "2026.100.0000", "/proj")
	want := spec.BuildRequest{Boxes: []string{"app"}, Tag: "2026.100.0000", Dir: "/proj", Cache: "none", Push: true, Concurrency: 3, ActionConcurrency: 5}
	if !reflect.DeepEqual(req, want) {
		t.Fatalf("request = %+v\nwant      %+v", req, want)
	}
}

// TestBuildGrammar_UndefinedConcurrencyFlagsRejected: `--jobs` and `--stage-parallelism` are not
// flags of the grammar (DESIGN D-STORE-15 names the two concurrency overrides, `--concurrency` and
// `--action-concurrency`), so each fails AT THE FLAG rather than being silently accepted.
func TestBuildGrammar_UndefinedConcurrencyFlagsRejected(t *testing.T) {
	for _, flag := range []string{"--jobs", "--stage-parallelism"} {
		var g buildGrammar
		if _, err := parseLeaf("build", &g, []string{flag, "2"}); err == nil {
			t.Errorf("%s parsed; a flag the grammar does not define must be rejected", flag)
		}
	}
}

// TestBuildGrammar_Parse_MinimalArgs confirms every flag defaults to its zero value when omitted —
// dispatchBuild threads the parsed grammar into the spec.BuildRequest it invokes build:box with.
func TestBuildGrammar_Parse_MinimalArgs(t *testing.T) {
	var g buildGrammar
	if _, err := parseLeaf("build", &g, nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(g.Boxes) != 0 {
		t.Errorf("Boxes = %v, want empty", g.Boxes)
	}
	if g.Push || g.NoCache || g.IncludeDisabled || g.DevLocalPkg {
		t.Errorf("bool flags = %+v, want all false", g)
	}
	if g.Tag != "" || g.Platform != "" || g.Cache != "" {
		t.Errorf("string flags = %+v, want all empty", g)
	}
	if g.Concurrency != 0 || g.ActionConcurrency != 0 {
		t.Errorf("int flags = %+v, want all zero", g)
	}
}

// TestCanonicalLabelKey_ExpandsShorthand + TestSortedLabelKeys_FiltersToContractUnlessAll: moved
// from charly/box_labels_cmd_test.go (K3 reentry-class dissolution — canonicalLabelKey/
// sortedLabelKeys moved here with dispatchLabels).
func TestCanonicalLabelKey_ExpandsShorthand(t *testing.T) {
	cases := map[string]string{
		"init":                      "ai.opencharly.init",
		"box":                       "ai.opencharly.box",
		"ai.opencharly.description": "ai.opencharly.description",
		"org.opencontainers.x":      "org.opencontainers.x",
	}
	for in, want := range cases {
		if got := canonicalLabelKey(in); got != want {
			t.Errorf("canonicalLabelKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSortedLabelKeys_FiltersToContractUnlessAll(t *testing.T) {
	labels := map[string]string{
		"ai.opencharly.box":  "2026.001.0001",
		"ai.opencharly.init": "supervisord",
		"maintainer":         "someone",
	}
	if got := sortedLabelKeys(labels, false); !reflect.DeepEqual(got, []string{"ai.opencharly.box", "ai.opencharly.init"}) {
		t.Errorf("contract-only keys = %v", got)
	}
	if got := sortedLabelKeys(labels, true); !reflect.DeepEqual(got, []string{"ai.opencharly.box", "ai.opencharly.init", "maintainer"}) {
		t.Errorf("all keys = %v", got)
	}
}

// TestNewProjectGrammar_NextStepsNameBuild: the next steps `box new project` prints add the box
// with its package formats, so a reader who copies them gets a box that generates.
func TestNewProjectGrammar_NextStepsNameBuild(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proj")
	var runErr error
	_, stderr := captureStdioForLabels(t, func() { runErr = (&newProjectGrammar{Dir: dir}).Run() })
	if runErr != nil {
		t.Fatalf("new project: %v", runErr)
	}
	want := "charly -C " + dir + " box new box my-box --base quay.io/fedora/fedora:43 --build rpm --candy my-candy"
	if !strings.Contains(stderr, want) {
		t.Errorf("next steps do not print %q:\n%s", want, stderr)
	}
}
