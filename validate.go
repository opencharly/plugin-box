package box

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/opencharly/spec/spec"
)

// validateGrammar is the `charly box validate [--include-disabled]` CLI surface.
type validateGrammar struct {
	IncludeDisabled bool `name:"include-disabled" help:"Include boxes with enabled: false in validation (does not modify charly.yml)"`
}

// dispatchValidate runs `charly box validate`: it asks core for the plugin closure of the project
// the call serves through the host `closure` method (D-PLUG-6) and prints it. Core
// computes the closure; the command only formats it.
func dispatchValidate(hc *hostClient, args []string) error {
	var g validateGrammar
	if done, err := parseLeaf("validate", &g, args); err != nil || done {
		return err
	}
	if hc == nil || hc.exec == nil {
		const refusal = "box validate: no host service is attached; the plugin closure is answered by core's closure method"
		if hc != nil && hc.hostErr != nil {
			return fmt.Errorf("%s: %w", refusal, hc.hostErr)
		}
		return errors.New(refusal)
	}
	report, err := hc.exec.Closure(hc.ctx)
	if err != nil {
		return fmt.Errorf("box validate: %w", err)
	}
	return printClosure(os.Stdout, report)
}

// printClosure writes the plugin closure as a tree, one block per plugin: its word, repository and
// rev with its tags (or the working-tree override), how it runs, whether the project uses it, the registry
// keys it provides and every declaring path. A plugin the project's own `plugin:` declares whose
// words are never used is an error (D-PLUG-6, D-LAW-2); the report is printed in full first, so
// the error lists what to delete.
func printClosure(w io.Writer, report spec.ClosureOutput) error {
	if len(report.Plugin) == 0 {
		_, err := fmt.Fprintln(w, "plugin closure: no plugins")
		return err
	}
	var unused []string
	for _, p := range report.Plugin {
		if _, err := fmt.Fprintf(w, "%s  %s  run=%s  used=%t\n", p.Word, pluginSource(p), p.Run, p.Used); err != nil {
			return err
		}
		if len(p.Provide) > 0 {
			if _, err := fmt.Fprintf(w, "  provides: %s\n", joinKeys(p.Provide)); err != nil {
				return err
			}
		}
		for _, path := range p.Via {
			if _, err := fmt.Fprintf(w, "  via: %s\n", declaringPath(path)); err != nil {
				return err
			}
		}
		if !p.Used && declaredByProject(p) {
			unused = append(unused, string(p.Word))
		}
	}
	if len(unused) > 0 {
		return fmt.Errorf("box validate: plugin %s declared by the project provides words nothing uses; delete the declaration (D-PLUG-6)", strings.Join(unused, ", "))
	}
	return nil
}

// pluginSource renders where a plugin comes from: the repository at its rev, with the tags its
// declarations write, or the working tree a repository override names (D-REF-9, D-PLUG-6).
func pluginSource(p spec.ClosurePlugin) string {
	if p.Override != "" {
		return fmt.Sprintf("%s (override %s)", p.Repo, p.Override)
	}
	src := fmt.Sprintf("%s@%s", p.Repo, p.Rev)
	if len(p.Tag) == 0 {
		return src
	}
	tags := make([]string, len(p.Tag))
	for i, t := range p.Tag {
		tags[i] = string(t)
	}
	return fmt.Sprintf("%s (%s)", src, strings.Join(tags, ", "))
}

// declaringPath renders one declaring path; the empty path is the project's own `plugin:` list.
func declaringPath(path []spec.Name) string {
	if len(path) == 0 {
		return "the project"
	}
	words := make([]string, len(path))
	for i, w := range path {
		words[i] = string(w)
	}
	return "the project > " + strings.Join(words, " > ")
}

// declaredByProject reports whether one declaring path is the project's own `plugin:` list.
func declaredByProject(p spec.ClosurePlugin) bool {
	for _, path := range p.Via {
		if len(path) == 0 {
			return true
		}
	}
	return false
}

func joinKeys(keys []spec.Key) string {
	words := make([]string, len(keys))
	for i, k := range keys {
		words[i] = string(k)
	}
	return strings.Join(words, ", ")
}
