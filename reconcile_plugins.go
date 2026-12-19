package box

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/opencharly/spec/proc"
	"github.com/opencharly/spec/refs"
	"github.com/opencharly/spec/spec"
)

// reconcile_plugins.go — the `plugin:` half of `charly box reconcile`, the one writer of a
// declaration's `release` and `digest` (D-REF-5). A declaration's repository is aligned like any
// other pin, and its digest is that of the release's fetched tree (D-REF-3). An entry that names
// only its `repo:` gets both fields written.

// pluginEntry is one entry of a document's `plugin:`, as nodes of the authored file.
type pluginEntry struct {
	name                           string
	body                           *yaml.Node
	repoKey, repo, release, digest *yaml.Node
}

func (d pluginEntry) repoPath() string {
	path, _ := spec.NormalizeRepoSpec(d.repo.Value)
	return path
}

// pluginEntries returns the entries of the document's own `plugin:` directive. A candy's nested
// `plugin:` block is not one.
func pluginEntries(root *yaml.Node) []pluginEntry {
	if len(root.Content) == 0 {
		return nil
	}
	decls := mappingValue(root.Content[0], "plugin")
	if decls == nil || decls.Kind != yaml.MappingNode {
		return nil
	}
	var out []pluginEntry
	for i := 0; i+1 < len(decls.Content); i += 2 {
		d := pluginEntry{name: decls.Content[i].Value, body: decls.Content[i+1]}
		if d.body.Kind != yaml.MappingNode {
			continue
		}
		for j := 0; j+1 < len(d.body.Content); j += 2 {
			switch key, val := d.body.Content[j], d.body.Content[j+1]; key.Value {
			case "repo":
				d.repoKey, d.repo = key, val
			case "release":
				d.release = val
			case "digest":
				d.digest = val
			}
		}
		if d.repo != nil && d.repo.Value != "" {
			out = append(out, d)
		}
	}
	return out
}

func mappingValue(n *yaml.Node, key string) *yaml.Node {
	if n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// releaseDigestFn is the digest of one release's fetched tree — a package var so tests read a local
// tree. An override would hash a working tree that is not the release, so it is refused.
var releaseDigestFn = func(repoPath, release string) (string, error) {
	if _, ok, err := proc.RepoOverrideDir(repoPath, os.Getenv(proc.RepoOverrideEnv)); err != nil {
		return "", err
	} else if ok {
		return "", fmt.Errorf("%s is overridden by %s: unset it to write the release's digest", repoPath, proc.RepoOverrideEnv)
	}
	dir, err := refs.DownloadRepo(repoPath, release)
	if err != nil {
		return "", err
	}
	return refs.TreeDigest(dir)
}

// pluginEdit is what one entry's release and digest become.
type pluginEdit struct {
	entry           pluginEntry
	release, digest string
}

func (e pluginEdit) was() string {
	return fmt.Sprintf("plugin %s %s %s", e.entry.name, scalarOr(e.entry.release, "(no release)"), scalarOr(e.entry.digest, "(no digest)"))
}

func (e pluginEdit) becomes() string { return fmt.Sprintf("%s %s", e.release, e.digest) }

func scalarOr(n *yaml.Node, absent string) string {
	if n == nil {
		return absent
	}
	return n.Value
}

// pluginEdits returns an edit for every entry whose release or digest differs from its
// repository's target release and that release's digest.
func pluginEdits(entries []pluginEntry, target map[string]string) ([]pluginEdit, error) {
	var out []pluginEdit
	for _, d := range entries {
		release := target[d.repoPath()]
		digest, err := releaseDigestFn(d.repoPath(), release)
		if err != nil {
			return nil, fmt.Errorf("plugin %s: %w", d.name, err)
		}
		if scalarOr(d.release, "") != release || scalarOr(d.digest, "") != digest {
			out = append(out, pluginEdit{entry: d, release: release, digest: digest})
		}
	}
	return out, nil
}

// applyPluginEdits writes each entry's release and digest into the authored bytes: a present value
// is replaced on its line, and a missing field is added in the entry's own style. Edits run from
// the last line to the first, so an added line moves no line still to be edited.
func applyPluginEdits(src []byte, edits []pluginEdit) ([]byte, error) {
	lines := strings.Split(string(src), "\n")
	ordered := slices.Clone(edits)
	slices.SortFunc(ordered, func(a, b pluginEdit) int { return b.entry.repo.Line - a.entry.repo.Line })
	for _, e := range ordered {
		flow := e.entry.body.Style&yaml.FlowStyle != 0
		var missing []string
		for _, f := range []struct {
			key, value string
			node       *yaml.Node
		}{{"release", e.release, e.entry.release}, {"digest", e.digest, e.entry.digest}} {
			switch {
			case f.node != nil:
				// The value keeps its author's quoting.
				if err := replaceOnLine(lines, f.node.Line, authored(f.node), quoted(f.node.Style, f.value)); err != nil {
					return nil, err
				}
			case flow && f.key == "digest":
				missing = append(missing, f.key+": "+quoted(yaml.DoubleQuotedStyle, f.value))
			default:
				missing = append(missing, f.key+": "+f.value)
			}
		}
		if len(missing) == 0 {
			continue
		}
		if flow {
			repo := authored(e.entry.repo)
			if err := replaceOnLine(lines, e.entry.repo.Line, repo, repo+", "+strings.Join(missing, ", ")); err != nil {
				return nil, err
			}
			continue
		}
		indent := strings.Repeat(" ", e.entry.repoKey.Column-1)
		for i := range missing {
			missing[i] = indent + missing[i]
		}
		lines = slices.Insert(lines, e.entry.repo.Line, missing...)
	}
	return []byte(strings.Join(lines, "\n")), nil
}

// authored is a scalar as its file writes it, quotes included.
func authored(n *yaml.Node) string { return quoted(n.Style, n.Value) }

func quoted(style yaml.Style, value string) string {
	switch {
	case style&yaml.DoubleQuotedStyle != 0:
		return `"` + value + `"`
	case style&yaml.SingleQuotedStyle != 0:
		return "'" + value + "'"
	}
	return value
}

func replaceOnLine(lines []string, line int, from, to string) error {
	if line < 1 || line > len(lines) || !strings.Contains(lines[line-1], from) {
		return fmt.Errorf("value %q not present on line %d", from, line)
	}
	lines[line-1] = strings.Replace(lines[line-1], from, to, 1)
	return nil
}
