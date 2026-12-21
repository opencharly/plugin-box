package box

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/refs"
	"github.com/opencharly/spec/spec"
	"gopkg.in/yaml.v3"
)

// reconcileGrammar is the `charly box reconcile [--dry-run]` CLI surface.
type reconcileGrammar struct {
	DryRun bool `name:"dry-run" help:"Print the diff without writing any file."`
}

// calVerRef is a repository reference whose tag is a CalVer release (D-REF-3, D-REF-11), with the
// path of a candy in it where a `require:` entry writes one. A rev, a branch, `latest`, any other tag
// and an image reference do not match, so they stand as their author wrote them (D-REF-5).
var calVerRef = regexp.MustCompile(`^@([a-z0-9-]+\.[a-z0-9.-]+/[A-Za-z0-9-]+/[A-Za-z0-9_.-]+)(?:/[^\s:@]+)?:(v[0-9]{4}\.[0-9]{3}\.[0-9]{4})$`)

// calVerTag is the form of a release's tag (#Release).
var calVerTag = regexp.MustCompile(`^v[0-9]{4}\.[0-9]{3}\.[0-9]{4}$`)

// newestReleaseFn asks a repository's host for its newest release; tests replace it.
var newestReleaseFn = func(repo string) (string, error) { return refs.GitLatestTag(refs.RepoGitURL(repo)) }

// tagMove is one CalVer tag to move, on one line of one file.
type tagMove struct {
	line     int
	from, to string
}

// dispatchReconcile runs `charly box reconcile` (D-REF-5): it moves the CalVer tag of every repository
// reference of the project's documents to the newest release its host lists now, and prints the diff.
// Every file is read and every host asked before the first file is written.
func dispatchReconcile(args []string) error {
	var g reconcileGrammar
	if done, err := parseLeaf("reconcile", &g, args); err != nil || done {
		return err
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	files := reconcileFiles(dir)
	if len(files) == 0 {
		return fmt.Errorf("no charly.yml in %s: run from a project directory or use -C", dir)
	}
	newest := map[string]string{}
	written := map[string][]byte{}
	moved := 0
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		moves, err := tagMoves(src, newest)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		if len(moves) == 0 {
			continue
		}
		out, err := moveTags(src, moves)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		written[f] = out
		moved += len(moves)
		if err := printMoves(os.Stdout, relTo(dir, f), moves); err != nil {
			return err
		}
	}
	if moved == 0 {
		fmt.Println("every CalVer tag is its repository's newest release")
		return nil
	}
	if g.DryRun {
		return nil
	}
	for _, f := range files {
		out, ok := written[f]
		if !ok {
			continue
		}
		if err := os.WriteFile(f, out, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// tagMoves returns the moves of one document. newest holds the releases asked for so far, so each host
// is asked once per repository.
func tagMoves(src []byte, newest map[string]string) ([]tagMove, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(src, &root); err != nil {
		return nil, err
	}
	var moves []tagMove
	var failed error
	walkScalars(&root, func(n *yaml.Node) {
		m := calVerRef.FindStringSubmatch(n.Value)
		if m == nil || failed != nil {
			return
		}
		repo, tag := m[1], m[2]
		if _, ok := newest[repo]; !ok {
			release, err := newestReleaseFn(repo)
			if err != nil {
				failed = fmt.Errorf("the newest release of %s: %w", repo, err)
				return
			}
			if !calVerTag.MatchString(release) {
				failed = fmt.Errorf("the newest release of %s: its newest tag %s is not a CalVer release", repo, release)
				return
			}
			newest[repo] = release
		}
		if to := newest[repo]; to != tag {
			moves = append(moves, tagMove{line: n.Line, from: n.Value, to: strings.TrimSuffix(n.Value, tag) + to})
		}
	})
	return moves, failed
}

// moveTags rewrites the moved references in the authored bytes, so comments, quoting and every other
// line stay as they are. A line that does not hold its reference is an error, never a guess.
func moveTags(src []byte, moves []tagMove) ([]byte, error) {
	lines := strings.Split(string(src), "\n")
	for _, m := range moves {
		if m.line < 1 || m.line > len(lines) || !strings.Contains(lines[m.line-1], m.from) {
			return nil, fmt.Errorf("%s is not on line %d", m.from, m.line)
		}
		lines[m.line-1] = strings.Replace(lines[m.line-1], m.from, m.to, 1)
	}
	return []byte(strings.Join(lines, "\n")), nil
}

// printMoves writes the diff of one file.
func printMoves(w io.Writer, file string, moves []tagMove) error {
	for _, m := range moves {
		if _, err := fmt.Fprintf(w, "%s:%d\n- %s\n+ %s\n", file, m.line, m.from, m.to); err != nil {
			return err
		}
	}
	return nil
}

// reconcileFiles returns the project's documents: its charly.yml and every YAML file under box/ and
// candy/, a submodule's excepted, because that is another project.
func reconcileFiles(dir string) []string {
	var out []string
	if p := filepath.Join(dir, spec.UnifiedFileName); kit.FileExists(p) {
		out = append(out, p)
	}
	for _, sub := range []string{kit.DefaultBoxDir, kit.DefaultCandyDir} {
		root := filepath.Join(dir, sub)
		_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err != nil || info == nil {
				return nil
			}
			if info.IsDir() {
				if kit.IsGitSubmoduleDir(p, root) {
					return filepath.SkipDir
				}
				return nil
			}
			if ext := filepath.Ext(p); ext == ".yml" || ext == ".yaml" {
				out = append(out, p)
			}
			return nil
		})
	}
	return out
}

// walkScalars visits every scalar of a YAML tree.
func walkScalars(n *yaml.Node, fn func(*yaml.Node)) {
	if n == nil {
		return
	}
	if n.Kind == yaml.ScalarNode {
		fn(n)
		return
	}
	for _, c := range n.Content {
		walkScalars(c, fn)
	}
}

// relTo names a file relative to the project.
func relTo(root, path string) string {
	if r, err := filepath.Rel(root, path); err == nil {
		return r
	}
	return path
}
