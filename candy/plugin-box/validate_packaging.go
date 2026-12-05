package box

// validate_packaging.go — D-VAL-23: a node that declares `packaging` declares nothing else but its
// `description`. Such a node holds the metadata of charly's own packages and installs nothing
// (D-CANDY-11), so the rule reads what the author WROTE — the keys of the node in its manifest —
// never the resolved model, whose zero values cannot tell an absent field from an empty one.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/opencharly/spec/spec"
)

// packagingNodeFields are the only fields a packaging node's candy body declares (D-VAL-23).
var packagingNodeFields = []string{"description", "packaging"}

// validatePackagingNodes reports every packaging node of the project's own manifests that declares
// anything besides its description and packaging: the project document in dir, and the manifest of
// every local candy. A fetched candy is its own repository's concern, as for the other authoring
// rules.
func validatePackagingNodes(dir string, vc *vctx, e *vErr) {
	for _, f := range projectManifests(dir, vc) {
		data, err := os.ReadFile(f)
		if err != nil {
			continue // a manifest that is not on disk holds no node to check; the loader reports it
		}
		faults, err := packagingNodeFaults(data)
		if err != nil {
			e.Add("%s: reading packaging nodes: %v", f, err)
			continue
		}
		for _, fault := range faults {
			e.Add("%s: %s", f, fault)
		}
	}
}

// projectManifests is the sorted, de-duplicated set of manifests the project authors: dir's own
// document and the manifest in the source directory of every local candy.
func projectManifests(dir string, vc *vctx) []string {
	seen := map[string]bool{}
	var out []string
	add := func(d string) {
		if d == "" {
			return
		}
		f := filepath.Join(d, spec.UnifiedFileName)
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	add(dir)
	for name, m := range vc.models {
		if vc.views[name].Remote {
			continue
		}
		add(m.SourceDir)
	}
	slices.Sort(out)
	return out
}

// packagingNodeFaults returns one message per node of a manifest (every YAML document in it) whose
// candy body declares `packaging` beside anything but its description, or that carries another
// kind beside that candy body. The fields are named in sorted order.
func packagingNodeFaults(data []byte) ([]string, error) {
	var faults []string
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	for {
		var doc yaml.Node
		if err := dec.Decode(&doc); err != nil {
			if errors.Is(err, io.EOF) {
				return faults, nil
			}
			return nil, err
		}
		if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
			continue
		}
		top := doc.Content[0]
		for i := 0; i+1 < len(top.Content); i += 2 {
			name, node := top.Content[i].Value, top.Content[i+1]
			if fault := packagingNodeFault(name, node); fault != "" {
				faults = append(faults, fault)
			}
		}
	}
}

// packagingNodeFault is the D-VAL-23 verdict on one top-level node: "" when the node declares no
// packaging, or declares it with nothing but its description.
func packagingNodeFault(name string, node *yaml.Node) string {
	if node.Kind != yaml.MappingNode {
		return ""
	}
	var body *yaml.Node
	var extra []string
	for i := 0; i+1 < len(node.Content); i += 2 {
		if k := node.Content[i].Value; k == "candy" {
			body = node.Content[i+1]
		} else {
			extra = append(extra, k)
		}
	}
	if body == nil || body.Kind != yaml.MappingNode {
		return ""
	}
	declares := false
	for i := 0; i+1 < len(body.Content); i += 2 {
		k := body.Content[i].Value
		switch {
		case k == "packaging":
			declares = true
		case !slices.Contains(packagingNodeFields, k):
			extra = append(extra, k)
		}
	}
	if !declares || len(extra) == 0 {
		return ""
	}
	slices.Sort(extra)
	return fmt.Sprintf("node %q declares packaging and also %s; a packaging node holds only its description and packaging (D-VAL-23)", name, strings.Join(extra, ", "))
}
