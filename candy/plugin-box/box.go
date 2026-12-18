package box

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
)

// hostClient is the box commands' host coupling: the call context and the released method-table
// executor a handler uses for the host rows it needs.
type hostClient struct {
	ctx  context.Context
	exec *sdk.Executor
}

// dispatchBoxCommand routes a box command word to its handler.
func dispatchBoxCommand(hc *hostClient, word string, args []string) error {
	switch word {
	case "new":
		return dispatchNew(args)
	case "labels":
		return dispatchLabels(args)
	case "load":
		return dispatchLoad(hc, args)
	case "reconcile":
		return dispatchReconcile(args)
	case "validate":
		return dispatchValidate(hc, args)
	case "build", "pull", "push", "inspect", "list", "merge", "set", "add-candy", "rm-candy", "write", "cat":
		return fmt.Errorf("box %s: not ported in this slice; its producer/row dependency is tracked in opencharly/plugin-box#152", word)
	default:
		return fmt.Errorf("box: unknown command word %q", word)
	}
}

// parseLeaf kong-parses args into a single-command grammar struct (positional args + flags, no
// subcommands) via the shared sdk helper, which neutralises kong's process-exit and handles
// `--help`/`--version` cleanly. done=true means kong printed help/version — the caller MUST return
// nil without running the leaf's action (otherwise `charly box <leaf> --help` would run the leaf).
func parseLeaf(name string, target any, args []string) (done bool, err error) {
	return sdk.ParseInProcCLI("box "+name, target, args)
}

// --- box labels ---

// labelsGrammar is the `charly box labels <image> [--format key] [--all]` CLI surface.
type labelsGrammar struct {
	Image  string `arg:"" help:"Image reference: a full ref, '<box>:<calver>' to pin one build, or a bare short name resolved against local container storage (refused when a newer local build of that box exists); never reads charly.yml"`
	Format string `name:"format" help:"Print only this label's raw value — a full key, or the ai.opencharly.<key> shorthand (e.g. 'init'); exits non-zero when the label is absent"`
	All    bool   `name:"all" help:"Print every label, not just the ai.opencharly.* contract"`
}

// dispatchLabels prints a built image's OCI labels straight from local container storage — pure
// container-storage probes (kit.ResolveRuntime/ResolveLocalImageRef/InspectImageLabels), zero
// loader coupling, zero host reentry (K3 reentry-class dissolution — this word no longer needs
// hc at all, matching the `new` group's zero-reentry pattern).
func dispatchLabels(args []string) error {
	var g labelsGrammar
	if done, err := parseLeaf("labels", &g, args); err != nil || done {
		return err
	}
	rt, err := kit.ResolveRuntime()
	if err != nil {
		return err
	}
	// `charly box labels` is the charly-native R8 artifact check — a verdict on a built artifact.
	// Reporting an older image's labels as the fresh build's is the same false-proof class as a
	// stale `charly check box`, so it resolves through the guarded form.
	imageRef, err := kit.ResolveBuiltImageRef(rt.RunEngine, g.Image)
	if err != nil {
		return err
	}
	// Provenance FIRST, on every path — the same rule `charly check box` follows. This verb is the
	// charly-native R8 artifact check, so a reader must be able to tell WHICH image the labels came
	// from; without the line, `box labels <short-name>` reports a capability contract with no way to
	// audit which artifact it read. It goes to STDERR so `--format <key>`'s single raw stdout value
	// (the scripting contract every plan step pipes into grep) is byte-unchanged.
	fmt.Fprintf(os.Stderr, "Image: %s\n", imageRef)
	labels, err := kit.InspectImageLabels(rt.RunEngine, imageRef)
	if err != nil {
		if !kit.LocalImageExists(rt.RunEngine, imageRef) {
			return fmt.Errorf("%w: %s", kit.ErrImageNotLocal, imageRef)
		}
		return err
	}
	if g.Format != "" {
		key := canonicalLabelKey(g.Format)
		v, ok := labels[key]
		if !ok {
			return fmt.Errorf("label %q not present on %s — an empty or missing capability label is a failure (CLAUDE.md R8)", key, imageRef)
		}
		fmt.Println(v)
		return nil
	}
	keys := sortedLabelKeys(labels, g.All)
	if len(keys) == 0 {
		return fmt.Errorf("no %s labels on %s — not an opencharly image (use --all for every label)", "ai.opencharly.*", imageRef)
	}
	for _, k := range keys {
		fmt.Printf("%s=%s\n", k, labels[k])
	}
	return nil
}

// canonicalLabelKey expands the ai.opencharly.<key> shorthand: a bare token without dots refers
// to the capability-contract namespace. Moved from charly/box_labels_cmd.go (K3 reentry-class
// dissolution).
func canonicalLabelKey(k string) string {
	if strings.Contains(k, ".") {
		return k
	}
	return "ai.opencharly." + k
}

// sortedLabelKeys returns the label keys to print, sorted; without --all only the
// ai.opencharly.* contract participates. Moved from charly/box_labels_cmd.go (K3 reentry-class
// dissolution).
func sortedLabelKeys(labels map[string]string, all bool) []string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		if !all && !strings.HasPrefix(k, "ai.opencharly.") {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// --- box new (candy/project/box) ---

// newGrammar is the `charly box new candy/project/box …` subcommand group. Each leaf's Run calls the
// sdk/kit scaffold ENGINE directly (kit.ScaffoldCandy / kit.ScaffoldProject / kit.AddBox), so the
// whole `new` group externalizes with ZERO core reentry — the scaffolders already live in sdk/kit.
type newGrammar struct {
	Candy   newCandyGrammar   `cmd:"" name:"candy" help:"Scaffold a candy directory"`
	Project newProjectGrammar `cmd:"" name:"project" help:"Scaffold a fresh charly project (charly.yml + candy/)"`
	Box     newBoxGrammar     `cmd:"" name:"box" help:"Add a new box entry to charly.yml"`
}

// dispatchNew kong-parses the `new` subcommand tree and runs the selected leaf (kctx.Run dispatches
// to that leaf's Run — none needs the host reverse channel).
func dispatchNew(args []string) error {
	var g newGrammar
	return sdk.RunInProcCLI("box new", &g, args)
}

type newCandyGrammar struct {
	Name string `arg:"" help:"Candy name"`
}

func (c *newCandyGrammar) Run() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := kit.ScaffoldCandy(dir, c.Name); err != nil {
		return err
	}
	fmt.Printf("Created candy at %s\n", filepath.Join(dir, kit.DefaultCandyDir, c.Name))
	fmt.Println("Files created:")
	fmt.Println("  charly.yml - Candy config (distro packages, require, env, port, route, service)")
	fmt.Println()
	fmt.Println("Optional files you can add:")
	fmt.Println("  root.yml        - Custom root install task")
	fmt.Println("  pixi.toml       - Python/conda packages")
	fmt.Println("  package.json    - npm packages")
	fmt.Println("  Cargo.toml      - Rust crate (requires src/)")
	fmt.Println("  user.yml        - Custom user install task")
	return nil
}

type newProjectGrammar struct {
	Dir string `arg:"" help:"Directory to scaffold the project in (created if missing)"`
}

func (c *newProjectGrammar) Run() error {
	if err := kit.ScaffoldProject(c.Dir); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Scaffolded project at %s\n", c.Dir)
	fmt.Fprintln(os.Stderr, "Next steps:")
	fmt.Fprintln(os.Stderr, "  # The distro/builder/init build vocabulary is embedded — declare distro:/builder:/init: only to override it.")
	fmt.Fprintln(os.Stderr, "  # Add a candy, populate it, wire it into a box, then build:")
	fmt.Fprintln(os.Stderr, "  charly -C "+c.Dir+" box new candy my-candy")
	fmt.Fprintln(os.Stderr, "  charly -C "+c.Dir+" candy add-rpm my-candy curl jq")
	fmt.Fprintln(os.Stderr, "  charly -C "+c.Dir+" box new box my-box --base arch-image --candy my-candy")
	fmt.Fprintln(os.Stderr, "  charly -C "+c.Dir+" box build my-box")
	return nil
}

type newBoxGrammar struct {
	Name    string   `arg:"" help:"Name for the new box entry"`
	Base    string   `name:"base" required:"" help:"Source node the new box starts from (from:), e.g. arch-image"`
	Candies []string `name:"candy" sep:"," help:"Comma-separated list of candy names to require"`
}

func (c *newBoxGrammar) Run() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := kit.AddBox(dir, c.Name, c.Base, c.Candies); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Added box %s to charly.yml\n", c.Name)
	return nil
}
