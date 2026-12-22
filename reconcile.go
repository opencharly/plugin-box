package box

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/callerror"
	"github.com/opencharly/spec/spec"
)

// reconcileGrammar is `charly box reconcile`: it moves the project's repository references at an older
// CalVer tag to the newest release (D-REF-5). Core says where they stand and what that release is.
type reconcileGrammar struct {
	Repository []string `arg:"" optional:"" help:"Move only these repositories, such as opencharly/plugin-box"`
	Emit       bool     `help:"Print the diff and change no file"`
	output
}

// move is one reference to be moved, as `#BoxReconciled` prints it.
type move struct {
	File    string             `json:"file"`
	Line    spec.Line          `json:"line"`
	Repo    spec.Repo          `json:"repo"`
	Tag     spec.RepositoryTag `json:"tag"`
	Release spec.Release       `json:"release"`

	column spec.Line
}

func (g *reconcileGrammar) Run(c *call) error {
	root, err := c.project()
	if err != nil {
		return err
	}
	if c.exec == nil {
		return fmt.Errorf("box reconcile: core, which reads the project's documents, cannot be reached: %w", c.hostErr)
	}
	moves, err := g.moves(c)
	if err != nil {
		return fmt.Errorf("box reconcile: %w", err)
	}
	diff, err := apply(root, moves, !g.Emit)
	if err != nil {
		return fmt.Errorf("box reconcile: %w", err)
	}
	return g.print(c, map[string][]move{"move": moves}, func() error {
		if len(moves) == 0 {
			diff = "Every reference at a CalVer tag names the newest release.\n"
		}
		_, err := io.WriteString(c.Stdout, diff)
		return err
	})
}

// moves is every reference to be moved, in the order of the documents.
func (g *reconcileGrammar) moves(c *call) ([]move, error) {
	answer, err := c.exec.Get(c.ctx, spec.StoreKeyWire{Document: &struct{}{}})
	if err != nil {
		return nil, fmt.Errorf("read where the project writes references: %w", err)
	}
	if answer.Document == nil {
		return nil, errors.New("core answered no documents")
	}
	written, err := g.written(*answer.Document)
	if err != nil {
		return nil, err
	}

	newest := map[spec.Repo]spec.Release{}
	for _, m := range written {
		newest[m.Repo] = ""
	}
	var unknown []error
	for _, repo := range slices.Sorted(maps.Keys(newest)) {
		answer, err := c.exec.Get(c.ctx, spec.StoreKeyWire{Release: repo})
		if err == nil {
			err = sdk.ValidateGenerated("#Release", answer.Release)
		}
		if err != nil {
			unknown = append(unknown, fmt.Errorf("the newest release of %s: %w", repo, err))
		}
		newest[repo] = answer.Release
	}
	if err := errors.Join(unknown...); err != nil {
		return nil, err
	}

	moves := []move{}
	for _, m := range written {
		m.Release = newest[m.Repo]
		if string(m.Tag) < string(m.Release) { // a CalVer tag has a fixed width, so text order is time order
			moves = append(moves, m)
		}
	}
	return moves, nil
}

// written is every reference at a CalVer tag, of the repositories the call names or of all. What D-REF-5
// refuses is an error here, before any release is asked for.
func (g *reconcileGrammar) written(documents []spec.DocumentReport) ([]move, error) {
	var written []move
	var refused []error
	overridden := map[spec.Repo]spec.Directory{}
	missing := map[string]bool{}
	for _, name := range g.Repository {
		missing[name] = true
	}
	for _, d := range documents {
		if d.Error != nil {
			refused = append(refused, fmt.Errorf("the document %s: %w", d.File, &callerror.Error{Said: *d.Error}))
			continue
		}
		if d.Reference == nil {
			return nil, fmt.Errorf("core answered neither references nor an error for %s", d.File)
		}
		for _, r := range *d.Reference {
			if len(g.Repository) > 0 && !slices.Contains(g.Repository, string(r.Repo)) || sdk.ValidateGenerated("#Release", r.Tag) != nil {
				continue
			}
			delete(missing, string(r.Repo))
			if r.Override != "" {
				overridden[r.Repo] = r.Override
			}
			written = append(written, move{File: string(d.File), Line: r.Line, column: r.Column, Repo: r.Repo, Tag: r.Tag})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(missing)) {
		refused = append(refused, fmt.Errorf("no reference of the project names %s at a CalVer tag", name))
	}
	for _, repo := range slices.Sorted(maps.Keys(overridden)) {
		refused = append(refused, fmt.Errorf("CHARLY_REPO_OVERRIDE replaces %s with %s: run it without that override", repo, overridden[repo]))
	}
	return written, errors.Join(refused...)
}

// apply makes the moves in the files below root and returns their diff. It writes only when every move
// fits its file. A release is as long as the tag it replaces, so no other byte of a file changes.
func apply(root string, moves []move, write bool) (diff string, failed error) {
	below, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer func() { failed = errors.Join(failed, below.Close()) }()

	flag := os.O_RDONLY
	if write {
		flag = os.O_RDWR
	}
	var out strings.Builder
	var pending []func() error
	for _, name := range files(moves) {
		file, err := below.OpenFile(filepath.FromSlash(name), flag, 0)
		if err != nil {
			return "", err
		}
		defer func() { failed = errors.Join(failed, file.Close()) }()
		old, err := io.ReadAll(file)
		if err != nil {
			return "", err
		}
		changed := bytes.Clone(old)
		for _, m := range moves {
			if m.File != name {
				continue
			}
			at, err := tagAt(old, m)
			if err != nil {
				return "", err
			}
			copy(changed[at:], m.Release)
			pending = append(pending, func() error {
				_, err := file.WriteAt([]byte(m.Release), int64(at))
				return err
			})
		}
		writeDiff(&out, name, old, changed)
	}
	if write {
		for _, change := range pending {
			if err := change(); err != nil {
				return "", err
			}
		}
	}
	return out.String(), nil
}

// files is each file of the moves once, in their order.
func files(moves []move) []string {
	var names []string
	for _, m := range moves {
		if !slices.Contains(names, m.File) {
			names = append(names, m.File)
		}
	}
	return names
}

// tagAt is the offset of the tag of the reference whose opening quote stands at the move's place. YAML has no
// plain text that starts with `@`, so there is one.
func tagAt(content []byte, m move) (int, error) {
	rest := content
	for range m.Line - 1 {
		_, rest, _ = bytes.Cut(rest, []byte("\n"))
	}
	for range m.column - 1 {
		_, size := utf8.DecodeRune(rest)
		rest = rest[size:]
	}
	name := string(m.Repo)
	if strings.Count(name, "/") == 1 {
		name = spec.GitSourcePrefix + name
	}
	before := "@" + name + ":"
	reference := before + string(m.Tag)
	if !bytes.HasPrefix(rest, []byte("'"+reference+"'")) && !bytes.HasPrefix(rest, []byte(`"`+reference+`"`)) {
		return 0, fmt.Errorf("%s:%d:%d: '%s' does not stand there in quotes; no file is changed", m.File, m.Line, m.column, reference)
	}
	return len(content) - len(rest) + len("'"+before), nil
}

// writeDiff writes the unified diff of a file whose lines keep their number, without context lines.
func writeDiff(out *strings.Builder, name string, before, after []byte) {
	fmt.Fprintf(out, "--- a/%[1]s\n+++ b/%[1]s\n", name)
	was, is := bytes.SplitAfter(before, []byte("\n")), bytes.SplitAfter(after, []byte("\n"))
	for i := range was {
		if bytes.Equal(was[i], is[i]) {
			continue
		}
		end := ""
		if !bytes.HasSuffix(was[i], []byte("\n")) {
			end = "\n\\ No newline at end of file\n"
		}
		fmt.Fprintf(out, "@@ -%[1]d +%[1]d @@\n-%[2]s%[4]s+%[3]s%[4]s", i+1, was[i], is[i], end)
	}
}
