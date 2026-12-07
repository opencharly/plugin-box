package box

import (
	"strings"
	"testing"

	"github.com/opencharly/spec/spec"
)

// validatePackageEntries refuses a version OPERATOR in an authored package entry (D-CANDY-2) and
// leaves package NAMES alone. The accepting cases are the measured ones: the org's
// `name-<digits>` matches, which are all Debian names that a bare-rpm heuristic would refuse.
func TestValidatePackageEntriesRefusesAVersionOperator(t *testing.T) {
	run := func(top []string, tagged []string, managed []string) string {
		m := spec.CandyModel{Name: "c"}
		if top != nil || tagged != nil || managed != nil {
			m.TopPackages = top
			m.TagSections = map[string]spec.TagPkgConfig{"arch": {
				Package:  tagged,
				Managers: map[string]spec.PackageSection{"pacman": {FormatName: "pacman", Packages: managed}},
			}}
		}
		e := &vErr{}
		validatePackageEntries(newVctx(&spec.ResolvedProject{CandyModels: map[string]spec.CandyModel{"c": m}}), e)
		return strings.Join(e.msgs, "\n")
	}

	for _, pinned := range []string{"charly=2026.268.1917", "ripgrep=14.1.0", "foo>=2.0", "foo~1.2", "pacman:foo=1.2"} {
		got := run([]string{pinned}, nil, nil)
		if !strings.Contains(got, "D-CANDY-2") {
			t.Errorf("top-level package entry %q carrying a version operator was accepted: %q", pinned, got)
		}
	}
	if got := run(nil, []string{"foo=1.0"}, nil); !strings.Contains(got, "D-CANDY-2") {
		t.Errorf("a tagged package entry carrying a version operator was accepted: %q", got)
	}
	if got := run(nil, nil, []string{"foo=1.0"}); !strings.Contains(got, "D-CANDY-2") {
		t.Errorf("a manager-scoped package entry carrying a version operator was accepted: %q", got)
	}

	// The six measured Debian names (twelve entries; two candies carry the same six) that a
	// bare-rpm heuristic would refuse, plus one manager locator and three plain names.
	names := []string{
		"libkrb5-3", "libatk1.0-0t64", "libpango-1.0-0", "libatspi2.0-0t64",
		"libx11-6", "libglib2.0-0t64", "ripgrep", "pacman:ripgrep", "python3-pip", "g++",
	}
	if got := run(names, names, names); got != "" {
		t.Errorf("a package NAME was refused as a version pin: %q", got)
	}
}
