package box

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/opencharly/spec/spec"
)

// validateGrammar is `charly box validate`: core computes the plugin closure of the call's project
// and serves it through the host `closure` method; the command only formats it (D-PLUG-6).
type validateGrammar struct{ output }

func (g *validateGrammar) Run(c *call) error {
	if c.exec == nil {
		return fmt.Errorf("box validate: core, which computes the plugin closure, cannot be reached: %w", c.hostErr)
	}
	report, err := c.exec.Closure(c.ctx)
	if err != nil {
		return fmt.Errorf("box validate: %w", err)
	}
	if err := g.print(c, report, func() error { return printClosure(c.Stdout, report) }); err != nil {
		return err
	}
	return unused(report)
}

// printClosure writes the plugin closure as a tree, one block per plugin: its word, repository and
// rev with its tags (or the working-tree override), how it runs, whether the project uses it, the registry
// keys it provides and every declaring path, or that it is built in when no declaration names it.
func printClosure(w io.Writer, report spec.ClosureOutput) error {
	if len(report.Plugin) == 0 {
		_, err := fmt.Fprintln(w, "plugin closure: no plugins")
		return err
	}
	for _, p := range report.Plugin {
		if _, err := fmt.Fprintf(w, "%s  %s  run=%s  used=%t\n", p.Word, pluginSource(p), p.Run, p.Used); err != nil {
			return err
		}
		if len(p.Provide) > 0 {
			if _, err := fmt.Fprintf(w, "  provides: %s\n", joinKeys(p.Provide)); err != nil {
				return err
			}
		}
		if len(p.Via) == 0 {
			if _, err := fmt.Fprintln(w, "  built in: no declaration names it"); err != nil {
				return err
			}
		}
		for _, path := range p.Via {
			if _, err := fmt.Fprintf(w, "  via: %s\n", declaringPath(path)); err != nil {
				return err
			}
		}
	}
	return nil
}

// unused is the error for a plugin the project's own `plugin:` declares and nothing uses. A plugin that
// serves a command is used by typing it (D-PLUG-6).
func unused(report spec.ClosureOutput) error {
	var words []string
	for _, p := range report.Plugin {
		if !p.Used && declaredByProject(p) && !servesCommand(p) {
			words = append(words, string(p.Word))
		}
	}
	if len(words) == 0 {
		return nil
	}
	return fmt.Errorf("box validate: nothing uses %s, so delete it from the plugin: of the project", strings.Join(words, ", "))
}

// pluginSource renders where a plugin comes from: the repository at its rev, with the tags its
// declarations write, or the working tree a repository override names (D-REF-9, D-PLUG-6).
func pluginSource(p spec.ClosurePlugin) string {
	if p.Override != "" {
		return fmt.Sprintf("%s (override %s)", p.Repo, p.Override)
	}
	if p.Rev == "" {
		return string(p.Repo)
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

// servesCommand reports whether the plugin serves a command.
func servesCommand(p spec.ClosurePlugin) bool {
	return slices.ContainsFunc(p.Provide, func(k spec.Key) bool { return strings.HasPrefix(string(k), "subcommand:") })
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
