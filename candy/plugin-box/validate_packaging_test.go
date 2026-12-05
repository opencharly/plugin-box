package box

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opencharly/spec/spec"
)

// A packaging node declares nothing but its description and its packaging (D-VAL-23): every other
// field of its candy body, and every other kind beside it, is a fault naming the node and the field.
func TestPackagingNodeFaults(t *testing.T) {
	for _, tc := range []struct {
		name, manifest string
		want           []string
	}{
		{"a conforming node", `
charly-packaging:
    candy:
        description: charly's native packages.
        packaging:
            name: charly
`, nil},
		{"a node without packaging", `
tool:
    candy:
        description: a tool.
        package: [ripgrep]
`, nil},
		{"content beside packaging", `
charly:
    candy:
        description: charly, installed from its repository, with its package metadata beside it.
        package: [charly]
        plan:
            - check: charly runs
              command: charly version
        packaging:
            name: charly
`, []string{`node "charly" declares packaging and also package, plan; a packaging node holds only its description and packaging (D-VAL-23)`}},
		{"another kind beside the candy body", `
charly:
    candy:
        description: charly's native packages.
        packaging:
            name: charly
    skill:
        name: charly
`, []string{`node "charly" declares packaging and also skill; a packaging node holds only its description and packaging (D-VAL-23)`}},
		{"every document of the manifest", `
version: 1
---
charly-packaging:
    candy:
        description: charly's native packages.
        distro:
            fedora:
                package: [charly]
        packaging:
            name: charly
`, []string{`node "charly-packaging" declares packaging and also distro; a packaging node holds only its description and packaging (D-VAL-23)`}},
	} {
		got, err := packagingNodeFaults([]byte(tc.manifest))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: faults = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// The rule reads the project's own document and every local candy's manifest; a fetched candy's
// manifest is its own repository's concern.
func TestValidatePackagingNodesReadsTheProjectsOwnManifests(t *testing.T) {
	root, local, remote := t.TempDir(), t.TempDir(), t.TempDir()
	violating := "x:\n    candy:\n        description: d\n        package: [p]\n        packaging:\n            name: x\n"
	for _, d := range []string{root, local, remote} {
		if err := os.WriteFile(filepath.Join(d, spec.UnifiedFileName), []byte(violating), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	vc := newVctx(&spec.ResolvedProject{
		CandyModels: map[string]spec.CandyModel{"l": {Name: "l", SourceDir: local}, "r": {Name: "r", SourceDir: remote}},
		Candies:     map[string]spec.CandyView{"l": {}, "r": {Remote: true}},
	})
	e := &vErr{}
	validatePackagingNodes(root, vc, e)
	got := strings.Join(e.msgs, "\n")
	for _, d := range []string{root, local} {
		if !strings.Contains(got, filepath.Join(d, spec.UnifiedFileName)) {
			t.Errorf("faults %q name no fault in %s", got, d)
		}
	}
	if strings.Contains(got, remote) {
		t.Errorf("faults %q include the fetched candy's manifest %s", got, remote)
	}
}

// A packaging node is valid content: it holds the metadata of charly's own packages and installs
// nothing (D-CANDY-11), so the content rule accepts it with no install file of its own.
func TestPackagingNodeIsContent(t *testing.T) {
	rp := &spec.ResolvedProject{
		CandyModels: map[string]spec.CandyModel{"charly-packaging": {Name: "charly-packaging", Packaging: &spec.Packaging{Name: "charly"}}},
		Candies:     map[string]spec.CandyView{"charly-packaging": {Description: "charly's native packages."}},
	}
	e := &vErr{}
	validateCandyContents(newVctx(rp), e)
	if len(e.msgs) != 0 {
		t.Errorf("a packaging node: validate reports %q, want no fault (D-CANDY-11)", e.msgs)
	}
}
